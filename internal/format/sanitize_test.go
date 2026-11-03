package format

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizeTerminal(t *testing.T) {
	assert.Equal(t, "plain ünïcode 日本", SanitizeTerminal("plain ünïcode 日本"))
	assert.Equal(t, "a�[31mred�[0m", SanitizeTerminal("a\x1b[31mred\x1b[0m"))
	assert.Equal(t, "����", SanitizeTerminal("\x00\r\x7f\u009b"))
	assert.Equal(t, "a�b�c", SanitizeTerminal("a\nb\tc"))
	assert.Equal(t, " ¡", SanitizeTerminal(" ¡"))
}

func TestSanitizeTerminalLines(t *testing.T) {
	assert.Equal(t, "a\nb�\nc", SanitizeTerminalLines("a\nb\x1b\nc"))
}

func TestTableSanitizesCells(t *testing.T) {
	buf := new(bytes.Buffer)
	require.NoError(t, prettyFormatTableObject(buf, map[string]any{"k\x1b[2J": "v\x1b]0;pwn\x07"}, 0))
	// pterm adds its own colour codes, so look for the injected sequences only.
	assert.NotContains(t, buf.String(), "\x1b[2J")
	assert.NotContains(t, buf.String(), "\x1b]0;")
	assert.NotContains(t, buf.String(), "\x07")
}
