package ui

import (
	"errors"
	"io"
	"strings"

	"github.com/jhelfh/alias-manager/internal/term"
)

type Screen interface {
	io.Writer
	Size() (int, int)
	SetCursor(bool)
	ReadKey() (term.Key, error)
}

func Run(s Screen, m *Model) error {
	for !m.Quit() {
		cols, rows := s.Size()
		f := m.Render(cols, rows)
		var b strings.Builder
		b.WriteString(term.CursorHide + term.MoveTo(1, 1))
		for i, l := range f.Lines {
			if i >= rows {
				break
			}
			b.WriteString(l + "\x1b[K")
			if i < len(f.Lines)-1 && i < rows-1 {
				b.WriteString("\r\n")
			}
		}
		b.WriteString("\x1b[J")
		visible := f.CursorRow > 0 && f.CursorRow <= rows
		if visible {
			b.WriteString(term.MoveTo(f.CursorRow, f.CursorCol))
		}
		io.WriteString(s, b.String())
		s.SetCursor(visible)
		k, err := s.ReadKey()
		if errors.Is(err, term.ErrResized) {
			continue
		}
		if err != nil {
			return err
		}
		m.Handle(k)
	}
	return nil
}
