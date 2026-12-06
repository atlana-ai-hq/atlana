package moon

import (
	"strings"
	"testing"
)

// Backup models (atlana-moons US-22) and OpenRouter (US-23).
func TestFallbackAndOpenRouterValid(t *testing.T) {
	for name, extra := range map[string]string{
		"fallback":   "fallback:\n  - model: claude-haiku\n  - provider: openrouter\n    model: deepseek/deepseek-chat:free\n  - provider: local\n    endpoint: http://localhost:11434\n    model: qwen3:8b\n",
		"openrouter": "",
	} {
		dir := t.TempDir()
		y := base + extra
		if name == "openrouter" {
			y = strings.Replace(base, "claude", "openrouter", 1) + "auth: api_key\nmodel: meta-llama/llama-3.3-70b-instruct:free\n"
		}
		write(t, dir, map[string]string{"moon.yaml": y})
		if _, issues := Check(dir); len(issues) > 0 {
			t.Errorf("%s: %v", name, issues)
		}
	}
}

func TestFallbackAndOpenRouterInvalid(t *testing.T) {
	for name, tc := range map[string]struct{ yaml, want string }{
		"unknown key":         {base + "fallback:\n  - tools: x\n", "tools"},
		"too many":            {base + "fallback:\n" + strings.Repeat("  - model: m\n", 6), "fallback"},
		"local no endpoint":   {base + "fallback:\n  - provider: local\n", "fallback.0.endpoint"},
		"endpoint not local":  {base + "fallback:\n  - provider: grok\n    endpoint: http://x:1\n", "fallback.0.endpoint"},
		"bad provider":        {base + "fallback:\n  - provider: nope\n", "provider"},
		"openrouter sub":      {strings.Replace(base, "claude", "openrouter", 1) + "auth: subscription\n", "OpenRouter needs an API key"},
		"openrouter fallback": {base + "fallback:\n  - provider: openrouter\n    auth: subscription\n", "fallback.0.auth"},
	} {
		dir := t.TempDir()
		write(t, dir, map[string]string{"moon.yaml": tc.yaml})
		_, issues := Check(dir)
		got := ""
		for _, is := range issues {
			got += is.String() + "\n"
		}
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: want %q in:\n%s", name, tc.want, got)
		}
	}
}
