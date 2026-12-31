package ui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	t "github.com/jhelfh/alias-manager/internal/term"
)

const (
	maxWidth   = 64
	minWidth   = 20
	fullRows   = 26
	fullCols   = 50
	margin     = "  "
	prompt     = "alias-manager > "
	signature  = "made by reiethereal"
	maxNameCol = 18
)

var logo = []string{
	`    _    _     ___    _    ____  `,
	`   / \  | |   |_ _|  / \  / ___| `,
	`  / _ \ | |    | |  / _ \ \___ \ `,
	` / ___ \| |___ | | / ___ \ ___) |`,
	`/_/   \_\_____|___/_/   \_\____/ `,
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

type seg struct {
	color string
	text  string
}

type builder struct {
	w     int
	lines []string
	crow  int
	ccol  int
}

func (b *builder) segs(parts ...seg) {
	var out strings.Builder
	out.WriteString(margin)
	left := b.w
	for _, p := range parts {
		if left <= 0 {
			break
		}
		text := p.text
		if width(text) > left {
			text = cut(text, left)
		}
		left -= width(text)
		if p.color != "" {
			out.WriteString(p.color + text + t.Reset)
		} else {
			out.WriteString(text)
		}
	}
	b.lines = append(b.lines, strings.TrimRight(out.String(), " "))
}

func (b *builder) row(color, text string) {
	b.segs(seg{color, text})
}

func (b *builder) blank() {
	b.lines = append(b.lines, "")
}

func (b *builder) sep() {
	b.row(t.Dim, strings.Repeat("-", b.w))
}

func (b *builder) cursorAt(col int) {
	b.crow = len(b.lines)
	b.ccol = width(margin) + col + 1
}

func (b *builder) fill(height, used int) {
	for ; used < height; used++ {
		b.blank()
	}
}

func (m *Model) Render(cols, rows int) Frame {
	w := cols - 2*width(margin)
	if w > maxWidth {
		w = maxWidth
	}
	if w < minWidth {
		w = minWidth
	}
	b := &builder{w: w, crow: -1}
	m.header(b, rows >= fullRows && cols >= fullCols)
	body := rows - len(b.lines) - 5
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
	b.sep()
	switch {
	case m.message == "":
		b.blank()
	case m.isError && m.mode != modeInfo:
		b.row(t.Red, "✖ ERROR: "+m.message)
	default:
		b.row(t.Bright, m.message)
	}
	b.row(t.Green, m.keys())
	b.blank()
	m.promptRow(b)
	row := 0
	if b.crow >= 0 {
		row = b.crow + 1
	}
	return Frame{Lines: b.lines, CursorRow: row, CursorCol: b.ccol}
}

func (m *Model) header(b *builder, full bool) {
	ver := "v" + m.cfg.Version
	if full {
		b.blank()
		for _, l := range logo {
			b.row(t.Bright, l)
		}
		b.row(t.Bright, center("M A N A G E R", width(logo[0])))
		b.segs(seg{t.Green, pad(ver, b.w-width(signature))}, seg{t.Dim, signature})
		b.blank()
		return
	}
	title := "ALIAS MANAGER " + ver
	if width(title)+width(signature)+2 <= b.w {
		b.segs(seg{t.Bright, pad(title, b.w-width(signature))}, seg{t.Dim, signature})
	} else {
		b.row(t.Bright, title)
	}
	b.blank()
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
	return w + 3
}

func plural(n int) string {
	if n == 1 {
		return "1 alias"
	}
	return strconv.Itoa(n) + " aliases"
}

func (m *Model) titled(b *builder, title, right string) {
	b.segs(seg{t.Bright, pad(title, b.w-width(right))}, seg{t.Dim, right})
	b.sep()
}

func (m *Model) listBody(b *builder, height int) {
	if m.fatal != nil {
		m.titled(b, "CANNOT LOAD ALIASES", "")
		lines := wrap(describe(m.fatal), b.w)
		for _, l := range lines {
			b.row(t.Red, l)
		}
		b.blank()
		b.row(t.Green, "Fix or move the file, then start again.")
		b.fill(height, len(lines)+4)
		return
	}
	v := m.visible()
	count := plural(len(m.aliases))
	if len(m.query) > 0 {
		count = strconv.Itoa(len(v)) + "/" + count
	}
	m.titled(b, "YOUR ALIASES", count)
	rows := height - 2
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
		msg := "no aliases yet, press [a] to add one"
		if len(m.query) > 0 {
			msg = "nothing matches \"" + string(m.query) + "\""
		}
		b.row(t.Dim, msg)
		b.fill(rows, 1)
		return
	}
	nw := m.nameWidth()
	numw := len(strconv.Itoa(len(m.aliases)))
	if numw < 2 {
		numw = 2
	}
	for i := 0; i < rows; i++ {
		j := m.offset + i
		if j >= len(v) {
			b.blank()
			continue
		}
		a := v[j]
		num := strconv.Itoa(j + 1)
		num = strings.Repeat("0", numw-len(num)) + num
		name := pad(cut(a.Name, nw-2), nw)
		if j == m.selected {
			b.segs(seg{t.Bright, "> " + num + "  " + name}, seg{t.Bright, a.Command})
		} else {
			b.segs(seg{t.Dim, "  " + num + "  "}, seg{t.Bright, name}, seg{t.Green, a.Command})
		}
	}
}

func (m *Model) formBody(b *builder, height int) {
	f := m.form
	title := map[formKind]string{formAdd: "ADD ALIAS", formEdit: "EDIT ALIAS", formRename: "RENAME ALIAS"}[f.kind]
	m.titled(b, title, "")
	used := 2
	for i, fl := range f.fields {
		marker := "> "
		if fl.readOnly {
			marker = ": "
		}
		prefix := pad(fl.label, 9) + marker
		avail := b.w - width(prefix)
		text, cpos := fl.window(avail)
		switch {
		case fl.readOnly:
			b.segs(seg{t.Dim, prefix + cut(fl.String(), avail)})
		case i == f.focus:
			b.cursorAt(width(prefix) + cpos)
			b.segs(seg{t.Bright, prefix}, seg{t.Bright, text})
		default:
			b.segs(seg{t.Green, prefix}, seg{t.Green, text})
		}
		used++
	}
	for _, h := range []string{"", "name: letters, digits and _ - . @ + : , % ^", "command: any single line, stored as typed"} {
		if used >= height {
			break
		}
		b.row(t.Dim, h)
		used++
	}
	b.fill(height, used)
}

func (m *Model) confirmBody(b *builder, height int) {
	a, _ := m.current()
	m.titled(b, "DELETE ALIAS", "")
	b.segs(seg{t.Bright, a.Name}, seg{t.Dim, "  ->  "}, seg{t.Green, a.Command})
	b.blank()
	b.row(t.Bright, "Delete this alias? [y/N]")
	b.fill(height, 5)
}

func (m *Model) setupBody(b *builder, height int) {
	m.titled(b, "FIRST RUN // BASH INTEGRATION", "")
	lines := []string{
		"Enable Bash integration?",
		"",
		"> a marked block is added to ~/.bashrc",
		"> a backup of ~/.bashrc is saved first",
		"> aliases appear in open Bash sessions on the next prompt",
		"> without it aliases are stored but not loaded into Bash",
	}
	for i, l := range lines {
		c := t.Green
		if i == 0 {
			c = t.Bright
		}
		b.row(c, l)
	}
	b.fill(height, len(lines)+2)
}

func (m *Model) infoBody(b *builder, height int) {
	used := 0
	for _, l := range m.info {
		c := t.Green
		if strings.HasPrefix(l, "✖") {
			c = t.Red
		}
		for _, w := range wrap(l, b.w) {
			b.row(c, w)
			used++
		}
	}
	b.fill(height, used)
}

func (m *Model) promptRow(b *builder) {
	switch m.mode {
	case modeSearch:
		b.cursorAt(width(prompt) + 1 + len(m.query))
		b.segs(seg{t.Bright, prompt}, seg{t.Green, "/" + string(m.query)})
	case modeForm:
		b.segs(seg{t.Dim, prompt + "editing"})
	case modeInfo:
		b.segs(seg{t.Bright, prompt})
	default:
		b.cursorAt(width(prompt))
		b.segs(seg{t.Bright, prompt})
	}
}

func (m *Model) keys() string {
	switch m.mode {
	case modeForm:
		return "[tab] next  [enter] save  [esc] cancel"
	case modeConfirm:
		return "[y] delete  [any] cancel"
	case modeSetup:
		return "[y] enable  [n] skip"
	case modeInfo:
		return "[any key] continue"
	case modeSearch:
		return "type to filter  [enter] done  [esc] clear"
	}
	if m.fatal != nil {
		return "[q] quit"
	}
	return "[a] add  [e] edit  [r] rename  [d] delete  [/] search  [q] quit"
}

func wrap(s string, n int) []string {
	if n < 10 {
		n = 10
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			for width(w) > n {
				r := []rune(w)
				if line != "" {
					out = append(out, line)
					line = ""
				}
				out = append(out, string(r[:n]))
				w = string(r[n:])
			}
			switch {
			case line == "":
				line = w
			case width(line)+1+width(w) <= n:
				line += " " + w
			default:
				out = append(out, line)
				line = w
			}
		}
		out = append(out, line)
	}
	return out
}
