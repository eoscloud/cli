package terminal

// DrainPending copies pending bytes into p. Returns bytes copied and true if
// any bytes were served (caller should return immediately).
func DrainPending(p []byte, pending *[]byte) (int, bool) {
	if len(*pending) == 0 {
		return 0, false
	}
	n := copy(p, *pending)
	*pending = (*pending)[n:]
	return n, true
}

// CopyWithPending copies src into dst, storing any overflow in pending.
func CopyWithPending(dst []byte, src []byte, pending *[]byte) int {
	n := copy(dst, src)
	if n < len(src) {
		*pending = append(*pending, src[n:]...)
	}
	return n
}

// EscapeFilter detects a ctrl-a followed by q/Q disconnect sequence.
type EscapeFilter struct {
	FoundEscape bool
}

// Filter processes input bytes, stripping the ctrl-a escape sequence.
// Returns filtered output and true if the disconnect sequence was triggered.
func (e *EscapeFilter) Filter(input []byte) ([]byte, bool) {
	out := make([]byte, 0, len(input))
	for _, b := range input {
		if !e.FoundEscape && b == 0x01 {
			e.FoundEscape = true
			continue
		}
		if e.FoundEscape {
			e.FoundEscape = false
			if b == 'q' || b == 'Q' {
				return nil, true
			}
			out = append(out, b)
			continue
		}
		out = append(out, b)
	}
	return out, false
}
