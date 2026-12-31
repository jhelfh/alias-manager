package launcher

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fakeSystem(paths map[string]string, links map[string]string) System {
	return System{
		LookPath: func(name string) (string, error) {
			if p, ok := paths[name]; ok {
				return p, nil
			}
			return "", exec.ErrNotFound
		},
		EvalSymlinks: func(p string) (string, error) {
			if t, ok := links[p]; ok {
				return t, nil
			}
			return p, nil
		},
	}
}

func names(cs []Candidate) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Adapter.Name+"@"+c.Path)
	}
	return out
}

func TestOrderUbuntu2404(t *testing.T) {
	s := fakeSystem(
		map[string]string{"x-terminal-emulator": "/usr/bin/x-terminal-emulator", "gnome-terminal": "/usr/bin/gnome-terminal", "xterm": "/usr/bin/xterm"},
		map[string]string{"/usr/bin/x-terminal-emulator": "/usr/bin/gnome-terminal.wrapper"},
	)
	got := s.Candidates()
	want := []string{"gnome-terminal.wrapper@/usr/bin/gnome-terminal.wrapper", "gnome-terminal@/usr/bin/gnome-terminal", "xterm@/usr/bin/xterm"}
	if !reflect.DeepEqual(names(got), want) {
		t.Fatal(names(got))
	}
	if argv := got[0].Argv([]string{"/usr/bin/alias-manager", "--tui"}); !reflect.DeepEqual(argv, []string{"/usr/bin/gnome-terminal.wrapper", "-e", "/usr/bin/alias-manager", "--tui"}) {
		t.Fatal(argv)
	}
}

func TestOrderUbuntu2604(t *testing.T) {
	s := fakeSystem(
		map[string]string{"xdg-terminal-exec": "/usr/bin/xdg-terminal-exec", "x-terminal-emulator": "/usr/bin/x-terminal-emulator", "ptyxis": "/usr/bin/ptyxis"},
		map[string]string{"/usr/bin/x-terminal-emulator": "/usr/bin/ptyxis"},
	)
	got := s.Candidates()
	want := []string{"xdg-terminal-exec@/usr/bin/xdg-terminal-exec", "ptyxis@/usr/bin/ptyxis"}
	if !reflect.DeepEqual(names(got), want) {
		t.Fatal(names(got))
	}
	if argv := got[1].Argv([]string{"/a", "--tui"}); !reflect.DeepEqual(argv, []string{"/usr/bin/ptyxis", "--new-window", "--", "/a", "--tui"}) {
		t.Fatal(argv)
	}
}

func TestUnknownAlternativeUsesXtermStyle(t *testing.T) {
	s := fakeSystem(map[string]string{"x-terminal-emulator": "/usr/bin/x-terminal-emulator"}, map[string]string{"/usr/bin/x-terminal-emulator": "/opt/weird/term"})
	got := s.Candidates()
	if len(got) != 1 || got[0].Adapter.Name != "x-terminal-emulator" || !reflect.DeepEqual(got[0].Argv([]string{"/a"}), []string{"/usr/bin/x-terminal-emulator", "-e", "/a"}) {
		t.Fatal(names(got))
	}
}

func TestAdapterArgs(t *testing.T) {
	cmd := []string{"/usr/bin/alias-manager", "--tui", "--ready=/run/x y"}
	want := map[string][]string{
		"ptyxis":         {"--new-window", "--"},
		"gnome-terminal": {"--wait", "--"},
		"konsole":        {"-e"},
		"kitty":          {},
		"alacritty":      {"-e"},
		"foot":           {},
		"wezterm":        {"start", "--"},
		"xfce4-terminal": {"-x"},
		"mate-terminal":  {"-x"},
		"terminator":     {"-x"},
		"xterm":          {"-e"},
	}
	for _, a := range Known {
		if a.Name == "tilix" {
			if got := a.Args(cmd); !reflect.DeepEqual(got, []string{"-e", `'/usr/bin/alias-manager' '--tui' '--ready=/run/x y'`}) {
				t.Fatal(got)
			}
			continue
		}
		w, ok := want[a.Name]
		if !ok {
			t.Fatalf("no expectation for %s", a.Name)
		}
		if got := a.Args(cmd); !reflect.DeepEqual(got, append(append([]string{}, w...), cmd...)) {
			t.Errorf("%s: %q", a.Name, got)
		}
	}
}

func TestSanitizeVSCodeSnap(t *testing.T) {
	in := []string{
		"HOME=/home/u",
		"DISPLAY=:0",
		"SNAP=/snap/code/123",
		"SNAP_NAME=code",
		"GTK_PATH=/snap/code/123/usr/lib/x86_64-linux-gnu/gtk-3.0",
		"GTK_PATH_VSCODE_SNAP_ORIG=",
		"GIO_MODULE_DIR=/home/u/snap/code/common/.cache/gio-modules",
		"GIO_MODULE_DIR_VSCODE_SNAP_ORIG=",
		"GSETTINGS_SCHEMA_DIR=/snap/code/123/usr/share/glib-2.0/schemas",
		"XDG_DATA_DIRS=/home/u/snap/code/123/.local/share:/snap/code/123/usr/share:/usr/share",
		"XDG_DATA_DIRS_VSCODE_SNAP_ORIG=/usr/share/ubuntu:/usr/local/share:/usr/share",
		"LOCPATH=/snap/code/123/usr/lib/locale",
		"GDK_PIXBUF_MODULE_FILE=/home/u/snap/code/common/.cache/gdk-pixbuf-loaders.cache",
		"LD_LIBRARY_PATH=/snap/code/123/usr/lib",
		"BAMF_DESKTOP_FILE_HINT=/var/lib/snapd/desktop/applications/code_code.desktop",
		"PATH=/home/u/bin:/snap/bin:/usr/bin",
		"GDK_BACKEND=x11",
	}
	got := map[string]string{}
	for _, kv := range Sanitize(in) {
		k, v, _ := strings.Cut(kv, "=")
		got[k] = v
	}
	for _, k := range []string{"SNAP", "SNAP_NAME", "GTK_PATH", "GIO_MODULE_DIR", "GSETTINGS_SCHEMA_DIR", "LOCPATH", "GDK_PIXBUF_MODULE_FILE", "LD_LIBRARY_PATH", "BAMF_DESKTOP_FILE_HINT", "GTK_PATH_VSCODE_SNAP_ORIG", "XDG_DATA_DIRS_VSCODE_SNAP_ORIG"} {
		if _, ok := got[k]; ok {
			t.Errorf("%s kept", k)
		}
	}
	if got["XDG_DATA_DIRS"] != "/usr/share/ubuntu:/usr/local/share:/usr/share" {
		t.Error(got["XDG_DATA_DIRS"])
	}
	if got["PATH"] != "/home/u/bin:/snap/bin:/usr/bin" || got["HOME"] != "/home/u" || got["DISPLAY"] != ":0" || got["GDK_BACKEND"] != "x11" {
		t.Error(got)
	}
}

func TestSanitizeLeavesNormalEnvAlone(t *testing.T) {
	in := []string{"HOME=/h", "GTK_PATH=/usr/lib/gtk", "LD_LIBRARY_PATH=/opt/lib", "PATH=/snap/bin:/usr/bin"}
	if got := Sanitize(in); !reflect.DeepEqual(got, in) {
		t.Fatal(got)
	}
}

func TestSanitizeDoesNotTouchParent(t *testing.T) {
	t.Setenv("GTK_PATH", "/snap/code/1/gtk")
	t.Setenv("SNAP", "/snap/code/1")
	Sanitize(os.Environ())
	if os.Getenv("GTK_PATH") != "/snap/code/1/gtk" {
		t.Fatal("parent env changed")
	}
}

func TestGraphicalSession(t *testing.T) {
	if HasGraphicalSession([]string{"HOME=/h", "DISPLAY="}) {
		t.Fatal("empty DISPLAY counted")
	}
	if !HasGraphicalSession([]string{"WAYLAND_DISPLAY=wayland-0"}) || !HasGraphicalSession([]string{"DISPLAY=:1"}) {
		t.Fatal("session not detected")
	}
	_, err := Launch(Options{Environ: []string{"HOME=/h"}})
	if !errors.Is(err, ErrNoGraphicalSession) {
		t.Fatal(err)
	}
}

func script(t *testing.T, dir, name, body string) string {
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func pathSystem(dir string) System {
	return System{
		LookPath: func(n string) (string, error) {
			p := filepath.Join(dir, n)
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
			return "", exec.ErrNotFound
		},
		EvalSymlinks: filepath.EvalSymlinks,
	}
}

func readyCommand(t *testing.T, dir string) []string {
	return []string{script(t, dir, "child", `for a; do case $a in --ready=*) : > "${a#--ready=}";; esac; done; env > "`+dir+`/child.env"; printf '%s\n' "$@" > "`+dir+`/child.args"`)}
}

func TestLaunchFallsBackWhenTerminalFails(t *testing.T) {
	dir := t.TempDir()
	script(t, dir, "xdg-terminal-exec", "exit 1")
	script(t, dir, "ptyxis", `[ "$1" = --new-window ] && [ "$2" = -- ] || exit 9; shift 2; ( "$@" & ) ; exit 0`)
	c, err := Launch(Options{System: pathSystem(dir), Environ: []string{"DISPLAY=:0", "SNAP=/snap/code/1", "GTK_PATH=/snap/code/1/x", "PATH=/usr/bin:/bin"}, Command: readyCommand(t, dir), Timeout: 3 * time.Second, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if c.Adapter.Name != "ptyxis" {
		t.Fatal(c.Adapter.Name)
	}
	time.Sleep(100 * time.Millisecond)
	env, _ := os.ReadFile(filepath.Join(dir, "child.env"))
	if strings.Contains(string(env), "GTK_PATH") || strings.Contains(string(env), "SNAP=") {
		t.Fatalf("snap vars leaked: %s", env)
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, "alias-manager-ready-*"))
	if len(leftovers) != 0 {
		t.Fatal(leftovers)
	}
}

func TestLaunchTimeoutStopsWithoutOpeningMoreWindows(t *testing.T) {
	dir := t.TempDir()
	script(t, dir, "ptyxis", "exit 0")
	script(t, dir, "xterm", "touch "+dir+"/xterm-called")
	_, err := Launch(Options{System: pathSystem(dir), Environ: []string{"DISPLAY=:0"}, Command: readyCommand(t, dir), Timeout: 300 * time.Millisecond, Dir: dir})
	var le *LaunchError
	if !errors.As(err, &le) || !errors.Is(le.Attempts[0].Err, errTimeout) || !strings.Contains(err.Error(), "ptyxis") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "xterm-called")); err == nil {
		t.Fatal("second terminal started after timeout")
	}
}

func TestLaunchNoTerminal(t *testing.T) {
	_, err := Launch(Options{System: pathSystem(t.TempDir()), Environ: []string{"DISPLAY=:0"}, Command: []string{"/x"}})
	if err == nil || !strings.Contains(err.Error(), "no supported terminal") {
		t.Fatal(err)
	}
}

func TestRealGnomeTerminalWrapper(t *testing.T) {
	wrapper := "/usr/bin/gnome-terminal.wrapper"
	if _, err := os.Stat(wrapper); err != nil {
		t.Skip("gnome-terminal.wrapper not installed")
	}
	if _, err := exec.LookPath("perl"); err != nil {
		t.Skip("perl not installed")
	}
	dir := t.TempDir()
	script(t, dir, "gnome-terminal", `while [ "$1" != -- ]; do shift; done; shift; exec "$@"`)
	marker := filepath.Join(dir, "ran")
	argv := Candidate{Adapter: gnomeWrapper, Path: wrapper}.Argv([]string{"/bin/sh", "-c", "touch " + marker, "x y"})
	cmd := exec.Command("perl", argv...)
	cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("wrapper did not run the command")
	}
}
