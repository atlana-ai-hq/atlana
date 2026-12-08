package manifest

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"gopkg.in/yaml.v3"
)

// Command is a canonical slash command (commands/<name>.md). The body uses
// $ARGUMENTS for the text typed after the command.
type Command struct {
	Name         string `yaml:"-"`
	Description  string `yaml:"description"`
	ArgumentHint string `yaml:"argument-hint"`
	Body         string `yaml:"-"`
}

// Positional matches $1…$9, which only some agents understand.
var Positional = regexp.MustCompile(`\$[1-9]`)

// CommandFile is the path of commands/<name>.md.
func (p *Pack) CommandFile(name string) string {
	return filepath.Join(p.Dir, "commands", name+".md")
}

// Command reads commands/<name>.md.
func (p *Pack) Command(name string) (Command, error) {
	return ParseCommand(p.CommandFile(name), name)
}

// ParseCommand reads a command file; the name comes from the file.
func ParseCommand(path, name string) (Command, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Command{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte("\ufeff"))
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	fm, err := Frontmatter(raw)
	if err != nil {
		return Command{}, i18n.Errorf("the command needs frontmatter with a description: %w", err)
	}
	c := Command{Name: name}
	dec := yaml.NewDecoder(bytes.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return Command{}, i18n.Errorf("invalid frontmatter: %w", err)
	}
	c.Body = strings.TrimLeft(string(raw[4+len(fm)+4:]), "\n")
	return c, nil
}

func checkCommand(p *Pack, name string, rep *Report) {
	file := p.CommandFile(name)
	if !isFile(file) {
		rep.errorf(filepath.Join(p.Dir, FileName), "commands: %q is declared, but commands/%s.md doesn't exist", name, name)
		return
	}
	c, err := ParseCommand(file, name)
	if err != nil {
		rep.errorf(file, "%v", err)
		return
	}
	if strings.TrimSpace(c.Description) == "" {
		rep.errorf(file, "description is required")
	}
	if strings.TrimSpace(c.Body) == "" {
		rep.errorf(file, "the body (the command's prompt) is empty")
	}
	if Positional.MatchString(c.Body) {
		rep.warnf(file, "$1…$9 only work in Claude Code and OpenCode; prefer $ARGUMENTS")
	}
}
