package constellations

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
	"github.com/atlana-ai-hq/atlana-station/internal/moon"
	"github.com/atlana-ai-hq/atlana-station/internal/source"
)

func readFile(dir, name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }

// Problem is one thing wrong with an entry (Entry "" for the file).
type Problem struct {
	Entry, Message string
}

func (p Problem) String() string {
	if p.Entry == "" {
		return p.Message
	}
	return p.Entry + ": " + p.Message
}

// CheckDir validates what an entry points to: a pack with the pack checks,
// a moon with the moon checks. The folder must hold the right kind.
func CheckDir(e Entry, dir string) []Problem {
	var out []Problem
	// Paths in messages are relative to the entry's folder.
	add := func(msg string) {
		msg = strings.ReplaceAll(msg, dir+string(filepath.Separator), "")
		out = append(out, Problem{e.Name, msg})
	}
	switch e.Kind {
	case KindPack:
		if _, err := os.Stat(filepath.Join(dir, manifest.FileName)); err != nil {
			add(i18n.Sprintf("no %s in %s", manifest.FileName, e.Source))
			return out
		}
		_, rep, err := manifest.Load(dir)
		if rep != nil {
			for _, is := range rep.Issues {
				if !is.Warning {
					add(is.String())
				}
			}
		}
		if err != nil && len(out) == 0 {
			add(err.Error())
		}
	case KindMoon:
		m, issues := moon.Check(dir)
		for _, is := range issues {
			add(is.String())
		}
		if len(issues) == 0 && m.Name != e.Name {
			add(i18n.Sprintf("moon.yaml's name is %q; the entry must use the same name", m.Name))
		}
		if len(issues) == 0 && e.Role != "" && m.Role != e.Role {
			add(roleMismatch(e.Role, m.Role))
		}
	}
	return out
}

// Check validates a catalogue file and every entry in it. repoDir is the
// catalogue's checkout (in-repo entries are read from it); entries from
// other repos are downloaded with fetch. A nil fetch checks only the format
// and in-repo entries.
func Check(b []byte, repoDir string, fetch Fetch) []Problem {
	c, problems := Parse(b)
	if len(problems) > 0 {
		var out []Problem
		for _, p := range problems {
			out = append(out, Problem{"", p})
		}
		return out
	}
	var out []Problem
	for _, e := range c.Entries {
		if e.InRepo() {
			p, err := inRepoPath(e.Source)
			if err != nil {
				out = append(out, Problem{e.Name, err.Error()})
				continue
			}
			dir := filepath.Join(repoDir, filepath.FromSlash(p))
			if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
				out = append(out, Problem{e.Name, i18n.Sprintf("no folder %s in the catalogue repo", e.Source)})
				continue
			}
			out = append(out, CheckDir(e, dir)...)
			continue
		}
		if fetch == nil {
			continue
		}
		o, err := source.Parse(e.Source)
		if err != nil {
			out = append(out, Problem{e.Name, err.Error()})
			continue
		}
		res, err := fetch(o)
		if err != nil {
			out = append(out, Problem{e.Name, err.Error()})
			continue
		}
		out = append(out, CheckDir(e, res.Dir)...)
	}
	return out
}

// roleMismatch says that an entry's role isn't the one its moon.yaml sets, so
// a catalogue can't promise a role the moon doesn't have.
func roleMismatch(entry, file string) string {
	if file == "" {
		return i18n.Sprintf("the entry says role %s, but moon.yaml sets no role", entry)
	}
	return i18n.Sprintf("the entry says role %s, but moon.yaml sets role %s", entry, file)
}
