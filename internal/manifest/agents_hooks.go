package manifest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"gopkg.in/yaml.v3"
)

// Abstract subagent tools; each adapter translates them to the agent's own.
var AgentTools = []string{"read", "search", "edit", "write", "shell", "shell:readonly", "web", "mcp"}

// Abstract subagent models.
var AgentModels = []string{"inherit", "fast", "smart"}

// Subagent is agents/<name>.md: canonical frontmatter and the prompt in the body.
type Subagent struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Tools       []string `yaml:"tools"`
	Model       string   `yaml:"model"`
	Body        string   `yaml:"-"`
}

// AgentFile is the path of agents/<name>.md.
func (p *Pack) AgentFile(name string) string { return filepath.Join(p.Dir, "agents", name+".md") }

// Subagent reads and normalizes agents/<name>.md (empty model = inherit).
func (p *Pack) Subagent(name string) (Subagent, error) {
	return ParseSubagent(p.AgentFile(name))
}

// ParseSubagent reads a subagent file.
func ParseSubagent(path string) (Subagent, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Subagent{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte("\ufeff"))
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	fm, err := Frontmatter(raw)
	if err != nil {
		return Subagent{}, err
	}
	var s Subagent
	dec := yaml.NewDecoder(bytes.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return Subagent{}, i18n.Errorf("invalid frontmatter: %w", err)
	}
	// raw = "---\n" + fm + "\n---" + corpo
	s.Body = strings.TrimLeft(string(raw[4+len(fm)+4:]), "\n")
	if s.Model == "" {
		s.Model = "inherit"
	}
	return s, nil
}

func checkSubagent(p *Pack, name string, rep *Report) {
	file := p.AgentFile(name)
	if !isFile(file) {
		rep.errorf(filepath.Join(p.Dir, FileName), "agents: %q is declared, but agents/%s.md doesn't exist", name, name)
		return
	}
	s, err := ParseSubagent(file)
	if err != nil {
		rep.errorf(file, "%v", err)
		return
	}
	if s.Name != name {
		rep.errorf(file, "name %q must match the file name (%s)", s.Name, name)
	}
	if strings.TrimSpace(s.Description) == "" {
		rep.errorf(file, "description is required")
	}
	for _, t := range s.Tools {
		if !contains(AgentTools, t) {
			rep.errorf(file, "unknown tool %q (valid: %s)", t, strings.Join(AgentTools, ", "))
		}
	}
	if !contains(AgentModels, s.Model) {
		rep.errorf(file, "invalid model %q (use inherit, fast or smart)", s.Model)
	}
	if strings.TrimSpace(s.Body) == "" {
		rep.errorf(file, "the body (the subagent's prompt) is empty")
	}
}

// Canonical hook events, tools and fallbacks.
var (
	HookEvents = []string{"pre_tool", "post_tool", "post_tool_failure", "prompt_submit", "session_start", "stop", "session_end"}
	// HookInputs: normalized (default) is the portable JSON; raw is the agent's own payload (ADR 0021).
	HookInputs    = []string{"normalized", "raw"}
	HookTools     = []string{"shell", "edit", "write", "read", "mcp"}
	HookFallbacks = []string{"rule", "skip", "fail"}
)

// Hook is hooks/<name>/hook.yaml.
type Hook struct {
	Name  string `yaml:"name"`
	Event string `yaml:"event"`
	Match struct {
		Tool []string `yaml:"tool"`
		Path []string `yaml:"path"`
	} `yaml:"match"`
	Run      string `yaml:"run"`
	Timeout  int    `yaml:"timeout"`
	Fallback string `yaml:"fallback"`
	// Input is what the script gets on stdin: normalized (default) or raw.
	Input string `yaml:"input"`

	// Dir is the hook's directory (not from the YAML).
	Dir string `yaml:"-"`
}

// HookDir is the hooks/<name> directory.
func (p *Pack) HookDir(name string) string { return filepath.Join(p.Dir, "hooks", name) }

// Hook reads hooks/<name>/hook.yaml.
func (p *Pack) Hook(name string) (Hook, error) { return ParseHook(p.HookDir(name)) }

// ParseHook reads dir/hook.yaml and applies the defaults (timeout 30, fallback skip).
func ParseHook(dir string) (Hook, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "hook.yaml"))
	if err != nil {
		return Hook{}, err
	}
	var h Hook
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&h); err != nil {
		return Hook{}, i18n.Errorf("invalid hook.yaml: %w", err)
	}
	if h.Timeout == 0 {
		h.Timeout = 30
	}
	if h.Fallback == "" {
		h.Fallback = "skip"
	}
	if h.Input == "" {
		h.Input = "normalized"
	}
	h.Dir = dir
	return h, nil
}

// IsToolEvent says whether the event fires around a tool call (match applies).
func IsToolEvent(e string) bool {
	return e == "pre_tool" || e == "post_tool" || e == "post_tool_failure"
}

// Raw says whether the script gets the agent's own payload instead of the normalized JSON.
func (h Hook) Raw() bool { return h.Input == "raw" }

// RulePath is the text installed as a rule when the agent has no hooks (fallback: rule).
func (h Hook) RulePath() string { return filepath.Join(h.Dir, "rule.md") }

func checkHook(p *Pack, name string, rep *Report) {
	dir := p.HookDir(name)
	file := filepath.Join(dir, "hook.yaml")
	if !isFile(file) {
		rep.errorf(filepath.Join(p.Dir, FileName), "hooks: %q is declared, but hooks/%s/hook.yaml doesn't exist", name, name)
		return
	}
	h, err := ParseHook(dir)
	if err != nil {
		rep.errorf(file, "%v", err)
		return
	}
	if h.Name != name {
		rep.errorf(file, "name %q must match the directory (%s)", h.Name, name)
	}
	if !contains(HookEvents, h.Event) {
		rep.errorf(file, "invalid event %q (valid: %s)", h.Event, strings.Join(HookEvents, ", "))
	}
	for _, t := range h.Match.Tool {
		if !contains(HookTools, t) {
			rep.errorf(file, "invalid match.tool %q (valid: %s)", t, strings.Join(HookTools, ", "))
		}
	}
	if (len(h.Match.Tool) > 0 || len(h.Match.Path) > 0) && !IsToolEvent(h.Event) {
		rep.errorf(file, "match only applies to pre_tool, post_tool and post_tool_failure")
	}
	if !contains(HookInputs, h.Input) {
		rep.errorf(file, "invalid input %q (use normalized or raw)", h.Input)
	}
	if h.Run == "" || !safeRel(h.Run) {
		rep.errorf(file, "run %q must be a relative path inside the hook (e.g. ./run.sh)", h.Run)
	} else if st, err := os.Stat(filepath.Join(dir, h.Run)); err != nil || st.IsDir() {
		rep.errorf(file, "run: %s doesn't exist", h.Run)
	} else if st.Mode()&0o111 == 0 {
		rep.errorf(file, "run: %s must be executable (chmod +x)", h.Run)
	}
	if h.Timeout < 1 || h.Timeout > 60 {
		rep.errorf(file, "timeout must be between 1 and 60 seconds")
	}
	if !contains(HookFallbacks, h.Fallback) {
		rep.errorf(file, "invalid fallback %q (use rule, skip or fail)", h.Fallback)
	}
	if h.Fallback == "rule" && !isFile(h.RulePath()) {
		rep.errorf(file, "fallback: rule needs hooks/%s/rule.md", name)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
