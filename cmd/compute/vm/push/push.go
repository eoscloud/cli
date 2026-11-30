package push

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// pushStream streams local file content as 0x00-prefixed stdin data frames
// over a non-interactive exec session. When the source drains, Read returns
// EOF; the SDK closes the websocket, the server closes the remote process's
// stdin, and `cat` flushes the final buffered bytes and exits.
type pushStream struct {
	in   io.Reader
	out  io.Writer
	errw io.Writer
	done bool

	// exitCode receives the exit code reported by a 0x02 control frame, if any.
	exitCode chan int
}

func (s *pushStream) Read(p []byte) (int, error) {
	if s.done {
		return 0, io.EOF
	}
	if len(p) < 2 {
		return 0, io.ErrShortBuffer
	}
	n, err := s.in.Read(p[1:])
	if n > 0 {
		p[0] = 0x00
		return n + 1, nil
	}
	if err != nil {
		s.done = true
		return 0, err
	}
	return 0, nil
}

func (s *pushStream) Write(p []byte) (int, error) {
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
		return s.out.Write(p)
	}
}

type pushExecExitCode struct {
	Code int `json:"exit-code" yaml:"exit-code"`
}

// handleControl parses an incoming control frame and, if it reports the
// command's exit code, delivers it on s.exitCode.
func (s *pushStream) handleControl(payload []byte) {
	var exit pushExecExitCode
	if err := json.Unmarshal(payload, &exit); err != nil {
		return
	}
	select {
	case s.exitCode <- exit.Code:
	default:
	}
}

func (s *pushStream) Close() error { return nil }

// shellQuote wraps s in single quotes, escaping any embedded single quotes
// so the result is safe to splice into a POSIX shell command.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func getListAPICall() func() api.Lister[model.ListVM] {
	return func() api.Lister[model.ListVM] {
		return client.Instance.Compute.VM
	}
}

var CmdVirtualMachinePush = &cobra.Command{
	Use:   "push <vm-id> <local-path> <remote-path>",
	Short: "Push a file into a running VM",
	Long: `Push a local file into a running virtual machine.

The file is streamed through the non-interactive exec command's stdin
to a remote ` + "`cat`" + ` that writes it to the given path.

Example: eos compute vm push <vm-id> ./config.yaml /etc/app/config.yaml`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		vmID := args[0]
		localPath := args[1]
		remotePath := args[2]

		info, err := os.Stat(localPath)
		if err != nil {
			return fmt.Errorf("stat local file: %w", err)
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", localPath)
		}

		f, err := os.Open(localPath)
		if err != nil {
			return fmt.Errorf("open local file: %w", err)
		}
		defer func() { _ = f.Close() }()

		// Server tokenizes Command into argv without a shell, so `>` would be
		// passed to cat as a filename. Wrap in `sh -c '…'` so sh performs
		// the redirect.
		inner := fmt.Sprintf("cat > %s", shellQuote(remotePath))
		req := &model.VMExecRequest{
			Command:     "sh -c " + shellQuote(inner),
			Interactive: false,
			Environment: map[string]string{},
		}

		rwc := &pushStream{
			in:       f,
			out:      cmd.OutOrStdout(),
			errw:     cmd.ErrOrStderr(),
			exitCode: make(chan int, 1),
		}
		defer func() { _ = rwc.Close() }()

		readErrChan, writeErrChan, err := client.Instance.Compute.VM.Exec(
			cmd.Context(), &vmID, req, rwc, client.SentryHeaders(),
		)
		if err != nil {
			return err
		}
		select {
		case err := <-readErrChan:
			_ = err // the session has ended; the error is not reported
		case err := <-writeErrChan:
			_ = err // the session has ended; the error is not reported
		}
		select {
		case code := <-rwc.exitCode:
			if code != 0 {
				os.Exit(code)
			}
		default:
		}
		return nil
	},
	ValidArgsFunction: command.BuildObjectIDCompletionFunc(getListAPICall(), url.Values{}),
}
