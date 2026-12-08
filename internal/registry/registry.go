// Package registry is the Hub's local index (hub.yaml): names of Atlana projects
// and each one's github:owner/repo source. It keeps no tokens and no content:
// private repos are listed only when the user's own authentication reaches them.
package registry

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"gopkg.in/yaml.v3"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
	"github.com/atlana-ai-hq/atlana-station/internal/source"
	"github.com/atlana-ai-hq/atlana-station/spec"
)

// FileName is the registry's file name.
const FileName = "hub.yaml"

// Kind do documento.
const Kind = "HubRegistry"

// Project is a registry entry.
type Project struct {
	Name       string `yaml:"name"`
	Origin     string `yaml:"origin"`
	Visibility string `yaml:"visibility"`
	// Path is the local clone of Origin (US-4), absolute; "" when unknown.
	Path string `yaml:"path,omitempty"`
}

// Registry is the content of hub.yaml.
type Registry struct {
	APIVersion string    `yaml:"apiVersion"`
	Kind       string    `yaml:"kind"`
	Projects   []Project `yaml:"projects"`
}

// Path returns $XDG_CONFIG_HOME/atlana/hub.yaml (default ~/.config/atlana/hub.yaml).
func Path(home, xdgConfigHome string) string {
	base := xdgConfigHome
	if base == "" {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "atlana", FileName)
}

// Load reads the registry; if it doesn't exist, it returns an empty one.
func Load(path string) (*Registry, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Registry{APIVersion: spec.APIVersion, Kind: Kind}, nil
	}
	if err != nil {
		return nil, err
	}
	r := &Registry{}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(r); err != nil {
		return nil, i18n.Errorf("invalid %s: %w", path, err)
	}
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// Validate checks apiVersion, kind and each project.
func (r *Registry) Validate() error {
	if !spec.Supported(r.APIVersion) {
		return i18n.Errorf("unsupported apiVersion %q (expected %s)", r.APIVersion, spec.APIVersion)
	}
	if r.Kind != Kind {
		return i18n.Errorf("invalid kind %q (expected %s)", r.Kind, Kind)
	}
	seen := map[string]bool{}
	for i, p := range r.Projects {
		if !manifest.ValidName(p.Name) {
			return i18n.Errorf("projects[%d]: invalid name %q (lowercase letters, digits and hyphens)", i, p.Name)
		}
		if seen[p.Name] {
			return i18n.Errorf("projects[%d]: duplicate name %q", i, p.Name)
		}
		seen[p.Name] = true
		o, err := source.Parse(p.Origin)
		if err != nil {
			return fmt.Errorf("projects[%d] (%s): %w", i, p.Name, err)
		}
		if o.Path != "" || o.Ref != "" {
			return i18n.Errorf("projects[%d] (%s): a registry source is just the repo (no //path or @ref)", i, p.Name)
		}
		if p.Visibility != "public" && p.Visibility != "private" {
			return i18n.Errorf("projects[%d] (%s): visibility must be public or private", i, p.Name)
		}
		if p.Path != "" && !filepath.IsAbs(p.Path) {
			return i18n.Errorf("projects[%d] (%s): path must be absolute", i, p.Name)
		}
	}
	return nil
}

// Get finds a project by name.
func (r *Registry) Get(name string) (Project, bool) {
	for _, p := range r.Projects {
		if p.Name == name {
			return p, true
		}
	}
	return Project{}, false
}

// Add inserts or replaces a project.
func (r *Registry) Add(p Project) error {
	if p.Visibility == "" {
		p.Visibility = "public"
	}
	next := *r
	next.Projects = nil
	for _, x := range r.Projects {
		if x.Name != p.Name {
			next.Projects = append(next.Projects, x)
		}
	}
	next.Projects = append(next.Projects, p)
	sort.Slice(next.Projects, func(i, j int) bool { return next.Projects[i].Name < next.Projects[j].Name })
	if err := next.Validate(); err != nil {
		return err
	}
	*r = next
	return nil
}

// Remove takes a project out; it returns false if it wasn't there.
func (r *Registry) Remove(name string) bool {
	out := r.Projects[:0]
	found := false
	for _, p := range r.Projects {
		if p.Name == name {
			found = true
			continue
		}
		out = append(out, p)
	}
	r.Projects = out
	return found
}

// Save writes atomically.
func (r *Registry) Save(path string) error {
	if err := r.Validate(); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("# Local Atlana Hub registry. No tokens: private repos use your gh or SSH.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(r); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hub.yaml-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Resolve translates "<name>[//path][@ref]" into a source, if the name is in the registry.
func (r *Registry) Resolve(ref string) (source.Origin, bool, error) {
	name, rest := ref, ""
	for i := 0; i < len(ref); i++ {
		if ref[i] == '/' || ref[i] == '@' {
			name, rest = ref[:i], ref[i:]
			break
		}
	}
	p, ok := r.Get(name)
	if !ok {
		return source.Origin{}, false, nil
	}
	o, err := source.Parse(p.Origin + rest)
	return o, true, err
}
