package ui

import "github.com/jhelfh/alias-manager/internal/term"

type field struct {
	label    string
	value    []rune
	pos      int
	readOnly bool
}

func newField(label, value string, readOnly bool) *field {
	r := []rune(value)
	return &field{label: label, value: r, pos: len(r), readOnly: readOnly}
}

func (f *field) String() string {
	return string(f.value)
}

func (f *field) handle(k term.Key) bool {
	if f.readOnly {
		return false
	}
	switch k.Type {
	case term.KeyRune:
		f.value = append(f.value[:f.pos], append([]rune{k.Rune}, f.value[f.pos:]...)...)
		f.pos++
	case term.KeyBackspace:
		if f.pos > 0 {
			f.value = append(f.value[:f.pos-1], f.value[f.pos:]...)
			f.pos--
		}
	case term.KeyDelete:
		if f.pos < len(f.value) {
			f.value = append(f.value[:f.pos], f.value[f.pos+1:]...)
		}
	case term.KeyLeft:
		if f.pos > 0 {
			f.pos--
		}
	case term.KeyRight:
		if f.pos < len(f.value) {
			f.pos++
		}
	case term.KeyHome:
		f.pos = 0
	case term.KeyEnd:
		f.pos = len(f.value)
	case term.KeyCtrlU:
		f.value = f.value[f.pos:]
		f.pos = 0
	default:
		return false
	}
	return true
}

func (f *field) window(width int) (string, int) {
	if width < 1 {
		width = 1
	}
	start := 0
	if f.pos >= width {
		start = f.pos - width + 1
	}
	end := start + width
	if end > len(f.value) {
		end = len(f.value)
	}
	return string(f.value[start:end]), f.pos - start
}
