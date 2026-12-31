package setup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 31, 22, 0, 0, 0, time.UTC)

func TestInstallAppendsBlockWithBackup(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".bashrc")
	orig := "alias ll='ls'\nexport X=1"
	must(t, os.WriteFile(rc, []byte(orig), 0o640))
	res, backup, err := Install(rc, "/opt/hook.bash", now)
	must(t, err)
	if res != Installed || backup != rc+".alias-manager-backup.20261231-220000" {
		t.Fatalf("res %v backup %q", res, backup)
	}
	b, _ := os.ReadFile(backup)
	if string(b) != orig {
		t.Fatal("backup content differs")
	}
	got, _ := os.ReadFile(rc)
	want := orig + "\n\n" + Block("/opt/hook.bash")
	if string(got) != want {
		t.Fatalf("got %q", got)
	}
	info, _ := os.Stat(rc)
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".bashrc")
	must(t, os.WriteFile(rc, []byte("x=1\n"), 0o644))
	_, _, err := Install(rc, HookPath, now)
	must(t, err)
	first, _ := os.ReadFile(rc)
	res, backup, err := Install(rc, HookPath, now.Add(time.Second))
	must(t, err)
	second, _ := os.ReadFile(rc)
	if res != AlreadyInstalled || backup != "" || string(first) != string(second) {
		t.Fatal("second install changed something")
	}
	backups, _ := filepath.Glob(rc + ".alias-manager-backup.*")
	if len(backups) != 1 {
		t.Fatalf("backups %v", backups)
	}
}

func TestInstallCreatesMissingBashrc(t *testing.T) {
	rc := filepath.Join(t.TempDir(), ".bashrc")
	_, backup, err := Install(rc, HookPath, now)
	must(t, err)
	got, _ := os.ReadFile(rc)
	if backup != "" || string(got) != Block(HookPath) {
		t.Fatalf("got %q backup %q", got, backup)
	}
}

func TestSymlinkIsNotTouched(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles-bashrc")
	rc := filepath.Join(dir, ".bashrc")
	must(t, os.WriteFile(target, []byte("x=1\n"), 0o644))
	must(t, os.Symlink(target, rc))
	_, _, err := Install(rc, HookPath, now)
	if !errors.Is(err, ErrSymlink) {
		t.Fatalf("got %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "x=1\n" {
		t.Fatal("target modified")
	}
	if fi, _ := os.Lstat(rc); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink replaced")
	}
}

func TestBrokenBlockIsNotTouched(t *testing.T) {
	bodies := []string{
		BeginMarker + "\n",
		EndMarker + "\n",
		EndMarker + "\n" + BeginMarker + "\n",
		Block(HookPath) + Block(HookPath),
	}
	for _, body := range bodies {
		rc := filepath.Join(t.TempDir(), ".bashrc")
		must(t, os.WriteFile(rc, []byte(body), 0o644))
		if _, _, err := Install(rc, HookPath, now); !errors.Is(err, ErrBrokenBlock) {
			t.Errorf("%q: got %v", body, err)
		}
		got, _ := os.ReadFile(rc)
		if string(got) != body {
			t.Errorf("%q modified", body)
		}
	}
}

func TestBackupNameCollision(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".bashrc")
	must(t, os.WriteFile(rc, []byte("x\n"), 0o644))
	must(t, os.WriteFile(rc+".alias-manager-backup.20261231-220000", []byte("old"), 0o644))
	_, backup, err := Install(rc, HookPath, now)
	must(t, err)
	if !strings.HasSuffix(backup, "-1") {
		t.Fatal(backup)
	}
	old, _ := os.ReadFile(rc + ".alias-manager-backup.20261231-220000")
	if string(old) != "old" {
		t.Fatal("existing backup overwritten")
	}
}

func TestBlockIsSafeWithoutPackage(t *testing.T) {
	script := Block("/nonexistent/alias-manager/hook.bash") + "echo ok"
	out, err := exec.Command("bash", "--norc", "--noprofile", "-c", script).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("%v %q", err, out)
	}
}

func TestBlockLoadsHookInInteractiveShell(t *testing.T) {
	home := t.TempDir()
	hook, _ := filepath.Abs("../../share/hook.bash")
	rc := filepath.Join(home, ".bashrc")
	_, _, err := Install(rc, hook, now)
	must(t, err)
	cmd := exec.Command("bash", "--rcfile", rc, "-i")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "PS1="}
	cmd.Stdin = strings.NewReader("echo \"[$__alias_manager_hook_loaded][$PROMPT_COMMAND]\"\nexit\n")
	out, err := cmd.Output()
	must(t, err)
	if strings.TrimSpace(string(out)) != "[1][__alias_manager_prompt]" {
		t.Fatalf("%q", out)
	}
}

func TestDecision(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfg")
	d, err := ReadDecision(dir)
	must(t, err)
	if d != Undecided {
		t.Fatal(d)
	}
	must(t, WriteDecision(dir, Declined))
	d, _ = ReadDecision(dir)
	if d != Declined {
		t.Fatal(d)
	}
	must(t, WriteDecision(dir, Enabled))
	d, _ = ReadDecision(dir)
	if d != Enabled {
		t.Fatal(d)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
