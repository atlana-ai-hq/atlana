package source

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	o, err := Parse("github:atlana-ai-hq/atlana-station//packs/hello@v0.1.0")
	if err != nil || o.Owner != "atlana-ai-hq" || o.Repo != "atlana-station" || o.Path != "packs/hello" || o.Ref != "v0.1.0" {
		t.Fatalf("%+v %v", o, err)
	}
	if o.String() != "github:atlana-ai-hq/atlana-station//packs/hello@v0.1.0" || o.RepoID() != "github:atlana-ai-hq/atlana-station" {
		t.Fatal(o.String())
	}
	if o, _ := Parse("github:a/b.git"); o.Repo != "b" || o.Path != "" || o.Ref != "" {
		t.Fatalf("%+v", o)
	}
	for _, bad := range []string{"github:a", "gitlab:a/b", "github:a/b//../x", "github:a/b@-x", "github:a/b@a..b", "github:a/b c"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// remote creates a repo with packs/demo and returns the file:// URL and the first commit.
func remote(t *testing.T) (string, string, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git isn't installed")
	}
	work := t.TempDir()
	git(t, work, "init", "--quiet", "--initial-branch=main")
	os.MkdirAll(filepath.Join(work, "packs", "demo"), 0o755)
	os.WriteFile(filepath.Join(work, "packs", "demo", "v.txt"), []byte("1"), 0o644)
	git(t, work, "add", ".")
	git(t, work, "commit", "--quiet", "-m", "v1")
	git(t, work, "tag", "v1")
	first := git(t, work, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(work, "packs", "demo", "v.txt"), []byte("2"), 0o644)
	git(t, work, "commit", "--quiet", "-am", "v2")
	bare := filepath.Join(t.TempDir(), "repo.git")
	cmd := exec.Command("git", "clone", "--quiet", "--bare", work, bare)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	return "file://" + bare, first, work
}

func TestFetchRefsAndCache(t *testing.T) {
	url, first, work := remote(t)
	f := Fetcher{CacheDir: t.TempDir(), URLs: func(string, string) []string {
		return []string{"file:///does/not/exist.git", url} // the first fails, the second works
	}}
	read := func(o Origin) (string, Result) {
		t.Helper()
		r, err := f.Fetch(o)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(r.Dir, "v.txt"))
		return string(b), r
	}
	o, _ := Parse("github:me/repo//packs/demo")
	if v, r := read(o); v != "2" || len(r.Commit) != 40 {
		t.Fatalf("default branch: %s %+v", v, r)
	}
	o.Ref = "v1"
	if v, r := read(o); v != "1" || r.Commit != first || r.Pinned(o) != "github:me/repo//packs/demo@"+first {
		t.Fatalf("tag: %s %+v", v, r)
	}
	o.Ref = first[:10]
	if v, _ := read(o); v != "1" {
		t.Fatal("commit curto")
	}

	// New commit on the remote: the next fetch picks it up.
	os.WriteFile(filepath.Join(work, "packs", "demo", "v.txt"), []byte("3"), 0o644)
	git(t, work, "commit", "--quiet", "-am", "v3")
	git(t, work, "push", "--quiet", strings.TrimPrefix(url, "file://"), "main")
	o.Ref = "main"
	if v, _ := read(o); v != "3" {
		t.Fatalf("fetch didn't update: %s", v)
	}

	o.Ref = "nope"
	if _, err := f.Fetch(o); err == nil || !strings.Contains(err.Error(), `ref "nope" doesn't exist`) {
		t.Fatalf("ref inexistente: %v", err)
	}
	o.Ref, o.Path = "", "packs/other"
	if _, err := f.Fetch(o); err == nil || !strings.Contains(err.Error(), "doesn't exist in commit") {
		t.Fatalf("missing path: %v", err)
	}
}

func TestFetchAndAccessFailures(t *testing.T) {
	url, _, _ := remote(t)
	ok := Fetcher{CacheDir: t.TempDir(), URLs: func(string, string) []string { return []string{url} }}
	o, _ := Parse("github:me/repo")
	if err := ok.Access(o); err != nil {
		t.Fatal(err)
	}
	bad := Fetcher{CacheDir: t.TempDir(), URLs: func(string, string) []string { return []string{"file:///does/not/exist.git"} }}
	if err := bad.Access(o); err == nil || !strings.Contains(err.Error(), "no access") {
		t.Fatalf("Access: %v", err)
	}
	if _, err := bad.Fetch(o); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Fatalf("Fetch: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bad.CacheDir, "github", "me", "repo")); !os.IsNotExist(err) {
		t.Fatal("a failed clone must not leave junk in the cache")
	}
}
