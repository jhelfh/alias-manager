package ui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	t "github.com/jhelfh/alias-manager/internal/term"
)

const (
	fullWidth  = 66
	fullRows   = 30
	minWidth   = 30
	prompt     = "root@alias-manager:~$ "
	signature  = "  // made by reiethereal"
	maxNameCol = 18
)

var logo = []string{
	" █████╗ ██╗     ██╗ █████╗ ███████╗",
	"██╔══██╗██║     ██║██╔══██╗██╔════╝",
	"███████║██║     ██║███████║███████╗",
	"██╔══██║██║     ██║██╔══██║╚════██║",
	"██║  ██║███████╗██║██║  ██║███████║",
	"╚═╝  ╚═╝╚══════╝╚═╝╚═╝  ╚═╝╚══════╝",
}

type Frame struct {
	Lines     []string
	CursorRow int
	CursorCol int
}

func (f Frame) Plain() []string {
	out := make([]string, len(f.Lines))
	for i, l := range f.Lines {
		out[i] = stripANSI(l)
	}
	return out
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			i = j
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func width(s string) int {
	return utf8.RuneCountInString(s)
}

func pad(s string, n int) string {
	if w := width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}

func cut(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if width(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

func center(s string, n int) string {
	p := (n - width(s)) / 2
	if p < 0 {
		p = 0
	}
	return strings.Repeat(" ", p) + s
}

type builder struct {
	inner int
	lines []string
	crow  int
	ccol  int
}

func (b *builder) content() int {
	return b.inner - 2
}

func (b *builder) border(l, fill, r string) {
	b.lines = append(b.lines, t.Dim+l+strings.Repeat(fill, b.inner)+r+t.Reset)
}

func (b *builder) row(color, text string) {
	b.lines = append(b.lines, t.Dim+"║ "+t.Reset+color+pad(cut(text, b.content()), b.content())+t.Reset+t.Dim+" ║"+t.Reset)
}

func (b *builder) cursorAt(col int) {
	b.crow = len(b.lines)
	b.ccol = col + 3
}

func (m *Model) Render(cols, rows int) Frame {
	inner := cols - 2
	if inner > fullWidth {
		inner = fullWidth
	}
	if inner < minWidth {
		inner = minWidth
	}
	b := &builder{inner: inner, crow: -1}
	full := inner == fullWidth && rows >= fullRows
	m.header(b, full)
	body := rows - len(b.lines) - 7
	if body < 3 {
		body = 3
	}
	switch m.mode {
	case modeSetup:
		m.setupBody(b, body)
	case modeInfo:
		m.infoBody(b, body)
	case modeForm:
		m.formBody(b, body)
	case modeConfirm:
		m.confirmBody(b, body)
	default:
		m.listBody(b, body)
	}
	b.border("╟", "─", "╢")
	if m.message != "" {
		if m.isError && m.mode != modeInfo {
			b.row(t.Red, "✖ ERROR: "+m.message)
		} else {
			b.row(t.Bright, m.message)
		}
	} else {
		b.row("", "")
	}
	m.promptRow(b)
	b.border("╟", "─", "╢")
	b.row(t.Green, m.keys())
	b.border("╚", "═", "╝")
	b.lines = append(b.lines, t.Dim+signature+t.Reset)
	row := 0
	if b.crow >= 0 {
		row = b.crow + 1
	}
	return Frame{Lines: b.lines, CursorRow: row, CursorCol: b.ccol}
}

func (m *Model) header(b *builder, full bool) {
	b.border("╔", "═", "╗")
	if full {
		b.row("", "")
		for _, l := range logo {
			b.row(t.Bright, center(l, b.content()))
		}
		b.row(t.Bright, center("M  A  N  A  G  E  R", b.content()))
		right := "bash alias control  "
		b.row(t.Dim, pad("  v"+m.cfg.Version, b.content()-width(right))+right)
	} else {
		left := " ALIAS MANAGER v" + m.cfg.Version
		right := "bash alias control "
		if width(left)+width(right) > b.content() {
			right = ""
		}
		b.row(t.Bright, pad(left, b.content()-width(right))+right)
	}
	b.border("╟", "─", "╢")
}

func (m *Model) nameWidth() int {
	w := 8
	for _, a := range m.aliases {
		if n := width(a.Name); n > w {
			w = n
		}
	}
	if w > maxNameCol {
		w = maxNameCol
	}
	return w + 2
}

func (m *Model) listBody(b *builder, height int) {
	if m.fatal != nil {
		b.row(t.Red, " ✖ CANNOT LOAD ALIASES")
		for _, l := range wrap(describe(m.fatal), b.content()-2) {
			b.row(t.Red, " "+l)
		}
		b.row("", "")
		b.row(t.Green, " Fix or move the file, then start again.")
		for i := len(wrap(describe(m.fatal), b.content()-2)) + 3; i < height; i++ {
			b.row("", "")
		}
		return
	}
	v := m.visible()
	nw := m.nameWidth()
	count := strconv.Itoa(len(m.aliases)) + " aliases"
	if len(m.query) > 0 {
		count = strconv.Itoa(len(v)) + "/" + count
	}
	head := pad("   NAME", nw+3) + "COMMAND"
	b.row(t.Dim, pad(head, b.content()-width(count))+count)
	rows := height - 1
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+rows {
		m.offset = m.selected - rows + 1
	}
	if m.offset > len(v)-rows {
		m.offset = len(v) - rows
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if len(v) == 0 {
		msg := " no aliases yet, press [a] to add one"
		if len(m.query) > 0 {
			msg = " nothing matches \"" + string(m.query) + "\""
		}
		b.row(t.Dim, msg)
		rows--
	}
	for i := 0; i < rows; i++ {
		j := m.offset + i
		if j >= len(v) {
			b.row("", "")
			continue
		}
		a := v[j]
		line := pad(cut(a.Name, nw-1), nw) + cut(a.Command, b.content()-nw-3)
		if j == m.selected {
			b.row(t.Bright, " ▶ "+line)
		} else {
			b.row(t.Green, "   "+line)
		}
	}
}

func (m *Model) boxed(b *builder, title string, lines []string) {
	w := b.content() - 1
	top := "┌─ " + title + " "
	b.row(t.Bright, " "+top+strings.Repeat("─", max(0, w-width(top)-1))+"┐")
	for _, l := range lines {
		b.row(t.Green, " │"+pad(cut(l, w-3), w-2)+"│")
	}
	b.row(t.Bright, " └"+strings.Repeat("─", max(0, w-2))+"┘")
}

func (m *Model) formBody(b *builder, height int) {
	f := m.form
	title := map[formKind]string{formAdd: "ADD ALIAS", formEdit: "EDIT ALIAS", formRename: "RENAME ALIAS"}[f.kind]
	w := b.content() - 1
	b.row(t.Bright, " ┌─ "+title+" "+strings.Repeat("─", max(0, w-width(title)-5))+"┐")
	used := 2
	for i, fl := range f.fields {
		label := "  " + pad(fl.label, 9)
		marker := "▸ "
		if fl.readOnly {
			marker = "· "
		}
		prefix := " │" + label + marker
		avail := w - width(prefix)
		text, cpos := fl.window(avail)
		color := t.Green
		if i == f.focus {
			color = t.Bright
			b.cursorAt(width(prefix) + cpos)
		}
		if fl.readOnly {
			color = t.Dim
			text = cut(fl.String(), avail)
		}
		b.row(color, prefix+pad(text, avail)+"│")
		used++
	}
	b.row(t.Bright, " └"+strings.Repeat("─", max(0, w-2))+"┘")
	hints := []string{"", "  name: letters, digits and _ - . @ + : , % ^", "  command: any single line, stored as typed"}
	for _, h := range hints {
		if used >= height {
			break
		}
		b.row(t.Dim, h)
		used++
	}
	for ; used < height; used++ {
		b.row("", "")
	}
}

func (m *Model) confirmBody(b *builder, height int) {
	a, _ := m.current()
	m.boxed(b, "DELETE ALIAS", []string{"  " + a.Name + "  ──▶  " + a.Command, "", "  Delete this alias? [y/N]"})
	for used := 5; used < height; used++ {
		b.row("", "")
	}
}

func (m *Model) setupBody(b *builder, height int) {
	lines := []string{
		" FIRST RUN // BASH INTEGRATION",
		"",
		" Enable Bash integration?",
		"",
		" ▸ a marked block is added to ~/.bashrc",
		" ▸ a backup of ~/.bashrc is saved first",
		" ▸ aliases appear in open Bash sessions on the next prompt",
		" ▸ without it aliases are stored but not loaded into Bash",
	}
	for i, l := range lines {
		c := t.Green
		if i == 0 {
			c = t.Bright
		}
		b.row(c, l)
	}
	for used := len(lines); used < height; used++ {
		b.row("", "")
	}
}

func (m *Model) infoBody(b *builder, height int) {
	used := 0
	for _, l := range m.info {
		for _, w := range wrap(l, b.content()-2) {
			c := t.Green
			if strings.HasPrefix(l, "✖") {
				c = t.Red
			}
			b.row(c, " "+w)
			used++
		}
	}
	for ; used < height; used++ {
		b.row("", "")
	}
}

func (m *Model) promptRow(b *builder) {
	switch m.mode {
	case modeSearch:
		text := prompt + "/" + string(m.query)
		b.cursorAt(width(text))
		b.row(t.Green, text)
	case modeForm:
		b.row(t.Dim, prompt+"editing")
	case modeInfo:
		b.row(t.Green, prompt)
	default:
		b.cursorAt(width(prompt))
		b.row(t.Green, prompt)
	}
}

func (m *Model) keys() string {
	switch m.mode {
	case modeForm:
		return " [tab] next  [enter] save  [esc] cancel"
	case modeConfirm:
		return " [y] delete  [any] cancel"
	case modeSetup:
		return " [y] enable  [n] skip"
	case modeInfo:
		return " [any key] continue"
	case modeSearch:
		return " type to filter  [enter] done  [esc] clear"
	}
	if m.fatal != nil {
		return " [q] quit"
	}
	return " [a]dd [e]dit [r]ename [d]elete [/]search [q]uit"
}

func wrap(s string, n int) []string {
	if n < 10 {
		n = 10
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		line := ""
		for _, w := range words {
			for width(w) > n {
				r := []rune(w)
				if line != "" {
					out = append(out, line)
					line = ""
				}
				out = append(out, string(r[:n]))
				w = string(r[n:])
			}
			if line == "" {
				line = w
			} else if width(line)+1+width(w) <= n {
				line += " " + w
			} else {
				out = append(out, line)
				line = w
			}
		}
		out = append(out, line)
	}
	return out
}
