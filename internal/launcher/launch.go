package launcher

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var (
	ErrNoGraphicalSession = errors.New("no graphical session (DISPLAY and WAYLAND_DISPLAY are not set)")
	ErrNoTerminal         = errors.New("no supported terminal emulator found")
)

type Attempt struct {
	Candidate Candidate
	Err       error
}

type LaunchError struct {
	Attempts []Attempt
}

func (e *LaunchError) Error() string {
	if len(e.Attempts) == 0 {
		return ErrNoTerminal.Error()
	}
	var b strings.Builder
	b.WriteString("could not open a terminal window:")
	for _, a := range e.Attempts {
		fmt.Fprintf(&b, "\n  %s (%s): %v", a.Candidate.Adapter.Name, a.Candidate.Path, a.Err)
	}
	return b.String()
}

type Options struct {
	System  System
	Environ []string
	Command []string
	Timeout time.Duration
	Dir     string
}

func ReadyFile(dir string) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("alias-manager-ready-%d-%s", os.Getpid(), hex.EncodeToString(b[:]))), nil
}

func RuntimeDir(environ []string) string {
	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, "XDG_RUNTIME_DIR="); ok && filepath.IsAbs(v) {
			if fi, err := os.Stat(v); err == nil && fi.IsDir() {
				return v
			}
		}
	}
	return os.TempDir()
}

func Launch(o Options) (Candidate, error) {
	if !HasGraphicalSession(o.Environ) {
		return Candidate{}, ErrNoGraphicalSession
	}
	if o.Timeout == 0 {
		o.Timeout = 10 * time.Second
	}
	if o.Dir == "" {
		o.Dir = RuntimeDir(o.Environ)
	}
	env := Sanitize(o.Environ)
	failure := &LaunchError{}
	for _, c := range o.System.Candidates() {
		ready, err := ReadyFile(o.Dir)
		if err != nil {
			return Candidate{}, err
		}
		cmd := append(append([]string(nil), o.Command...), "--ready="+ready)
		err = try(c, cmd, env, ready, o.Timeout)
		os.Remove(ready)
		if err == nil {
			return c, nil
		}
		failure.Attempts = append(failure.Attempts, Attempt{Candidate: c, Err: err})
		if errors.Is(err, errTimeout) {
			break
		}
	}
	return Candidate{}, failure
}

var errTimeout = errors.New("window did not start alias-manager in time")

func try(c Candidate, cmd, env []string, ready string, timeout time.Duration) error {
	argv := c.Argv(cmd)
	p := exec.Command(argv[0], argv[1:]...)
	p.Env = env
	p.Stdin, p.Stdout, p.Stderr = nil, nil, nil
	p.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := p.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- p.Wait() }()
	deadline := time.After(timeout)
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		if _, err := os.Stat(ready); err == nil {
			return nil
		}
		select {
		case err := <-exited:
			exited = nil
			if _, serr := os.Stat(ready); serr == nil {
				return nil
			}
			if err != nil {
				return fmt.Errorf("terminal exited: %v", err)
			}
		case <-deadline:
			return errTimeout
		case <-tick.C:
		}
	}
}

func SignalReady(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}
