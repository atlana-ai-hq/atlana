// Package build generates native plugins from a pack, for people who don't want
// to install the CLI: a Claude Code plugin, a Cursor plugin and a plugin in the
// open Agent Plugins standard. Build computes everything in memory; only Write
// writes, and only to atlana's own build directories (ADR 0007).
package build

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/adapter"
	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// Target is an output format.
type Target string

const (
	ClaudePlugin Target = "claude-plugin"
	CursorPlugin Target = "cursor-plugin"
	AgentPlugin  Target = "agent-plugin"
)

// Targets lists the supported formats.
var Targets = []Target{ClaudePlugin, CursorPlugin, AgentPlugin}

// ParseTarget validates a target name.
func ParseTarget(s string) (Target, error) {
	for _, t := range Targets {
		if string(t) == s {
			return t, nil
		}
	}
	return "", i18n.Errorf("unknown target %q (valid: claude-plugin, cursor-plugin, agent-plugin)", s)
}

// AgentPluginsSchema and AgentPluginsMCPSchema are the $schema values the Agent Plugins 1.0.0 spec requires.
const (
	AgentPluginsSchema    = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json"
	AgentPluginsMCPSchema = "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json"
)

// File is a file of the artifact: generated content or a copy of Source.
type File struct {
	Path    string // relative to the artifact root, with "/"
	Content []byte
	Source  string
}

// Result is the computed artifact.
type Result struct {
	Target Target
	Name   string
	Files  []File
	Notes  []string
}

// Build translates the pack for the target. Empty modules = all but hooks (hooks
// run commands: they're included only when asked for, as in install).
func Build(p *manifest.Pack, t Target, modules []manifest.Module) (*Result, error) {
	b := &builder{p: p, res: &Result{Target: t, Name: p.Name}, mods: map[manifest.Module]bool{}}
	if len(modules) == 0 {
		for _, m := range manifest.AllModules {
			if len(p.Modules.Items(m)) == 0 {
				continue
			}
			if m == manifest.ModuleHooks {
				b.note("the pack has hooks; they're included in the artifact only with --only hooks")
				continue
			}
			b.mods[m] = true
		}
	} else {
		for _, m := range modules {
			if len(p.Modules.Items(m)) > 0 {
				b.mods[m] = true
			}
		}
	}
	var err error
	switch t {
	case ClaudePlugin:
		err = b.claude()
	case CursorPlugin:
		err = b.cursor()
	case AgentPlugin:
		err = b.agentPlugin()
	default:
		err = fmt.Errorf("target desconhecido %q", t)
	}
	if err != nil {
		return nil, err
	}
	if err := b.support(); err != nil {
		return nil, err
	}
	b.readme()
	sort.Slice(b.res.Files, func(i, j int) bool { return b.res.Files[i].Path < b.res.Files[j].Path })
	return b.res, nil
}

type builder struct {
	p    *manifest.Pack
	res  *Result
	mods map[manifest.Module]bool
}

func (b *builder) note(format string, a ...any) {
	b.res.Notes = append(b.res.Notes, i18n.Sprintf(format, a...))
}

func (b *builder) add(path string, content []byte) {
	b.res.Files = append(b.res.Files, File{Path: path, Content: content})
}

func (b *builder) addJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b.add(path, append(raw, '\n'))
	return nil
}

// copyDir plans the copy of src to dst (relative to the artifact), without symbolic links.
func (b *builder) copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return i18n.Errorf("%s: symbolic links aren't allowed", path)
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		b.res.Files = append(b.res.Files, File{Path: dst + "/" + filepath.ToSlash(rel), Source: path})
		return nil
	})
}

func (b *builder) skills() error {
	if !b.mods[manifest.ModuleSkills] {
		return nil
	}
	for _, s := range b.p.Modules.Skills {
		if err := b.copyDir(b.p.SkillDir(s), "skills/"+s); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) subagents(id string) error {
	if !b.mods[manifest.ModuleAgents] {
		return nil
	}
	ad, _ := adapter.Get(id)
	aa := ad.(adapter.AgentsAdapter)
	for _, name := range b.p.Modules.Agents {
		s, err := b.p.Subagent(name)
		if err != nil {
			return err
		}
		file, content, notes, err := aa.Subagent(s)
		b.res.Notes = append(b.res.Notes, notes...)
		if err != nil {
			b.note("subagent %s skipped: %v", name, err)
			continue
		}
		b.add("agents/"+file, content)
	}
	return nil
}

// commands generates commands/<name>.<ext> with the agent's translator (claude).
func (b *builder) commands(id string) error {
	if !b.mods[manifest.ModuleCommands] {
		return nil
	}
	ad, _ := adapter.Get(id)
	ca := ad.(adapter.CommandsAdapter)
	for _, name := range b.p.Modules.Commands {
		c, err := b.p.Command(name)
		if err != nil {
			return err
		}
		file, content, notes, err := ca.Command(c)
		b.res.Notes = append(b.res.Notes, notes...)
		if err != nil {
			b.note("command %s skipped: %v", name, err)
			continue
		}
		b.add("commands/"+file, content)
	}
	return nil
}

func (b *builder) rules() ([]adapter.RuleFile, error) {
	if !b.mods[manifest.ModuleRules] {
		return nil, nil
	}
	var out []adapter.RuleFile
	for _, r := range b.p.Modules.Rules {
		raw, err := os.ReadFile(filepath.Join(b.p.Dir, filepath.FromSlash(r)))
		if err != nil {
			return nil, err
		}
		out = append(out, adapter.RuleFile{Rel: filepath.ToSlash(filepath.Clean(r)), Content: raw})
	}
	return out, nil
}

// mcp translates each server with the agent's adapter; root is the plugin's root variable.
func (b *builder) mcp(id, root string) (map[string]any, error) {
	if !b.mods[manifest.ModuleMCP] {
		return nil, nil
	}
	defs, err := b.p.MCPServers()
	if err != nil {
		return nil, err
	}
	ad, _ := adapter.Get(id)
	ma := ad.(adapter.MCPAdapter)
	out := map[string]any{}
	for _, name := range b.p.Modules.MCP {
		s, err := ma.MCPServer(defs[name], root)
		if err != nil {
			b.note("server %s skipped: %v", name, err)
			continue
		}
		out[name] = s
	}
	return out, nil
}

// hooks generates hooks/hooks.json with one dispatcher per event and copies the hooks
// to hooks/atlana/<pack>/<hook>/. The dispatcher needs atlana on the PATH.
func (b *builder) hooks(id, rootVar string) error {
	if !b.mods[manifest.ModuleHooks] {
		return nil
	}
	ad, _ := adapter.Get(id)
	ha := ad.(adapter.HooksAdapter)
	events := map[string][]any{}
	used := map[string]bool{}
	for _, name := range b.p.Modules.Hooks {
		h, err := b.p.Hook(name)
		if err != nil {
			return err
		}
		native, ok := ha.HookEvent(h.Event)
		if !ok {
			b.note("hook %s: the %s event doesn't exist in this agent (skipped)", name, h.Event)
			continue
		}
		if err := b.copyDir(h.Dir, "hooks/atlana/"+b.p.Name+"/"+name); err != nil {
			return err
		}
		if used[h.Event] {
			continue
		}
		used[h.Event] = true
		cmd := fmt.Sprintf(`station hook dispatch --agent %s --event %s --dir "%s/hooks/atlana"`, id, h.Event, rootVar)
		events[native] = append(events[native], ha.HookEntry(native, cmd))
	}
	if len(events) == 0 {
		return nil
	}
	b.note("the artifact's hooks call `station hook dispatch`: whoever installs the plugin needs station on the PATH")
	return b.addJSON("hooks/hooks.json", map[string]any{"hooks": events})
}

// hookFallbacks applies rule | skip | fail; it returns the rules to generate.
func (b *builder) hookFallbacks(target string) ([]adapter.RuleFile, error) {
	if !b.mods[manifest.ModuleHooks] {
		return nil, nil
	}
	var rules []adapter.RuleFile
	for _, name := range b.p.Modules.Hooks {
		h, err := b.p.Hook(name)
		if err != nil {
			return nil, err
		}
		switch h.Fallback {
		case "fail":
			return nil, i18n.Errorf("the hook %s requires hooks (fallback: fail), and %s has none", name, target)
		case "skip":
			b.note("hook %s skipped: %s has no hooks (fallback: skip)", name, target)
		case "rule":
			raw, err := os.ReadFile(h.RulePath())
			if err != nil {
				return nil, err
			}
			rules = append(rules, adapter.RuleFile{Rel: "hooks/" + name + ".md", Content: raw})
		}
	}
	return rules, nil
}

func (b *builder) author() map[string]any {
	if len(b.p.Authors) == 0 {
		return nil
	}
	return map[string]any{"name": b.p.Authors[0]}
}

func (b *builder) manifest(extra map[string]any) map[string]any {
	m := map[string]any{"name": b.p.Name, "version": b.p.Version, "description": b.p.Description}
	if a := b.author(); a != nil {
		m["author"] = a
	}
	if b.p.License != "" {
		m["license"] = b.p.License
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func (b *builder) claude() error {
	if err := b.addJSON(".claude-plugin/plugin.json", b.manifest(nil)); err != nil {
		return err
	}
	if err := b.skills(); err != nil {
		return err
	}
	if err := b.subagents("claude"); err != nil {
		return err
	}
	if err := b.commands("claude"); err != nil {
		return err
	}
	if b.mods[manifest.ModuleRules] {
		b.note("rules: Claude Code plugins don't load CLAUDE.md; install the rules with `station install` (skipped)")
	}
	servers, err := b.mcp("claude", "${CLAUDE_PLUGIN_ROOT}")
	if err != nil {
		return err
	}
	if len(servers) > 0 {
		if err := b.addJSON(".mcp.json", map[string]any{"mcpServers": servers}); err != nil {
			return err
		}
	}
	return b.hooks("claude", "${CLAUDE_PLUGIN_ROOT}")
}

func (b *builder) cursor() error {
	m := b.manifest(nil)
	delete(m, "license")
	if err := b.addJSON(".cursor-plugin/plugin.json", m); err != nil {
		return err
	}
	if err := b.skills(); err != nil {
		return err
	}
	rules, err := b.rules()
	if err != nil {
		return err
	}
	fallback, err := b.hookFallbacks("Cursor (no plugin)")
	if err != nil {
		return err
	}
	for _, r := range append(rules, fallback...) {
		name, content := adapter.CursorRule(b.p.Name, r)
		b.add("rules/"+name, content)
	}
	if b.mods[manifest.ModuleAgents] {
		b.note("subagents aren't generated for Cursor yet (skipped)")
	}
	if b.mods[manifest.ModuleCommands] {
		b.note("commands aren't generated for the Cursor plugin yet (skipped)")
	}
	servers, err := b.mcp("cursor", "${PLUGIN_ROOT}")
	if err != nil {
		return err
	}
	for name, s := range servers {
		raw, _ := json.Marshal(s)
		if strings.Contains(string(raw), "${PLUGIN_ROOT}") {
			// Cursor doesn't document a plugin root variable.
			delete(servers, name)
			b.note("server %s skipped: it uses ${PLUGIN_ROOT}, which the Cursor plugin doesn't expand", name)
		}
	}
	if len(servers) > 0 {
		return b.addJSON("mcp.json", map[string]any{"mcpServers": servers})
	}
	return nil
}

// agentPlugin follows the Agent Plugins 1.0.0 spec: skills and MCP only.
func (b *builder) agentPlugin() error {
	m := b.manifest(map[string]any{"$schema": AgentPluginsSchema})
	if err := b.addJSON("plugin.json", m); err != nil {
		return err
	}
	if err := b.skills(); err != nil {
		return err
	}
	for _, mod := range []manifest.Module{manifest.ModuleRules, manifest.ModuleAgents, manifest.ModuleHooks, manifest.ModuleCommands} {
		if b.mods[mod] {
			b.note("%s: the Agent Plugins 1.0.0 spec only has skills and MCP (skipped)", mod)
		}
	}
	if !b.mods[manifest.ModuleMCP] {
		return nil
	}
	defs, err := b.p.MCPServers()
	if err != nil {
		return err
	}
	servers := map[string]any{}
	for _, name := range b.p.Modules.MCP {
		s, err := agentPluginServer(defs[name])
		if err != nil {
			b.note("server %s skipped: %v", name, err)
			continue
		}
		servers[name] = s
	}
	if len(servers) == 0 {
		return nil
	}
	return b.addJSON("mcp.json", map[string]any{"$schema": AgentPluginsMCPSchema, "mcpServers": servers})
}

// agentPluginServer converts to the spec's closed set of fields. The spec doesn't
// expand ${VAR} (only ${PLUGIN_ROOT} and ${PLUGIN_DATA} in args, env and cwd) and takes no secrets.
func agentPluginServer(def map[string]any) (map[string]any, error) {
	hasVar := func(v any) bool {
		raw, _ := json.Marshal(v)
		s := strings.NewReplacer("${PLUGIN_ROOT}", "", "${PLUGIN_DATA}", "").Replace(string(raw))
		return strings.Contains(s, "${")
	}
	if u, ok := def["url"].(string); ok {
		typ := "streamable-http"
		if def["type"] == "sse" {
			typ = "sse"
		}
		out := map[string]any{"type": typ, "url": u}
		if h, ok := def["headers"]; ok {
			if raw, _ := json.Marshal(h); strings.Contains(string(raw), "${") {
				return nil, i18n.New("headers with ${VAR}: the Agent Plugins spec doesn't expand variables or accept secrets")
			}
			out["headers"] = h
		}
		return out, nil
	}
	cmd, _ := def["command"].(string)
	switch {
	case strings.HasPrefix(cmd, "${PLUGIN_ROOT}/"):
		cmd = "./" + strings.TrimPrefix(cmd, "${PLUGIN_ROOT}/")
	case strings.Contains(cmd, "${"):
		return nil, i18n.New("command with a variable: the spec only accepts a plain name or ./path")
	}
	out := map[string]any{"type": "stdio", "command": cmd}
	for _, k := range []string{"args", "env", "cwd"} {
		v, ok := def[k]
		if !ok {
			continue
		}
		if hasVar(v) {
			return nil, i18n.Errorf("%s with ${VAR}: the Agent Plugins spec doesn't expand environment variables", k)
		}
		out[k] = v
	}
	return out, nil
}

// support copies the pack's support files (e.g. bin/, scripts/), which MCP servers
// reference through the plugin root. Modules and the manifest are already handled.
func (b *builder) support() error {
	skip := map[string]bool{manifest.FileName: true, "mcp.json": true, "skills": true, "agents": true, "hooks": true, "commands": true, ".git": true}
	for _, r := range b.p.Modules.Rules {
		skip[strings.SplitN(filepath.ToSlash(filepath.Clean(r)), "/", 2)[0]] = true
	}
	taken := map[string]bool{}
	for _, f := range b.res.Files {
		taken[f.Path] = true
	}
	entries, err := os.ReadDir(b.p.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if skip[e.Name()] || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		src := filepath.Join(b.p.Dir, e.Name())
		if e.IsDir() {
			if err := b.copyDir(src, e.Name()); err != nil {
				return err
			}
			continue
		}
		if !taken[e.Name()] && e.Type().IsRegular() {
			b.res.Files = append(b.res.Files, File{Path: e.Name(), Source: src})
		}
	}
	return nil
}

// readme generates a README.md when the pack has none: plugin directories
// (e.g. Claude Code's) ask for a README to list and review the plugin.
// The generated README is always in English, since it ships with the plugin.
func (b *builder) readme() {
	for _, f := range b.res.Files {
		if strings.EqualFold(f.Path, "README.md") {
			return
		}
	}
	var r strings.Builder
	fmt.Fprintf(&r, "# %s\n\n%s\n\n", b.p.Name, b.p.Description)
	fmt.Fprintf(&r, "Version %s, generated by [Atlana Station](https://github.com/atlana-ai-hq/atlana-station) (`station build --target %s`) from a pack in the Atlana format. To edit it, change the pack and build again.\n\n", b.p.Version, b.res.Target)
	r.WriteString("## Contents\n\n")
	sections := []struct {
		title string
		mod   manifest.Module
		items []string
	}{
		{"Skills", manifest.ModuleSkills, b.p.Modules.Skills},
		{"Subagents", manifest.ModuleAgents, b.p.Modules.Agents},
		{"Hooks", manifest.ModuleHooks, b.p.Modules.Hooks},
		{"MCP servers", manifest.ModuleMCP, b.p.Modules.MCP},
		{"Commands", manifest.ModuleCommands, b.p.Modules.Commands},
		{"Rules", manifest.ModuleRules, b.p.Modules.Rules},
	}
	for _, s := range sections {
		if b.mods[s.mod] && len(s.items) > 0 {
			fmt.Fprintf(&r, "- **%s:** %s\n", s.title, strings.Join(s.items, ", "))
		}
	}
	if len(b.p.Requires.Env) > 0 {
		fmt.Fprintf(&r, "\n## Configuration\n\nSet these environment variables before use: %s.\n", strings.Join(b.p.Requires.Env, ", "))
	}
	if b.mods[manifest.ModuleHooks] && b.res.Target != AgentPlugin && b.res.Target != CursorPlugin {
		r.WriteString("\n## Hooks\n\nThe hooks run commands on your machine and call `station hook dispatch`; install station (`go install github.com/atlana-ai-hq/atlana-station/cmd/station@latest`) and keep it on the PATH.\n")
	}
	if b.p.License != "" {
		fmt.Fprintf(&r, "\n## License\n\n%s\n", b.p.License)
	}
	b.add("README.md", []byte(r.String()))
}
