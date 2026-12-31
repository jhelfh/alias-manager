package term

import "unicode/utf8"

type KeyType int

const (
	KeyRune KeyType = iota
	KeyEnter
	KeyTab
	KeyBacktab
	KeyBackspace
	KeyDelete
	KeyEscape
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyCtrlC
	KeyCtrlD
	KeyCtrlU
	KeyUnknown
)

type Key struct {
	Type KeyType
	Rune rune
}

var sequences = map[string]KeyType{
	"\x1b[A": KeyUp, "\x1b[B": KeyDown, "\x1b[C": KeyRight, "\x1b[D": KeyLeft,
	"\x1bOA": KeyUp, "\x1bOB": KeyDown, "\x1bOC": KeyRight, "\x1bOD": KeyLeft,
	"\x1b[H": KeyHome, "\x1b[F": KeyEnd, "\x1bOH": KeyHome, "\x1bOF": KeyEnd,
	"\x1b[1~": KeyHome, "\x1b[4~": KeyEnd, "\x1b[7~": KeyHome, "\x1b[8~": KeyEnd,
	"\x1b[3~": KeyDelete, "\x1b[5~": KeyPageUp, "\x1b[6~": KeyPageDown,
	"\x1b[Z": KeyBacktab,
}

func Decode(b []byte, more bool) (Key, int, bool) {
	if len(b) == 0 {
		return Key{}, 0, false
	}
	c := b[0]
	switch {
	case c == 0x1b:
		return decodeEscape(b, more)
	case c == '\r' || c == '\n':
		return Key{Type: KeyEnter}, 1, true
	case c == '\t':
		return Key{Type: KeyTab}, 1, true
	case c == 0x7f || c == 0x08:
		return Key{Type: KeyBackspace}, 1, true
	case c == 0x03:
		return Key{Type: KeyCtrlC}, 1, true
	case c == 0x04:
		return Key{Type: KeyCtrlD}, 1, true
	case c == 0x15:
		return Key{Type: KeyCtrlU}, 1, true
	case c < 0x20:
		return Key{Type: KeyUnknown}, 1, true
	}
	if !utf8.FullRune(b) {
		if more {
			return Key{}, 0, false
		}
		return Key{Type: KeyUnknown}, len(b), true
	}
	r, n := utf8.DecodeRune(b)
	if r == utf8.RuneError {
		return Key{Type: KeyUnknown}, n, true
	}
	return Key{Type: KeyRune, Rune: r}, n, true
}

func decodeEscape(b []byte, more bool) (Key, int, bool) {
	if len(b) == 1 {
		if more {
			return Key{}, 0, false
		}
		return Key{Type: KeyEscape}, 1, true
	}
	switch b[1] {
	case '[':
		for i := 2; i < len(b); i++ {
			if b[i] >= 0x40 && b[i] <= 0x7e {
				if k, ok := sequences[string(b[:i+1])]; ok {
					return Key{Type: k}, i + 1, true
				}
				return Key{Type: KeyUnknown}, i + 1, true
			}
		}
		if more {
			return Key{}, 0, false
		}
		return Key{Type: KeyUnknown}, len(b), true
	case 'O':
		if len(b) < 3 {
			if more {
				return Key{}, 0, false
			}
			return Key{Type: KeyUnknown}, len(b), true
		}
		if k, ok := sequences[string(b[:3])]; ok {
			return Key{Type: k}, 3, true
		}
		return Key{Type: KeyUnknown}, 3, true
	}
	return Key{Type: KeyEscape}, 1, true
}
