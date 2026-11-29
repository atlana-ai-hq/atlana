package configmerge

import (
	"strings"
	"testing"
)

var srv = map[string]any{"command": "npx", "args": []any{"-y", "demo"}, "env": map[string]any{"TOKEN": "${TOKEN}"}}

func TestJSONKeepsOtherKeysAndOrder(t *testing.T) {
	raw := []byte(`{"zeta": 1, "mcpServers": {"mine": {"command": "x"}}, "alpha": {"b": [1,2]}}`)
	d, err := Parse(JSON, raw, "mcpServers")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Set("demo", srv); err != nil {
		t.Fatal(err)
	}
	got := string(d.Bytes())
	iz, im, ia := strings.Index(got, `"zeta"`), strings.Index(got, `"mcpServers"`), strings.Index(got, `"alpha"`)
	if iz < 0 || !(iz < im && im < ia) || !strings.Contains(got, `"mine"`) || !strings.Contains(got, `"demo"`) {
		t.Fatalf("order or keys lost:\n%s", got)
	}
	want, _ := d.HashOf("demo", srv)
	re, _ := Parse(JSON, d.Bytes(), "mcpServers")
	if h, ok := re.Hash("demo"); !ok || h != want {
		t.Fatal("the hash after rereading should match")
	}
	re.Delete("demo")
	if _, ok := re.Hash("demo"); ok || !strings.Contains(string(re.Bytes()), `"mine"`) {
		t.Fatal("delete should take out only our server")
	}
}

func TestJSONHashIgnoresFormatting(t *testing.T) {
	a, _ := Parse(JSON, []byte(`{"mcpServers":{"s":{"b":1,"a":"x"}}}`), "mcpServers")
	b, _ := Parse(JSON, []byte("{\n  \"mcpServers\": {\n    \"s\": { \"a\": \"x\",\n \"b\": 1 }\n  }\n}"), "mcpServers")
	ha, _ := a.Hash("s")
	hb, _ := b.Hash("s")
	if ha != hb {
		t.Fatal("reformatting shouldn't change the hash")
	}
}

func TestJSONNewAndInvalid(t *testing.T) {
	d, err := Parse(JSON, nil, "mcpServers")
	if err != nil {
		t.Fatal(err)
	}
	d.Set("demo", srv)
	if !strings.HasPrefix(string(d.Bytes()), "{\n  \"mcpServers\": {\n    \"demo\"") {
		t.Fatalf("unexpected new file:\n%s", d.Bytes())
	}
	for _, bad := range []string{`[1]`, `{"a": }`, `{} {}`, `{"mcpServers": []}`} {
		if _, err := Parse(JSON, []byte(bad), "mcpServers"); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

const codexCfg = `model = "o3"

[mcp_servers.user]
command = "user-cmd"

[mcp_servers.user.env]
A = "1"

[profiles.x]
model = "y"
`

func TestTOMLSetReplaceDelete(t *testing.T) {
	d, err := Parse(TOML, []byte(codexCfg), "mcp_servers")
	if err != nil {
		t.Fatal(err)
	}
	v := map[string]any{"command": "npx", "args": []any{"-y", "demo"}, "env_vars": []any{"TOKEN"}}
	if err := d.Set("demo", v); err != nil {
		t.Fatal(err)
	}
	got := string(d.Bytes())
	if !strings.HasPrefix(got, codexCfg) || !strings.HasSuffix(got, "\n\n[mcp_servers.demo]\nargs = [\"-y\", \"demo\"]\ncommand = \"npx\"\nenv_vars = [\"TOKEN\"]\n") {
		t.Fatalf("append inesperado:\n%s", got)
	}
	want, _ := d.HashOf("demo", v)
	if h, _ := d.Hash("demo"); h != want {
		t.Fatal("the written block's hash should match")
	}

	// the user's block includes the .env subtable and stops before [profiles.x]
	u1, _ := d.Hash("user")
	d.Set("user", map[string]any{"command": "other"})
	if strings.Contains(string(d.Bytes()), `A = "1"`) || !strings.Contains(string(d.Bytes()), "[profiles.x]") {
		t.Fatalf("replace should swap the block and the subtable:\n%s", d.Bytes())
	}
	if u2, _ := d.Hash("user"); u1 == u2 {
		t.Fatal("the hash should change")
	}

	d.Delete("demo")
	if strings.Contains(string(d.Bytes()), "demo") || !strings.HasSuffix(string(d.Bytes()), "model = \"y\"\n") {
		t.Fatalf("delete inesperado:\n%s", d.Bytes())
	}
}

func TestTOMLRefusesOtherForms(t *testing.T) {
	for _, raw := range []string{"[mcp_servers]\nx = { command = \"a\" }\n", "mcp_servers = {}\n", "mcp_servers.x.command = \"a\"\n"} {
		if _, err := Parse(TOML, []byte(raw), "mcp_servers"); err == nil {
			t.Errorf("should refuse:\n%s", raw)
		}
	}
	if _, err := Parse(TOML, []byte("[mcp_servers.ok]\ncommand = \"a\"\n"), "mcp_servers"); err != nil {
		t.Fatal(err)
	}
}

func TestTOMLQuotedNamesAndComments(t *testing.T) {
	d, _ := Parse(TOML, []byte("[mcp_servers.\"a.b\"]\n# comment\ncommand = \"x\"\n"), "mcp_servers")
	h1, ok := d.Hash("a.b")
	if !ok {
		t.Fatal("quoted name not found")
	}
	h2, _ := d.HashOf("a.b", map[string]any{"command": "x"})
	if h1 != h2 {
		t.Fatal("comments shouldn't change the hash")
	}
}

func TestArrayItems(t *testing.T) {
	ours := func(_ string, it map[string]any) bool { return it["id"] == "atlana" }
	raw := []byte(`{"theme": "x", "hooks": {"PreToolUse": [{"id": "user"}], "Stop": [{"id": "u2"}]}}`)
	d, err := ParseArrayItems(raw, "hooks", ours)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.Hash("PreToolUse"); ok {
		t.Fatal("the user's item isn't ours")
	}
	item := map[string]any{"id": "atlana", "cmd": "a"}
	d.Set("PreToolUse", item)
	d.Set("PostToolUse", item)
	want, _ := d.HashOf("PreToolUse", item)
	if h, ok := d.Hash("PreToolUse"); !ok || h != want {
		t.Fatal("our item's hash")
	}
	item["cmd"] = "b"
	d.Set("PreToolUse", item) // replaces, doesn't duplicate
	got := string(d.Bytes())
	if strings.Count(got, `"atlana"`) != 2 || !strings.Contains(got, `"user"`) || !strings.Contains(got, `"theme"`) {
		t.Fatalf("array merge:\n%s", got)
	}
	d.Delete("PreToolUse")
	d.Delete("PostToolUse")
	got = string(d.Bytes())
	if strings.Contains(got, "atlana") || strings.Contains(got, "PostToolUse") || !strings.Contains(got, `"user"`) {
		t.Fatalf("delete should take out only our item (and the empty list):\n%s", got)
	}
	if _, err := ParseArrayItems([]byte(`{"hooks": {"X": {}}}`), "hooks", ours); err == nil {
		t.Fatal("an event that isn't a list should fail")
	}
}

func TestJSONDropsEmptySectionAfterDelete(t *testing.T) {
	d, err := Parse(JSON, []byte(`{"theme":"dark","atlana":{"guard":{"a":1}}}`), "atlana")
	if err != nil {
		t.Fatal(err)
	}
	d.Delete("guard")
	if got := string(d.Bytes()); strings.Contains(got, "atlana") || !strings.Contains(got, `"theme": "dark"`) {
		t.Fatalf("an empty section should go away:\n%s", got)
	}
	// An empty section that already existed and wasn't touched stays.
	d, _ = Parse(JSON, []byte(`{"atlana":{}}`), "atlana")
	if err := d.Set("x", map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(d.Bytes()), `"atlana"`) {
		t.Fatal("a section with an item should stay")
	}
}
