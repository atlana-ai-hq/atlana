package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/moon"
)

// The shared case with atlana-moons: `moons new` with these flags writes the
// same bytes (both repos keep testdata/new-moon/hello.yaml).
var goldenNewMoon = []string{"hello", "--provider", "claude", "--purpose", "A first moon to try.",
	"--task", "Say hello", "--task", "Explain what a moon can do", "--budget", "100000"}

func TestNewMoonGolden(t *testing.T) {
	a, out, errb := newApp(t)
	dir := t.TempDir()
	args := append([]string{"new", "moon", "--dir", dir}, goldenNewMoon...)
	if code := a.Run(args); code != 0 {
		t.Fatalf("exit %d: %s", code, errb)
	}
	got, err := os.ReadFile(filepath.Join(dir, "hello", "moon.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(filepath.Join("testdata", "new-moon", "hello.yaml"))
	if string(got) != string(want) {
		t.Fatalf("differs from the golden file:\n%s\nwant:\n%s", got, want)
	}
	if !strings.Contains(out.String(), "moons login claude") {
		t.Fatalf("no next step: %s", out)
	}
	if _, issues := moon.Check(filepath.Join(dir, "hello")); len(issues) > 0 {
		t.Fatalf("Check: %v", issues)
	}
}

func TestNewMoonErrorsWriteNothing(t *testing.T) {
	base := []string{"--provider", "claude", "--purpose", "p", "--task", "t"}
	cases := map[string][]string{
		"bad name":           append([]string{"Hello!"}, base...),
		"no name":            base,
		"two names":          append([]string{"a1", "b1"}, base...),
		"no provider":        {"m1", "--purpose", "p", "--task", "t"},
		"no purpose":         {"m1", "--provider", "claude", "--task", "t"},
		"no task":            {"m1", "--provider", "claude", "--purpose", "p"},
		"endpoint not local": append([]string{"m1", "--endpoint", "http://localhost:1"}, base...),
		"local no endpoint":  {"m1", "--provider", "local", "--purpose", "p", "--task", "t"},
		"bad auth":           append([]string{"m1", "--auth", "token"}, base...),
		"unknown provider":   {"m1", "--provider", "nope", "--purpose", "p", "--task", "t"},
		"negative budget":    append([]string{"m1", "--budget", "-1"}, base...),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			a, _, errb := newApp(t)
			dir := t.TempDir()
			if code := a.Run(append([]string{"new", "moon", "--dir", dir}, args...)); code == 0 {
				t.Fatalf("exit 0: %s", errb)
			}
			if entries, _ := os.ReadDir(dir); len(entries) > 0 {
				t.Fatalf("wrote %v", entries)
			}
		})
	}
	a, _, _ := newApp(t)
	if code := a.Run([]string{"new", "pack", "x"}); code != 2 {
		t.Fatalf("new pack: exit %d", code)
	}
}

func TestNewMoonForceAndLocal(t *testing.T) {
	dir := t.TempDir()
	args := []string{"new", "moon", "m1", "--dir", dir, "--provider", "claude", "--auth", "api_key", "--purpose", "p", "--task", "t", "--channel", "#frontend"}
	a, _, _ := newApp(t)
	if code := a.Run(args); code != 0 {
		t.Fatal("first write failed")
	}
	a, _, errb := newApp(t)
	if code := a.Run(args); code != 1 || !strings.Contains(errb.String(), "--force") {
		t.Fatalf("second write: %d %s", code, errb)
	}
	a, _, errb = newApp(t)
	if code := a.Run(append(args, "--force")); code != 0 {
		t.Fatal(errb)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "m1", "moon.yaml"))
	if !strings.Contains(string(b), "auth: api_key") || !strings.Contains(string(b), "- '#frontend'") {
		t.Fatalf("moon:\n%s", b)
	}
	a, out, errb := newApp(t)
	if code := a.Run([]string{"new", "moon", "l1", "--dir", dir, "--provider", "local", "--endpoint", "http://localhost:11434",
		"--model", "llama3", "--purpose", "p", "--task", "t"}); code != 0 {
		t.Fatal(errb)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "l1", "moon.yaml"))
	if !strings.Contains(string(b), "endpoint: http://localhost:11434") || strings.Contains(string(b), "auth:") || strings.Contains(out.String(), "moons login") {
		t.Fatalf("local moon:\n%s\nout: %s", b, out)
	}
}

func TestNewMoonDefaultDirIsProject(t *testing.T) {
	a, _, errb := newApp(t)
	if code := a.Run(append([]string{"new", "moon"}, goldenNewMoon...)); code != 0 {
		t.Fatal(errb)
	}
	if _, err := os.Stat(filepath.Join(a.Env.WorkDir, ".moons", "moons", "hello", "moon.yaml")); err != nil {
		t.Fatal(err)
	}
}

// The second shared case with atlana-moons: --role goes after model, as
// `moons new` writes it (testdata/new-moon/hello-worker.yaml in both repos).
func TestNewMoonRoleGolden(t *testing.T) {
	a, _, errb := newApp(t)
	dir := t.TempDir()
	args := append([]string{"new", "moon", "--dir", dir}, goldenNewMoon...)
	args = append(args, "--role", "worker")
	args[4] = "hello-worker"
	if code := a.Run(args); code != 0 {
		t.Fatalf("exit %d: %s", code, errb)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "hello-worker", "moon.yaml"))
	want, _ := os.ReadFile(filepath.Join("testdata", "new-moon", "hello-worker.yaml"))
	if string(got) != string(want) {
		t.Fatalf("differs from the golden file:\n%s\nwant:\n%s", got, want)
	}
	if _, issues := moon.Check(filepath.Join(dir, "hello-worker")); len(issues) > 0 {
		t.Fatalf("Check: %v", issues)
	}
	a, _, errb = newApp(t)
	if code := a.Run([]string{"new", "moon", "--dir", dir, "m2", "--provider", "claude", "--purpose", "p", "--task", "t", "--role", "boss"}); code == 0 || !strings.Contains(errb.String(), "invalid_role") {
		t.Fatalf("bad role: %d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "m2")); err == nil {
		t.Fatal("a bad role wrote a moon")
	}
}
