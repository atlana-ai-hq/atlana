// Package hookrun is the dispatcher agents call when a hook fires.
//
// It reads the agent's native payload, normalizes it to a single JSON shape
// ({"event","agent","tool","path","command","prompt","cwd"}), picks the installed
// hooks that match and runs each script. Exit 2 from a script denies the action
// and is passed on to the agent (Claude Code treats exit 2 as a block).
// A hook with input: raw gets the agent's payload unchanged instead (ADR 0021).
package hookrun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// Event is the normalized payload scripts get on stdin.
type Event struct {
	Event   string `json:"event"`
	Agent   string `json:"agent"`
	Tool    string `json:"tool,omitempty"`
	Path    string `json:"path,omitempty"`
	Command string `json:"command,omitempty"`
	Prompt  string `json:"prompt,omitempty"`
	Cwd     string `json:"cwd,omitempty"`

	// Session context, so a hook can group events without the native payload
	// (ADR 0022). Empty when the agent doesn't send it; never guessed.
	SessionID string `json:"session_id,omitempty"`
	TS        string `json:"ts,omitempty"`        // the agent's timestamp, as sent
	ToolName  string `json:"tool_name,omitempty"` // the agent's own tool name
	Outcome   string `json:"outcome,omitempty"`   // post_tool: "ok" ("unknown" for codex); post_tool_failure: "error"
	ExitCode  *int   `json:"exit_code,omitempty"` // when the agent or the error text gives it
	Error     string `json:"error,omitempty"`     // error text, capped at MaxError bytes

	// Raw is the agent's own payload, given as is to hooks with input: raw.
	Raw []byte `json:"-"`
}

// MaxError caps Event.Error.
const MaxError = 2048

var exitCodeRE = regexp.MustCompile(`(?i)exit (?:code|status) (-?\d+)`)

// Normalize converts the native payload. toolCategory comes from the agent's adapter.
func Normalize(agent, event string, payload map[string]any, toolCategory func(string) string) Event {
	ev := Event{Event: event, Agent: agent}
	str := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if s, ok := m[k].(string); ok && s != "" {
				return s
			}
		}
		return ""
	}
	ev.Cwd = str(payload, "cwd")
	ev.Prompt = str(payload, "prompt")
	ev.SessionID = str(payload, "session_id", "sessionId", "conversation_id", "conversationId", "trajectoryId")
	ev.TS = str(payload, "timestamp", "ts")
	if name := str(payload, "tool_name"); name != "" {
		ev.Tool = toolCategory(name)
		ev.ToolName = name
	}
	if in, ok := payload["tool_input"].(map[string]any); ok {
		ev.Path = str(in, "file_path", "filePath", "path", "absolute_path", "notebook_path")
		ev.Command = str(in, "command")
		if ev.Cwd == "" {
			ev.Cwd = str(in, "working_directory", "workingDirectory")
		}
	}
	// Antigravity: {"toolCall": {"name", "args"}, "lastUserInput"}.
	if tc, ok := payload["toolCall"].(map[string]any); ok {
		if name := str(tc, "name"); name != "" {
			ev.Tool = toolCategory(name)
			ev.ToolName = name
		}
		if args, ok := tc["args"].(map[string]any); ok {
			ev.Path = str(args, "TargetFile", "AbsolutePath", "Path")
			ev.Command = str(args, "CommandLine")
		}
	}
	// Cursor: afterShellExecution / afterFileEdit put command and file_path at the top level.
	if ev.Command == "" {
		ev.Command = str(payload, "command")
	}
	if ev.Path == "" {
		ev.Path = str(payload, "file_path", "filePath", "path")
	}
	if ev.Cwd == "" {
		if roots, ok := payload["workspace_roots"].([]any); ok && len(roots) > 0 {
			if s, ok := roots[0].(string); ok {
				ev.Cwd = s
			}
		}
	}
	if ev.Prompt == "" {
		ev.Prompt = str(payload, "lastUserInput")
	}
	switch event {
	case "post_tool":
		ev.Outcome = "ok"
		if agent == "codex" {
			// Codex reports failed commands as PostToolUse too, without an
			// exit code: the outcome isn't known (ADR 0022).
			ev.Outcome = "unknown"
		}
	case "post_tool_failure":
		ev.Outcome = "error"
		ev.Error = str(payload, "error", "error_message")
		if len(ev.Error) > MaxError {
			ev.Error = ev.Error[:MaxError]
		}
	}
	if n, ok := payload["exit_code"].(float64); ok {
		c := int(n)
		ev.ExitCode = &c
	} else if m := exitCodeRE.FindStringSubmatch(ev.Error); m != nil {
		if c, err := strconv.Atoi(m[1]); err == nil {
			ev.ExitCode = &c
		}
	}
	if ev.Path != "" && ev.Cwd != "" && filepath.IsAbs(ev.Path) {
		if rel, err := filepath.Rel(ev.Cwd, ev.Path); err == nil && !strings.HasPrefix(rel, "..") {
			ev.Path = filepath.ToSlash(rel)
		}
	}
	return ev
}

// Matches says whether the hook applies to the event.
func Matches(h manifest.Hook, ev Event) bool {
	if h.Event != ev.Event {
		return false
	}
	if len(h.Match.Tool) > 0 && !contains(h.Match.Tool, ev.Tool) {
		return false
	}
	if len(h.Match.Path) > 0 {
		if ev.Path == "" {
			return false
		}
		ok := false
		for _, g := range h.Match.Path {
			if Glob(g, ev.Path) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// Glob matches paths with "/" using *, ? and ** (any depth).
func Glob(pattern, path string) bool {
	var re strings.Builder
	re.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '*' && i+1 < len(pattern) && pattern[i+1] == '*':
			i++
			if i+1 < len(pattern) && pattern[i+1] == '/' {
				i++
				re.WriteString("(.*/)?")
			} else {
				re.WriteString(".*")
			}
		case c == '*':
			re.WriteString("[^/]*")
		case c == '?':
			re.WriteString("[^/]")
		default:
			re.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	re.WriteString("$")
	ok, _ := regexp.MatchString(re.String(), path)
	return ok
}

// Hooks reads the hooks installed in dir (<dir>/<pack>/<hook>/hook.yaml), in a stable order.
func Hooks(dir string) ([]manifest.Hook, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*", "*", "hook.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []manifest.Hook
	for _, f := range files {
		h, err := manifest.ParseHook(filepath.Dir(f))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		out = append(out, h)
	}
	return out, nil
}

// Dispatch runs the matching hooks and returns the exit code for the agent:
// 2 if any denied, 0 otherwise (failures that aren't a denial only warn).
// packs (optional) limits it to those packs' hooks, for agents with one plugin per pack.
func Dispatch(dir string, ev Event, stderr io.Writer, packs ...string) int {
	hooks, err := Hooks(dir)
	if err != nil {
		fmt.Fprintln(stderr, "station hook:", err)
		return 0
	}
	if len(packs) > 0 {
		want := map[string]bool{}
		for _, p := range packs {
			want[p] = true
		}
		kept := hooks[:0]
		for _, h := range hooks {
			if want[filepath.Base(filepath.Dir(h.Dir))] {
				kept = append(kept, h)
			}
		}
		hooks = kept
	}
	normalized, _ := json.Marshal(ev)
	for _, h := range hooks {
		input := normalized
		if h.Raw() && len(ev.Raw) > 0 {
			input = ev.Raw
		}
		if !Matches(h, ev) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(h.Timeout)*time.Second)
		cmd := exec.CommandContext(ctx, filepath.Join(h.Dir, filepath.FromSlash(h.Run)))
		cmd.WaitDelay = time.Second // children of the script that hold stderr don't hang the agent
		cmd.Stdin = bytes.NewReader(input)
		var errb bytes.Buffer
		cmd.Stderr = &errb
		cmd.Stdout = io.Discard // some agents read stdout as JSON; we don't pass it on
		if st, err := os.Stat(ev.Cwd); ev.Cwd != "" && err == nil && st.IsDir() {
			cmd.Dir = ev.Cwd
		}
		err := cmd.Run()
		timedOut := ctx.Err() != nil
		cancel()
		var exit *exec.ExitError
		switch {
		case err == nil:
		case timedOut:
			fmt.Fprintln(stderr, i18n.Sprintf("station hook %s: took over %ds; ignored", h.Name, h.Timeout))
		case errors.As(err, &exit) && exit.ExitCode() == 2:
			msg := strings.TrimSpace(errb.String())
			if msg == "" {
				msg = i18n.T("blocked by the hook ") + h.Name
			}
			fmt.Fprintln(stderr, msg)
			return 2
		default:
			fmt.Fprintf(stderr, "station hook %s: %v %s\n", h.Name, err, strings.TrimSpace(errb.String()))
		}
	}
	return 0
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
