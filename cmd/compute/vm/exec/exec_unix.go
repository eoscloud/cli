//go:build !windows

package exec

import (
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// handleResize listens for terminal resize events (SIGWINCH) and enqueues
// a window-resize control frame with the current terminal dimensions.
func handleResize(rwc *Terminal) {
	ch := make(chan os.Signal, 10)
	signal.Notify(ch, unix.SIGWINCH)

	go func() {
		for range ch {
			width, height, err := term.GetSize(int(os.Stdin.Fd()))
			if err != nil {
				continue
			}
			_ = rwc.EnqueueResize(width, height)
		}
	}()
}
