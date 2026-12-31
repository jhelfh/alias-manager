package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jhelfh/alias-manager/internal/store"
)

const (
	HookPath     = "/usr/share/alias-manager/hook.bash"
	BeginMarker  = "# >>> alias-manager >>>"
	EndMarker    = "# <<< alias-manager <<<"
	decisionFile = "setup"
)

type Result int

const (
	Installed Result = iota
	AlreadyInstalled
)

type Decision string

const (
	Undecided Decision = ""
	Enabled   Decision = "enabled"
	Declined  Decision = "declined"
)

var (
	ErrSymlink     = errors.New("~/.bashrc is a symlink and was not modified")
	ErrBrokenBlock = errors.New("~/.bashrc contains an incomplete or duplicated alias-manager block")
	ErrNotRegular  = errors.New("~/.bashrc is not a regular file")
)

func Block(hookPath string) string {
	return BeginMarker + "\n" +
		"if [ -r " + store.Quote(hookPath) + " ]; then\n" +
		"    . " + store.Quote(hookPath) + "\n" +
		"fi\n" +
		EndMarker + "\n"
}

func DefaultBashrc() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".bashrc"), nil
}

func Status(content string) (bool, error) {
	begins := strings.Count(content, BeginMarker)
	ends := strings.Count(content, EndMarker)
	switch {
	case begins == 0 && ends == 0:
		return false, nil
	case begins == 1 && ends == 1 && strings.Index(content, BeginMarker) < strings.Index(content, EndMarker):
		return true, nil
	default:
		return false, ErrBrokenBlock
	}
}

func Install(bashrc, hookPath string, now time.Time) (Result, string, error) {
	info, err := os.Lstat(bashrc)
	if errors.Is(err, os.ErrNotExist) {
		return Installed, "", store.WriteAtomic(bashrc, []byte(Block(hookPath)), 0o644)
	}
	if err != nil {
		return 0, "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return 0, "", ErrSymlink
	}
	if !info.Mode().IsRegular() {
		return 0, "", ErrNotRegular
	}
	data, err := os.ReadFile(bashrc)
	if err != nil {
		return 0, "", err
	}
	content := string(data)
	present, err := Status(content)
	if err != nil {
		return 0, "", err
	}
	if present {
		return AlreadyInstalled, "", nil
	}
	backup, err := writeBackup(bashrc, data, info.Mode().Perm(), now)
	if err != nil {
		return 0, "", fmt.Errorf("backup failed, ~/.bashrc not modified: %w", err)
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if content != "" {
		content += "\n"
	}
	content += Block(hookPath)
	if err := store.WriteAtomic(bashrc, []byte(content), info.Mode().Perm()); err != nil {
		return 0, backup, err
	}
	return Installed, backup, nil
}

func writeBackup(bashrc string, data []byte, perm os.FileMode, now time.Time) (string, error) {
	base := bashrc + ".alias-manager-backup." + now.Format("20060102-150405")
	for i := 0; i < 100; i++ {
		name := base
		if i > 0 {
			name += "-" + strconv.Itoa(i)
		}
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(name)
			return "", err
		}
		if err := f.Sync(); err != nil {
			f.Close()
			os.Remove(name)
			return "", err
		}
		return name, f.Close()
	}
	return "", errors.New("too many backups with the same timestamp")
}

func ReadDecision(configDir string) (Decision, error) {
	data, err := os.ReadFile(filepath.Join(configDir, decisionFile))
	if errors.Is(err, os.ErrNotExist) {
		return Undecided, nil
	}
	if err != nil {
		return Undecided, err
	}
	switch d := Decision(strings.TrimSpace(string(data))); d {
	case Enabled, Declined:
		return d, nil
	default:
		return Undecided, nil
	}
}

func WriteDecision(configDir string, d Decision) error {
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return err
	}
	return store.WriteAtomic(filepath.Join(configDir, decisionFile), []byte(string(d)+"\n"), 0o600)
}
