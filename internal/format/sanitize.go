package format

import "strings"

// SanitizeTerminal replaces C0 control characters (including ESC), DEL and C1
// control characters with U+FFFD, so that server-controlled text cannot inject
// terminal escape sequences.
func SanitizeTerminal(s string) string {
	if !strings.ContainsFunc(s, isControl) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if isControl(r) {
			return '�'
		}
		return r
	}, s)
}

// SanitizeTerminalLines is SanitizeTerminal for multi-line text: line feeds
// are kept, every other control character is replaced.
func SanitizeTerminalLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = SanitizeTerminal(line)
	}
	return strings.Join(lines, "\n")
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}
