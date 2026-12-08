package adapter

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

// RuleFile is one of the pack's rule files (e.g. AGENTS.md), already read.
type RuleFile struct {
	Rel     string // path relative to the pack, with "/"
	Content []byte
}

// RuleOutput is a file the adapter wants to write for the rules.
type RuleOutput struct {
	Path    string
	Content []byte
}

// RulesAdapter is implemented by adapters that install rules.
//
// Rules never go into the user's CLAUDE.md, GEMINI.md or AGENTS.md: each adapter
// writes only its own files, inside RulesRoot (ADR 0003).
type RulesAdapter interface {
	// RulesRoot is the directory where the rule files go (the limit for pruning empty folders).
	RulesRoot(scope Scope, env Env) (string, error)
	// Rules translates the pack's rules into files and into warnings for the user.
	Rules(pack string, files []RuleFile, scope Scope, env Env) ([]RuleOutput, []string, error)
}

// copyRules writes each rule unchanged to <root>/atlana-<pack>/<rel>.
func copyRules(root, pack string, files []RuleFile) []RuleOutput {
	out := make([]RuleOutput, 0, len(files))
	for _, f := range files {
		out = append(out, RuleOutput{Path: filepath.Join(root, "atlana-"+pack, filepath.FromSlash(f.Rel)), Content: f.Content})
	}
	return out
}

// claude: ~/.claude/rules or <project>/.claude/rules, which Claude Code loads on its own.
func (claude) RulesRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".claude", "rules")
}
func (c claude) Rules(pack string, files []RuleFile, scope Scope, env Env) ([]RuleOutput, []string, error) {
	root, err := c.RulesRoot(scope, env)
	if err != nil {
		return nil, nil, err
	}
	return copyRules(root, pack, files), nil, nil
}

// cursor: <project>/.cursor/rules/atlana-<pack>-<slug>.mdc with alwaysApply.
// Cursor's user rules live in the app's settings, not in a file.
func (cursor) RulesRoot(scope Scope, env Env) (string, error) {
	if scope != ScopeProject {
		return "", i18n.Errorf("Cursor rules only in the project scope (user rules live in the app's settings): %w", ErrUnsupported)
	}
	return scopedDir(scope, env, ".cursor", "rules")
}
func (c cursor) Rules(pack string, files []RuleFile, scope Scope, env Env) ([]RuleOutput, []string, error) {
	root, err := c.RulesRoot(scope, env)
	if err != nil {
		return nil, nil, err
	}
	out := make([]RuleOutput, 0, len(files))
	for _, f := range files {
		name, body := CursorRule(pack, f)
		out = append(out, RuleOutput{Path: filepath.Join(root, name), Content: body})
	}
	return out, nil, nil
}

// CursorRule generates a rule's .mdc (alwaysApply): file name and content.
func CursorRule(pack string, f RuleFile) (string, []byte) {
	slug := strings.ReplaceAll(strings.TrimSuffix(f.Rel, filepath.Ext(f.Rel)), "/", "-")
	body := fmt.Sprintf("---\ndescription: %s (%s, installed by atlana)\nalwaysApply: true\n---\n\n%s", f.Rel, pack, stripFrontmatter(f.Content))
	return "atlana-" + pack + "-" + slug + ".mdc", []byte(body)
}

// codex: <CODEX_HOME|~/.codex>/atlana or <project>/.codex/atlana. Codex's
// AGENTS.md doesn't import other files, so the user references them by hand.
func (codex) RulesRoot(scope Scope, env Env) (string, error) {
	if scope == ScopeUser && env.Getenv != nil {
		if h := env.Getenv("CODEX_HOME"); h != "" {
			return filepath.Join(h, "atlana"), nil
		}
	}
	return scopedDir(scope, env, ".codex", "atlana")
}
func (c codex) Rules(pack string, files []RuleFile, scope Scope, env Env) ([]RuleOutput, []string, error) {
	root, err := c.RulesRoot(scope, env)
	if err != nil {
		return nil, nil, err
	}
	out := copyRules(root, pack, files)
	notes := []string{i18n.Sprintf("codex: AGENTS.md doesn't import files; reference or copy the contents of %s in your AGENTS.md", filepath.Join(root, "atlana-"+pack))}
	return out, notes, nil
}

// stripFrontmatter removes a leading YAML frontmatter, so it doesn't duplicate the .mdc's.
func stripFrontmatter(b []byte) string {
	s := string(b)
	if !strings.HasPrefix(s, "---\n") {
		return s
	}
	if i := strings.Index(s[4:], "\n---\n"); i >= 0 {
		return strings.TrimLeft(s[4+i+5:], "\n")
	}
	return s
}
