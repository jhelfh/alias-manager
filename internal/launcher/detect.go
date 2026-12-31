package launcher

import (
	"os/exec"
	"path/filepath"
)

type Candidate struct {
	Adapter Adapter
	Path    string
	Reason  string
}

func (c Candidate) Argv(cmd []string) []string {
	return append([]string{c.Path}, c.Adapter.Args(cmd)...)
}

type System struct {
	LookPath     func(string) (string, error)
	EvalSymlinks func(string) (string, error)
}

func Host() System {
	return System{LookPath: exec.LookPath, EvalSymlinks: filepath.EvalSymlinks}
}

func (s System) Candidates() []Candidate {
	var out []Candidate
	seen := map[string]bool{}
	add := func(c Candidate) {
		key := c.Adapter.Name + "\x00" + c.Path
		if !seen[key] {
			seen[key] = true
			out = append(out, c)
		}
	}
	if p, err := s.LookPath("xdg-terminal-exec"); err == nil {
		add(Candidate{Adapter: xdgTerminalExec, Path: p, Reason: "user default (xdg-terminal-exec)"})
	}
	if p, err := s.LookPath("x-terminal-emulator"); err == nil {
		target, err := s.EvalSymlinks(p)
		if err != nil {
			target = p
		}
		if a, ok := byBinary(filepath.Base(target)); ok {
			add(Candidate{Adapter: a, Path: target, Reason: "system default (x-terminal-emulator -> " + target + ")"})
		} else {
			add(Candidate{Adapter: xtermStyle, Path: p, Reason: "system default (x-terminal-emulator -> " + target + ")"})
		}
	}
	for _, a := range Known {
		for _, b := range a.Binaries {
			if p, err := s.LookPath(b); err == nil {
				if r, err := s.EvalSymlinks(p); err == nil {
					p = r
				}
				add(Candidate{Adapter: a, Path: p, Reason: "installed"})
				break
			}
		}
	}
	return out
}
