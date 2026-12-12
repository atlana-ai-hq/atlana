package constellations

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/source"
)

func TestParse(t *testing.T) {
	good := `{"v":1,"entries":[{"name":"moon-a","kind":"moon","source":"./moons/moon-a","description":"x"},{"name":"tools","kind":"pack","source":"github:acme/kit//packs/tools@v1","description":"y"}]}`
	if c, p := Parse([]byte(good)); len(p) > 0 || len(c.Entries) != 2 || !c.Entries[0].InRepo() {
		t.Fatalf("%v %v", c, p)
	}
	for name, bad := range map[string]string{
		"json":     `{`,
		"version":  `{"v":2,"entries":[]}`,
		"kind":     `{"v":1,"entries":[{"name":"ab","kind":"tool","source":"github:a/b","description":"x"}]}`,
		"source":   `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"https://x","description":"x"}]}`,
		"escape":   `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"./../x","description":"x"}]}`,
		"dup":      `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"github:a/b","description":"x"},{"name":"ab","kind":"pack","source":"github:a/c","description":"y"}]}`,
		"extra":    `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"github:a/b","description":"x","run":"rm -rf /"}]}`,
		"bad repo": `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"github:a","description":"x"}]}`,
	} {
		if _, p := Parse([]byte(bad)); len(p) == 0 {
			t.Errorf("%s: accepted", name)
		}
	}
}

func cats() []Loaded {
	pub := Loaded{Source: Default, Origin: source.Origin{Owner: "atlana-ai-hq", Repo: "constellations"}, Commit: "c1",
		Catalogue: Catalogue{V: 1, Entries: []Entry{{Name: "review", Kind: KindMoon, Source: "./moons/review", Description: "Reviews Go"}, {Name: "tools", Kind: KindPack, Source: "github:a/b", Description: "Go tools"}}}}
	team := Loaded{Source: "github:acme/stars", Origin: source.Origin{Owner: "acme", Repo: "stars"}, Commit: "c2",
		Catalogue: Catalogue{V: 1, Entries: []Entry{{Name: "review", Kind: KindMoon, Source: "./moons/review", Description: "Team review"}}}}
	return []Loaded{pub, team}
}

func TestSearchAndLookup(t *testing.T) {
	got := Search(cats(), []string{"review"}, "")
	if len(got) != 2 || got[0].Catalogue != "github:acme/stars" {
		t.Fatalf("%+v", got)
	}
	if got := Search(cats(), []string{"GO"}, KindPack); len(got) != 1 || got[0].Name != "tools" {
		t.Errorf("%+v", got)
	}
	if _, err := Lookup(cats(), "review"); err == nil || !strings.Contains(err.Error(), "acme/stars/review") {
		t.Errorf("ambiguous: %v", err)
	}
	f, err := Lookup(cats(), "acme/stars/review")
	if err != nil {
		t.Fatal(err)
	}
	o, _ := f.Origin(f.Repo, f.Commit)
	if o.String() != "github:acme/stars//moons/review@c2" {
		t.Errorf("in-repo origin %s", o)
	}
	if _, err := Lookup(cats(), "none"); err == nil {
		t.Error("missing name found")
	}
}

func TestCheck(t *testing.T) {
	repo := t.TempDir()
	write := func(p, c string) {
		os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755)
		os.WriteFile(filepath.Join(repo, p), []byte(c), 0o644)
	}
	write("moons/moon-a/moon.yaml", "apiVersion: moons/v1\nname: moon-a\nprovider: claude\ncontext:\n  max_tokens: 60000\ngoals:\n  purpose: p\n  tasks: [t]\n")
	write("moons/wrong/moon.yaml", "apiVersion: moons/v1\nname: other\nprovider: claude\ncontext:\n  max_tokens: 60000\ngoals:\n  purpose: p\n  tasks: [t]\n")
	cat := `{"v":1,"entries":[
	 {"name":"moon-a","kind":"moon","source":"./moons/moon-a","description":"ok"},
	 {"name":"wrong","kind":"moon","source":"./moons/wrong","description":"name differs"},
	 {"name":"missing","kind":"moon","source":"./moons/nope","description":"no folder"},
	 {"name":"remote","kind":"pack","source":"github:a/b//p","description":"fetched"}]}`
	var fetched []string
	fetch := func(o source.Origin) (source.Result, error) {
		fetched = append(fetched, o.String())
		return source.Result{}, errors.New("offline")
	}
	got := Check([]byte(cat), repo, fetch)
	text := ""
	for _, p := range got {
		text += p.String() + "\n"
	}
	for _, want := range []string{`wrong: moon.yaml's name is "other"`, "missing: no folder ./moons/nope", "remote: offline"} {
		if !strings.Contains(text, want) {
			t.Errorf("want %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "moon-a:") || len(fetched) != 1 {
		t.Errorf("moon-a should pass, remote fetched once:\n%s %v", text, fetched)
	}
	if got := Check([]byte(cat), repo, nil); len(got) != 2 {
		t.Errorf("offline check: %v", got)
	}
}

// US-32: a moon entry may say its role; check holds it to the moon's file.
func TestEntryRole(t *testing.T) {
	ok := `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"./m/ab","description":"x","role":"watcher"}]}`
	if c, p := Parse([]byte(ok)); len(p) > 0 || c.Entries[0].Role != "watcher" {
		t.Fatalf("%v %v", c, p)
	}
	for name, bad := range map[string]string{
		"unknown role": `{"v":1,"entries":[{"name":"ab","kind":"moon","source":"./m/ab","description":"x","role":"boss"}]}`,
		"pack role":    `{"v":1,"entries":[{"name":"ab","kind":"pack","source":"./p/ab","description":"x","role":"worker"}]}`,
	} {
		if _, p := Parse([]byte(bad)); len(p) == 0 {
			t.Errorf("%s: accepted", name)
		}
	}
	repo := t.TempDir()
	write := func(p, c string) {
		os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755)
		os.WriteFile(filepath.Join(repo, p), []byte(c), 0o644)
	}
	moonFile := func(name, role string) string {
		return "apiVersion: moons/v1\nname: " + name + "\nprovider: claude\n" + role + "context:\n  max_tokens: 60000\ngoals:\n  purpose: p\n  tasks: [t]\n"
	}
	write("m/same/moon.yaml", moonFile("same", "role: worker\n"))
	write("m/other/moon.yaml", moonFile("other", "role: watcher\n"))
	write("m/none/moon.yaml", moonFile("none", ""))
	write("m/quiet/moon.yaml", moonFile("quiet", "role: watcher\n"))
	cat := `{"v":1,"entries":[
	 {"name":"same","kind":"moon","source":"./m/same","description":"x","role":"worker"},
	 {"name":"other","kind":"moon","source":"./m/other","description":"x","role":"worker"},
	 {"name":"none","kind":"moon","source":"./m/none","description":"x","role":"worker"},
	 {"name":"quiet","kind":"moon","source":"./m/quiet","description":"no role in the entry is fine"}]}`
	text := ""
	for _, p := range Check([]byte(cat), repo, nil) {
		text += p.String() + "\n"
	}
	for _, want := range []string{"other: the entry says role worker, but moon.yaml sets role watcher", "none: the entry says role worker, but moon.yaml sets no role"} {
		if !strings.Contains(text, want) {
			t.Errorf("want %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "same:") || strings.Contains(text, "quiet:") {
		t.Errorf("same and quiet should pass:\n%s", text)
	}
}
