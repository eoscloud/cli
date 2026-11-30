package exec

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/object"
	"go.eoscloud.io/cli/internal/terminal"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"golang.org/x/term"
)

// The exec stream uses a simple framing protocol:
// - Outgoing data (stdin → server): payload is prefixed with 0x00
// - Outgoing control (e.g., resize): JSON payload is prefixed with 0x01
// - Incoming data (server → stdout): 0x00-prefixed payload is printed
// - Incoming error (server → stderr): 0x01-prefixed payload is printed to stderr
// - Incoming control (server → client): 0x02-prefixed JSON payload, e.g. carries
//   the exit code of the executed command once it has finished

var objectFlags = flags.NewStructFlags[model.VMExecRequest]()

type Terminal struct {
	r io.Reader
	w io.Writer

	consoleDisconnect *chan struct{}
	escape            terminal.EscapeFilter

	// pending holds leftover framed bytes for subsequent Read calls
	pending   []byte
	ctrlQueue chan []byte

	// inW is a writer that feeds the reader r. Backed by an io.Pipe to allow
	// programmatic writes into the input stream without blocking on os.Stdin.
	inW *io.PipeWriter

	// inCh receives chunks read from r (stdin pipe) so Read can select
	// between control frames and stdin without blocking on one or the other.
	inCh chan []byte
}

// stdinDrainGrace is the maximum time Read waits after piped stdin drains
// before reporting EOF. The only way to signal "no more input" to the remote
// command is to close the websocket, but the SDK closes it immediately once
// Read returns EOF, and the underlying library discards any messages that
// arrive while the close handshake is in flight. Any output the remote
// produces strictly *after* it observes EOF on its stdin (e.g. a final
// flush, or an exit code that depends on stdin closing) races that discard
// window and can be lost. Read shortens this wait as soon as the exit-code
// control frame arrives: messages on the connection are delivered in order,
// so seeing that frame means every earlier message (including final output)
// has already been received, and there's nothing left to wait for. This
// grace period is only a fallback for commands that never report an exit
// code promptly.
const stdinDrainGrace = 300 * time.Millisecond

// nonInteractiveStream implements io.ReadWriteCloser for non-interactive exec.
//   - Read: if stdin is piped, forwards data read from it as 0x00-prefixed
//     frames; once the source drains, Read waits for the exit-code control
//     frame (or stdinDrainGrace, whichever comes first) and then returns EOF,
//     which closes the websocket and signals the remote command's stdin as
//     closed. When stdin is not piped (e.g. a terminal, so there is nothing
//     to send), no data is read or sent.
//   - Write: routes 0x00-prefixed payloads to stdout, 0x01-prefixed to stderr,
//     and 0x02-prefixed control frames are inspected for the command's exit code
//   - Close: no-op
type nonInteractiveStream struct {
	out  io.Writer
	errw io.Writer

	// in is the piped stdin source, or nil if stdin is not piped.
	in   io.Reader
	done bool

	// exitCode receives the exit code reported by a 0x02 control frame, if any.
	exitCode chan int

	// exitCodeReceived is closed once a 0x02 control frame has been observed,
	// so Read can stop waiting for stdinDrainGrace as soon as it fires.
	exitCodeReceived chan struct{}
	exitOnce         sync.Once
}

func (s *nonInteractiveStream) Read(p []byte) (int, error) {
	if len(p) < 2 {
		return 0, io.ErrShortBuffer
	}
	if s.done {
		return 0, io.EOF
	}
	if s.in == nil {
		p[0] = 0x00
		return 1, nil
	}
	n, err := s.in.Read(p[1:])
	if n > 0 {
		p[0] = 0x00
		return n + 1, nil
	}
	if err != nil {
		s.done = true
		select {
		case <-s.exitCodeReceived:
		case <-time.After(stdinDrainGrace):
		}
		return 0, err
	}
	return 0, nil
}

func (s *nonInteractiveStream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	prefix := p[0]
	payload := p[1:]
	switch prefix {
	case 0x00:
		n, err := s.out.Write(payload)
		return n + 1, err
	case 0x01:
		n, err := s.errw.Write(payload)
		return n + 1, err
	case 0x02:
		s.handleControl(payload)
		return len(p), nil
	default:
		// Unknown prefix: write entire buffer to stdout
		return s.out.Write(p)
	}
}

type InstanceExecExitCode struct {
	Code int `json:"exit-code" yaml:"exit-code"`
}

// handleControl parses an incoming control frame and, if it reports the
// command's exit code, delivers it on s.exitCode and closes
// s.exitCodeReceived so Read can stop waiting on stdinDrainGrace.
func (s *nonInteractiveStream) handleControl(payload []byte) {
	var exit InstanceExecExitCode
	if err := json.Unmarshal(payload, &exit); err != nil {
		return
	}
	select {
	case s.exitCode <- exit.Code:
	default:
	}
	s.exitOnce.Do(func() { close(s.exitCodeReceived) })
}

func (s *nonInteractiveStream) Close() error { return nil }

func (t *Terminal) Read(p []byte) (n int, err error) {
	if n, ok := terminal.DrainPending(p, &t.pending); ok {
		return n, nil
	}

	// Fast-path: if a control frame is ready, send it immediately.
	select {
	case frame, ok := <-t.ctrlQueue:
		if ok && frame != nil {
			return terminal.CopyWithPending(p, frame, &t.pending), nil
		}
	default:
	}

	// Block waiting for either a control frame (resize) or stdin data.
	select {
	case frame, ok := <-t.ctrlQueue:
		if ok && frame != nil {
			return terminal.CopyWithPending(p, frame, &t.pending), nil
		}
	case buf, ok := <-t.inCh:
		if !ok || buf == nil {
			return 0, io.EOF
		}
		return t.processStdinData(p, buf)
	}

	return 0, io.EOF
}

func (t *Terminal) processStdinData(p []byte, buf []byte) (int, error) {
	out, disconnected := t.escape.Filter(buf)
	if disconnected {
		t.disconnect()
		return 0, io.EOF
	}

	framed := append([]byte{0x00}, out...)
	return terminal.CopyWithPending(p, framed, &t.pending), nil
}

func (t *Terminal) disconnect() {
	if t.consoleDisconnect != nil && *t.consoleDisconnect != nil {
		func() { defer func() { _ = recover() }(); close(*t.consoleDisconnect) }()
	}
	if t.inW != nil {
		_ = t.inW.Close()
	}
}

func (t *Terminal) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	// The first byte is the stream prefix from the server.
	prefix := p[0]
	payload := p[1:]
	switch prefix {
	case 0x00:
		// Data stream → print to stdout (writer)
		wn, werr := t.w.Write(payload)
		if werr != nil {
			return wn + 1, werr
		}
		return wn + 1, nil
	case 0x01:
		// Error stream → print to stderr
		wn, werr := os.Stderr.Write(payload)
		if werr != nil {
			return wn + 1, werr
		}
		return wn + 1, nil
	default:
		// Unknown prefix; best effort: write as-is to stdout
		wn, werr := t.w.Write(p)
		if werr != nil {
			return wn, werr
		}
		return wn, nil
	}
}

func (t *Terminal) Close() error {
	var firstErr error
	if t.inW != nil {
		if err := t.inW.Close(); err != nil && !errors.Is(err, io.ErrClosedPipe) {
			firstErr = err
		}
	}
	if t.ctrlQueue != nil {
		// Best-effort close: drain and close to unblock readers
		func() { defer func() { _ = recover() }(); close(t.ctrlQueue) }()
	}
	if t.consoleDisconnect != nil && *t.consoleDisconnect != nil {
		func() { defer func() { _ = recover() }(); close(*t.consoleDisconnect) }()
	}
	return firstErr
}

func getListAPICall() func() api.Lister[model.ListVM] {
	return func() api.Lister[model.ListVM] {
		return client.Instance.Compute.VM
	}
}

var CmdVirtualMachineExec = &cobra.Command{
	Use:   "exec <vm-id> [command]",
	Short: "Exec into VM",
	Long: `Execute a command inside a virtual machine.

If a command is provided as the second argument, it will be used for the exec request.
Example: eos compute vm exec <vm-id> "bash" or eos compute vm exec <vm-id> "ls -la"`,
	Args: cobra.MinimumNArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		requiredFlagNames, _ := objectFlags.GetFlagNames()
		cmd.MarkFlagsRequiredTogether(requiredFlagNames...)
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {

		po, err := objectFlags.FlagValuesToObject(cmd)
		if err != nil {
			return err
		}

		ctx := cmd.Context()
		vmID := args[0]
		req, err := object.BuildObject[model.VMExecRequest]("", po)
		if err != nil {
			return err
		}

		// Allow specifying the command as the second and subsequent arguments
		// e.g.: exec <vm-id> bash  OR  exec <vm-id> ls -la
		if len(args) > 1 {
			req.Command = strings.Join(args[1:], " ")
		}

		// Respect the interactive completion as provided by the user/flags.
		if req.Environment == nil {
			req.Environment = map[string]string{}
		}
		if _, exists := req.Environment["TERM"]; !exists {
			if termEnv := os.Getenv("TERM"); termEnv != "" {
				req.Environment["TERM"] = termEnv
			} else {
				req.Environment["TERM"] = "xterm-256color"
			}
		}
		if !req.Interactive {
			// Non-interactive mode: send a single command and print output.
			// No TTY raw mode, no detach instructions, no resize handling.
			rwc := &nonInteractiveStream{out: cmd.OutOrStdout(), errw: cmd.ErrOrStderr(), exitCode: make(chan int, 1), exitCodeReceived: make(chan struct{})}
			if in := cmd.InOrStdin(); in != nil {
				// Only forward stdin when it's actually piped/redirected; a
				// terminal has no data to send and reading it would block.
				if f, ok := in.(*os.File); !ok || !term.IsTerminal(int(f.Fd())) {
					rwc.in = in
				}
			}
			readErrChan, writeErrChan, err := client.Instance.Compute.VM.Exec(ctx, &vmID, req, rwc, client.SentryHeaders())
			if err != nil {
				return err
			}
			select {
			case err := <-readErrChan:
				_ = err // the session has ended; the error is not reported
				_ = rwc.Close()
			case err := <-writeErrChan:
				_ = err // the session has ended; the error is not reported
				_ = rwc.Close()
			}
			select {
			case code := <-rwc.exitCode:
				if code != 0 {
					os.Exit(code)
				}
			default:
			}
			return nil
		}

		// Interactive mode
		consoleDisconnect := make(chan struct{})
		// Create a pipe so we can feed input from multiple sources (stdin and
		// programmatic writes) into the exec reader without blocking on stdin.
		pr, pw := io.Pipe()
		rwc := &Terminal{
			r:                 pr,
			w:                 os.Stdout,
			consoleDisconnect: &consoleDisconnect,
			ctrlQueue:         make(chan []byte, 8),
			inW:               pw,
			inCh:              make(chan []byte, 4),
		}
		readErrChan, writeErrChan, err := client.Instance.Compute.VM.Exec(ctx, &vmID, req, rwc, client.SentryHeaders())
		if err != nil {
			return err
		}

		_, err = cmd.OutOrStdout().Write([]byte("To detach from the session, press: <ctrl>+a q\n\r"))
		if err != nil {
			return err
		}

		oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			panic(err)
		}
		defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }()

		// Copy user keystrokes from stdin into the input pipe in a goroutine.
		go func() {
			_, _ = io.Copy(pw, os.Stdin)
			_ = pw.Close()
		}()

		// Bridge reader r (pipe) into a channel so Read can select with ctrlQueue.
		go func() {
			buf := make([]byte, 4096)
			for {
				n, err := pr.Read(buf)
				if n > 0 {
					// copy to avoid data race on shared buffer
					chunk := make([]byte, n)
					copy(chunk, buf[:n])
					// Best-effort send; if receiver is slow, this blocks which is fine.
					rwc.inCh <- chunk
				}
				if err != nil {
					// Close channel to signal EOF to Read
					close(rwc.inCh)
					return
				}
			}
		}()

		// Send initial window size as a control frame (if available)
		if width, height, szErr := term.GetSize(int(os.Stdin.Fd())); szErr == nil {
			_ = rwc.EnqueueResize(width, height)
		}

		// Start resize handler for UNIX (noop on other platforms)
		handleResize(rwc)

		select {
		case err := <-readErrChan:
			_ = err // the session has ended; the error is not reported
			_ = rwc.Close()
		case err := <-writeErrChan:
			_ = err // the session has ended; the error is not reported
			_ = rwc.Close()
		case <-consoleDisconnect:
			_ = rwc.Close()
		}
		return nil
	},
	ValidArgsFunction: command.BuildObjectIDCompletionFunc(getListAPICall(), url.Values{}),
}

func init() {
	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	// Set a helpful default for interactive=true (even if user doesn't pass it)
	if f := objectSpecificFlagSet.Lookup("interactive"); f != nil {
		_ = f.Value.Set("true")
		f.DefValue = "true"
		// keep the completion available but defaulted to true
	}
	CmdVirtualMachineExec.Flags().AddFlagSet(objectSpecificFlagSet)
}

type InstanceExecControl struct {
	Command string            `json:"command" yaml:"command"`
	Args    map[string]string `json:"args" yaml:"args"`
}

// EnqueueResize prepares and enqueues a control frame for window resize.
// The frame format is: 0x01 + JSON({"command":"window-resize","args":{"width":w,"height":h}})
func (t *Terminal) EnqueueResize(width, height int) error {
	if t.ctrlQueue == nil {
		return errors.New("control queue not initialized")
	}
	msg := InstanceExecControl{
		Command: "window-resize",
		Args: map[string]string{
			"width":  strconv.Itoa(width),
			"height": strconv.Itoa(height),
		},
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	// Control frame: type byte 0x01 followed by the JSON message.
	frame := append([]byte{0x01}, b...)
	select {
	case t.ctrlQueue <- frame:
		return nil
	default:
		// If queue is full, drop oldest to make room
		select {
		case <-t.ctrlQueue:
		default:
		}
		t.ctrlQueue <- frame
		return nil
	}
}
