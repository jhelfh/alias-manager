package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/jhelfh/alias-manager/internal/setup"
	"github.com/jhelfh/alias-manager/internal/store"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "am-e2e")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "alias-manager")
	out, err := exec.Command("go", "build", "-ldflags", "-X main.version=9.9.9", "-o", binary, "../../cmd/alias-manager").CombinedOutput()
	if err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func ioctl(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

type session struct {
	t      *testing.T
	cmd    *exec.Cmd
	master *os.File
	slave  *os.File
	mu     sync.Mutex
	out    bytes.Buffer
	before syscall.Termios
}

func start(t *testing.T, home string, args ...string) *session {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skip("no pty")
	}
	var unlock int32
	var n uint32
	ioctl(master.Fd(), syscall.TIOCSPTLCK, unsafe.Pointer(&unlock))
	ioctl(master.Fd(), syscall.TIOCGPTN, unsafe.Pointer(&n))
	slave, err := os.OpenFile("/dev/pts/"+strconv.Itoa(int(n)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	ws := [4]uint16{24, 80, 0, 0}
	ioctl(slave.Fd(), syscall.TIOCSWINSZ, unsafe.Pointer(&ws))
	s := &session{t: t, master: master, slave: slave}
	ioctl(slave.Fd(), syscall.TCGETS, unsafe.Pointer(&s.before))
	s.cmd = exec.Command(binary, args...)
	s.cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin", "TERM=xterm-256color"}
	s.cmd.Stdin, s.cmd.Stdout, s.cmd.Stderr = slave, slave, slave
	s.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		var b [4096]byte
		for {
			n, err := master.Read(b[:])
			s.mu.Lock()
			s.out.Write(b[:n])
			s.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		s.cmd.Process.Kill()
		s.cmd.Wait()
		master.Close()
		slave.Close()
	})
	return s
}

func (s *session) output() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.String()
}

func (s *session) waitFor(text string) {
	s.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(s.output(), text) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.t.Fatalf("timeout waiting for %q; output tail: %q", text, tail(s.output()))
}

func tail(s string) string {
	if len(s) > 2000 {
		return s[len(s)-2000:]
	}
	return s
}

func (s *session) send(text string) {
	s.master.Write([]byte(text))
	time.Sleep(30 * time.Millisecond)
}

func (s *session) finish() {
	s.t.Helper()
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			s.t.Fatalf("exit: %v", err)
		}
	case <-time.After(5 * time.Second):
		s.t.Fatal("did not exit")
	}
	var after syscall.Termios
	ioctl(s.slave.Fd(), syscall.TCGETS, unsafe.Pointer(&after))
	if after.Lflag != s.before.Lflag || after.Iflag != s.before.Iflag {
		s.t.Fatal("termios not restored")
	}
	out := s.output()
	if !strings.HasSuffix(strings.TrimRight(out, "\r\n"), "\x1b[?1049l") || strings.LastIndex(out, "\x1b[?25h") < strings.LastIndex(out, "\x1b[?25l") {
		s.t.Fatalf("terminal not restored: %q", tail(out))
	}
}

func TestFullSession(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bashrc"), []byte("alias ll='ls'\n"), 0o644)
	s := start(t, home, "--here")
	s.waitFor("Enable Bash integration?")
	s.send("y")
	s.waitFor("Bash integration enabled")
	s.send(" ")
	s.waitFor("[a] add")
	s.send("a")
	s.waitFor("ADD ALIAS")
	s.send("gs\tgit status\r")
	s.waitFor("alias gs added")
	s.send("a")
	s.send("bad name\tx\r")
	s.waitFor("\x1b[1;31m✖ ERROR: invalid alias name")
	s.send("\x1b")
	time.Sleep(100 * time.Millisecond)
	s.send("q")
	s.finish()

	cfg := filepath.Join(home, ".config", "alias-manager")
	list, err := store.New(cfg).Load()
	if err != nil || len(list) != 1 || list[0] != (store.Alias{Name: "gs", Command: "git status"}) {
		t.Fatalf("%v %v", list, err)
	}
	rc, _ := os.ReadFile(filepath.Join(home, ".bashrc"))
	if !strings.HasPrefix(string(rc), "alias ll='ls'\n") || strings.Count(string(rc), setup.BeginMarker) != 1 {
		t.Fatalf("%q", rc)
	}
	backups, _ := filepath.Glob(filepath.Join(home, ".bashrc.alias-manager-backup.*"))
	if len(backups) != 1 {
		t.Fatal(backups)
	}

	s = start(t, home, "--here")
	s.waitFor("1 alias")
	if strings.Contains(s.output(), "Enable Bash integration?") {
		t.Fatal("first run asked twice")
	}
	s.send("\x03")
	s.finish()
}

func TestOtherShellPicksUpChanges(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, ".config", "alias-manager")
	setup.WriteDecision(cfg, setup.Declined)
	hook, _ := filepath.Abs("../../share/hook.bash")
	sh := exec.Command("bash", "--norc", "--noprofile", "-i")
	sh.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin", "PS1="}
	stdin, _ := sh.StdinPipe()
	var out bytes.Buffer
	sh.Stdout = &out
	sh.Start()
	stdin.Write([]byte(". " + store.Quote(hook) + "\n"))
	stdin.Write([]byte("type hi 2>/dev/null || echo none\n"))
	time.Sleep(200 * time.Millisecond)

	s := start(t, home, "--here")
	s.waitFor("[a] add")
	s.send("a")
	s.send("hi\techo hello from manager\r")
	s.waitFor("alias hi added")
	s.send("q")
	s.finish()

	stdin.Write([]byte("true\n"))
	stdin.Write([]byte("hi\n"))
	stdin.Write([]byte("exit\n"))
	sh.Wait()
	got := strings.TrimSpace(out.String())
	if got != "none\nhello from manager" {
		t.Fatalf("%q", got)
	}
}

func TestNotATerminal(t *testing.T) {
	cmd := exec.Command(binary, "--here")
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "not a terminal") {
		t.Fatalf("%v %q", err, out)
	}
}

func TestVersionAndUnknownOption(t *testing.T) {
	out, err := exec.Command(binary, "--version").Output()
	if err != nil || strings.TrimSpace(string(out)) != "alias-manager 9.9.9" {
		t.Fatalf("%v %q", err, out)
	}
	if err := exec.Command(binary, "--bogus").Run(); err == nil {
		t.Fatal("unknown option accepted")
	}
}
