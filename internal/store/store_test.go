package store

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return New(filepath.Join(t.TempDir(), "alias-manager"))
}

func TestLoadMissingIsEmpty(t *testing.T) {
	list, err := newStore(t).Load()
	if err != nil || len(list) != 0 {
		t.Fatalf("got %v %v", list, err)
	}
}

func TestCrudRoundTrip(t *testing.T) {
	s := newStore(t)
	must(t, s.Add(Alias{"ll", "ls -la"}))
	must(t, s.Add(Alias{"gs", "git status"}))
	must(t, s.Edit("ll", "ls -alh"))
	must(t, s.Rename("gs", "gst"))
	must(t, s.Add(Alias{"tmp", "echo tmp"}))
	must(t, s.Delete("tmp"))
	list, err := New(s.Dir()).Load()
	must(t, err)
	want := []Alias{{"gst", "git status"}, {"ll", "ls -alh"}}
	if fmt.Sprint(list) != fmt.Sprint(want) {
		t.Fatalf("got %v want %v", list, want)
	}
}

func TestErrors(t *testing.T) {
	s := newStore(t)
	must(t, s.Add(Alias{"ll", "ls"}))
	must(t, s.Add(Alias{"la", "ls -A"}))
	cases := map[string]struct {
		err  error
		want error
	}{
		"duplicate add":   {s.Add(Alias{"ll", "x"}), ErrExists},
		"rename to taken": {s.Rename("la", "ll"), ErrExists},
		"edit missing":    {s.Edit("nope", "x"), ErrNotFound},
		"delete missing":  {s.Delete("nope"), ErrNotFound},
		"bad name":        {s.Add(Alias{"a b", "x"}), ErrInvalidName},
		"empty command":   {s.Add(Alias{"x", "  "}), ErrInvalidCommand},
		"newline command": {s.Add(Alias{"x", "a\nb"}), ErrInvalidCommand},
	}
	for name, c := range cases {
		if !errors.Is(c.err, c.want) {
			t.Errorf("%s: got %v want %v", name, c.err, c.want)
		}
	}
}

func TestValidateName(t *testing.T) {
	good := []string{"ll", "..", "g.s", "a-b", "x_1", "c++", "git:st", "@home"}
	bad := []string{"", "-x", "a b", "a=b", "a/b", "a$b", "a`b", "a'b", `a"b`, "a;b", "a|b", "a\tb", "ё", strings.Repeat("a", 65)}
	for _, n := range good {
		if err := ValidateName(n); err != nil {
			t.Errorf("%q: %v", n, err)
		}
	}
	for _, n := range bad {
		if ValidateName(n) == nil {
			t.Errorf("%q accepted", n)
		}
	}
}

func TestCorruptFileIsNeverOverwritten(t *testing.T) {
	bodies := []string{
		`{"version":1,"aliases":[`,
		`not json`,
		`{"version":2,"aliases":[]}`,
		`{"version":1,"aliases":[{"name":"a b","command":"x"}]}`,
		`{"version":1,"aliases":[{"name":"a","command":"x"},{"name":"a","command":"y"}]}`,
		`{"version":1,"aliases":[],"extra":1}`,
		`{"version":1,"aliases":[]}{}`,
	}
	for _, body := range bodies {
		s := newStore(t)
		must(t, os.MkdirAll(s.Dir(), 0o700))
		p := filepath.Join(s.Dir(), DataFile)
		must(t, os.WriteFile(p, []byte(body), 0o600))
		if _, err := s.Load(); !errors.Is(err, ErrCorrupt) {
			t.Errorf("%s: load got %v", body, err)
		}
		if err := s.Add(Alias{"new", "x"}); !errors.Is(err, ErrCorrupt) {
			t.Errorf("%s: add got %v", body, err)
		}
		got, _ := os.ReadFile(p)
		if string(got) != body {
			t.Errorf("%s: file changed to %s", body, got)
		}
		if _, err := os.Stat(filepath.Join(s.Dir(), ExportFile)); err == nil {
			t.Errorf("%s: export written for corrupt store", body)
		}
	}
}

func TestFailedUpdateKeepsData(t *testing.T) {
	s := newStore(t)
	must(t, s.Add(Alias{"ll", "ls"}))
	before, _ := os.ReadFile(filepath.Join(s.Dir(), DataFile))
	gen := s.Generation()
	err := s.Update(func(l []Alias) ([]Alias, error) { return append(l, Alias{"bad name", "x"}), nil })
	if err == nil {
		t.Fatal("invalid update accepted")
	}
	after, _ := os.ReadFile(filepath.Join(s.Dir(), DataFile))
	if string(before) != string(after) || s.Generation() != gen {
		t.Fatal("data changed after failed update")
	}
}

func TestNoTempFilesLeft(t *testing.T) {
	s := newStore(t)
	for i := 0; i < 5; i++ {
		must(t, s.Add(Alias{fmt.Sprintf("a%d", i), "x"}))
	}
	entries, _ := os.ReadDir(s.Dir())
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Fatalf("temp file left: %s", e.Name())
		}
	}
	info, _ := os.Stat(filepath.Join(s.Dir(), DataFile))
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
}

func TestConcurrentWritersLoseNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "am")
	var wg sync.WaitGroup
	const n = 40
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- New(dir).Add(Alias{fmt.Sprintf("a%02d", i), "echo"})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		must(t, err)
	}
	list, err := New(dir).Load()
	must(t, err)
	if len(list) != n {
		t.Fatalf("got %d aliases want %d", len(list), n)
	}
	if New(dir).Generation() != n {
		t.Fatalf("generation %d", New(dir).Generation())
	}
}

func TestGenerationIncrements(t *testing.T) {
	s := newStore(t)
	must(t, s.Add(Alias{"a", "x"}))
	must(t, s.Add(Alias{"b", "x"}))
	if s.Generation() != 2 {
		t.Fatalf("generation %d", s.Generation())
	}
}

func TestDefaultDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x/cfg")
	if d, _ := DefaultDir(); d != "/x/cfg/alias-manager" {
		t.Fatal(d)
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	t.Setenv("HOME", "/home/u")
	if d, _ := DefaultDir(); d != "/home/u/.config/alias-manager" {
		t.Fatal(d)
	}
}

func TestExportInBashDoesNotExecute(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "pwned")
	list := []Alias{
		{"a1", "echo $(touch " + marker + ")"},
		{"a2", "echo `touch " + marker + "`"},
		{"a3", `echo 'single' "double" \back`},
		{"a4", "ls; touch " + marker},
		{"a5", `printf "%s\n" "${PATH//:/$'\n'}"`},
		{"a6", "echo '; touch " + marker + "; '"},
	}
	script := Export(list) + `for n in "${__alias_manager_names[@]}"; do printf '%s\0%s\0' "$n" "${BASH_ALIASES[$n]}"; done; [[ $__alias_manager_export_complete == 1 ]] || exit 3`
	out, err := exec.Command(bash, "--norc", "--noprofile", "-c", script).Output()
	if err != nil {
		t.Fatalf("bash: %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("command executed during export")
	}
	parts := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if len(parts) != 2*len(list) {
		t.Fatalf("got %q", parts)
	}
	for i, a := range list {
		if parts[2*i] != a.Name || parts[2*i+1] != a.Command {
			t.Errorf("got %q=%q want %q=%q", parts[2*i], parts[2*i+1], a.Name, a.Command)
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
