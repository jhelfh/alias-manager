package store

import (
	"errors"
	"fmt"
	"strings"
)

type Alias struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

var (
	ErrInvalidName    = errors.New("invalid alias name")
	ErrInvalidCommand = errors.New("invalid command")
	ErrExists         = errors.New("alias already exists")
	ErrNotFound       = errors.New("alias not found")
)

const nameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-.@+:,%^"

func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: empty", ErrInvalidName)
	}
	if len(name) > 64 {
		return fmt.Errorf("%w %q: longer than 64 characters", ErrInvalidName, name)
	}
	if name[0] == '-' {
		return fmt.Errorf("%w %q: must not start with -", ErrInvalidName, name)
	}
	for _, r := range name {
		if !strings.ContainsRune(nameChars, r) {
			return fmt.Errorf("%w %q: allowed letters, digits and _ - . @ + : , %% ^", ErrInvalidName, name)
		}
	}
	return nil
}

func ValidateCommand(command string) error {
	if strings.TrimSpace(command) == "" {
		return fmt.Errorf("%w: empty", ErrInvalidCommand)
	}
	if strings.ContainsAny(command, "\x00\n\r") {
		return fmt.Errorf("%w: must be a single line", ErrInvalidCommand)
	}
	return nil
}

func (a Alias) Validate() error {
	if err := ValidateName(a.Name); err != nil {
		return err
	}
	return ValidateCommand(a.Command)
}
