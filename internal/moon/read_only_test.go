package moon

import (
	"strings"
	"testing"
)

// read_only marks on scripts and MCP servers (atlana-moons US-25).
func TestReadOnly(t *testing.T) {
	for extra, want := range map[string]string{
		"scripts:\n  - {name: a, run: sh -c true, read_only: true}\n":       "",
		"tools:\n  mcp:\n    - {server: s, command: c, read_only: [get]}\n": "",
		"scripts:\n  - {name: a, run: sh -c true, read_only: maybe}\n":      "read_only",
		"tools:\n  mcp:\n    - {server: s, command: c, read_only: true}\n":  "read_only",
	} {
		dir := t.TempDir()
		write(t, dir, map[string]string{"moon.yaml": base + extra})
		_, issues := Check(dir)
		if want == "" && len(issues) > 0 || want != "" && (len(issues) == 0 || !strings.Contains(issues[0].String(), want)) {
			t.Errorf("%q: %v", extra, issues)
		}
	}
}
