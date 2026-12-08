package adapter

import (
	"path/filepath"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// ErrUnsupported means the adapter can't install the requested module yet.
var ErrUnsupported = i18n.Sentinel("module not supported by this adapter yet")

// cursor: skills in ~/.cursor/skills or <project>/.cursor/skills.
type cursor struct{}

func (cursor) ID() string   { return "cursor" }
func (cursor) Name() string { return "Cursor" }
func (cursor) Detect(env Env) Detection {
	return detectBy(env, []string{"cursor", "cursor-agent"}, []string{filepath.Join(env.Home, ".cursor")})
}
func (cursor) Supports(m manifest.Module) bool {
	return m == manifest.ModuleSkills || m == manifest.ModuleRules || m == manifest.ModuleMCP ||
		m == manifest.ModuleCommands || m == manifest.ModuleAgents || m == manifest.ModuleHooks
}
func (cursor) SkillsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".cursor", "skills")
}

// claude: skills in ~/.claude/skills or <project>/.claude/skills.
type claude struct{}

func (claude) ID() string   { return "claude" }
func (claude) Name() string { return "Claude Code" }
func (claude) Detect(env Env) Detection {
	return detectBy(env, []string{"claude"}, []string{filepath.Join(env.Home, ".claude")})
}
func (claude) Supports(m manifest.Module) bool {
	return m == manifest.ModuleSkills || m == manifest.ModuleRules || m == manifest.ModuleMCP ||
		m == manifest.ModuleAgents || m == manifest.ModuleHooks || m == manifest.ModuleCommands
}
func (claude) SkillsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".claude", "skills")
}

// codex: skills in ~/.agents/skills or <project>/.agents/skills (the Agent Skills
// path Codex reads). Detection honors $CODEX_HOME.
type codex struct{}

func (codex) ID() string   { return "codex" }
func (codex) Name() string { return "Codex CLI" }
func (codex) Detect(env Env) Detection {
	dir := filepath.Join(env.Home, ".codex")
	if env.Getenv != nil {
		if h := env.Getenv("CODEX_HOME"); h != "" {
			dir = h
		}
	}
	return detectBy(env, []string{"codex"}, []string{dir})
}
func (codex) Supports(m manifest.Module) bool {
	return m == manifest.ModuleSkills || m == manifest.ModuleRules || m == manifest.ModuleMCP ||
		m == manifest.ModuleAgents || m == manifest.ModuleHooks
}
func (codex) SkillsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".agents", "skills")
}
