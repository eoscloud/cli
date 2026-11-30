package console

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"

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

var objectFlags = flags.NewStructFlags[model.VMConsoleRequestRequest]()

type Terminal struct {
	// stdin source (local keyboard)
	r io.Reader
	// stdout sink (local screen)
	w io.Writer

	// signal to detach the console (<ctrl>+a then 'q')
	consoleDisconnect *chan struct{}
	escape            terminal.EscapeFilter

	// pending bytes to be returned on next Read (already framed)
	pending []byte
	// queue of control frames (each entry must already be 0x01-prefixed)
	ctrlQueue chan []byte
}

func (t *Terminal) Read(p []byte) (int, error) {
	if n, ok := terminal.DrainPending(p, &t.pending); ok {
		return n, nil
	}

	// Non-blocking: flush a queued control frame if any
	select {
	case ctrl := <-t.ctrlQueue:
		return terminal.CopyWithPending(p, ctrl, &t.pending), nil
	default:
	}

	// Read user input from stdin, filter escape, and prefix as data (0x00)
	if len(p) == 0 {
		return 0, nil
	}

	out, err := t.readAndFilter(p)
	if out == nil {
		return 0, err
	}

	// Frame as data: 0x00 + payload
	framed := append([]byte{0x00}, out...)
	return terminal.CopyWithPending(p, framed, &t.pending), nil
}

func (t *Terminal) readAndFilter(p []byte) ([]byte, error) {
	bufSize := max(1, len(p)-1)
	tmp := make([]byte, bufSize)
	n, err := t.r.Read(tmp)
	if n == 0 && err != nil {
		return nil, err
	}

	out, disconnected := t.escape.Filter(tmp[:n])
	if disconnected {
		if t.consoleDisconnect != nil {
			close(*t.consoleDisconnect)
			t.consoleDisconnect = nil
		}
		return nil, io.EOF
	}
	if len(out) == 0 {
		return nil, err
	}
	return out, nil
}

// Write writes in direction to stdout
func (t *Terminal) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	// Expect the first byte as a channel prefix. For console, 0x00 = data, 0x01 = control.
	switch b[0] {
	case 0x00:
		// Write the data payload to local stdout
		n, err := t.w.Write(b[1:])
		// Account for the prefix in the reported count
		return n + 1, err
	case 0x01:
		// Control messages from the remote are currently not needed; ignore payload.
		return len(b), nil
	default:
		// If no prefix given, treat entire buffer as data for robustness
		n, err := t.w.Write(b)
		return n, err
	}
}

func (t *Terminal) Close() error {
	// Best effort: nothing special to close here.
	return nil
}

func getListAPICall() func() api.Lister[model.ListVM] {
	return func() api.Lister[model.ListVM] {
		return client.Instance.Compute.VM
	}
}

var CmdVirtualMachineConsole = &cobra.Command{
	Use:   "console",
	Short: "Open VM console",
	Long:  `Opens a console to a virtual machine.`,
	Args:  cobra.ExactArgs(1),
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
		model, err := object.BuildObject[model.VMConsoleRequestRequest]("", po)
		if err != nil {
			return err
		}

		consoleDisconnect := make(chan struct{})
		rwc := &Terminal{
			r:                 os.Stdin,
			w:                 os.Stdout,
			consoleDisconnect: &consoleDisconnect,
			ctrlQueue:         make(chan []byte, 8),
		}

		readErrChan, writeErrChan, err := client.Instance.Compute.VM.Console(ctx, &vmID, model, rwc, client.SentryHeaders())
		if err != nil {
			return err
		}

		fmt.Print("To detach from the console, press: <ctrl>+a q" + "\n\r")

		oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			panic(err)
		}
		defer func() {
			_ = term.Restore(int(os.Stdin.Fd()), oldState)
		}()

		width, height, err := term.GetSize(int(os.Stdin.Fd()))
		if err != nil {
			return err
		}

		// Send the initial window size using a control message
		_ = rwc.EnqueueResize(width, height)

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

// EnqueueResize prepares and enqueues a control frame for window resize.
// The frame format is: 0x01 + JSON({"command":"window-resize","args":{"width":w,"height":h}})
func (t *Terminal) EnqueueResize(width, height int) error {
	if t.ctrlQueue == nil {
		return errors.New("control queue not initialized")
	}
	msg := map[string]any{
		"command": "window-resize",
		"args": map[string]string{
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
		// If the queue is full, drop the oldest to make room
		select {
		case <-t.ctrlQueue:
		default:
		}
		t.ctrlQueue <- frame
		return nil
	}
}

func init() {
	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	CmdVirtualMachineConsole.Flags().AddFlagSet(objectSpecificFlagSet)
}
