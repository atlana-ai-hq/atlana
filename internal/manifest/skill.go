package manifest

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"unicode/utf8"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"

	"gopkg.in/yaml.v3"
)

// SKILL.md frontmatter rules from the Agent Skills specification
// (https://agentskills.io/specification).
const (
	maxNameLen          = 64
	maxDescriptionLen   = 1024
	maxCompatibilityLen = 500
)

var nameRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var knownSkillKeys = map[string]bool{
	"name": true, "description": true, "license": true,
	"compatibility": true, "metadata": true, "allowed-tools": true,
}

// ValidName applies the Agent Skills name rule (also used for packs).
func ValidName(s string) bool {
	return len(s) >= 1 && len(s) <= maxNameLen && nameRE.MatchString(s)
}

// Frontmatter extracts the YAML block between the "---" delimiters at the start of the file.
func Frontmatter(content []byte) ([]byte, error) {
	content = bytes.TrimPrefix(content, []byte("\ufeff"))
	content = bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(content, []byte("---\n")) {
		return nil, i18n.New("SKILL.md must start with YAML frontmatter (---)")
	}
	rest := content[4:]
	end := bytes.Index(rest, []byte("\n---"))
	if end < 0 {
		return nil, i18n.New("frontmatter without the closing delimiter (---)")
	}
	after := rest[end+4:]
	if len(after) > 0 && after[0] != '\n' {
		return nil, i18n.New("malformed closing delimiter of the frontmatter")
	}
	return rest[:end], nil
}

// ValidateSkill validates skillDir/SKILL.md. The directory name must match `name`.
func ValidateSkill(skillDir string) []Issue {
	file := filepath.Join(skillDir, "SKILL.md")
	var issues []Issue
	errf := func(format string, a ...any) {
		issues = append(issues, Issue{File: file, Message: i18n.Sprintf(format, a...)})
	}
	warnf := func(format string, a ...any) {
		issues = append(issues, Issue{File: file, Message: i18n.Sprintf(format, a...), Warning: true})
	}

	raw, err := os.ReadFile(file)
	if err != nil {
		errf("couldn't read: %v", err)
		return issues
	}
	fm, err := Frontmatter(raw)
	if err != nil {
		errf("%v", err)
		return issues
	}
	var meta map[string]any
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		errf("invalid YAML frontmatter: %v", err)
		return issues
	}

	name, ok := meta["name"].(string)
	switch {
	case !ok || name == "":
		errf("required field `name` is missing or isn't text")
	case !ValidName(name):
		errf("invalid `name` %q: use 1-%d characters a-z, 0-9 and hyphen, with no leading, trailing or double hyphen", name, maxNameLen)
	case name != filepath.Base(skillDir):
		errf("`name` %q must match the directory name %q", name, filepath.Base(skillDir))
	}

	desc, ok := meta["description"].(string)
	switch {
	case !ok || desc == "":
		errf("required field `description` is missing or empty")
	case utf8.RuneCountInString(desc) > maxDescriptionLen:
		errf("`description` has %d characters (maximum %d)", utf8.RuneCountInString(desc), maxDescriptionLen)
	}

	if v, ok := meta["compatibility"]; ok {
		s, isStr := v.(string)
		if !isStr || s == "" || utf8.RuneCountInString(s) > maxCompatibilityLen {
			errf("`compatibility` must be text of 1-%d characters", maxCompatibilityLen)
		}
	}
	if v, ok := meta["metadata"]; ok {
		m, isMap := v.(map[string]any)
		if !isMap {
			errf("`metadata` must be a map of text to text")
		} else {
			for k, mv := range m {
				if _, isStr := mv.(string); !isStr {
					errf("`metadata.%s` must be text", k)
				}
			}
		}
	}
	if v, ok := meta["allowed-tools"]; ok {
		if _, isStr := v.(string); !isStr {
			errf("`allowed-tools` must be text (space-separated list)")
		}
	}
	if v, ok := meta["license"]; ok {
		if _, isStr := v.(string); !isStr {
			errf("`license` must be text")
		}
	}
	keys := make([]string, 0, len(meta))
	for k := range meta {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !knownSkillKeys[k] {
			warnf("field %q isn't part of the Agent Skills spec; some agents will ignore it", k)
		}
	}
	return issues
}
