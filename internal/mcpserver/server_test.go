package mcpserver

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func serve(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := s.Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var resps []map[string]any
	dec := json.NewDecoder(&out)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		resps = append(resps, m)
	}
	return resps
}

func TestInitializeAndNotifications(t *testing.T) {
	s := &Server{Version: "1.2.3", Run: func([]string) (string, string, int) { return "", "", 0 }}
	resps := serve(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("notifications must not be answered: %v", resps)
	}
	res := resps[0]["result"].(map[string]any)
	if res["protocolVersion"] != "2024-11-05" {
		t.Errorf("older client must get its own revision, got %v", res["protocolVersion"])
	}
	if res["serverInfo"].(map[string]any)["version"] != "1.2.3" {
		t.Errorf("serverInfo = %v", res["serverInfo"])
	}
}

func TestToolsListIsReadOnly(t *testing.T) {
	s := &Server{Run: func([]string) (string, string, int) { return "", "", 0 }}
	resps := serve(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	list := resps[0]["result"].(map[string]any)["tools"].([]any)
	if len(list) != len(tools) {
		t.Fatalf("got %d tools", len(list))
	}
	for _, it := range list {
		m := it.(map[string]any)
		if m["annotations"].(map[string]any)["readOnlyHint"] != true {
			t.Errorf("%v is not read-only", m["name"])
		}
	}
}

func TestToolArgs(t *testing.T) {
	cases := []struct {
		tool string
		in   map[string]any
		want []string
	}{
		{"doctor", nil, []string{"doctor"}},
		{"validate", map[string]any{"path": "packs"}, []string{"validate", "packs"}},
		{"plan_install", map[string]any{"pack": "packs/hello", "agent": "claude", "scope": "project"},
			[]string{"install", "packs/hello", "--dry-run", "--agent", "claude", "--scope", "project"}},
		{"plan_uninstall", map[string]any{"pack": "hello"}, []string{"uninstall", "hello", "--dry-run"}},
	}
	for _, c := range cases {
		tl, _ := findTool(c.tool)
		got, err := tl.args(c.in)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, %v", c.tool, got, err)
		}
	}
}

func TestToolArgsRejected(t *testing.T) {
	pi, _ := findTool("plan_install")
	for _, in := range []map[string]any{
		{},                                // missing pack
		{"pack": "--yes"},                 // would become a flag
		{"pack": "x", "yes": "true"},      // unknown argument
		{"pack": 3},                       // not a string
		{"pack": "x", "only": "-dry-run"}, // flag in a value
	} {
		if _, err := pi.args(in); err == nil {
			t.Errorf("accepted %v", in)
		}
	}
}

func TestCallReportsExitCode(t *testing.T) {
	var got []string
	s := &Server{Run: func(a []string) (string, string, int) { got = a; return "plan\n", "boom\n", 1 }}
	resps := serve(t, s,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"validate","arguments":{"path":"p"}}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"apply"}}`,
		`{"jsonrpc":"2.0","id":9,"method":"nope"}`,
		`not json`,
	)
	if !reflect.DeepEqual(got, []string{"validate", "p"}) {
		t.Errorf("args = %v", got)
	}
	res := resps[0]["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] != true || !strings.Contains(text, "plan") || !strings.Contains(text, "boom") || !strings.Contains(text, "exit code 1") {
		t.Errorf("result = %v", res)
	}
	for i, code := range []float64{codeInvalidParams, codeNoMethod, codeParse} {
		if e, _ := resps[i+1]["error"].(map[string]any); e == nil || e["code"] != code {
			t.Errorf("response %d = %v", i+1, resps[i+1])
		}
	}
}
