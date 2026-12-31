package term

import "testing"

func TestDecode(t *testing.T) {
	cases := []struct {
		in   string
		more bool
		want Key
		n    int
		ok   bool
	}{
		{"a", true, Key{KeyRune, 'a'}, 1, true},
		{"я", true, Key{KeyRune, 'я'}, 2, true},
		{"\xd1", true, Key{}, 0, false},
		{"\xd1", false, Key{Type: KeyUnknown}, 1, true},
		{"\r", true, Key{Type: KeyEnter}, 1, true},
		{"\n", true, Key{Type: KeyEnter}, 1, true},
		{"\t", true, Key{Type: KeyTab}, 1, true},
		{"\x7f", true, Key{Type: KeyBackspace}, 1, true},
		{"\x08", true, Key{Type: KeyBackspace}, 1, true},
		{"\x03", true, Key{Type: KeyCtrlC}, 1, true},
		{"\x04", true, Key{Type: KeyCtrlD}, 1, true},
		{"\x15", true, Key{Type: KeyCtrlU}, 1, true},
		{"\x1b", true, Key{}, 0, false},
		{"\x1b", false, Key{Type: KeyEscape}, 1, true},
		{"\x1b[A", true, Key{Type: KeyUp}, 3, true},
		{"\x1bOB", true, Key{Type: KeyDown}, 3, true},
		{"\x1b[3~", true, Key{Type: KeyDelete}, 4, true},
		{"\x1b[6~x", true, Key{Type: KeyPageDown}, 4, true},
		{"\x1b[Z", true, Key{Type: KeyBacktab}, 3, true},
		{"\x1b[1;5C", true, Key{Type: KeyUnknown}, 6, true},
		{"\x1b[", true, Key{}, 0, false},
		{"\x1b[", false, Key{Type: KeyUnknown}, 2, true},
		{"\x1bx", true, Key{Type: KeyEscape}, 1, true},
	}
	for _, c := range cases {
		k, n, ok := Decode([]byte(c.in), c.more)
		if k != c.want || n != c.n || ok != c.ok {
			t.Errorf("%q more=%v: got %v %d %v", c.in, c.more, k, n, ok)
		}
	}
}

func TestMoveTo(t *testing.T) {
	if MoveTo(3, 12) != "\x1b[3;12H" || MoveTo(0, 0) != "\x1b[1;1H" {
		t.Fatal(MoveTo(3, 12))
	}
}
