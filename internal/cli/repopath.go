package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
	"github.com/atlana-ai-hq/atlana-station/internal/source"
)

// repoPath checks `registry add --path` (US-4): it expands ~, makes the path
// absolute and requires the root of a git repo. When the repo's origin
// remote is another repo than src it only warns: forks and mirrors are
// normal.
func (a *App) repoPath(dir, src string) (string, error) {
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		dir = filepath.Join(a.Env.Home, strings.TrimPrefix(dir, "~"))
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(a.Env.WorkDir, dir)
	}
	dir = filepath.Clean(dir)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", i18n.Errorf("%s is not a folder", dir)
	}
	top, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil || !samePath(strings.TrimSpace(string(top)), dir) {
		return "", i18n.Errorf("%s is not the top folder of a git repo", dir)
	}
	url, _ := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output()
	if o, err := source.Parse(src); err == nil && !sameRepo(strings.TrimSpace(string(url)), o.Owner, o.Repo) {
		a.warn(i18n.Sprintf("warning: the origin of %s is not %s/%s; saved anyway (a fork or mirror is fine)", dir, o.Owner, o.Repo))
	}
	return dir, nil
}

func (a *App) warn(msg string) {
	if a.Stderr != nil {
		_, _ = a.Stderr.Write([]byte(msg + "\n"))
	}
}

// samePath compares two folders after resolving symlinks (macOS /var → /private/var).
func samePath(x, y string) bool {
	rx, err1 := filepath.EvalSymlinks(x)
	ry, err2 := filepath.EvalSymlinks(y)
	return err1 == nil && err2 == nil && rx == ry
}

// sameRepo says whether a git remote URL points at github owner/repo.
func sameRepo(url, owner, repo string) bool {
	u := strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git"))
	want := strings.ToLower(owner + "/" + repo)
	return strings.HasSuffix(u, ":"+want) || strings.HasSuffix(u, "/"+want)
}

// githubRE finds owner/repo in a GitHub clone URL, with or without a
// github: prefix pasted in front of it.
var githubRE = regexp.MustCompile(`github\.com[:/]([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+?)(\.git)?/?$`)

// githubShort turns a pasted clone URL into the github:owner/repo form
// atlana expects, or "" when src isn't one.
func githubShort(src string) string {
	m := githubRE.FindStringSubmatch(src)
	if m == nil {
		return ""
	}
	return "github:" + m[1] + "/" + m[2]
}
