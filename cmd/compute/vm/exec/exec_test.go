package exec

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestNonInteractiveStream(t *testing.T) {
	t.Run("NoStdin", func(t *testing.T) {
		s := &nonInteractiveStream{exitCodeReceived: make(chan struct{})}
		p := make([]byte, 8)
		n, err := s.Read(p)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != 1 || p[0] != 0x00 {
			t.Fatalf("expected single 0x00 frame, got n=%d p[0]=%x", n, p[0])
		}
	})

	t.Run("PipedStdin", func(t *testing.T) {
		s := &nonInteractiveStream{in: strings.NewReader("hello"), exitCodeReceived: make(chan struct{})}

		var got []byte
		buf := make([]byte, 8)
		for {
			n, err := s.Read(buf)
			if n > 0 {
				if buf[0] != 0x00 {
					t.Fatalf("expected 0x00 data prefix, got %x", buf[0])
				}
				got = append(got, buf[1:n]...)
			}
			if err != nil {
				if err != io.EOF {
					t.Fatalf("unexpected error: %v", err)
				}
				break
			}
		}
		if string(got) != "hello" {
			t.Fatalf("expected %q, got %q", "hello", string(got))
		}

		// Once drained, further reads must keep returning EOF (not resume the
		// no-stdin fallback frame).
		n, err := s.Read(buf)
		if n != 0 || err != io.EOF {
			t.Fatalf("expected (0, io.EOF) after drain, got (%d, %v)", n, err)
		}
	})

	t.Run("Write", func(t *testing.T) {
		var out, errw bytes.Buffer
		s := &nonInteractiveStream{out: &out, errw: &errw, exitCode: make(chan int, 1), exitCodeReceived: make(chan struct{})}

		if _, err := s.Write(append([]byte{0x00}, "stdout"...)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, err := s.Write(append([]byte{0x01}, "stderr"...)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.String() != "stdout" {
			t.Fatalf("expected stdout %q, got %q", "stdout", out.String())
		}
		if errw.String() != "stderr" {
			t.Fatalf("expected stderr %q, got %q", "stderr", errw.String())
		}

		if _, err := s.Write(append([]byte{0x02}, `{"exit-code":3}`...)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		select {
		case code := <-s.exitCode:
			if code != 3 {
				t.Fatalf("expected exit code 3, got %d", code)
			}
		default:
			t.Fatal("expected exit code to be delivered")
		}
		select {
		case <-s.exitCodeReceived:
		default:
			t.Fatal("expected exitCodeReceived to be closed")
		}
	})

	t.Run("PipedStdinExitCodeShortensWait", func(t *testing.T) {
		s := &nonInteractiveStream{in: strings.NewReader("hi"), exitCode: make(chan int, 1), exitCodeReceived: make(chan struct{})}

		go func() {
			time.Sleep(20 * time.Millisecond)
			s.handleControl([]byte(`{"exit-code":0}`))
		}()

		buf := make([]byte, 8)
		start := time.Now()
		for {
			_, err := s.Read(buf)
			if err != nil {
				break
			}
		}
		if elapsed := time.Since(start); elapsed >= stdinDrainGrace {
			t.Fatalf("expected Read to return well before stdinDrainGrace (%v) once exit code arrived, took %v", stdinDrainGrace, elapsed)
		}
	})
}
