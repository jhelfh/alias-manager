package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jhelfh/alias-manager/internal/store"
	"github.com/jhelfh/alias-manager/internal/term"
)

func modes(t *testing.T) map[string]*Model {
	long := store.Alias{Name: "averyveryverylongaliasname", Command: strings.Repeat("echo кириллица ", 20)}
	out := map[string]*Model{}
	f := newFixture(t, false, long, store.Alias{Name: "ll", Command: "ls -la"})
	out["setup"] = f.m
	f = newFixture(t, false)
	f.keys("y")
	out["info"] = f.m
	for i := 0; i < 40; i++ {
		long.Name = fmt.Sprintf("a%02d", i)
		f.s.Add(long)
	}
	f.keys("x")
	f.m.reload("")
	out["list"] = f.m
	f = newFixture(t, true)
	out["empty"] = f.m
	f = newFixture(t, true, long)
	f.keys("a", strings.Repeat("x", 100))
	out["form"] = f.m
	f = newFixture(t, true, long)
	f.keys("d")
	out["confirm"] = f.m
	f = newFixture(t, true, long)
	f.keys("/", "echo")
	out["search"] = f.m
	f = newFixture(t, true, long)
	f.keys("a", "bad name", term.KeyEnter)
	out["error"] = f.m
	return out
}

func TestFramesAreRectangular(t *testing.T) {
	for name, m := range modes(t) {
		for _, size := range [][2]int{{80, 24}, {120, 40}, {68, 30}, {50, 20}, {30, 10}, {10, 5}, {200, 60}} {
			f := m.Render(size[0], size[1])
			lines := f.Plain()
			want := width(lines[0])
			for i, l := range lines[:len(lines)-1] {
				if width(l) != want {
					t.Errorf("%s %v line %d width %d want %d: %q", name, size, i, width(l), want, l)
				}
			}
			if want > size[0] && size[0] >= minWidth+2 {
				t.Errorf("%s %v: frame %d wider than terminal", name, size, want)
			}
			if size[1] >= 20 && len(lines) > size[1] {
				t.Errorf("%s %v: %d lines taller than terminal", name, size, len(lines))
			}
		}
	}
}

func TestFullLogoOnlyWhenRoomy(t *testing.T) {
	f := newFixture(t, true)
	if !strings.Contains(strings.Join(f.m.Render(80, 32).Plain(), "\n"), "█████╗") {
		t.Fatal("no logo on large terminal")
	}
	small := strings.Join(f.m.Render(80, 24).Plain(), "\n")
	if strings.Contains(small, "█████╗") || !strings.Contains(small, "ALIAS MANAGER v0.1.0") {
		t.Fatal(small)
	}
}

func TestColors(t *testing.T) {
	f := newFixture(t, true, store.Alias{Name: "ll", Command: "ls"})
	f.keys("a", "bad name", term.KeyEnter)
	raw := strings.Join(f.m.Render(80, 24).Lines, "\n")
	if !strings.Contains(raw, term.Red+"✖ ERROR") {
		t.Fatal("error not red")
	}
	if strings.Contains(raw, "\x1b[4") && strings.Contains(raw, "\x1b[40") {
		t.Fatal("background color set")
	}
	for _, l := range f.m.Render(80, 24).Lines {
		for _, bg := range []string{"\x1b[40m", "\x1b[41m", "\x1b[42m", "\x1b[49m", "\x1b[48;"} {
			if strings.Contains(l, bg) {
				t.Fatal("background color used")
			}
		}
	}
}

func TestCursorPlacement(t *testing.T) {
	f := newFixture(t, true)
	f.keys("a", "gs")
	fr := f.m.Render(80, 24)
	line := fr.Plain()[fr.CursorRow-1]
	r := []rune(line)
	if string(r[fr.CursorCol-3:fr.CursorCol-1]) != "gs" {
		t.Fatalf("cursor at %d in %q", fr.CursorCol, line)
	}
	f.keys(term.KeyLeft)
	fr = f.m.Render(80, 24)
	if r := []rune(fr.Plain()[fr.CursorRow-1]); r[fr.CursorCol-1] != 's' {
		t.Fatal("cursor not moved left")
	}
	f.keys(term.KeyEscape, "/", "ab")
	fr = f.m.Render(80, 24)
	if r := []rune(fr.Plain()[fr.CursorRow-1]); string(r[fr.CursorCol-3:fr.CursorCol-1]) != "ab" {
		t.Fatal("search cursor misplaced")
	}
}
