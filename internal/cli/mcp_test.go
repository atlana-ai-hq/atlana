package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPPlanInstallWritesNothing(t *testing.T) {
	app, out, _ := newApp(t, "claude")
	app.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"plan_install","arguments":{"pack":"` +
		filepath.ToSlash(helloPack) + `","agent":"claude"}}}` + "\n")
	if code := app.Run([]string{"mcp"}); code != 0 {
		t.Fatal(code)
	}
	var resp struct {
		Result struct {
			IsError bool                    `json:"isError"`
			Content []struct{ Text string } `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("%v: %q", err, out)
	}
	text := resp.Result.Content[0].Text
	if resp.Result.IsError || !strings.Contains(text, "--dry-run") {
		t.Fatalf("result = %+v", resp.Result)
	}
	entries, _ := os.ReadDir(app.Env.Home)
	if len(entries) != 0 {
		t.Errorf("plan_install wrote to HOME: %v", entries)
	}
}

func TestMCPRejectsArguments(t *testing.T) {
	app, _, _ := newApp(t)
	if code := app.Run([]string{"mcp", "x"}); code != 2 {
		t.Fatalf("code=%d", code)
	}
}
