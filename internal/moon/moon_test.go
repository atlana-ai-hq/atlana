package moon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const base = "apiVersion: moons/v1\nname: moon-a\nprovider: claude\ncontext:\n  max_tokens: 60000\ngoals:\n  purpose: Reviews Go.\n  tasks: [review]\n"

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestValidMoon(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"moon.yaml":              base + "skills: [skills/review]\nscripts:\n  - name: lint\n    run: scripts/lint.sh\n  - name: inline\n    run: sh -c 'go vet ./...'\ntools:\n  mcp:\n    - server: atlana\n      pack: tools\n      allow: [validate]\n",
		"skills/review/SKILL.md": "---\nname: review\ndescription: Reviews Go code for bugs.\n---\n# Review\n",
		"scripts/lint.sh":        "#!/bin/sh\n",
		"packs/tools/mcp.json":   `{"mcpServers":{"atlana":{"command":"station","args":["mcp"]}}}`,
	})
	m, issues := Check(dir)
	if len(issues) > 0 || m.Name != "moon-a" {
		t.Fatalf("%v %+v", issues, m)
	}
}

func TestInvalidMoons(t *testing.T) {
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"no file":          {map[string]string{}, "no moon.yaml"},
		"yaml":             {map[string]string{"moon.yaml": "a: [b"}, "invalid YAML"},
		"schema":           {map[string]string{"moon.yaml": base + "colour: blue\n"}, "colour"},
		"provider":         {map[string]string{"moon.yaml": strings.Replace(base, "claude", "nope", 1)}, "provider"},
		"local endpoint":   {map[string]string{"moon.yaml": strings.Replace(base, "claude", "local", 1)}, "needs `endpoint:`"},
		"endpoint":         {map[string]string{"moon.yaml": base + "endpoint: http://localhost:1\n"}, "only for `provider: local`"},
		"skill":            {map[string]string{"moon.yaml": base + "skills: [skills/none]\n"}, `skill "skills/none" not found`},
		"bad skill":        {map[string]string{"moon.yaml": base + "skills: [skills/x]\n", "skills/x/SKILL.md": "---\nname: other\ndescription: d\n---\n"}, "must match the directory"},
		"outside":          {map[string]string{"moon.yaml": base + "skills: [../x]\n"}, "outside the moon folder"},
		"script":           {map[string]string{"moon.yaml": base + "scripts:\n  - name: a\n    run: run.sh\n"}, `script "run.sh" not found`},
		"dup script":       {map[string]string{"moon.yaml": base + "scripts:\n  - name: a\n    run: sh -c x\n  - name: a\n    run: sh -c y\n"}, "duplicate script"},
		"memory mode":      {map[string]string{"moon.yaml": base + "memory:\n  mode: private\n"}, "memory.mode"},
		"memory no mode":   {map[string]string{"moon.yaml": base + "memory:\n  read_from: [shared]\n"}, "mode"},
		"shared namespace": {map[string]string{"moon.yaml": base + "memory:\n  mode: isolated\n  namespace: shared\n"}, "namespace shared is reserved"},
		"ns without iso":   {map[string]string{"moon.yaml": base + "memory:\n  mode: shared\n  namespace: moon-ui\n"}, "memory.mode"},
		"bad namespace":    {map[string]string{"moon.yaml": base + "memory:\n  mode: isolated\n  namespace: Moon UI\n"}, "memory.namespace"},
		"bad read_from":    {map[string]string{"moon.yaml": base + "memory:\n  mode: isolated\n  read_from: [\"a b\"]\n"}, "memory.read_from"},
		"retention":        {map[string]string{"moon.yaml": base + "memory:\n  mode: isolated\n  retention_days: 0\n"}, "memory.retention_days"},
		"pack":             {map[string]string{"moon.yaml": base + "tools:\n  mcp:\n    - server: s\n      pack: p\n      allow: [x]\n"}, `pack "p" isn't installed`},
	} {
		dir := t.TempDir()
		write(t, dir, tc.files)
		_, issues := Check(dir)
		got := ""
		for _, is := range issues {
			got += is.String() + "\n"
		}
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: want %q in:\n%s", name, tc.want, got)
		}
	}
}

func TestMemoryBlock(t *testing.T) {
	for name, mem := range map[string]string{
		"omitted":  "",
		"off":      "memory:\n  mode: off\n",
		"shared":   "memory:\n  mode: shared\n  read_from: [moon:ops]\n",
		"isolated": "memory:\n  mode: isolated\n  namespace: moon-ui\n  read_from: [shared, moon:ops]\n  retention_days: 30\n",
	} {
		dir := t.TempDir()
		write(t, dir, map[string]string{"moon.yaml": base + mem})
		if _, issues := Check(dir); len(issues) > 0 {
			t.Errorf("%s: %v", name, issues)
		}
	}
}
