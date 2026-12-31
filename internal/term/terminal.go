package term

import (
	"errors"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	BlinkInterval = 500 * time.Millisecond
	escapeTimeout = 40 * time.Millisecond
)

var ErrNotTerminal = errors.New("standard input is not a terminal")

type Terminal struct {
	in       *os.File
	out      io.Writer
	fd       int
	orig     syscall.Termios
	once     sync.Once
	mu       sync.Mutex
	buf      []byte
	cursorOn bool
	resized  chan struct{}
	signals  chan os.Signal
	done     chan struct{}
	exit     func(int)
}

func Open(in *os.File, out io.Writer) (*Terminal, error) {
	fd := int(in.Fd())
	orig, err := getTermios(fd)
	if err != nil {
		return nil, ErrNotTerminal
	}
	if err := setTermios(fd, makeRaw(orig)); err != nil {
		return nil, err
	}
	t := &Terminal{
		in:      in,
		out:     out,
		fd:      fd,
		orig:    orig,
		resized: make(chan struct{}, 1),
		signals: make(chan os.Signal, 4),
		done:    make(chan struct{}),
		exit:    os.Exit,
	}
	t.write(AltScreenOn + CursorBar + CursorHide + ClearScreen)
	signal.Notify(t.signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGWINCH)
	go t.watchSignals()
	return t, nil
}

func (t *Terminal) watchSignals() {
	for {
		select {
		case <-t.done:
			return
		case s := <-t.signals:
			if s == syscall.SIGWINCH {
				select {
				case t.resized <- struct{}{}:
				default:
				}
				continue
			}
			t.Restore()
			code := 128
			if n, ok := s.(syscall.Signal); ok {
				code += int(n)
			}
			t.exit(code)
		}
	}
}

func (t *Terminal) Restore() {
	t.once.Do(func() {
		close(t.done)
		signal.Stop(t.signals)
		t.write(Reset + CursorDefault + CursorShow + AltScreenOff)
		setTermios(t.fd, t.orig)
	})
}

func (t *Terminal) Resized() <-chan struct{} {
	return t.resized
}

func (t *Terminal) Size() (int, int) {
	cols, rows, err := Size(t.fd)
	if err != nil || cols <= 0 || rows <= 0 {
		return 80, 24
	}
	return cols, rows
}

func (t *Terminal) write(s string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	io.WriteString(t.out, s)
}

func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.out.Write(p)
}

func (t *Terminal) SetCursor(visible bool) {
	t.cursorOn = visible
	if !visible {
		t.write(CursorHide)
	}
}

func (t *Terminal) ReadKey() (Key, error) {
	shown := false
	if t.cursorOn {
		t.write(CursorShow)
		shown = true
	}
	defer func() {
		if shown {
			t.write(CursorHide)
		}
	}()
	for {
		if k, n, ok := Decode(t.buf, true); ok {
			t.buf = t.buf[n:]
			return k, nil
		}
		wait := BlinkInterval
		if len(t.buf) > 0 {
			wait = escapeTimeout
		}
		ready, err := waitReadable(t.fd, wait)
		if err != nil {
			return Key{}, err
		}
		if !ready {
			if len(t.buf) > 0 {
				k, n, _ := Decode(t.buf, false)
				t.buf = t.buf[n:]
				return k, nil
			}
			select {
			case <-t.resized:
				return Key{Type: KeyUnknown}, ErrResized
			default:
			}
			if t.cursorOn {
				shown = !shown
				if shown {
					t.write(CursorShow)
				} else {
					t.write(CursorHide)
				}
			}
			continue
		}
		var chunk [256]byte
		n, err := syscall.Read(t.fd, chunk[:])
		if err == syscall.EINTR || err == syscall.EAGAIN {
			continue
		}
		if err != nil {
			return Key{}, err
		}
		if n == 0 {
			return Key{}, io.EOF
		}
		t.buf = append(t.buf, chunk[:n]...)
	}
}

var ErrResized = errors.New("terminal resized")
