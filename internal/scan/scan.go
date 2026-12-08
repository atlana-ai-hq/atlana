// Package scan looks, before publishing, for what can't go into a public
// repository: names from a local list (employer, internal projects) and packs
// marked as private. Secrets are left to gitleaks in CI.
//
// The list of names is never in the repo: it comes from ~/.config/atlana/private-names.txt
// or from ATLANA_PRIVATE_NAMES (comma-separated), which is a secret in CI.
package scan

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// NamesFile is the local file with one name per line (# starts a comment).
const NamesFile = "private-names.txt"

// EnvVar is the variable with comma-separated names.
const EnvVar = "ATLANA_PRIVATE_NAMES"

// Kinds of finding.
const (
	KindName        = "name"
	KindPrivatePack = "private-pack"
)

// Finding is one result. Index is the name's position in the list (to report it without exposing the name).
type Finding struct {
	File  string
	Line  int
	Index int
	Name  string
	Kind  string // KindName or KindPrivatePack
}

// LoadNames merges the names from the local file (if any) and from the variable.
func LoadNames(configDir string, getenv func(string) string) ([]string, error) {
	var names []string
	f, err := os.Open(filepath.Join(configDir, NamesFile))
	switch {
	case err == nil:
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
				names = append(names, l)
			}
		}
		if err := sc.Err(); err != nil {
			return nil, err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	if getenv != nil {
		for _, n := range strings.Split(getenv(EnvVar), ",") {
			if n = strings.TrimSpace(n); n != "" {
				names = append(names, n)
			}
		}
	}
	return names, nil
}

var skipDirs = map[string]bool{".git": true, "dist": true, "node_modules": true, "bin": true}

// Scan walks root and returns the findings, ordered by file and line.
func Scan(root string, names []string) ([]Finding, error) {
	res := make([]*regexp.Regexp, len(names))
	for i, n := range names {
		res[i] = regexp.MustCompile(`(?i)(^|[^\pL\pN_])` + regexp.QuoteMeta(n) + `($|[^\pL\pN_])`)
	}
	var out []Finding
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrPermission) && path != root {
			return filepath.SkipDir // folder we can't read: not repo content
		}
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if d.Name() == manifest.FileName {
			if p, _, err := manifest.Load(filepath.Dir(path)); err == nil && p.Visibility == "private" {
				out = append(out, Finding{File: rel, Line: 1, Index: -1, Kind: KindPrivatePack})
			}
		}
		if len(res) == 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 2<<20 {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
			return nil // binary
		}
		for ln, line := range strings.Split(string(b), "\n") {
			for i, re := range res {
				if re.MatchString(line) {
					out = append(out, Finding{File: rel, Line: ln + 1, Index: i, Name: names[i], Kind: KindName})
				}
			}
		}
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out, err
}
