package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/atlana-ai-hq/atlana-station/internal/adapter"
	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

var helloPack, _ = filepath.Abs(filepath.Join("..", "..", "packs", "hello"))

func newApp(t *testing.T, bins ...string) (*App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	have := map[string]bool{}
	for _, b := range bins {
		have[b] = true
	}
	var out, errb bytes.Buffer
	return &App{
		Stdout: &out, Stderr: &errb, Stdin: strings.NewReader(""),
		Env: adapter.Env{
			Home: t.TempDir(), WorkDir: t.TempDir(),
			LookPath: func(b string) (string, error) {
				if have[b] {
					return "/usr/bin/" + b, nil
				}
				return "", errors.New("x")
			},
			Getenv: func(string) string { return "" },
		},
		Now: func() time.Time { return time.Unix(0, 0) },
	}, &out, &errb
}

func TestVersion(t *testing.T) {
	app, out, _ := newApp(t)
	if code := app.Run([]string{"version"}); code != 0 || !strings.Contains(out.String(), "atlana/v1") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestUnknownCommand(t *testing.T) {
	app, _, _ := newApp(t)
	if code := app.Run([]string{"nope"}); code != 2 {
		t.Fatalf("code=%d", code)
	}
}

func TestDoctor(t *testing.T) {
	app, out, _ := newApp(t, "cursor-agent")
	if code := app.Run([]string{"doctor"}); code != 0 {
		t.Fatal(code)
	}
	for _, want := range []string{"Cursor", "Claude Code", "Codex CLI", "Antigravity", "Grok Bot", "no (export only)", "/usr/bin/cursor-agent"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("doctor without %q:\n%s", want, out)
		}
	}
}

func TestValidateRepoPacks(t *testing.T) {
	app, out, errb := newApp(t)
	if code := app.Run([]string{"validate", filepath.Dir(helloPack)}); code != 0 {
		t.Fatalf("code=%d\n%s%s", code, out, errb)
	}
}

func TestValidateInvalid(t *testing.T) {
	app, out, _ := newApp(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "atlana.yaml"), []byte("apiVersion: atlana/v1\nkind: Pack\nname: X\n"), 0o644)
	if code := app.Run([]string{"validate", dir}); code != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestInstallDryRunThenApplyThenUninstall(t *testing.T) {
	app, out, errb := newApp(t)
	skill := filepath.Join(app.Env.Home, ".cursor", "skills", "conventional-commit-message", "SKILL.md")

	// flags after the positional argument, as in the README.
	code := app.Run([]string{"install", helloPack, "--only", "skills", "--agent", "cursor,claude", "--dry-run"})
	if code != 0 || !strings.Contains(out.String(), "--dry-run: nothing was changed") {
		t.Fatalf("dry-run code=%d\n%s%s", code, out, errb)
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote to disk")
	}

	// No terminal and no --yes: refuse.
	if code := app.Run([]string{"install", helloPack, "--agent", "cursor"}); code != 2 {
		t.Fatalf("without --yes it should fail with 2, got %d", code)
	}

	out.Reset()
	if code := app.Run([]string{"install", "--agent", "cursor,claude", "--yes", helloPack}); code != 0 {
		t.Fatalf("install code=%d\n%s%s", code, out, errb)
	}
	if _, err := os.Stat(skill); err != nil {
		t.Fatal("skill not installed")
	}

	out.Reset()
	app.Run([]string{"status"})
	if !strings.Contains(out.String(), "hello") || strings.Count(out.String(), " ok") != 2 {
		t.Fatalf("status inesperado:\n%s", out)
	}

	if code := app.Run([]string{"uninstall", "hello", "--yes"}); code != 0 {
		t.Fatalf("uninstall code=%d %s", code, errb)
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatal("uninstall didn't remove it")
	}
}

func TestInstallGrokPrintsExportDir(t *testing.T) {
	app, out, errb := newApp(t)
	root := filepath.Join(app.Env.Home, ".config", "atlana", "exports", "grok", "skills")
	if code := app.Run([]string{"install", helloPack, "--agent", "grok", "--yes"}); code != 0 {
		t.Fatalf("code=%d\n%s%s", code, out, errb)
	}
	if _, err := os.Stat(filepath.Join(root, "conventional-commit-message", "SKILL.md")); err != nil {
		t.Fatal("skill not exported")
	}
	if !strings.Contains(out.String(), "skills exported to "+root) {
		t.Fatalf("missing the export message:\n%s", out)
	}
}

func TestInteractiveConfirm(t *testing.T) {
	app, out, _ := newApp(t)
	app.Interactive = true
	app.Stdin = strings.NewReader("n\n")
	app.Run([]string{"install", helloPack, "--agent", "cursor"})
	if !strings.Contains(out.String(), "Cancelled") {
		t.Fatalf("want a cancellation:\n%s", out)
	}
	app.Stdin = strings.NewReader("s\n")
	if code := app.Run([]string{"install", helloPack, "--agent", "cursor"}); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(filepath.Join(app.Env.Home, ".cursor", "skills", "conventional-commit-message", "SKILL.md")); err != nil {
		t.Fatal("confirming with 's' should install")
	}
}

func TestInstallNoAgentsDetected(t *testing.T) {
	app, _, errb := newApp(t)
	if code := app.Run([]string{"install", helloPack, "--dry-run"}); code != 1 || !strings.Contains(errb.String(), "no agent detected") {
		t.Fatalf("code=%d err=%s", code, errb)
	}
}

func TestInstallBadFlags(t *testing.T) {
	app, _, _ := newApp(t)
	for _, args := range [][]string{
		{"install"},
		{"install", helloPack, "--only", "plugins", "--agent", "cursor"},
		{"install", helloPack, "--agent", "vim"},
		{"install", helloPack, "--scope", "global", "--agent", "cursor"},
	} {
		if code := app.Run(args); code != 2 {
			t.Errorf("%v: code=%d, esperado 2", args, code)
		}
	}
}

func TestScanCommand(t *testing.T) {
	app, out, errb := newApp(t)
	root := app.Env.WorkDir
	os.WriteFile(filepath.Join(root, "README.md"), []byte("made at AcmeCorp\n"), 0o644)
	if code := app.Run([]string{"scan"}); code != 0 || !strings.Contains(out.String(), "no private names configured") {
		t.Fatalf("no list: %d %s %s", code, out, errb)
	}
	cfg := filepath.Join(app.Env.Home, ".config", "atlana")
	os.MkdirAll(cfg, 0o755)
	os.WriteFile(filepath.Join(cfg, "private-names.txt"), []byte("AcmeCorp\n"), 0o644)
	out.Reset()
	if code := app.Run([]string{"scan", "."}); code != 1 || !strings.Contains(out.String(), "README.md:1: private name #1 from the list") || strings.Contains(out.String(), "AcmeCorp") {
		t.Fatalf("the default report must not expose the name: %d\n%s", code, out)
	}
	out.Reset()
	app.Run([]string{"scan", "--show"})
	if !strings.Contains(out.String(), `"AcmeCorp"`) {
		t.Fatalf("--show:\n%s", out)
	}
}

func TestRepoHasNothingPrivate(t *testing.T) {
	app, out, errb := newApp(t)
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	if code := app.Run([]string{"scan", repo}); code != 0 {
		t.Fatalf("o repo tem pack privado: %d\n%s%s", code, out, errb)
	}
}

func TestBuildCommand(t *testing.T) {
	app, out, errb := newApp(t)
	if code := app.Run([]string{"build", helloPack, "--target", "claude-plugin,agent-plugin"}); code != 0 {
		t.Fatalf("code=%d\n%s%s", code, out, errb)
	}
	for _, p := range []string{
		filepath.Join("dist", "claude-plugin", "hello", ".claude-plugin", "plugin.json"),
		filepath.Join("dist", "claude-plugin", "hello", "skills", "conventional-commit-message", "SKILL.md"),
		filepath.Join("dist", "agent-plugin", "hello", "plugin.json"),
	} {
		if _, err := os.Stat(filepath.Join(app.Env.WorkDir, p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if code := app.Run([]string{"build", helloPack, "--target", "vscode"}); code != 2 {
		t.Fatalf("invalid target: %d", code)
	}
	if code := app.Run([]string{"build", helloPack}); code != 2 {
		t.Fatalf("without --target: %d", code)
	}
}

func TestResolveVersion(t *testing.T) {
	for _, c := range []struct{ stamped, module, want string }{
		{"0.1.1", "v0.1.1", "0.1.1"},        // release: -ldflags wins
		{devVersion, "v0.1.1", "0.1.1"},     // go install ...@v0.1.1
		{devVersion, "(devel)", devVersion}, // go build local
		{devVersion, "", devVersion},
		{devVersion, "v0.1.2-0.20261127-abcdef123456", "0.1.2-0.20261127-abcdef123456"}, // pseudo-version
	} {
		if got := resolveVersion(c.stamped, c.module); got != c.want {
			t.Errorf("resolveVersion(%q, %q) = %q, esperado %q", c.stamped, c.module, got, c.want)
		}
	}
}

func TestPortugueseOutput(t *testing.T) {
	i18n.Set(i18n.Portuguese)
	t.Cleanup(func() { i18n.Set(i18n.English) })
	app, out, errb := newApp(t)
	code := app.Run([]string{"install", helloPack, "--agent", "cursor", "--dry-run"})
	for _, want := range []string{"Plano: instalar hello@", "(escopo user)", "  criar ", "Resumo: 1 criar", "--dry-run: nada foi alterado."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("without %q (code %d):\n%s%s", want, code, out, errb)
		}
	}
	errb.Reset()
	if app.Run([]string{"frobnicate"}) != 2 || !strings.Contains(errb.String(), "comando desconhecido") || !strings.Contains(errb.String(), "Comandos:") {
		t.Errorf("unknown command in Portuguese:\n%s", errb)
	}
}
