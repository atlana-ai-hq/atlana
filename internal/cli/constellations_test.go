package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/source"
)

const moonYAML = "apiVersion: moons/v1\nname: moon-a\nprovider: claude\ncontext:\n  max_tokens: 60000\ngoals:\n  purpose: Reviews Go.\n  tasks: [review]\n"

// fakeCatalogue makes github:team/stars, a catalogue holding the hello pack
// and moon-a in the repo itself, and points ATLANA_CONSTELLATIONS at it.
func fakeCatalogue(t *testing.T, app *App) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git isn't installed")
	}
	work := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", work}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "--quiet", "--initial-branch=main")
	if err := exec.Command("cp", "-R", helloPack, filepath.Join(work, "packs", "hello")).Run(); err != nil {
		os.MkdirAll(filepath.Join(work, "packs"), 0o755)
		if err := exec.Command("cp", "-R", helloPack, filepath.Join(work, "packs", "hello")).Run(); err != nil {
			t.Fatal(err)
		}
	}
	os.MkdirAll(filepath.Join(work, "moons", "moon-a"), 0o755)
	os.WriteFile(filepath.Join(work, "moons", "moon-a", "moon.yaml"), []byte(moonYAML), 0o644)
	os.WriteFile(filepath.Join(work, "constellations.json"), []byte(`{"v":1,"entries":[
	 {"name":"hello","kind":"pack","source":"./packs/hello","description":"Says hello in commit messages.","tags":["git"]},
	 {"name":"moon-a","kind":"moon","source":"./moons/moon-a","description":"Reviews Go code.","author":"team"}]}`), 0o644)
	git("add", ".")
	git("commit", "--quiet", "-m", "catalogue")
	bare := filepath.Join(t.TempDir(), "stars.git")
	git("clone", "--quiet", "--bare", work, bare)
	app.Fetcher = &source.Fetcher{CacheDir: t.TempDir(), URLs: func(owner, repo string) []string {
		if owner == "team" && repo == "stars" {
			return []string{"file://" + bare}
		}
		return []string{"file:///does/not/exist/" + repo + ".git"}
	}}
	app.Env.Getenv = func(k string) string {
		if k == "ATLANA_CONSTELLATIONS" {
			return "github:team/stars"
		}
		return ""
	}
	return work
}

func TestConstellations(t *testing.T) {
	app, out, errb := newApp(t)
	work := fakeCatalogue(t, app)
	run := func(args ...string) int {
		t.Helper()
		out.Reset()
		errb.Reset()
		return app.Run(args)
	}
	if code := run("constellations", "search", "go"); code != 0 || !strings.Contains(out.String(), "moon-a") || strings.Contains(out.String(), "hello ") || !strings.Contains(out.String(), "team/stars") {
		t.Fatalf("search: %d %s %s", code, out, errb)
	}
	if code := run("constellations", "search", "--kind", "pack"); code != 0 || !strings.Contains(out.String(), "hello") {
		t.Errorf("search --kind: %d %s", code, out)
	}
	// A pack installs by name, pinned to the catalogue's commit.
	if code := run("install", "hello", "--agent", "claude", "--yes"); code != 0 || !strings.Contains(out.String(), "untrusted") || !strings.Contains(out.String(), "Source: github:team/stars//packs/hello@") {
		t.Fatalf("install by name: %d %s %s", code, out, errb)
	}
	// A moon points to moons.
	if code := run("install", "moon-a", "--agent", "claude", "--yes"); code != 1 || !strings.Contains(errb.String(), "moons add moon-a") {
		t.Errorf("moon: %d %s", code, errb)
	}
	if code := run("install", "nobody", "--agent", "claude", "--yes"); code != 1 || !strings.Contains(errb.String(), "constellations search nobody") {
		t.Errorf("unknown: %d %s", code, errb)
	}
	// The catalogue's own check, from its checkout.
	if code := run("constellations", "check", filepath.Join(work, "constellations.json")); code != 0 || !strings.Contains(out.String(), "valid: 2 entries") {
		t.Errorf("check: %d %s %s", code, out, errb)
	}
	os.WriteFile(filepath.Join(work, "moons", "moon-a", "moon.yaml"), []byte(strings.Replace(moonYAML, "claude", "local", 1)), 0o644)
	if code := run("constellations", "check", filepath.Join(work, "constellations.json"), "--offline"); code != 1 || !strings.Contains(out.String(), "moon-a: moon.yaml: endpoint") {
		t.Errorf("broken moon: %d %s %s", code, out, errb)
	}
	// validate takes moon folders too.
	if code := run("validate", filepath.Join(work, "moons")); code != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Errorf("validate moon: %d %s", code, out)
	}
	if code := run("constellations"); code != 2 {
		t.Errorf("no subcommand: %d", code)
	}
}
