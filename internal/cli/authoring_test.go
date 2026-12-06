package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallAuthoringPackDryRun(t *testing.T) {
	pack, err := filepath.Abs(filepath.Join("..", "..", "packs", "authoring"))
	if err != nil {
		t.Fatal(err)
	}
	for _, agent := range []string{"claude", "cursor", "codex"} {
		t.Run(agent, func(t *testing.T) {
			app, out, errb := newApp(t)
			code := app.Run([]string{"install", pack, "--agent", agent, "--dry-run"})
			if code != 0 || !strings.Contains(out.String(), "--dry-run: nothing was changed") {
				t.Fatalf("code=%d\n%s%s", code, out, errb)
			}
			for _, skill := range []string{"atlana-create-moon", "atlana-create-skill", "atlana-create-pack"} {
				if !strings.Contains(out.String(), skill) {
					t.Errorf("plan without %q:\n%s", skill, out)
				}
			}
		})
	}
}
