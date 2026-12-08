//go:build !windows

package cli

import (
	"fmt"
	"os"
	"syscall"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

// handOff replaces atlana with moons, so the terminal, signals and the exit
// code belong to moons as if it had been run directly.
func (a *App) handOff(path string, args []string) int {
	err := syscall.Exec(path, append([]string{"moons"}, args...), os.Environ())
	fmt.Fprintln(a.Stderr, i18n.Sprintf("station: can't run moons: %v", err))
	return 1
}
