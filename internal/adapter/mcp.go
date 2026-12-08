package adapter

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

// Config file formats (the same values as configmerge.Format).
const (
	FormatJSON = "json"
	FormatTOML = "toml"
)

// ConfigFile says in which config file and section an agent keeps a module (MCP, hooks).
type ConfigFile struct {
	Path    string
	Format  string // FormatJSON or FormatTOML
	Section string // ex.: "mcpServers"
}

// MCPAdapter is implemented by adapters that install MCP servers.
//
// The server is merged into the agent's config; nothing else in it changes, and
// ownership is kept in atlana.lock (ADR 0004).
type MCPAdapter interface {
	MCPConfig(scope Scope, env Env) (ConfigFile, error)
	// MCPServer translates a server in the Agent Plugins format to the agent's.
	MCPServer(def map[string]any, packDir string) (map[string]any, error)
}

var envPlaceholder = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// prepare copies the server, replaces ${PLUGIN_ROOT} with the pack's directory
// and applies ref to each ${VAR} inside env and headers.
func prepare(def map[string]any, packDir string, ref func(name string) string) map[string]any {
	var walk func(v any, inSecret bool) any
	walk = func(v any, inSecret bool) any {
		switch x := v.(type) {
		case string:
			x = strings.ReplaceAll(x, "${PLUGIN_ROOT}", packDir)
			if inSecret && ref != nil {
				x = envPlaceholder.ReplaceAllStringFunc(x, func(m string) string {
					return ref(envPlaceholder.FindStringSubmatch(m)[1])
				})
			}
			return x
		case []any:
			out := make([]any, len(x))
			for i, it := range x {
				out[i] = walk(it, inSecret)
			}
			return out
		case map[string]any:
			out := make(map[string]any, len(x))
			for k, it := range x {
				out[k] = walk(it, inSecret)
			}
			return out
		}
		return v
	}
	out := make(map[string]any, len(def))
	for k, v := range def {
		out[k] = walk(v, k == "env" || k == "headers")
	}
	return out
}

// claude: ~/.claude.json (user) or <project>/.mcp.json (project). Claude Code
// expands ${VAR}; remote servers need "type".
func (claude) MCPConfig(scope Scope, env Env) (ConfigFile, error) {
	var path string
	var err error
	if scope == ScopeUser {
		path, err = scopedDir(scope, env, ".claude.json")
	} else {
		path, err = scopedDir(scope, env, ".mcp.json")
	}
	return ConfigFile{Path: path, Format: FormatJSON, Section: "mcpServers"}, err
}
func (claude) MCPServer(def map[string]any, packDir string) (map[string]any, error) {
	s := prepare(def, packDir, nil)
	if _, ok := s["url"]; ok {
		if _, ok := s["type"]; !ok {
			s["type"] = "http"
		}
	}
	return s, nil
}

// cursor: ~/.cursor/mcp.json or <project>/.cursor/mcp.json; variables as ${env:VAR}.
func (cursor) MCPConfig(scope Scope, env Env) (ConfigFile, error) {
	path, err := scopedDir(scope, env, ".cursor", "mcp.json")
	return ConfigFile{Path: path, Format: FormatJSON, Section: "mcpServers"}, err
}
func (cursor) MCPServer(def map[string]any, packDir string) (map[string]any, error) {
	return prepare(def, packDir, func(n string) string { return "${env:" + n + "}" }), nil
}

// codex: config.toml in $CODEX_HOME (or ~/.codex) or in <project>/.codex. Codex
// doesn't expand ${VAR}: env becomes env_vars (passes the variable through from
// the environment) and headers become bearer_token_env_var / env_http_headers.
func (codex) MCPConfig(scope Scope, env Env) (ConfigFile, error) {
	var path string
	var err error
	if scope == ScopeUser && env.Getenv != nil && env.Getenv("CODEX_HOME") != "" {
		path = filepath.Join(env.Getenv("CODEX_HOME"), "config.toml")
	} else {
		path, err = scopedDir(scope, env, ".codex", "config.toml")
	}
	return ConfigFile{Path: path, Format: FormatTOML, Section: "mcp_servers"}, err
}
func (codex) MCPServer(def map[string]any, packDir string) (map[string]any, error) {
	s := prepare(def, packDir, nil)
	delete(s, "type")
	if raw, ok := s["env"].(map[string]any); ok {
		delete(s, "env")
		var vars []any
		for _, k := range sortedKeys(raw) {
			m := envRef(raw[k])
			if m != k {
				return nil, i18n.Errorf("env %s=%v: Codex only passes through the variable with the same name (use %s: ${%s})", k, raw[k], k, k)
			}
			vars = append(vars, k)
		}
		if len(vars) > 0 {
			s["env_vars"] = vars
		}
	}
	if raw, ok := s["headers"].(map[string]any); ok {
		delete(s, "headers")
		envHeaders := map[string]any{}
		for _, k := range sortedKeys(raw) {
			v, _ := raw[k].(string)
			if strings.EqualFold(k, "Authorization") && strings.HasPrefix(v, "Bearer ") {
				s["bearer_token_env_var"] = envRef(strings.TrimPrefix(v, "Bearer "))
				continue
			}
			name := envRef(v)
			if name == "" {
				return nil, i18n.Errorf("header %s: Codex only accepts ${VAR} or Bearer ${VAR}", k)
			}
			envHeaders[k] = name
		}
		if len(envHeaders) > 0 {
			s["env_http_headers"] = envHeaders
		}
	}
	return s, nil
}

// envRef returns NAME if v is exactly "${NAME}".
func envRef(v any) string {
	s, _ := v.(string)
	m := envPlaceholder.FindStringSubmatch(s)
	if m == nil || m[0] != s {
		return ""
	}
	return m[1]
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
