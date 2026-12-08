package adapter

import (
	"strings"
	"testing"

	"github.com/atlana-ai-hq/atlana-station/internal/manifest"
)

func sub(tools []string, model string) manifest.Subagent {
	return manifest.Subagent{Name: "planner", Description: "Plans: in steps.", Tools: tools, Model: model, Body: "You plan.\n"}
}

func TestClaudeSubagent(t *testing.T) {
	file, b, notes, err := claude{}.Subagent(sub([]string{"read", "search", "shell:readonly"}, "fast"))
	if err != nil || file != "planner.md" {
		t.Fatal(file, err)
	}
	got := string(b)
	for _, want := range []string{"name: planner\n", "description: 'Plans: in steps.'\n", "tools: Read, Grep, Glob\n", "model: haiku\n", "---\n\nYou plan.\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "shell:readonly") {
		t.Errorf("notas: %v", notes)
	}
	if _, b, _, _ := (claude{}).Subagent(sub(nil, "inherit")); strings.Contains(string(b), "tools:") {
		t.Error("no tools = inherits all, without the key")
	}
	if _, _, _, err := (claude{}).Subagent(sub([]string{"mcp"}, "inherit")); err == nil {
		t.Error("a list that vanishes entirely must not become 'every tool'")
	}
}

func TestHookEventsAndTools(t *testing.T) {
	for _, c := range []struct {
		ad          HooksAdapter
		event, want string
	}{
		{claude{}, "pre_tool", "PreToolUse"}, {claude{}, "prompt_submit", "UserPromptSubmit"},
	} {
		if got, ok := c.ad.HookEvent(c.event); !ok || got != c.want {
			t.Errorf("%T %s = %s", c.ad, c.event, got)
		}
	}
	if (claude{}).ToolCategory("MultiEdit") != "edit" || (claude{}).ToolCategory("mcp__x__y") != "mcp" || (antigravity{}).ToolCategory("run_command") != "shell" {
		t.Error("categorias")
	}
	if _, ok := Adapter(cursor{}).(HooksAdapter); ok {
		t.Error("cursor doesn't wire hooks yet")
	}
	tool := (claude{}).HookEntry("PreToolUse", "cmd")
	stop := (claude{}).HookEntry("Stop", "cmd")
	if tool["matcher"] != "*" || stop["matcher"] != nil {
		t.Errorf("matcher: %v %v", tool, stop)
	}
}

func TestDispatchCommandQuoting(t *testing.T) {
	got := DispatchCommand("/opt/my bin/atlana", "claude", "pre_tool", "/h/it's/hooks/claude")
	want := `'/opt/my bin/atlana' hook dispatch --agent claude --event pre_tool --dir '/h/it'\''s/hooks/claude'`
	if got != want {
		t.Fatalf("\n%s\n%s", got, want)
	}
}
