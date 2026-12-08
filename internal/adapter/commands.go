package adapter

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

// CommandsAdapter is implemented by adapters that install slash commands.
type CommandsAdapter interface {
	CommandsRoot(scope Scope, env Env) (string, error)
	// Command translates the canonical command: file name in CommandsRoot,
	// content and warnings.
	Command(c manifest.Command) (file string, content []byte, notes []string, err error)
}

// markdownCommand: frontmatter (description, argument-hint) + body with $ARGUMENTS.
func markdownCommand(c manifest.Command, extra map[string]any) ([]byte, error) {
	front := map[string]any{"description": c.Description}
	order := []string{"description"}
	if c.ArgumentHint != "" {
		front["argument-hint"] = c.ArgumentHint
		order = append(order, "argument-hint")
	}
	for k, v := range extra {
		front[k] = v
		order = append(order, k)
	}
	return renderAgent(front, order, c.Body)
}

// claude: .claude/commands/<name>.md.
func (claude) CommandsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".claude", "commands")
}
func (claude) Command(c manifest.Command) (string, []byte, []string, error) {
	b, err := markdownCommand(c, nil)
	return c.Name + ".md", b, nil, err
}

// opencode: commands/<name>.md in the config directory (the binary reads
// {command,commands}/**/*.md and expands $ARGUMENTS and $1…).
func (opencode) CommandsRoot(scope Scope, env Env) (string, error) {
	return opencodeDir(scope, env, ".opencode", "commands")
}
func (opencode) Command(c manifest.Command) (string, []byte, []string, error) {
	b, err := markdownCommand(manifest.Command{Name: c.Name, Description: c.Description, Body: c.Body}, nil)
	return c.Name + ".md", b, nil, err
}

// cursor: .cursor/commands/<name>.md, plain Markdown. Cursor appends the text
// typed after the command; there's no documented placeholder.
func (cursor) CommandsRoot(scope Scope, env Env) (string, error) {
	return scopedDir(scope, env, ".cursor", "commands")
}
func (cursor) Command(c manifest.Command) (string, []byte, []string, error) {
	var notes []string
	if strings.Contains(c.Body, "$ARGUMENTS") || manifest.Positional.MatchString(c.Body) {
		notes = append(notes, i18n.Sprintf("cursor: the command %s uses $ARGUMENTS/$1…, which Cursor doesn't expand; the text typed after the command is appended to the prompt", c.Name))
	}
	return c.Name + ".md", []byte(c.Body), notes, nil
}

// tomlString: a TOML basic string. JSON's escapes (\" \\ \n \t \uXXXX) are
// also valid in TOML, without escaping <, > and &.
func tomlString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(buf.String(), "\n")
}
