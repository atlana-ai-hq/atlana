package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/registry"
)

// gitRepo makes a git repo with an origin remote inside dir.
func gitRepo(t *testing.T, dir, origin string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", origin}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return dir
}

func TestRegistryAddPath(t *testing.T) {
	a, out, errb := newApp(t)
	repo := gitRepo(t, filepath.Join(a.Env.Home, "code", "packs"), "git@github.com:Me/Packs.git")
	run := func(args ...string) int { out.Reset(); errb.Reset(); return a.Run(args) }

	if code := run("registry", "add", "mine", "github:me/packs", "--path", "~/code/packs"); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if errb.Len() != 0 {
		t.Fatalf("unexpected warning: %s", errb.String())
	}
	reg, err := registry.Load(a.registryPath())
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := reg.Get("mine"); p.Path != repo {
		t.Fatalf("path %q, want %q", p.Path, repo)
	}

	run("registry", "list")
	if !strings.Contains(out.String(), "PATH") || !strings.Contains(out.String(), repo) {
		t.Fatalf("list:\n%s", out.String())
	}

	// Another repo's clone: saved, with a warning.
	fork := gitRepo(t, filepath.Join(a.Env.Home, "fork"), "https://github.com/other/packs")
	if code := run("registry", "add", "fork", "github:me/packs", "--path", fork); code != 0 || !strings.Contains(errb.String(), "warning") {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}

	// An entry without a path, then JSON.
	run("registry", "add", "plain", "github:me/plain")
	run("registry", "list", "--json")
	var rows []map[string]string
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	got := map[string]string{}
	for _, r := range rows {
		got[r["name"]] = r["path"]
	}
	if got["mine"] != repo || got["fork"] != fork || got["plain"] != "" || len(got) != 3 {
		t.Fatalf("json rows %v", rows)
	}
}

func TestRegistryAddPathErrors(t *testing.T) {
	a, _, errb := newApp(t)
	notRepo := filepath.Join(a.Env.Home, "plain")
	_ = os.MkdirAll(notRepo, 0o755)
	repo := gitRepo(t, filepath.Join(a.Env.Home, "repo"), "git@github.com:me/packs.git")
	sub := filepath.Join(repo, "sub")
	_ = os.MkdirAll(sub, 0o755)
	for name, tc := range map[string]struct{ path, want string }{
		"missing":   {filepath.Join(a.Env.Home, "nope"), "is not a folder"},
		"not repo":  {notRepo, "not the top folder of a git repo"},
		"subfolder": {sub, "not the top folder of a git repo"},
	} {
		errb.Reset()
		if code := a.Run([]string{"registry", "add", "x", "github:me/packs", "--path", tc.path}); code == 0 || !strings.Contains(errb.String(), tc.want) {
			t.Errorf("%s: exit %d, stderr %q", name, code, errb.String())
		}
	}
	if reg, _ := registry.Load(a.registryPath()); len(reg.Projects) != 0 {
		t.Fatalf("saved on error: %+v", reg.Projects)
	}
}

func TestRegistryOldFileWithoutPath(t *testing.T) {
	a, out, _ := newApp(t)
	p := a.registryPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	old := "apiVersion: atlana/v1\nkind: HubRegistry\nprojects:\n  - name: mine\n    origin: github:me/packs\n    visibility: public\n"
	if err := os.WriteFile(p, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := a.Run([]string{"registry", "list", "--json"}); code != 0 || !strings.Contains(out.String(), `"path": ""`) {
		t.Fatalf("exit %d: %s", code, out.String())
	}
}

func TestRegistryRelativePathRejected(t *testing.T) {
	r := &registry.Registry{APIVersion: "atlana/v1", Kind: registry.Kind}
	if err := r.Add(registry.Project{Name: "x", Origin: "github:me/x", Path: "code/x"}); err == nil {
		t.Fatal("relative path accepted")
	}
}

func TestSameRepo(t *testing.T) {
	for url, want := range map[string]bool{
		"git@github.com:me/packs.git":      true,
		"https://github.com/Me/Packs":      true,
		"https://github.com/me/packs.git/": true,
		"https://github.com/me/packs-x":    false,
		"":                                 false,
	} {
		if sameRepo(url, "me", "packs") != want {
			t.Errorf("%q: want %v", url, want)
		}
	}
}

func TestRegistryAddClonURLHint(t *testing.T) {
	for _, src := range []string{
		"github:git@github.com:me/packs.git",
		"git@github.com:me/packs.git",
		"https://github.com/me/packs",
	} {
		a, _, errb := newApp(t)
		if code := a.Run([]string{"registry", "add", "mine", src}); code != 2 || !strings.Contains(errb.String(), "did you mean github:me/packs?") {
			t.Errorf("%s: exit %d, stderr %q", src, code, errb.String())
		}
	}
}
