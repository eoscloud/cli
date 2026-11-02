package format

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
	"github.com/pterm/pterm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrapCell(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		max      int
		expected []string
	}{
		{
			name:     "short text is untouched",
			in:       "vm1",
			max:      20,
			expected: []string{"vm1"},
		},
		{
			name:     "breaks on words",
			in:       "the quick brown fox jumps over the lazy dog",
			max:      15,
			expected: []string{"the quick brown", "fox jumps over", "the lazy dog"},
		},
		{
			name:     "breaks after dash",
			in:       "a-very-long-resource-name-for-a-virtual-machine",
			max:      20,
			expected: []string{"a-very-long-", "resource-name-for-a-", "virtual-machine"},
		},
		{
			name:     "breaks after underscore",
			in:       "boot_disk_size_in_gb_with_a_really_long_suffix",
			max:      20,
			expected: []string{"boot_disk_size_in_", "gb_with_a_really_", "long_suffix"},
		},
		{
			name:     "hard breaks an unbreakable token",
			in:       "550e8400e29b41d4a716446655440000",
			max:      12,
			expected: []string{"550e8400e29b", "41d4a7164466", "55440000"},
		},
		{
			name:     "keeps existing line breaks",
			in:       "line one\nline two is much longer than the limit",
			max:      14,
			expected: []string{"line one", "line two is", "much longer", "than the limit"},
		},
		{
			name:     "counts wide runes as two columns",
			in:       "日本語のテキストがとても長い場合",
			max:      10,
			expected: []string{"日本語のテ", "キストがと", "ても長い場", "合"},
		},
		{
			name:     "zero max disables wrapping",
			in:       "the quick brown fox",
			max:      0,
			expected: []string{"the quick brown fox"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(wrapCell(tt.in, tt.max), "\n")
			assert.Equal(t, tt.expected, lines)

			if tt.max > 0 {
				for _, line := range lines {
					assert.LessOrEqual(t, runewidth.StringWidth(line), tt.max, "line %q exceeds max", line)
				}
			}
		})
	}
}

func TestWrapCellDropsBreakingWhitespace(t *testing.T) {
	// The space that caused the break must not survive as trailing padding.
	for _, line := range strings.Split(wrapCell("aaa bbb ccc", 4), "\n") {
		assert.Equal(t, line, strings.TrimRight(line, " "))
	}
}

func TestPrettyFormatTableObjectRespectsWidth(t *testing.T) {
	data := map[string]any{
		"id":                   "550e8400-e29b-41d4-a716-446655440000",
		"name":                 "a-very-long-resource-name-for-a-virtual-machine-in-prod",
		"boot_disk_size_in_gb": 50,
		"description":          "the quick brown fox jumps over the lazy dog and keeps going for a while",
	}

	for _, totalWidth := range []int{80, 60, 40, 30} {
		buf := &strings.Builder{}
		require.NoError(t, prettyFormatTableObject(buf, data, totalWidth))

		for _, line := range strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n") {
			width := runewidth.StringWidth(pterm.RemoveColorFromString(line))
			assert.LessOrEqual(t, width, totalWidth, "total=%d, line %q", totalWidth, line)
		}
	}
}

func TestPrettyFormatTableObjectUnlimitedWidth(t *testing.T) {
	buf := &strings.Builder{}
	value := "a-very-long-resource-name-that-should-not-be-wrapped-at-all-here"
	require.NoError(t, prettyFormatTableObject(buf, map[string]any{"name": value}, 0))
	assert.Contains(t, buf.String(), value)
}

func TestPrettyFormatTableObjectKeepsLongSentenceOnOneLine(t *testing.T) {
	buf := &strings.Builder{}
	value := strings.TrimSpace(strings.Repeat("Highly available S3 compatible storage, ", 4))
	require.NoError(t, prettyFormatTableObject(buf, map[string]any{"description": value}, 200))
	assert.Contains(t, pterm.RemoveColorFromString(buf.String()), value)
}
