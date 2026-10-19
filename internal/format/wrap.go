package format

import (
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
)

// chunk is the smallest unit of text that must stay on one line, together with
// the run of whitespace that followed it. That whitespace is dropped when the
// chunk ends up at the end of a line.
type chunk struct {
	text   string
	spaces string
}

// breaksAfter reports whether a line may be broken directly after r, keeping r
// on the current line. Identifier separators count as break opportunities so
// that long keys and values such as "some-long-resource-name" or
// "boot_disk_size_in_gb" wrap at readable places instead of mid-word.
func breaksAfter(r rune) bool {
	return r == '-' || r == '_'
}

// splitChunks splits a single newline-free line into wrappable chunks.
func splitChunks(line string) []chunk {
	var (
		chunks []chunk
		cur    strings.Builder
	)

	flush := func(spaces string) {
		if cur.Len() == 0 && spaces == "" {
			return
		}
		chunks = append(chunks, chunk{text: cur.String(), spaces: spaces})
		cur.Reset()
	}

	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		if unicode.IsSpace(runes[i]) {
			var spaces strings.Builder
			for ; i < len(runes) && unicode.IsSpace(runes[i]); i++ {
				spaces.WriteRune(runes[i])
			}
			i--
			flush(spaces.String())
			continue
		}

		cur.WriteRune(runes[i])
		if breaksAfter(runes[i]) {
			flush("")
		}
	}
	flush("")

	return chunks
}

// cutWidth splits s after the longest prefix that fits into max display columns.
func cutWidth(s string, max int) (head, rest string) {
	width := 0
	for i, r := range s {
		w := runewidth.RuneWidth(r)
		if width+w > max {
			return s[:i], s[i:]
		}
		width += w
	}
	return s, ""
}

// wrapLine wraps a newline-free line to max display columns. Chunks that do not
// fit on a line of their own are broken hard.
func wrapLine(line string, max int) []string {
	if runewidth.StringWidth(line) <= max {
		return []string{line}
	}

	var (
		lines []string
		cur   strings.Builder
		width int
	)

	flush := func() {
		lines = append(lines, strings.TrimRight(cur.String(), " \t"))
		cur.Reset()
		width = 0
	}

	for _, c := range splitChunks(line) {
		if width > 0 && width+runewidth.StringWidth(c.text) > max {
			flush()
		}

		text := c.text
		for runewidth.StringWidth(text) > max {
			var head string
			head, text = cutWidth(text, max)
			cur.WriteString(head)
			flush()
		}

		cur.WriteString(text)
		cur.WriteString(c.spaces)
		width += runewidth.StringWidth(text) + runewidth.StringWidth(c.spaces)
	}

	if cur.Len() > 0 {
		flush()
	}

	return lines
}

// wrapCell wraps a table cell to max display columns, preserving line breaks
// that are already present. A max of zero or less leaves the cell untouched.
func wrapCell(s string, max int) string {
	if max <= 0 {
		return s
	}

	var lines []string
	for _, line := range strings.Split(s, "\n") {
		lines = append(lines, wrapLine(line, max)...)
	}
	return strings.Join(lines, "\n")
}
