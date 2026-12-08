package adapter

import (
	"fmt"
	"slices"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// writes says whether the abstract list asks for any tool that changes files.
func writes(tools []string) bool {
	return slices.Contains(tools, "edit") || slices.Contains(tools, "write")
}

// cursor: subagents in .cursor/agents/<name>.md. Cursor has no tool list: the
// only control is readonly (no edits and no state-changing shell), which applies
// when the pack asks for no edit, write or shell.
func (cursor) AgentsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".cursor", "agents")
}
func (cursor) Subagent(s manifest.Subagent) (string, []byte, []string, error) {
	front := map[string]any{"name": s.Name, "description": s.Description, "model": "inherit"}
	var notes []string
	if len(s.Tools) > 0 {
		switch {
		case !writes(s.Tools) && !slices.Contains(s.Tools, "shell"):
			front["readonly"] = true
		case !writes(s.Tools):
			notes = append(notes, i18n.Sprintf("cursor: the subagent %s asks for shell without edit/write; Cursor doesn't separate the two, so it gets every tool of the session", s.Name))
		default:
			notes = append(notes, i18n.Sprintf("cursor: Cursor doesn't restrict tools by list; the subagent %s gets every tool of the session", s.Name))
		}
	}
	if s.Model != "inherit" {
		notes = append(notes, i18n.Sprintf("cursor: model %q has no stable alias; the subagent %s uses the session's model", s.Model, s.Name))
	}
	b, err := renderAgent(front, []string{"name", "description", "model", "readonly"}, s.Body)
	return s.Name + ".md", b, notes, err
}

// codex: subagents in .codex/agents/<name>.toml (name, description,
// developer_instructions). The sandbox and approvals always come from the parent
// session; the file can only turn tools off (features.shell_tool).
func (codex) AgentsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".codex", "agents")
}
func (codex) Subagent(s manifest.Subagent) (string, []byte, []string, error) {
	var notes []string
	body := s.Body
	var b strings.Builder
	fmt.Fprintf(&b, "name = %s\ndescription = %s\n", tomlString(s.Name), tomlString(s.Description))
	if len(s.Tools) > 0 {
		if !writes(s.Tools) {
			body = "Don't edit or create files.\n\n" + body
			notes = append(notes, i18n.Sprintf("codex: Codex can't block edits in a subagent (the sandbox is the session's); the subagent %s is told not to edit", s.Name))
		}
		if !slices.Contains(s.Tools, "shell") && !slices.Contains(s.Tools, "shell:readonly") {
			b.WriteString("\n[features]\nshell_tool = false\n")
		} else if slices.Contains(s.Tools, "shell:readonly") && !slices.Contains(s.Tools, "shell") {
			notes = append(notes, i18n.Sprintf("codex: shell:readonly has no equivalent; the subagent %s gets the session's shell", s.Name))
		}
	}
	if s.Model != "inherit" {
		notes = append(notes, i18n.Sprintf("codex: model %q has no stable alias; the subagent %s uses the session's model", s.Model, s.Name))
	}
	// developer_instructions must come before any table.
	out := strings.Replace(b.String(), "\n[features]", "developer_instructions = "+tomlString(body)+"\n\n[features]", 1)
	if !strings.Contains(out, "developer_instructions") {
		out += "developer_instructions = " + tomlString(body) + "\n"
	}
	return s.Name + ".toml", []byte(out), notes, nil
}
