// Command atlana is a deprecated alias for station (Atlana Station).
// Prefer: go install github.com/atlana-ai-hq/atlana-station/cmd/station@latest
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/atlana-ai-hq/atlana-station/internal/adapter"
	"github.com/atlana-ai-hq/atlana-station/internal/cli"
	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

func main() {
	i18n.Set(i18n.Detect(os.Getenv))
	fmt.Fprintln(os.Stderr, i18n.T("atlana: renamed to station; this name is deprecated and will be removed. Use: station"))
	env, err := adapter.SystemEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "station:", err)
		os.Exit(1)
	}
	app := &cli.App{
		Stdout: os.Stdout, Stderr: os.Stderr, Stdin: os.Stdin,
		Env: env, Now: time.Now, Interactive: cli.IsTerminal(os.Stdin),
	}
	os.Exit(app.Run(os.Args[1:]))
}
