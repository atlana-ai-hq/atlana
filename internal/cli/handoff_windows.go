//go:build windows

package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

// handOff runs moons with atlana's streams and returns its exit code.
// Windows has no exec, so atlana waits; Ctrl-C reaches moons through the
// shared console, and atlana ignores it meanwhile.
func (a *App) handOff(path string, args []string) int {
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(a.Stderr, i18n.Sprintf("station: can't run moons: %v", err))
		return 1
	}
	return 0
}
