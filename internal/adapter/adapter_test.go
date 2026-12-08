package adapter

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

func fakeEnv(t *testing.T, bins ...string) Env {
	t.Helper()
	have := map[string]bool{}
	for _, b := range bins {
		have[b] = true
	}
	return Env{
		Home:    t.TempDir(),
		WorkDir: t.TempDir(),
		LookPath: func(b string) (string, error) {
			if have[b] {
				return "/usr/bin/" + b, nil
			}
			return "", errors.New("not found")
		},
		Getenv: func(string) string { return "" },
	}
}

func TestDetect(t *testing.T) {
	env := fakeEnv(t, "claude")
	if err := os.Mkdir(filepath.Join(env.Home, ".gemini"), 0o755); err != nil {
		t.Fatal(err)
	}
	// ~/.gemini alone doesn't prove Antigravity (the folder is shared with other Google tools).
	want := map[string]bool{"claude": true}
	for _, ad := range All() {
		if got := ad.Detect(env).Installed; got != want[ad.ID()] {
			t.Errorf("%s: Installed = %v, esperado %v", ad.ID(), got, want[ad.ID()])
		}
	}
	os.Mkdir(filepath.Join(env.Home, ".gemini", "antigravity-cli"), 0o755)
	for _, id := range []string{"antigravity"} {
		ad, _ := Get(id)
		if !ad.Detect(env).Installed {
			t.Errorf("%s should be detected", id)
		}
	}
	env2 := fakeEnv(t, "agy")
	if ad, _ := Get("antigravity"); !ad.Detect(env2).Installed {
		t.Error("antigravity through the agy binary")
	}
}

func TestCodexHome(t *testing.T) {
	env := fakeEnv(t)
	custom := t.TempDir()
	env.Getenv = func(k string) string {
		if k == "CODEX_HOME" {
			return custom
		}
		return ""
	}
	ad, _ := Get("codex")
	if !ad.Detect(env).Installed {
		t.Fatal("should detect through CODEX_HOME")
	}
}

func TestSkillsRoot(t *testing.T) {
	env := fakeEnv(t)
	cases := []struct {
		id    string
		scope Scope
		want  string
	}{
		{"cursor", ScopeUser, filepath.Join(env.Home, ".cursor", "skills")},
		{"cursor", ScopeProject, filepath.Join(env.WorkDir, ".cursor", "skills")},
		{"claude", ScopeUser, filepath.Join(env.Home, ".claude", "skills")},
		{"claude", ScopeProject, filepath.Join(env.WorkDir, ".claude", "skills")},
		{"codex", ScopeUser, filepath.Join(env.Home, ".agents", "skills")},
		{"codex", ScopeProject, filepath.Join(env.WorkDir, ".agents", "skills")},
		{"grok", ScopeUser, filepath.Join(env.Home, ".config", "atlana", "exports", "grok", "skills")},
		{"grok", ScopeProject, filepath.Join(env.WorkDir, ".atlana", "exports", "grok", "skills")},
		{"crush", ScopeUser, filepath.Join(env.Home, ".config", "crush", "skills")},
		{"crush", ScopeProject, filepath.Join(env.WorkDir, ".crush", "skills")},
		{"opencode", ScopeUser, filepath.Join(env.Home, ".config", "opencode", "skills")},
		{"opencode", ScopeProject, filepath.Join(env.WorkDir, ".opencode", "skills")},
	}
	for _, c := range cases {
		ad, err := Get(c.id)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ad.SkillsRoot(c.scope, env)
		if err != nil || got != c.want {
			t.Errorf("%s/%s = %q, %v; esperado %q", c.id, c.scope, got, err, c.want)
		}
	}
}

func TestGrok(t *testing.T) {
	ad, err := Get("grok")
	if err != nil {
		t.Fatal(err)
	}
	if !IsExporter(ad) || !ad.Supports(manifest.ModuleSkills) || ad.Supports(manifest.ModuleMCP) {
		t.Fatal("grok should only export skills")
	}
	for _, id := range []string{"cursor", "claude"} {
		if a, _ := Get(id); IsExporter(a) {
			t.Errorf("%s shouldn't be an exporter", id)
		}
	}

	env := fakeEnv(t, "grok")
	if d := ad.Detect(env); !d.Installed || d.Evidence[0] != "binary /usr/bin/grok" {
		t.Errorf("detection by binary failed: %+v", d)
	}
	env = fakeEnv(t)
	if err := os.Mkdir(filepath.Join(env.Home, ".grok"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !ad.Detect(env).Installed {
		t.Error("detection by ~/.grok failed")
	}

	xdg := t.TempDir()
	env.Getenv = func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return xdg
		}
		return ""
	}
	if got, _ := ad.SkillsRoot(ScopeUser, env); got != filepath.Join(xdg, "atlana", "exports", "grok", "skills") {
		t.Errorf("XDG_CONFIG_HOME ignorado: %s", got)
	}
	if _, err := ad.SkillsRoot(ScopeUser, Env{}); err == nil {
		t.Error("an empty HOME should be an error")
	}
}

func TestGetUnknown(t *testing.T) {
	if _, err := Get("vim"); err == nil {
		t.Fatal("want an error")
	}
}

func TestParseScope(t *testing.T) {
	if _, err := ParseScope("global"); err == nil {
		t.Fatal("want an error")
	}
}

func TestCrushAndOpenCode(t *testing.T) {
	env := fakeEnv(t, "crush")
	xdg := t.TempDir()
	vars := map[string]string{"XDG_CONFIG_HOME": xdg}
	env.Getenv = func(k string) string { return vars[k] }

	cr, _ := Get("crush")
	if d := cr.Detect(env); !d.Installed {
		t.Error("crush through its binary")
	}
	if got, _ := cr.SkillsRoot(ScopeUser, env); got != filepath.Join(xdg, "crush", "skills") {
		t.Errorf("XDG: %s", got)
	}
	vars["CRUSH_SKILLS_DIR"] = "/skills/crush"
	if got, _ := cr.SkillsRoot(ScopeUser, env); got != "/skills/crush" {
		t.Errorf("CRUSH_SKILLS_DIR: %s", got)
	}

	oc, _ := Get("opencode")
	if oc.Detect(env).Installed {
		t.Fatal("opencode isn't installed")
	}
	if err := os.Mkdir(filepath.Join(env.Home, ".opencode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !oc.Detect(env).Installed {
		t.Error("opencode por ~/.opencode (instalador oficial)")
	}
	if got, _ := oc.SkillsRoot(ScopeUser, env); got != filepath.Join(xdg, "opencode", "skills") {
		t.Errorf("opencode XDG: %s", got)
	}
	for _, m := range manifest.AllModules {
		if cr.Supports(m) != (m == manifest.ModuleSkills) {
			t.Errorf("crush: Supports(%s)", m)
		}
		if !oc.Supports(m) {
			t.Errorf("opencode: Supports(%s)", m)
		}
	}
}

func TestOpenCodeMCP(t *testing.T) {
	env := fakeEnv(t)
	ad, _ := Get("opencode")
	ma := ad.(MCPAdapter)
	cf, _ := ma.MCPConfig(ScopeUser, env)
	if cf.Path != filepath.Join(env.Home, ".config", "opencode", "opencode.json") || cf.Section != "mcp" {
		t.Fatalf("config: %+v", cf)
	}
	dir := filepath.Join(env.Home, ".config", "opencode")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "opencode.jsonc"), []byte("{}"), 0o644)
	if cf, _ := ma.MCPConfig(ScopeUser, env); cf.Path != filepath.Join(dir, "opencode.jsonc") {
		t.Fatalf("jsonc existente tem prioridade: %s", cf.Path)
	}
	if cf, _ := ma.MCPConfig(ScopeProject, env); cf.Path != filepath.Join(env.WorkDir, "opencode.json") {
		t.Fatalf("project: %s", cf.Path)
	}

	local, err := ma.MCPServer(map[string]any{"command": "${PLUGIN_ROOT}/bin/srv", "args": []any{"--x"}, "env": map[string]any{"TOKEN": "${TOKEN}"}}, "/pack")
	if err != nil {
		t.Fatal(err)
	}
	cmd := local["command"].([]any)
	if local["type"] != "local" || cmd[0] != "/pack/bin/srv" || cmd[1] != "--x" || local["environment"].(map[string]any)["TOKEN"] != "{env:TOKEN}" {
		t.Fatalf("local: %v", local)
	}
	if _, ok := local["env"]; ok {
		t.Fatal("env becomes environment")
	}
	remote, _ := ma.MCPServer(map[string]any{"type": "http", "url": "https://x/mcp", "headers": map[string]any{"Authorization": "Bearer ${T}"}}, "/pack")
	if remote["type"] != "remote" || remote["headers"].(map[string]any)["Authorization"] != "Bearer {env:T}" {
		t.Fatalf("remote: %v", remote)
	}
	if _, err := ma.MCPServer(map[string]any{"command": "x", "cwd": "./a"}, "/pack"); err == nil {
		t.Fatal("cwd has no equivalent")
	}
}

func TestOpenCodeSubagent(t *testing.T) {
	env := fakeEnv(t)
	ad, _ := Get("opencode")
	aa := ad.(AgentsAdapter)
	if root, _ := aa.AgentsRoot(ScopeUser, env); root != filepath.Join(env.Home, ".config", "opencode", "agents") {
		t.Fatalf("user: %s", root)
	}
	if root, _ := aa.AgentsRoot(ScopeProject, env); root != filepath.Join(env.WorkDir, ".opencode", "agents") {
		t.Fatalf("project: %s", root)
	}
	file, b, notes, err := aa.Subagent(manifest.Subagent{Name: "rev", Description: "Revisa.", Tools: []string{"read", "search", "shell:readonly"}, Model: "fast", Body: "Revise.\n"})
	if err != nil || file != "rev.md" {
		t.Fatal(file, err)
	}
	got := string(b)
	for _, want := range []string{"description: Revisa.", "mode: subagent", "bash: ask", "edit: deny", "webfetch: deny", "Revise."} {
		if !strings.Contains(got, want) {
			t.Errorf("without %q:\n%s", want, got)
		}
	}
	if len(notes) != 3 { // shell:readonly, mcp e model
		t.Errorf("notas: %v", notes)
	}
	_, b, _, _ = aa.Subagent(manifest.Subagent{Name: "free", Description: "Everything.", Model: "inherit", Body: "x"})
	if strings.Contains(string(b), "permission") {
		t.Errorf("no tools = no restriction:\n%s", b)
	}
}

func TestOpenCodeToolCategoryAndPlugin(t *testing.T) {
	ad, _ := Get("opencode")
	pa := ad.(PluginHooksAdapter)
	for native, want := range map[string]string{"bash": "shell", "edit": "edit", "apply_patch": "edit", "write": "write", "grep": "read", "webfetch": "", "github_create_issue": "mcp", "desconhecida": ""} {
		if got := pa.ToolCategory(native); got != want {
			t.Errorf("%s: %q, esperado %q", native, got, want)
		}
	}
	if _, ok := pa.HookEvent("prompt_submit"); ok {
		t.Error("prompt_submit has no verified format in OpenCode")
	}
	file, js := pa.HookPlugin("my-pack", `/opt/atlana "x"`, "/h/opencode", []string{"pre_tool", "session_start"})
	got := string(js)
	if file != "atlana-my-pack.js" || !strings.Contains(got, "export const AtlanaHooks_my_pack") || !strings.Contains(got, `const EXE = "/opt/atlana \"x\""`) {
		t.Fatalf("plugin:\n%s", got)
	}
	if !strings.Contains(got, "session.created") || strings.Contains(got, "session.idle") || strings.Contains(got, "tool.execute.after") {
		t.Fatalf("only the events used:\n%s", got)
	}
}

func TestCommands(t *testing.T) {
	c := manifest.Command{Name: "commit", Description: "Writes the commit message.", ArgumentHint: "[scope]", Body: "Write a commit for $ARGUMENTS.\nUse \"quotes\" and <tags> & \\slashes.\n"}
	env := fakeEnv(t)
	cases := []struct {
		id, root, file string
		want           []string
	}{
		{"claude", filepath.Join(env.WorkDir, ".claude", "commands"), "commit.md", []string{"description: Writes the commit message.", "argument-hint: '[scope]'", "for $ARGUMENTS."}},
		{"opencode", filepath.Join(env.WorkDir, ".opencode", "commands"), "commit.md", []string{"description: Writes the commit message.", "for $ARGUMENTS."}},
		{"cursor", filepath.Join(env.WorkDir, ".cursor", "commands"), "commit.md", []string{"Write a commit"}},
	}
	for _, tc := range cases {
		ad, _ := Get(tc.id)
		ca := ad.(CommandsAdapter)
		if root, _ := ca.CommandsRoot(ScopeProject, env); root != tc.root {
			t.Errorf("%s: root %s", tc.id, root)
		}
		file, b, notes, err := ca.Command(c)
		if err != nil || file != tc.file {
			t.Fatalf("%s: %s %v", tc.id, file, err)
		}
		for _, w := range tc.want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s: without %q:\n%s", tc.id, w, b)
			}
		}
		if tc.id == "cursor" && (len(notes) != 1 || strings.HasPrefix(string(b), "---")) {
			t.Errorf("cursor: plain Markdown with a note about $ARGUMENTS: %v\n%s", notes, b)
		}
		if tc.id == "opencode" && strings.Contains(string(b), "argument-hint") {
			t.Error("opencode has no argument-hint")
		}
	}
	ad, _ := Get("opencode")
	if root, _ := ad.(CommandsAdapter).CommandsRoot(ScopeUser, env); root != filepath.Join(env.Home, ".config", "opencode", "commands") {
		t.Errorf("opencode user: %s", root)
	}
	for _, id := range []string{"codex", "crush", "grok"} {
		ad, _ := Get(id)
		if ad.Supports(manifest.ModuleCommands) {
			t.Errorf("%s doesn't install commands", id)
		}
	}
}

func TestAntigravity(t *testing.T) {
	env := fakeEnv(t)
	ad, _ := Get("antigravity")
	a := ad.(antigravity)
	for _, c := range []struct {
		scope         Scope
		skills, rules string
	}{
		{ScopeUser, filepath.Join(env.Home, ".gemini", "config", "skills"), filepath.Join(env.Home, ".gemini", "config", "rules")},
		{ScopeProject, filepath.Join(env.WorkDir, ".agents", "skills"), filepath.Join(env.WorkDir, ".agents", "rules")},
	} {
		if r, _ := a.SkillsRoot(c.scope, env); r != c.skills {
			t.Errorf("skills %s: %s", c.scope, r)
		}
		if r, _ := a.RulesRoot(c.scope, env); r != c.rules {
			t.Errorf("rules %s: %s", c.scope, r)
		}
	}
	out, _, err := a.Rules("demo", []RuleFile{{Rel: "AGENTS.md", Content: []byte("---\nx: 1\n---\nSeja breve.\n")}, {Rel: "docs/estilo.md", Content: []byte("Estilo.\n")}}, ScopeProject, env)
	if err != nil || len(out) != 2 {
		t.Fatal(err)
	}
	if out[0].Path != filepath.Join(env.WorkDir, ".agents", "rules", "atlana-demo-AGENTS.md") || string(out[0].Content) != "---\ntrigger: always_on\n---\n\nSeja breve.\n" {
		t.Errorf("rule: %s\n%s", out[0].Path, out[0].Content)
	}
	if filepath.Base(out[1].Path) != "atlana-demo-docs-estilo.md" {
		t.Errorf("rule aninhada: %s", out[1].Path)
	}

	cfg, err := a.MCPConfig(ScopeUser, env)
	if err != nil || cfg.Path != filepath.Join(env.Home, ".gemini", "config", "mcp_config.json") || cfg.Section != "mcpServers" {
		t.Fatalf("%+v %v", cfg, err)
	}
	if _, err := a.MCPConfig(ScopeProject, env); !errors.Is(err, ErrUnsupported) {
		t.Errorf("mcp project: %v", err)
	}
	s, err := a.MCPServer(map[string]any{"command": "${PLUGIN_ROOT}/srv", "env": map[string]any{"GITHUB_TOKEN": "${GITHUB_TOKEN}", "MODE": "ro"}}, "/pack")
	if err != nil || s["command"] != "/pack/srv" || len(s["env"].(map[string]any)) != 1 || s["env"].(map[string]any)["MODE"] != "ro" {
		t.Errorf("stdio: %v %v", s, err)
	}
	s, err = a.MCPServer(map[string]any{"command": "srv", "env": map[string]any{"T": "${T}"}}, "/pack")
	if _, has := s["env"]; err != nil || has {
		t.Errorf("an env with only pass-through vanishes: %v %v", s, err)
	}
	for _, bad := range []map[string]any{
		{"url": "https://x/mcp", "headers": map[string]any{"Authorization": "Bearer ${TOK}"}},
		{"command": "srv", "env": map[string]any{"A": "${B}"}},
		{"command": "srv", "env": map[string]any{"A": "x-${A}"}},
		{"type": "sse", "url": "https://x/sse"},
	} {
		if _, err := a.MCPServer(bad, "/pack"); err == nil {
			t.Errorf("should refuse %v", bad)
		}
	}
	if s, err := a.MCPServer(map[string]any{"type": "http", "url": "https://x/mcp"}, "/pack"); err != nil || s["url"] != "https://x/mcp" || s["type"] != nil {
		t.Errorf("http: %v %v", s, err)
	}

	file, b, _, err := a.Command(manifest.Command{Name: "summarize", Description: "Summarizes.", Body: "Focus on $ARGUMENTS.\n"})
	if err != nil || file != filepath.Join("summarize", "SKILL.md") {
		t.Fatal(file, err)
	}
	for _, w := range []string{"name: summarize", "description: Summarizes.", "[the text the user typed after /summarize]"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("command-skill without %q:\n%s", w, b)
		}
	}
}

func TestAntigravityAgentsAndHooks(t *testing.T) {
	env := fakeEnv(t)
	a := antigravity{}
	if r, _ := a.AgentsRoot(ScopeProject, env); r != filepath.Join(env.WorkDir, ".agents", "agents") {
		t.Errorf("agents root: %s", r)
	}
	file, b, notes, err := a.Subagent(manifest.Subagent{Name: "reviewer", Description: "Reviews.", Tools: []string{"read", "search", "shell:readonly"}, Model: "fast", Body: "Review the diff.\n"})
	if err != nil || file != filepath.Join("reviewer", "agent.md") {
		t.Fatal(file, err)
	}
	for _, w := range []string{"subagent: true", "mainAgent: false", "tools:\n    - read_file\n", "# reviewer\n\nReview the diff."} {
		if !strings.Contains(string(b), w) {
			t.Errorf("without %q:\n%s", w, b)
		}
	}
	if strings.Contains(string(b), "run_command") || len(notes) != 2 {
		t.Errorf("shell:readonly is left out and model warns: %v\n%s", notes, b)
	}
	_, b, _, _ = a.Subagent(manifest.Subagent{Name: "all", Description: "Everything.", Model: "inherit", Body: "# Title\n\nBody.\n"})
	if !strings.Contains(string(b), "- search_web") || strings.Contains(string(b), "# all") {
		t.Errorf("no tools = full list, H1 kept:\n%s", b)
	}

	cfg, _ := a.HooksConfig(ScopeUser, env)
	if cfg.Path != filepath.Join(env.Home, ".gemini", "config", "hooks.json") || cfg.Section != "atlana" {
		t.Errorf("%+v", cfg)
	}
	if _, ok := a.HookEvent("prompt_submit"); ok {
		t.Error("prompt_submit has no faithful equivalent")
	}
	if e := a.HookEntry("PreToolUse", "x"); e["matcher"] != "*" || e["hooks"] == nil {
		t.Errorf("tool: %v", e)
	}
	if e := a.HookEntry("Stop", "x"); e["command"] != "x" || e["hooks"] != nil {
		t.Errorf("flat: %v", e)
	}
	if got := string(AntigravityReply("pre_tool", 2, "don't edit .plan\n")); got != `{"decision":"deny","reason":"don't edit .plan"}` {
		t.Errorf("deny: %s", got)
	}
	if got := string(AntigravityReply("pre_tool", 0, "")); got != `{"decision":"ask"}` {
		t.Errorf("no objection in pre_tool: %s (never allow; no decision means deny)", got)
	}
	for _, c := range []struct {
		ev   string
		code int
	}{{"stop", 2}, {"post_tool", 2}, {"session_start", 0}} {
		if got := string(AntigravityReply(c.ev, c.code, "x")); got != "{}" {
			t.Errorf("%v: %s", c, got)
		}
	}
}

func TestAntigravityToolMatcher(t *testing.T) {
	a := antigravity{}
	for _, c := range []struct {
		in   []string
		want string
	}{
		{[]string{"shell"}, "run_command"},
		{[]string{"write", "edit", "edit"}, "edit_file|write_file"},
		{[]string{"read"}, "find|grep_search|list_directory|read_file|view_file"},
		{[]string{""}, "*"},
		{[]string{"shell", "desconhecida"}, "*"},
		{nil, "*"},
	} {
		if got := a.ToolMatcher(c.in); got != c.want {
			t.Errorf("%v: %q, esperado %q", c.in, got, c.want)
		}
	}
	// Claude doesn't restrict: there, no decision follows the normal flow.
	if _, ok := Adapter(claude{}).(ToolMatcherAdapter); ok {
		t.Error("claude shouldn't implement ToolMatcherAdapter")
	}
}
