package command

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubCommand struct {
	cmd *cobra.Command
}

func (s *stubCommand) GetCommand() *cobra.Command { return s.cmd }

func newStub(use string) *stubCommand {
	return &stubCommand{cmd: &cobra.Command{Use: use}}
}

func TestCompositeCommand_Add(t *testing.T) {
	t.Run("adds commands to existing composite", func(t *testing.T) {
		c := NewCompositeCommand(newStub("first"))
		c.Add(newStub("second"), newStub("third"))

		cmds := c.GetCommands()
		require.Len(t, cmds, 3)
		assert.Equal(t, "first", cmds[0].Use)
		assert.Equal(t, "second", cmds[1].Use)
		assert.Equal(t, "third", cmds[2].Use)
	})

	t.Run("adds to empty composite", func(t *testing.T) {
		c := NewCompositeCommand()
		c.Add(newStub("cmd"))

		cmds := c.GetCommands()
		require.Len(t, cmds, 1)
		assert.Equal(t, "cmd", cmds[0].Use)
	})

	t.Run("preserves original commands", func(t *testing.T) {
		c := NewCompositeCommand(newStub("a"), newStub("b"))
		c.Add(newStub("c"))

		cmds := c.GetCommands()
		require.Len(t, cmds, 3)
		assert.Equal(t, "a", cmds[0].Use)
		assert.Equal(t, "b", cmds[1].Use)
		assert.Equal(t, "c", cmds[2].Use)
	})
}

func TestNewCompositeCommand(t *testing.T) {
	t.Run("wraps provided commands", func(t *testing.T) {
		c := NewCompositeCommand(newStub("x"), newStub("y"))

		cmds := c.GetCommands()
		require.Len(t, cmds, 2)
		assert.Equal(t, "x", cmds[0].Use)
		assert.Equal(t, "y", cmds[1].Use)
	})

	t.Run("empty composite returns no commands", func(t *testing.T) {
		c := NewCompositeCommand()
		assert.Empty(t, c.GetCommands())
	})
}
