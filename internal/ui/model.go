package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jhelfh/alias-manager/internal/setup"
	"github.com/jhelfh/alias-manager/internal/store"
	"github.com/jhelfh/alias-manager/internal/term"
)

type mode int

const (
	modeList mode = iota
	modeSearch
	modeForm
	modeConfirm
	modeSetup
	modeInfo
)

type formKind int

const (
	formAdd formKind = iota
	formEdit
	formRename
)

type form struct {
	kind   formKind
	target string
	fields []*field
	focus  int
}

type Config struct {
	Store    *store.Store
	Version  string
	Bashrc   string
	HookPath string
	Now      func() time.Time
}

type Model struct {
	cfg      Config
	mode     mode
	aliases  []store.Alias
	fatal    error
	selected int
	offset   int
	query    []rune
	form     *form
	message  string
	isError  bool
	info     []string
	quit     bool
}

func NewModel(cfg Config) *Model {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	m := &Model{cfg: cfg}
	m.reload("")
	if m.fatal == nil {
		if err := cfg.Store.Sync(); err != nil {
			m.fail(err)
		}
		if d, err := setup.ReadDecision(cfg.Store.Dir()); err == nil && d == setup.Undecided {
			m.mode = modeSetup
		}
	}
	return m
}

func (m *Model) Quit() bool {
	return m.quit
}

func (m *Model) reload(keep string) {
	list, err := m.cfg.Store.Load()
	if err != nil {
		m.fatal = err
		m.aliases = nil
		return
	}
	m.fatal = nil
	m.aliases = list
	if keep != "" {
		for i, a := range m.visible() {
			if a.Name == keep {
				m.selected = i
				return
			}
		}
	}
	m.clamp()
}

func (m *Model) visible() []store.Alias {
	if len(m.query) == 0 {
		return m.aliases
	}
	q := strings.ToLower(string(m.query))
	var out []store.Alias
	for _, a := range m.aliases {
		if strings.Contains(strings.ToLower(a.Name), q) || strings.Contains(strings.ToLower(a.Command), q) {
			out = append(out, a)
		}
	}
	return out
}

func (m *Model) clamp() {
	n := len(m.visible())
	if m.selected >= n {
		m.selected = n - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m *Model) current() (store.Alias, bool) {
	v := m.visible()
	if m.selected < len(v) {
		return v[m.selected], true
	}
	return store.Alias{}, false
}

func (m *Model) ok(format string, a ...any) {
	m.message, m.isError = fmt.Sprintf(format, a...), false
}

func (m *Model) fail(err error) {
	m.message, m.isError = describe(err), true
}

func describe(err error) string {
	switch {
	case errors.Is(err, store.ErrCorrupt):
		return err.Error() + " (nothing was changed)"
	default:
		return err.Error()
	}
}

func (m *Model) Handle(k term.Key) {
	if k.Type == term.KeyCtrlC || k.Type == term.KeyCtrlD {
		m.quit = true
		return
	}
	switch m.mode {
	case modeSetup:
		m.handleSetup(k)
	case modeInfo:
		m.mode = modeList
	case modeForm:
		m.handleForm(k)
	case modeConfirm:
		m.handleConfirm(k)
	case modeSearch:
		m.handleSearch(k)
	default:
		m.handleList(k)
	}
}

func (m *Model) handleList(k term.Key) {
	if m.fatal != nil {
		if k.Type == term.KeyRune && (k.Rune == 'q' || k.Rune == 'Q') || k.Type == term.KeyEscape {
			m.quit = true
		}
		return
	}
	n := len(m.visible())
	switch k.Type {
	case term.KeyUp:
		m.selected--
	case term.KeyDown:
		m.selected++
	case term.KeyPageUp:
		m.selected -= 10
	case term.KeyPageDown:
		m.selected += 10
	case term.KeyHome:
		m.selected = 0
	case term.KeyEnd:
		m.selected = n - 1
	case term.KeyEnter:
		m.openEdit()
	case term.KeyDelete:
		m.openDelete()
	case term.KeyEscape:
		m.query = nil
		m.message = ""
	case term.KeyRune:
		switch k.Rune {
		case 'k':
			m.selected--
		case 'j':
			m.selected++
		case 'a', 'A':
			m.openForm(formAdd, "", newField("name", "", false), newField("command", "", false))
		case 'e', 'E':
			m.openEdit()
		case 'r', 'R':
			if a, ok := m.current(); ok {
				m.openForm(formRename, a.Name, newField("name", a.Name, false), newField("command", a.Command, true))
			}
		case 'd', 'D':
			m.openDelete()
		case '/':
			m.mode = modeSearch
			m.query = nil
			m.selected = 0
			m.message = ""
		case 'q', 'Q':
			m.quit = true
		}
	}
	m.clamp()
}

func (m *Model) openEdit() {
	if a, ok := m.current(); ok {
		m.openForm(formEdit, a.Name, newField("name", a.Name, true), newField("command", a.Command, false))
	}
}

func (m *Model) openDelete() {
	if _, ok := m.current(); ok {
		m.mode = modeConfirm
		m.message = ""
	}
}

func (m *Model) openForm(kind formKind, target string, fields ...*field) {
	f := &form{kind: kind, target: target, fields: fields}
	for i, fl := range fields {
		if !fl.readOnly {
			f.focus = i
			break
		}
	}
	m.form = f
	m.mode = modeForm
	m.message = ""
}

func (m *Model) handleSearch(k term.Key) {
	switch k.Type {
	case term.KeyEnter:
		m.mode = modeList
	case term.KeyEscape:
		m.query = nil
		m.mode = modeList
	case term.KeyBackspace:
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
		} else {
			m.mode = modeList
		}
	case term.KeyCtrlU:
		m.query = nil
	case term.KeyRune:
		m.query = append(m.query, k.Rune)
	case term.KeyUp:
		m.selected--
	case term.KeyDown:
		m.selected++
	}
	m.clamp()
}

func (m *Model) handleForm(k term.Key) {
	f := m.form
	switch k.Type {
	case term.KeyEscape:
		m.mode = modeList
		m.form = nil
		m.message = ""
		return
	case term.KeyTab, term.KeyDown:
		m.moveFocus(1)
		return
	case term.KeyBacktab, term.KeyUp:
		m.moveFocus(-1)
		return
	case term.KeyEnter:
		m.submit()
		return
	}
	f.fields[f.focus].handle(k)
}

func (m *Model) moveFocus(d int) {
	f := m.form
	for i := 1; i <= len(f.fields); i++ {
		j := ((f.focus+d*i)%len(f.fields) + len(f.fields)) % len(f.fields)
		if !f.fields[j].readOnly {
			f.focus = j
			return
		}
	}
}

func (m *Model) submit() {
	f := m.form
	s := m.cfg.Store
	var err error
	var name string
	switch f.kind {
	case formAdd:
		name = strings.TrimSpace(f.fields[0].String())
		err = s.Add(store.Alias{Name: name, Command: f.fields[1].String()})
		if err == nil {
			m.ok("[ OK ] alias %s added", name)
		}
	case formEdit:
		name = f.target
		err = s.Edit(name, f.fields[1].String())
		if err == nil {
			m.ok("[ OK ] alias %s updated", name)
		}
	case formRename:
		name = strings.TrimSpace(f.fields[0].String())
		err = s.Rename(f.target, name)
		if err == nil {
			m.ok("[ OK ] alias %s renamed to %s", f.target, name)
		}
	}
	if err != nil {
		m.fail(err)
		if errors.Is(err, store.ErrCorrupt) {
			m.mode = modeList
			m.form = nil
			m.reload("")
		}
		return
	}
	m.mode = modeList
	m.form = nil
	m.query = nil
	m.reload(name)
}

func (m *Model) handleConfirm(k term.Key) {
	a, ok := m.current()
	m.mode = modeList
	if !ok || k.Type != term.KeyRune || (k.Rune != 'y' && k.Rune != 'Y') {
		m.message = ""
		return
	}
	if err := m.cfg.Store.Delete(a.Name); err != nil {
		m.fail(err)
	} else {
		m.ok("[ OK ] alias %s deleted", a.Name)
	}
	m.reload("")
}

func (m *Model) handleSetup(k term.Key) {
	if k.Type != term.KeyRune {
		return
	}
	switch k.Rune {
	case 'y', 'Y':
		m.enableIntegration()
	case 'n', 'N':
		if err := setup.WriteDecision(m.cfg.Store.Dir(), setup.Declined); err != nil {
			m.fail(err)
		} else {
			m.ok("[ OK ] Bash integration skipped")
		}
		m.mode = modeList
	}
}

func (m *Model) enableIntegration() {
	res, backup, err := setup.Install(m.cfg.Bashrc, m.cfg.HookPath, m.cfg.Now())
	if err != nil {
		m.info = []string{"✖ " + err.Error(), ""}
		if errors.Is(err, setup.ErrSymlink) || errors.Is(err, setup.ErrBrokenBlock) {
			m.info = append(m.info, "Add this block to your Bash startup file by hand:", "")
			m.info = append(m.info, strings.Split(strings.TrimSuffix(setup.Block(m.cfg.HookPath), "\n"), "\n")...)
			setup.WriteDecision(m.cfg.Store.Dir(), setup.Declined)
		}
		m.isError = true
		m.mode = modeInfo
		return
	}
	if err := setup.WriteDecision(m.cfg.Store.Dir(), setup.Enabled); err != nil {
		m.fail(err)
	}
	m.isError = false
	m.info = []string{"[ OK ] Bash integration enabled"}
	if res == setup.AlreadyInstalled {
		m.info = []string{"[ OK ] Bash integration was already enabled"}
	}
	if backup != "" {
		m.info = append(m.info, "[ OK ] backup: "+backup)
	}
	m.info = append(m.info, "", "Terminals opened before now need to be reopened to pick it up.")
	m.mode = modeInfo
}
