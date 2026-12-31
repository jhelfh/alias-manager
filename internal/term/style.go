package term

const (
	Reset   = "\x1b[0m"
	Green   = "\x1b[32m"
	Bright  = "\x1b[1;92m"
	Dim     = "\x1b[2;32m"
	Red     = "\x1b[1;31m"
	Inverse = "\x1b[7m"

	ClearScreen   = "\x1b[H\x1b[2J"
	ClearLine     = "\x1b[2K"
	CursorShow    = "\x1b[?25h"
	CursorHide    = "\x1b[?25l"
	CursorBar     = "\x1b[6 q"
	CursorDefault = "\x1b[0 q"
	AltScreenOn   = "\x1b[?1049h"
	AltScreenOff  = "\x1b[?1049l"
)

func MoveTo(row, col int) string {
	return "\x1b[" + itoa(row) + ";" + itoa(col) + "H"
}

func itoa(n int) string {
	if n <= 0 {
		return "1"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
