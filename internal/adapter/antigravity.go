package adapter

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// antigravity: Google Antigravity (CLI `agy`). The customization root is
// ~/.gemini/config (user) or <project>/.agents (project), with skills/<n>/SKILL.md,
// rules/*.md and mcp_config.json (ADR 0013).
type antigravity struct{}

func (antigravity) ID() string   { return "antigravity" }
func (antigravity) Name() string { return "Antigravity" }
func (antigravity) Detect(env Env) Detection {
	return detectBy(env, []string{"agy"}, []string{
		filepath.Join(env.Home, ".gemini", "antigravity-cli"),
		filepath.Join(env.Home, ".gemini", "antigravity"),
	})
}
func (antigravity) Supports(m manifest.Module) bool {
	return m == manifest.ModuleSkills || m == manifest.ModuleRules || m == manifest.ModuleMCP ||
		m == manifest.ModuleCommands || m == manifest.ModuleAgents || m == manifest.ModuleHooks
}

func antigravityRoot(scope Scope, env Env, sub ...string) (string, error) {
	if scope == ScopeUser {
		return scopedDir(scope, env, append([]string{".gemini", "config"}, sub...)...)
	}
	return scopedDir(scope, env, append([]string{".agents"}, sub...)...)
}

func (antigravity) SkillsRoot(scope Scope, env Env) (string, error) {
	return antigravityRoot(scope, env, "skills")
}

// Rules: flat files in rules/, each with trigger: always_on.
func (antigravity) RulesRoot(scope Scope, env Env) (string, error) {
	return antigravityRoot(scope, env, "rules")
}
func (a antigravity) Rules(pack string, files []RuleFile, scope Scope, env Env) ([]RuleOutput, []string, error) {
	root, err := a.RulesRoot(scope, env)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]string{}
	out := make([]RuleOutput, 0, len(files))
	for _, f := range files {
		name := "atlana-" + pack + "-" + strings.ReplaceAll(strings.TrimSuffix(f.Rel, filepath.Ext(f.Rel)), "/", "-") + ".md"
		if prev, ok := seen[name]; ok {
			return nil, nil, i18n.Errorf("antigravity: %s and %s become the same file %s", prev, f.Rel, name)
		}
		seen[name] = f.Rel
		body := "---\ntrigger: always_on\n---\n\n" + strings.TrimLeft(stripFrontmatter(f.Content), "\n")
		out = append(out, RuleOutput{Path: filepath.Join(root, name), Content: []byte(body)})
	}
	return out, nil, nil
}

// MCP: only ~/.gemini/config/mcp_config.json (the docs show no project config).
// Antigravity doesn't expand ${VAR}: "NAME": "${NAME}" in env is dropped from the
// entry and the server inherits the variable from agy's environment; any other
// ${VAR} refuses the server, because atlana never writes the secret's value.
func (antigravity) MCPConfig(scope Scope, env Env) (ConfigFile, error) {
	if scope != ScopeUser {
		return ConfigFile{}, i18n.Errorf("Antigravity MCP only in the user scope (~/.gemini/config/mcp_config.json): %w", ErrUnsupported)
	}
	path, err := antigravityRoot(scope, env, "mcp_config.json")
	return ConfigFile{Path: path, Format: FormatJSON, Section: "mcpServers"}, err
}
func (antigravity) MCPServer(def map[string]any, packDir string) (map[string]any, error) {
	s := prepare(def, packDir, nil)
	if t, _ := s["type"].(string); t == "sse" {
		return nil, i18n.Errorf("Antigravity doesn't support SSE; use Streamable HTTP or a stdio bridge")
	}
	delete(s, "type")
	if raw, ok := s["env"].(map[string]any); ok {
		kept := map[string]any{}
		for _, k := range sortedKeys(raw) {
			v := raw[k]
			if name := envRef(v); name != "" {
				if name != k {
					return nil, i18n.Errorf("env.%s uses ${%s}, but Antigravity doesn't expand variables; use the same name (%s: ${%s})", k, name, k, k)
				}
				continue // herdada do ambiente
			}
			if str, _ := v.(string); envPlaceholder.MatchString(str) {
				return nil, i18n.Errorf("env.%s mixes text and ${VAR}, which Antigravity doesn't expand", k)
			}
			kept[k] = v
		}
		delete(s, "env")
		if len(kept) > 0 {
			s["env"] = kept
		}
	}
	if h, ok := s["headers"].(map[string]any); ok {
		for _, k := range sortedKeys(h) {
			if str, _ := h[k].(string); envPlaceholder.MatchString(str) {
				return nil, i18n.Errorf("headers.%s uses ${VAR}, which Antigravity doesn't expand; atlana doesn't write secrets to the config", k)
			}
		}
	}
	return s, nil
}

// Commands: in Antigravity the skill is the slash command (/<name>), and workflows
// are deprecated. The command becomes skills/<name>/SKILL.md.
func (a antigravity) CommandsRoot(scope Scope, env Env) (string, error) {
	return a.SkillsRoot(scope, env)
}
func (antigravity) Command(c manifest.Command) (string, []byte, []string, error) {
	body := strings.ReplaceAll(c.Body, "$ARGUMENTS", "[the text the user typed after /"+c.Name+"]")
	var notes []string
	if manifest.Positional.MatchString(body) {
		notes = append(notes, i18n.Sprintf("antigravity: the command %s uses $1…$9, which Antigravity doesn't expand", c.Name))
	}
	b, err := renderAgent(map[string]any{"name": c.Name, "description": c.Description}, []string{"name", "description"}, body)
	return filepath.Join(c.Name, "SKILL.md"), b, notes, err
}

// Subagents: agents/<name>/agent.md with subagent: true and mainAgent: false.
// Without tools, Antigravity gives only a small read-only set; in atlana an
// empty list means "all", so it becomes the full list.
var antigravityTools = map[string][]string{
	"read": {"read_file"}, "search": {"read_file"}, "edit": {"edit_file"}, "write": {"write_file"},
	"shell": {"run_command", "manage_task"}, "web": {"search_web"},
	"shell:readonly": nil, "mcp": nil,
}

func (antigravity) AgentsRoot(scope Scope, env Env) (string, error) {
	return antigravityRoot(scope, env, "agents")
}
func (antigravity) Subagent(s manifest.Subagent) (string, []byte, []string, error) {
	front, notes, err := subagentWithTools("antigravity", s, antigravityTools)
	if err != nil {
		return "", nil, notes, err
	}
	if _, ok := front["tools"]; !ok {
		front["tools"] = []string{"read_file", "edit_file", "write_file", "run_command", "manage_task", "search_web"}
	}
	front["subagent"] = true
	front["mainAgent"] = false
	if s.Model != "inherit" {
		notes = append(notes, i18n.Sprintf("antigravity: model %q has no equivalent; the subagent %s uses the session's model", s.Model, s.Name))
	}
	body := s.Body
	if !strings.HasPrefix(strings.TrimLeft(body, "\n"), "# ") {
		body = "# " + s.Name + "\n\n" + body
	}
	b, err := renderAgent(front, []string{"name", "description", "subagent", "mainAgent", "tools"}, body)
	return filepath.Join(s.Name, "agent.md"), b, notes, err
}

// Hooks: the root hooks.json, in a hook named "atlana" with the same event
// format as Claude Code. Antigravity reads the decision as JSON on stdout (the
// dispatcher answers for it; see AntigravityReply).
var antigravityEvents = map[string]string{
	"pre_tool": "PreToolUse", "post_tool": "PostToolUse",
	"session_start": "SessionStart", "stop": "Stop",
	// prompt_submit is left out: PreInvocation runs before every call to the
	// model, not only when the user sends a message.
}

func (antigravity) HooksConfig(scope Scope, env Env) (ConfigFile, error) {
	path, err := antigravityRoot(scope, env, "hooks.json")
	return ConfigFile{Path: path, Format: FormatJSON, Section: "atlana"}, err
}
func (antigravity) HookEvent(e string) (string, bool) { n, ok := antigravityEvents[e]; return n, ok }
func (antigravity) ToolCategory(native string) string {
	switch {
	case native == "run_command":
		return "shell"
	case native == "edit_file":
		return "edit"
	case native == "write_file":
		return "write"
	case native == "read_file" || native == "view_file" || native == "list_directory" || native == "grep_search" || native == "find":
		return "read"
	case native == "mcp_tool" || strings.HasPrefix(native, "mcp_"):
		return "mcp"
	}
	return ""
}

// HookEntry: tool events use {matcher, hooks}; the others, the handler directly.
func (antigravity) HookEntry(nativeEvent, command string) map[string]any {
	if nativeEvent == "PreToolUse" || nativeEvent == "PostToolUse" {
		return toolEntry(nativeEvent, command, nativeEvent)
	}
	return map[string]any{"type": "command", "command": command}
}

// AntigravityReply translates the dispatcher's result to Antigravity's stdout.
// In pre_tool the decision is required, and no decision means deny (seen in
// agy 1.5.18): with no objection it answers "ask", which hands the call back to
// the user's normal permission flow (honoring "Always Allow"). Never "allow",
// which would skip those permissions. The other events get {}.
func AntigravityReply(event string, code int, reason string) []byte {
	if event != "pre_tool" {
		return []byte("{}")
	}
	if code == 2 {
		b, _ := json.Marshal(map[string]string{"decision": "deny", "reason": strings.TrimSpace(reason)})
		return b
	}
	return []byte(`{"decision":"ask"}`)
}

// ToolMatcherAdapter is implemented by agents whose tool hook matcher can be
// narrowed to the tools the hooks use. In Antigravity every PreToolUse needs a
// decision, and "ask" asks for confirmation; narrowing the matcher avoids the
// question for the other tools.
type ToolMatcherAdapter interface {
	// ToolMatcher returns the matcher for the categories (shell, edit…); "*" if
	// any is "" (a hook with no tool filter) or unknown.
	ToolMatcher(categories []string) string
}

var antigravityToolNames = map[string][]string{
	"shell": {"run_command"},
	"edit":  {"edit_file"},
	"write": {"write_file"},
	"read":  {"read_file", "view_file", "list_directory", "grep_search", "find"},
	"mcp":   {"mcp_tool", "mcp_.*"},
}

func (antigravity) ToolMatcher(categories []string) string {
	seen := map[string]bool{}
	var names []string
	for _, c := range categories {
		native, ok := antigravityToolNames[c]
		if !ok {
			return "*"
		}
		for _, n := range native {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	if len(names) == 0 {
		return "*"
	}
	sort.Strings(names)
	return strings.Join(names, "|")
}
