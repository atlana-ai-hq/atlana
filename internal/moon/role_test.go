package moon

import (
	"strings"
	"testing"
)

// Moon roles (atlana-moons US-24).
func TestRole(t *testing.T) {
	for role, valid := range map[string]bool{"worker": true, "orchestrator": true, "watcher": true, "boss": false, "": false} {
		dir := t.TempDir()
		write(t, dir, map[string]string{"moon.yaml": base + "role: " + role + "\n"})
		_, issues := Check(dir)
		if valid && len(issues) > 0 {
			t.Errorf("%q: %v", role, issues)
		}
		if !valid && (len(issues) != 1 || !strings.Contains(issues[0].String(), "role")) {
			t.Errorf("%q: want one role issue, got %v", role, issues)
		}
	}
}
