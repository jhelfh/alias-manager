package launcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRealWindow(t *testing.T) {
	if os.Getenv("ALIAS_MANAGER_REAL_LAUNCH") != "1" {
		t.Skip("set ALIAS_MANAGER_REAL_LAUNCH=1 to open a real terminal window")
	}
	dir := t.TempDir()
	child := filepath.Join(dir, "child")
	os.WriteFile(child, []byte("#!/bin/sh\nfor a; do case $a in --ready=*) : > \"${a#--ready=}\";; esac; done\nprintf '\\033[32mALIAS MANAGER LAUNCH TEST: tty=%s\\033[0m\\n' \"$(tty)\" > "+dir+"/tty\ncat "+dir+"/tty\nsleep 3\n"), 0o755)
	sys := Host()
	if os.Getenv("ALIAS_MANAGER_SKIP_XDG") == "1" {
		look := sys.LookPath
		sys.LookPath = func(n string) (string, error) {
			if n == "xdg-terminal-exec" {
				return "", os.ErrNotExist
			}
			return look(n)
		}
	}
	for _, c := range sys.Candidates() {
		t.Logf("candidate: %s %s (%s)", c.Adapter.Name, c.Path, c.Reason)
	}
	start := time.Now()
	c, err := Launch(Options{System: sys, Environ: os.Environ(), Command: []string{child}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("opened with %s in %v", c.Adapter.Name, time.Since(start))
	time.Sleep(500 * time.Millisecond)
	out, _ := os.ReadFile(filepath.Join(dir, "tty"))
	t.Logf("child output: %q", out)
	if len(out) == 0 {
		t.Fatal("child did not run in a terminal")
	}
}
