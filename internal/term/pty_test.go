package term

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func openPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skip("no /dev/ptmx")
	}
	var unlock int32
	if err := ioctl(int(master.Fd()), syscall.TIOCSPTLCK, unsafe.Pointer(&unlock)); err != nil {
		t.Fatal(err)
	}
	var n uint32
	if err := ioctl(int(master.Fd()), syscall.TIOCGPTN, unsafe.Pointer(&n)); err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile("/dev/pts/"+strconv.Itoa(int(n)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	return master, slave
}

type recorder struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (r *recorder) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.buf.String()
}

func record(f *os.File) *recorder {
	r := &recorder{}
	go func() {
		var b [4096]byte
		for {
			n, err := f.Read(b[:])
			if n > 0 {
				r.mu.Lock()
				r.buf.Write(b[:n])
				r.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	return r
}

func waitFor(t *testing.T, r *recorder, s string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(r.String(), s) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %q in %q", s, r.String())
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("ALIAS_MANAGER_TERM_HELPER") != "1" {
		return
	}
	term, err := Open(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(2)
	}
	term.SetCursor(true)
	fmt.Fprint(term, "READY\r\n")
	for {
		k, err := term.ReadKey()
		if err == ErrResized {
			fmt.Fprint(term, "RESIZED\r\n")
			continue
		}
		if err != nil {
			term.Restore()
			os.Exit(3)
		}
		fmt.Fprintf(term, "KEY %d %q\r\n", k.Type, k.Rune)
		if k.Type == KeyCtrlC || k.Type == KeyCtrlD {
			term.Restore()
			fmt.Print("BYE\n")
			os.Exit(0)
		}
	}
}

type child struct {
	cmd    *exec.Cmd
	master *os.File
	slave  *os.File
	out    *recorder
	before syscall.Termios
}

func startChild(t *testing.T) *child {
	t.Helper()
	master, slave := openPTY(t)
	before, err := getTermios(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	cmd.Env = append(os.Environ(), "ALIAS_MANAGER_TERM_HELPER=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &child{cmd: cmd, master: master, slave: slave, out: record(master), before: before}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
		master.Close()
		slave.Close()
	})
	waitFor(t, c.out, "READY")
	return c
}

func (c *child) assertRestored(t *testing.T) {
	t.Helper()
	after, err := getTermios(int(c.slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	if after.Lflag != c.before.Lflag || after.Iflag != c.before.Iflag || after.Cflag != c.before.Cflag || after.Oflag != c.before.Oflag {
		t.Fatalf("termios not restored: before %+v after %+v", c.before, after)
	}
	out := c.out.String()
	last := strings.LastIndex(out, AltScreenOff)
	if last < 0 || strings.LastIndex(out, CursorShow) < strings.LastIndex(out, CursorHide) || !strings.Contains(out, CursorDefault) {
		t.Fatalf("terminal state not restored in output %q", out)
	}
}

func TestEntersRawModeAndAltScreen(t *testing.T) {
	c := startChild(t)
	raw, _ := getTermios(int(c.slave.Fd()))
	if raw.Lflag&(syscall.ICANON|syscall.ECHO|syscall.ISIG) != 0 {
		t.Fatal("not in raw mode")
	}
	out := c.out.String()
	if !strings.Contains(out, AltScreenOn) || !strings.Contains(out, CursorBar) {
		t.Fatalf("missing setup sequences: %q", out)
	}
	c.master.Write([]byte{0x03})
	waitFor(t, c.out, "BYE")
}

func TestCursorBlinksWhileWaiting(t *testing.T) {
	c := startChild(t)
	start := len(c.out.String())
	time.Sleep(3*BlinkInterval + 200*time.Millisecond)
	tail := c.out.String()[start:]
	shows, hides := strings.Count(tail, CursorShow), strings.Count(tail, CursorHide)
	if shows < 1 || hides < 2 {
		t.Fatalf("expected blinking, got %d show %d hide in %q", shows, hides, tail)
	}
	c.master.Write([]byte{0x04})
	waitFor(t, c.out, "BYE")
}

func TestCtrlCRestores(t *testing.T) {
	c := startChild(t)
	c.master.Write([]byte("a\x1b[A\x03"))
	waitFor(t, c.out, "BYE")
	if err := c.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	out := c.out.String()
	if !strings.Contains(out, fmt.Sprintf("KEY %d 'a'", KeyRune)) || !strings.Contains(out, fmt.Sprintf("KEY %d", KeyUp)) {
		t.Fatalf("keys not decoded: %q", out)
	}
	c.assertRestored(t)
}

func TestCtrlDRestores(t *testing.T) {
	c := startChild(t)
	c.master.Write([]byte{0x04})
	waitFor(t, c.out, "BYE")
	if err := c.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	c.assertRestored(t)
}

func TestLoneEscape(t *testing.T) {
	c := startChild(t)
	c.master.Write([]byte{0x1b})
	waitFor(t, c.out, fmt.Sprintf("KEY %d", KeyEscape))
	c.master.Write([]byte{0x03})
	waitFor(t, c.out, "BYE")
}

func TestSignalsRestore(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			c := startChild(t)
			c.cmd.Process.Signal(sig)
			err := c.cmd.Wait()
			ee, ok := err.(*exec.ExitError)
			if !ok || ee.ExitCode() != 128+int(sig) {
				t.Fatalf("exit %v", err)
			}
			time.Sleep(50 * time.Millisecond)
			c.assertRestored(t)
		})
	}
}

func TestResizeIsReported(t *testing.T) {
	c := startChild(t)
	ws := winsize{Row: 30, Col: 100}
	if err := ioctl(int(c.master.Fd()), syscall.TIOCSWINSZ, unsafe.Pointer(&ws)); err != nil {
		t.Fatal(err)
	}
	waitFor(t, c.out, "RESIZED")
	if cols, rows, _ := Size(int(c.slave.Fd())); cols != 100 || rows != 30 {
		t.Fatalf("size %dx%d", cols, rows)
	}
	c.master.Write([]byte{0x03})
	waitFor(t, c.out, "BYE")
}

func TestOpenRejectsNonTerminal(t *testing.T) {
	r, w, _ := os.Pipe()
	defer r.Close()
	defer w.Close()
	if _, err := Open(r, w); err != ErrNotTerminal {
		t.Fatal(err)
	}
}
