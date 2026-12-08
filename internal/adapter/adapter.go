// Package adapter translates the Atlana format into each agent's paths and formats.
//
// Adding a new agent = creating a file with an Adapter and registering it in All().
package adapter

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// Scope defines where to install: for the user (~) or in the current project.
type Scope string

const (
	ScopeUser    Scope = "user"
	ScopeProject Scope = "project"
)

// ParseScope converts text into a Scope.
func ParseScope(s string) (Scope, error) {
	switch Scope(s) {
	case ScopeUser, ScopeProject:
		return Scope(s), nil
	}
	return "", i18n.Errorf("invalid scope %q (use user or project)", s)
}

// Env isolates everything that comes from the system, so adapters are testable with a fake HOME.
type Env struct {
	Home     string
	WorkDir  string
	LookPath func(string) (string, error)
	Getenv   func(string) string
	// Exe is the absolute path of the atlana binary, used by installed hooks.
	Exe string
}

// SystemEnv builds the Env from the current process.
func SystemEnv() (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	wd, err := os.Getwd()
	if err != nil {
		return Env{}, err
	}
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
	}
	return Env{Home: home, WorkDir: wd, LookPath: exec.LookPath, Getenv: os.Getenv, Exe: exe}, nil
}

// Detection is the result of Detect: whether the agent looks installed, and why.
type Detection struct {
	Installed bool
	Evidence  []string
}

// Adapter is each agent's contract.
type Adapter interface {
	// ID is the identifier used in --agent (e.g. "cursor").
	ID() string
	// Name is the human-readable name.
	Name() string
	// Detect checks binaries and config directories, without side effects.
	Detect(env Env) Detection
	// Supports says whether this adapter can install the module yet.
	Supports(m manifest.Module) bool
	// SkillsRoot returns the directory where skills go for the scope.
	SkillsRoot(scope Scope, env Env) (string, error)
}

// All returns every known adapter, sorted by ID.
func All() []Adapter {
	list := []Adapter{antigravity{}, cursor{}, claude{}, codex{}, crush{}, grok{}, opencode{}}
	sort.Slice(list, func(i, j int) bool { return list[i].ID() < list[j].ID() })
	return list
}

// Get finds an adapter by ID.
func Get(id string) (Adapter, error) {
	ids := make([]string, 0, 8)
	for _, a := range All() {
		if a.ID() == id {
			return a, nil
		}
		ids = append(ids, a.ID())
	}
	return nil, i18n.Errorf("unknown agent %q (known: %s)", id, strings.Join(ids, ", "))
}

// detectBy looks for binaries on the PATH and for config paths (folders or files).
func detectBy(env Env, bins []string, dirs []string) Detection {
	var d Detection
	if env.LookPath != nil {
		for _, b := range bins {
			if p, err := env.LookPath(b); err == nil {
				d.Evidence = append(d.Evidence, "binary "+p)
			}
		}
	}
	for _, dir := range dirs {
		if st, err := os.Stat(dir); err == nil {
			kind := "directory "
			if !st.IsDir() {
				kind = "file "
			}
			d.Evidence = append(d.Evidence, kind+dir)
		}
	}
	d.Installed = len(d.Evidence) > 0
	return d
}

// scopedDir resolves <home>/<sub> or <workdir>/<sub>.
func scopedDir(scope Scope, env Env, sub ...string) (string, error) {
	var base string
	switch scope {
	case ScopeUser:
		base = env.Home
	case ScopeProject:
		base = env.WorkDir
	default:
		return "", i18n.Errorf("invalid scope %q", scope)
	}
	if base == "" {
		return "", i18n.Errorf("empty base directory for the %s scope", scope)
	}
	return filepath.Join(append([]string{base}, sub...)...), nil
}
