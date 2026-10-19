//go:build !windows

package console

import (
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func handleResize(rwc *Terminal) {
	ch := make(chan os.Signal, 10)
	signal.Notify(ch, unix.SIGWINCH)

	go func() {
		for {
			<-ch
			width, height, err := term.GetSize(int(os.Stdin.Fd()))
			if err != nil {
				continue
			}
			_ = rwc.EnqueueResize(width, height)
		}
	}()
}
