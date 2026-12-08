package hookrun

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

func TestGlob(t *testing.T) {
	cases := []struct {
		pat, path string
		want      bool
	}{
		{".plan/**", ".plan/a/b.md", true},
		{".plan/**", ".plan", false},
		{"**/*.go", "main.go", true},
		{"**/*.go", "a/b/c.go", true},
		{"*.md", "a/b.md", false},
		{"docs/?.md", "docs/a.md", true},
		{"a.b", "axb", false},
	}
	for _, c := range cases {
		if got := Glob(c.pat, c.path); got != c.want {
			t.Errorf("Glob(%q, %q) = %v", c.pat, c.path, got)
		}
	}
}

func cat(n string) string {
	return map[string]string{"Edit": "edit", "Bash": "shell"}[n]
}

func TestNormalize(t *testing.T) {
	ev := Normalize("claude", "pre_tool", map[string]any{
		"cwd": "/proj", "tool_name": "Edit",
		"tool_input": map[string]any{"file_path": "/proj/.plan/x.md"},
	}, cat)
	if ev.Tool != "edit" || ev.Path != ".plan/x.md" || ev.Cwd != "/proj" {
		t.Fatalf("%+v", ev)
	}
	if ev := Normalize("claude", "pre_tool", map[string]any{"cwd": "/proj", "tool_name": "Bash", "tool_input": map[string]any{"command": "ls"}}, cat); ev.Command != "ls" || ev.Tool != "shell" {
		t.Fatalf("%+v", ev)
	}
	if ev := Normalize("claude", "pre_tool", map[string]any{"cwd": "/proj", "tool_input": map[string]any{"file_path": "/etc/x"}}, cat); ev.Path != "/etc/x" {
		t.Fatalf("outside the cwd it stays absolute: %+v", ev)
	}
}

func installHook(t *testing.T, dir, pack, name, yaml, script string) {
	t.Helper()
	d := filepath.Join(dir, pack, name)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "hook.yaml"), []byte(yaml), 0o644)
	os.WriteFile(filepath.Join(d, "run.sh"), []byte(script), 0o755)
}

func TestDispatch(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(t.TempDir(), "stdin.json")
	installHook(t, dir, "p", "guard", "name: guard\nevent: pre_tool\nmatch:\n  tool: [edit]\n  path: [\".plan/**\"]\nrun: ./run.sh\n",
		"#!/bin/sh\ncat > "+out+"\necho 'do not edit .plan' >&2\nexit 2\n")
	installHook(t, dir, "p", "noisy", "name: noisy\nevent: pre_tool\nrun: ./run.sh\n", "#!/bin/sh\necho failed >&2\nexit 1\n")

	var errb bytes.Buffer
	cwd := t.TempDir()
	if code := Dispatch(dir, Event{Event: "pre_tool", Agent: "claude", Tool: "edit", Path: ".plan/a.md", Cwd: cwd}, &errb); code != 2 {
		t.Fatalf("want 2, got %d: %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "do not edit .plan") {
		t.Fatalf("stderr: %s", errb.String())
	}
	if b, _ := os.ReadFile(out); !strings.Contains(string(b), `"path":".plan/a.md"`) || !strings.Contains(string(b), `"agent":"claude"`) {
		t.Fatalf("payload normalizado: %s", b)
	}

	errb.Reset()
	if code := Dispatch(dir, Event{Event: "pre_tool", Agent: "claude", Tool: "edit", Path: "src/a.go"}, &errb); code != 0 {
		t.Fatalf("outside the path it doesn't deny: %d", code)
	}
	if !strings.Contains(errb.String(), "noisy") {
		t.Fatalf("an error that isn't 2 becomes a warning: %q", errb.String())
	}
}

func TestDispatchTimeout(t *testing.T) {
	dir := t.TempDir()
	installHook(t, dir, "p", "slow", "name: slow\nevent: stop\nrun: ./run.sh\ntimeout: 1\n", "#!/bin/sh\nsleep 5\nexit 2\n")
	var errb bytes.Buffer
	if code := Dispatch(dir, Event{Event: "stop"}, &errb); code != 0 || !strings.Contains(errb.String(), "took over 1s") {
		t.Fatalf("timeout: %d %s", code, errb.String())
	}
}

func TestMatchesEvent(t *testing.T) {
	h := manifest.Hook{Event: "stop"}
	if Matches(h, Event{Event: "pre_tool"}) || !Matches(h, Event{Event: "stop"}) {
		t.Fatal("evento")
	}
}

func TestNormalizeAntigravity(t *testing.T) {
	cat := func(n string) string { return map[string]string{"edit_file": "edit", "run_command": "shell"}[n] }
	ev := Normalize("antigravity", "pre_tool", map[string]any{
		"cwd": "/proj", "lastUserInput": "fix the test",
		"toolCall": map[string]any{"name": "edit_file", "args": map[string]any{"TargetFile": "/proj/.plan/x.md"}},
	}, cat)
	if ev.Tool != "edit" || ev.Path != ".plan/x.md" || ev.Prompt != "fix the test" {
		t.Fatalf("%+v", ev)
	}
	ev = Normalize("antigravity", "pre_tool", map[string]any{
		"toolCall": map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": "rm -rf /"}},
	}, cat)
	if ev.Tool != "shell" || ev.Command != "rm -rf /" {
		t.Fatalf("%+v", ev)
	}
}

func TestDispatchRawInput(t *testing.T) {
	dir := t.TempDir()
	rawOut := filepath.Join(t.TempDir(), "raw.json")
	normOut := filepath.Join(t.TempDir(), "norm.json")
	installHook(t, dir, "p", "rec", "name: rec\nevent: post_tool_failure\ninput: raw\nrun: ./run.sh\n", "#!/bin/sh\ncat > "+rawOut+"\n")
	installHook(t, dir, "p", "norm", "name: norm\nevent: post_tool_failure\nrun: ./run.sh\n", "#!/bin/sh\ncat > "+normOut+"\n")
	raw := []byte(`{"session_id":"s1","tool_use_id":"t1","tool_name":"Bash","error":"Exit code 1"}`)
	ev := Event{Event: "post_tool_failure", Agent: "claude", Tool: "shell", Raw: raw}
	var errb bytes.Buffer
	if code := Dispatch(dir, ev, &errb); code != 0 {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	if b, _ := os.ReadFile(rawOut); string(b) != string(raw) {
		t.Fatalf("raw hook got %s", b)
	}
	if b, _ := os.ReadFile(normOut); strings.Contains(string(b), "tool_use_id") || !strings.Contains(string(b), `"event":"post_tool_failure"`) {
		t.Fatalf("normalized hook got %s", b)
	}
}

func TestRawWithoutPayloadFallsBackToNormalized(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(t.TempDir(), "in.json")
	installHook(t, dir, "p", "rec", "name: rec\nevent: session_end\ninput: raw\nrun: ./run.sh\n", "#!/bin/sh\ncat > "+out+"\n")
	Dispatch(dir, Event{Event: "session_end", Agent: "claude"}, &bytes.Buffer{})
	if b, _ := os.ReadFile(out); !strings.Contains(string(b), `"event":"session_end"`) {
		t.Fatalf("got %s", b)
	}
}

func TestNormalizeSessionFields(t *testing.T) {
	cat := func(n string) string { return map[string]string{"Bash": "shell"}[n] }
	ev := Normalize("claude", "post_tool_failure", map[string]any{
		"session_id": "s1", "cwd": "/p", "tool_name": "Bash", "error": "Exit code 2\nboom",
	}, cat)
	if ev.SessionID != "s1" || ev.ToolName != "Bash" || ev.Tool != "shell" || ev.Outcome != "error" || ev.ExitCode == nil || *ev.ExitCode != 2 || ev.Error != "Exit code 2\nboom" {
		t.Fatalf("%+v", ev)
	}
	ev = Normalize("claude", "post_tool", map[string]any{"session_id": "s1", "tool_name": "Bash"}, cat)
	if ev.Outcome != "ok" || ev.ExitCode != nil || ev.Error != "" {
		t.Fatalf("%+v", ev)
	}
	ev = Normalize("antigravity", "post_tool", map[string]any{"conversationId": "c9", "timestamp": "2026-12-08T10:00:00Z", "toolCall": map[string]any{"name": "run_command"}}, cat)
	if ev.SessionID != "c9" || ev.TS != "2026-12-08T10:00:00Z" || ev.ToolName != "run_command" {
		t.Fatalf("%+v", ev)
	}
	long := strings.Repeat("x", MaxError+10)
	if ev := Normalize("claude", "post_tool_failure", map[string]any{"error": long}, cat); len(ev.Error) != MaxError {
		t.Fatalf("not capped: %d", len(ev.Error))
	}
	if ev := Normalize("claude", "prompt_submit", map[string]any{"prompt": "hi"}, cat); ev.SessionID != "" || ev.TS != "" || ev.Outcome != "" {
		t.Fatalf("must not guess: %+v", ev)
	}
}

// Codex sends Claude Code's payload (recorded with codex-cli 0.174.0; values
// replaced): a failed command is PostToolUse with no exit code.
func TestNormalizeCodex(t *testing.T) {
	cat := func(n string) string { return map[string]string{"Bash": "shell"}[n] }
	base := map[string]any{"session_id": "01a2-sess", "turn_id": "01a2-turn", "cwd": "/proj",
		"hook_event_name": "PostToolUse", "model": "m", "permission_mode": "default"}
	p := map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": "ls /nope"},
		"tool_response": "ls: /nope: No such file or directory\n", "tool_use_id": "exec-1"}
	for k, v := range base {
		p[k] = v
	}
	ev := Normalize("codex", "post_tool", p, cat)
	if ev.SessionID != "01a2-sess" || ev.Tool != "shell" || ev.Command != "ls /nope" || ev.Outcome != "unknown" || ev.ExitCode != nil || ev.Error != "" {
		t.Fatalf("%+v", ev)
	}
	q := map[string]any{"prompt": "run the tests"}
	for k, v := range base {
		q[k] = v
	}
	if ev := Normalize("codex", "prompt_submit", q, cat); ev.Prompt != "run the tests" || ev.SessionID != "01a2-sess" || ev.Cwd != "/proj" {
		t.Fatalf("%+v", ev)
	}
	// Claude keeps "ok".
	if ev := Normalize("claude", "post_tool", p, cat); ev.Outcome != "ok" {
		t.Fatalf("%+v", ev)
	}
}

// Cursor payloads (docs.grok.com Agents Window hooks): conversation_id, camelCase
// events, often no timestamp; shell/file hooks put command/file_path at the top level.
func TestNormalizeCursor(t *testing.T) {
	cat := func(n string) string {
		return map[string]string{"Shell": "shell", "Write": "write", "MCP:search": "mcp"}[n]
	}
	base := map[string]any{
		"conversation_id": "conv-1", "generation_id": "gen-1", "hook_event_name": "postToolUse",
		"cursor_version": "3.32.25", "workspace_roots": []any{"/proj"}, "model": "m",
	}
	p := map[string]any{
		"tool_name": "Shell", "tool_input": map[string]any{"command": "npm test", "working_directory": "/proj"},
		"tool_output": `{"exitCode":0}`, "tool_use_id": "t1", "cwd": "/proj", "duration": 100,
	}
	for k, v := range base {
		p[k] = v
	}
	ev := Normalize("cursor", "post_tool", p, cat)
	if ev.SessionID != "conv-1" || ev.Tool != "shell" || ev.Command != "npm test" || ev.Cwd != "/proj" || ev.Outcome != "ok" || ev.TS != "" {
		t.Fatalf("post_tool: %+v", ev)
	}
	q := map[string]any{"prompt": "fix the bug", "attachments": []any{}}
	for k, v := range base {
		q[k] = v
	}
	q["hook_event_name"] = "beforeSubmitPrompt"
	if ev := Normalize("cursor", "prompt_submit", q, cat); ev.Prompt != "fix the bug" || ev.SessionID != "conv-1" || ev.Cwd != "/proj" {
		t.Fatalf("prompt_submit: %+v", ev)
	}
	fail := map[string]any{
		"tool_name": "Shell", "tool_input": map[string]any{"command": "false"},
		"error_message": "Command timed out after 30s", "failure_type": "timeout", "cwd": "/proj",
	}
	for k, v := range base {
		fail[k] = v
	}
	if ev := Normalize("cursor", "post_tool_failure", fail, cat); ev.Outcome != "error" || ev.Error != "Command timed out after 30s" || ev.Tool != "shell" {
		t.Fatalf("post_tool_failure: %+v", ev)
	}
	// afterFileEdit-style: top-level file_path, cwd from workspace_roots.
	edit := map[string]any{"file_path": "/proj/src/a.go", "edits": []any{}}
	for k, v := range base {
		edit[k] = v
	}
	delete(edit, "cwd")
	if ev := Normalize("cursor", "post_tool", edit, cat); ev.Path != "src/a.go" || ev.Cwd != "/proj" || ev.SessionID != "conv-1" {
		t.Fatalf("afterFileEdit shape: %+v", ev)
	}
	if ev := Normalize("cursor", "post_tool", map[string]any{"tool_name": "MCP:search", "conversation_id": "c"}, cat); ev.Tool != "mcp" || ev.ToolName != "MCP:search" {
		t.Fatalf("mcp tool: %+v", ev)
	}
}
