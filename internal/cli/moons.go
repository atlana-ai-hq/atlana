package cli

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/atlana-ai-hq/atlana-station/internal/i18n"
)

// moonsSite is where moons is installed from.
const moonsSite = "https://atlana-website.vercel.app/moons"

// moons hands off to the installed moons binary (US-3): atlana creates,
// checks and shares moons; moons runs them. The arguments pass unchanged.
//
// Only PATH is searched. exec.LookPath refuses a moons found through a
// relative PATH entry such as "." (exec.ErrDot), and that refusal is kept,
// so a cloned repo can't put its own moons in front of the real one. No
// variable or flag chooses another binary.
func (a *App) moons(args []string) int {
	path, err := exec.LookPath("moons")
	if err != nil {
		if errors.Is(err, exec.ErrDot) {
			fmt.Fprintln(a.Stderr, i18n.T("station: refusing to run a moons from the current folder; install moons on your PATH"))
		}
		fmt.Fprintln(a.Stderr, i18n.T("moons isn't installed. It runs your moons; station only creates and checks them."))
		fmt.Fprintln(a.Stderr, i18n.Sprintf("Install it: %s", moonsSite))
		return 127
	}
	return a.handOff(path, args)
}
