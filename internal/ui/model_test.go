package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jhelfh/alias-manager/internal/setup"
	"github.com/jhelfh/alias-manager/internal/store"
	"github.com/jhelfh/alias-manager/internal/term"
)

type fixture struct {
	t      *testing.T
	dir    string
	bashrc string
	s      *store.Store
	m      *Model
}

func newFixture(t *testing.T, decided bool, aliases ...store.Alias) *fixture {
	t.Helper()
	dir := t.TempDir()
	s := store.New(filepath.Join(dir, "cfg"))
	for _, a := range aliases {
		if err := s.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	if decided {
		setup.WriteDecision(s.Dir(), setup.Declined)
	}
	f := &fixture{t: t, dir: dir, bashrc: filepath.Join(dir, ".bashrc"), s: s}
	f.m = NewModel(Config{Store: s, Version: "0.1.0", Bashrc: f.bashrc, HookPath: "/usr/share/alias-manager/hook.bash", Now: func() time.Time { return time.Unix(0, 0) }})
	return f
}

func (f *fixture) keys(keys ...any) {
	for _, k := range keys {
		switch v := k.(type) {
		case string:
			for _, r := range v {
				f.m.Handle(term.Key{Type: term.KeyRune, Rune: r})
			}
		case term.KeyType:
			f.m.Handle(term.Key{Type: v})
		}
	}
}

func (f *fixture) stored() map[string]string {
	f.t.Helper()
	list, err := f.s.Load()
	if err != nil {
		f.t.Fatal(err)
	}
	out := map[string]string{}
	for _, a := range list {
		out[a.Name] = a.Command
	}
	return out
}

func (f *fixture) screen() string {
	return strings.Join(f.m.Render(80, 24).Plain(), "\n")
}

func TestAddEditRenameDelete(t *testing.T) {
	f := newFixture(t, true)
	f.keys("a", "gs", term.KeyTab, "git status", term.KeyEnter)
	if f.stored()["gs"] != "git status" {
		t.Fatal(f.stored())
	}
	if !strings.Contains(f.screen(), "[ OK ] alias gs added") {
		t.Fatal(f.screen())
	}
	f.keys("e", term.KeyCtrlU, "git status -sb", term.KeyEnter)
	if f.stored()["gs"] != "git status -sb" {
		t.Fatal(f.stored())
	}
	f.keys("r", term.KeyBackspace, term.KeyBackspace, "gst", term.KeyEnter)
	if got := f.stored(); got["gst"] != "git status -sb" || len(got) != 1 {
		t.Fatal(got)
	}
	f.keys("d", "n")
	if len(f.stored()) != 1 {
		t.Fatal("deleted without confirmation")
	}
	f.keys("d", "y")
	if len(f.stored()) != 0 {
		t.Fatal(f.stored())
	}
}

func TestEnterOpensEdit(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	f.keys(term.KeyEnter, " -la", term.KeyEnter)
	if f.stored()["ll"] != "ls -la" {
		t.Fatal(f.stored())
	}
}

func TestEscapeCancelsForm(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	f.keys("e", "XXX", term.KeyEscape)
	if f.stored()["ll"] != "ls" || f.m.mode != modeList {
		t.Fatal("escape saved changes")
	}
}

func TestValidationErrorKeepsForm(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	f.keys("a", "bad name", term.KeyTab, "x", term.KeyEnter)
	if f.m.mode != modeForm || !f.m.isError || !strings.Contains(f.screen(), "✖ ERROR: invalid alias name") {
		t.Fatal(f.screen())
	}
	f.keys(term.KeyBacktab)
	f.keys(term.KeyCtrlU, "ll", term.KeyEnter)
	if !strings.Contains(f.screen(), "already exists") || len(f.stored()) != 1 {
		t.Fatal(f.screen())
	}
}

func TestReadOnlyFieldsAreSkipped(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	f.keys("e", term.KeyTab, term.KeyTab, "!", term.KeyEnter)
	if f.stored()["ll"] != "ls!" {
		t.Fatal(f.stored())
	}
	f.keys("r", term.KeyTab, "2", term.KeyEnter)
	if f.stored()["ll2"] != "ls!" {
		t.Fatal(f.stored())
	}
}

func TestSearch(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "gs", Command: "git status"}, store.Alias{Name: "ll", Command: "ls"}, store.Alias{Name: "vpn", Command: "windscribe-cli connect"})
	f.keys("/", "GIT")
	if v := f.m.visible(); len(v) != 1 || v[0].Name != "gs" {
		t.Fatal(v)
	}
	if !strings.Contains(f.screen(), "1/3 aliases") || !strings.Contains(f.screen(), "alias-manager > /GIT") {
		t.Fatal(f.screen())
	}
	f.keys(term.KeyEnter, "d", "y")
	if _, ok := f.stored()["gs"]; ok {
		t.Fatal("search selection not used")
	}
	f.keys("/", "zzz")
	if !strings.Contains(f.screen(), `nothing matches "zzz"`) {
		t.Fatal(f.screen())
	}
	f.keys(term.KeyEscape)
	if len(f.m.visible()) != 2 {
		t.Fatal("escape did not clear search")
	}
}

func TestNavigationClamps(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "a", Command: "x"}, store.Alias{Name: "b", Command: "x"})
	f.keys(term.KeyUp, term.KeyUp)
	if f.m.selected != 0 {
		t.Fatal(f.m.selected)
	}
	f.keys(term.KeyPageDown, "j")
	if f.m.selected != 1 {
		t.Fatal(f.m.selected)
	}
	f.keys("k", term.KeyEnd)
	if f.m.selected != 1 {
		t.Fatal(f.m.selected)
	}
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []term.KeyType{term.KeyCtrlC, term.KeyCtrlD} {
		f := newFixture(t, true)
		f.keys("a", k)
		if !f.m.Quit() {
			t.Fatal("not quit")
		}
	}
	f := newFixture(t, true)
	f.keys("q")
	if !f.m.Quit() {
		t.Fatal("q did not quit")
	}
	f = newFixture(t, true)
	f.keys("a", "q")
	if f.m.Quit() {
		t.Fatal("q in form quit")
	}
}

func TestFirstRunEnable(t *testing.T) {
	f := newFixture(t, false)
	if f.m.mode != modeSetup || !strings.Contains(f.screen(), "Enable Bash integration?") {
		t.Fatal(f.screen())
	}
	os.WriteFile(f.bashrc, []byte("x=1\n"), 0o644)
	f.keys("y")
	data, _ := os.ReadFile(f.bashrc)
	if !strings.Contains(string(data), setup.BeginMarker) || !strings.Contains(f.screen(), "backup:") {
		t.Fatal(f.screen())
	}
	if d, _ := setup.ReadDecision(f.s.Dir()); d != setup.Enabled {
		t.Fatal(d)
	}
	f.keys("x")
	if f.m.mode != modeList {
		t.Fatal(f.m.mode)
	}
	again := NewModel(Config{Store: f.s, Version: "0.1.0", Bashrc: f.bashrc})
	if again.mode == modeSetup {
		t.Fatal("asked twice")
	}
}

func TestFirstRunSkip(t *testing.T) {
	f := newFixture(t, false)
	f.keys("z", "n")
	if _, err := os.Stat(f.bashrc); err == nil {
		t.Fatal("bashrc created")
	}
	if d, _ := setup.ReadDecision(f.s.Dir()); d != setup.Declined || f.m.mode != modeList {
		t.Fatal(d)
	}
}

func TestFirstRunSymlinkShowsManualBlock(t *testing.T) {
	f := newFixture(t, false)
	target := filepath.Join(f.dir, "dotfiles")
	os.WriteFile(target, []byte("x\n"), 0o644)
	os.Symlink(target, f.bashrc)
	f.keys("y")
	scr := f.screen()
	if !strings.Contains(scr, "symlink") || !strings.Contains(scr, setup.BeginMarker) {
		t.Fatal(scr)
	}
	if data, _ := os.ReadFile(target); string(data) != "x\n" {
		t.Fatal("symlink target changed")
	}
}

func TestCorruptStoreIsReadOnly(t *testing.T) {
	dir := t.TempDir()
	s := store.New(filepath.Join(dir, "cfg"))
	os.MkdirAll(s.Dir(), 0o700)
	p := filepath.Join(s.Dir(), store.DataFile)
	os.WriteFile(p, []byte("{broken"), 0o600)
	m := NewModel(Config{Store: s, Version: "0.1.0", Bashrc: filepath.Join(dir, ".bashrc")})
	scr := strings.Join(m.Render(80, 24).Plain(), "\n")
	if !strings.Contains(scr, "CANNOT LOAD ALIASES") || !strings.Contains(scr, "corrupted") {
		t.Fatal(scr)
	}
	m.Handle(term.Key{Type: term.KeyRune, Rune: 'a'})
	if m.mode != modeList {
		t.Fatal("form opened on corrupt store")
	}
	if data, _ := os.ReadFile(p); string(data) != "{broken" {
		t.Fatal("corrupt file changed")
	}
	m.Handle(term.Key{Type: term.KeyRune, Rune: 'q'})
	if !m.Quit() {
		t.Fatal("cannot quit")
	}
}

func TestStartupWritesExport(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	os.Remove(filepath.Join(f.s.Dir(), store.ExportFile))
	NewModel(Config{Store: f.s, Version: "0.1.0"})
	if _, err := os.Stat(filepath.Join(f.s.Dir(), store.ExportFile)); err != nil {
		t.Fatal("export not regenerated")
	}
}
