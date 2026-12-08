package adapter

import (
	"path/filepath"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// Exporter is implemented by adapters for agents without a local skills folder.
// The "install" becomes an export in the Agent Skills format, which the user
// uploads to the agent themselves. Planner, lock, status and uninstall work the
// same: only the root changes. See ADR 0002.
type Exporter interface {
	ExportOnly() bool
}

// IsExporter says whether the adapter only exports.
func IsExporter(a Adapter) bool {
	e, ok := a.(Exporter)
	return ok && e.ExportOnly()
}

// grok: Grok Bot has no local skills folder; v1 exports the SKILL.md folders
// for upload. No remote MCP and no automatic sync.
//
//	user:    $XDG_CONFIG_HOME/atlana/exports/grok/skills (default ~/.config/...)
//	project: <project>/.atlana/exports/grok/skills
type grok struct{}

func (grok) ID() string       { return "grok" }
func (grok) Name() string     { return "Grok Bot" }
func (grok) ExportOnly() bool { return true }
func (grok) Detect(env Env) Detection {
	return detectBy(env, []string{"grok"}, []string{filepath.Join(env.Home, ".grok")})
}
func (grok) Supports(m manifest.Module) bool { return m == manifest.ModuleSkills }
func (grok) SkillsRoot(scope Scope, env Env) (string, error) {
	if scope == ScopeUser {
		base := ""
		if env.Getenv != nil {
			base = env.Getenv("XDG_CONFIG_HOME")
		}
		if base == "" {
			if env.Home == "" {
				return scopedDir(scope, env) // returns the empty-base error
			}
			base = filepath.Join(env.Home, ".config")
		}
		return filepath.Join(base, "atlana", "exports", "grok", "skills"), nil
	}
	return scopedDir(scope, env, ".atlana", "exports", "grok", "skills")
}
