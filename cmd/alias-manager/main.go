package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/jhelfh/alias-manager/internal/setup"
	"github.com/jhelfh/alias-manager/internal/store"
	"github.com/jhelfh/alias-manager/internal/term"
	"github.com/jhelfh/alias-manager/internal/ui"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	for _, a := range args {
		switch a {
		case "--version", "-V":
			fmt.Println("alias-manager " + version)
			return 0
		case "--help", "-h":
			fmt.Println(usage)
			return 0
		case "--here", "--tui":
		default:
			fmt.Fprintf(os.Stderr, "%salias-manager: unknown option %s%s\n%s\n", term.Red, a, term.Reset, usage)
			return 2
		}
	}
	return runHere()
}

const usage = `usage: alias-manager [--here] [--version]

  --here     run in the current terminal
  --version  print version`

func runHere() int {
	dir, err := store.DefaultDir()
	if err != nil {
		return fail(err)
	}
	bashrc, err := setup.DefaultBashrc()
	if err != nil {
		return fail(err)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return fail(term.ErrNotTerminal)
	}
	model := ui.NewModel(ui.Config{
		Store:    store.New(dir),
		Version:  strings.TrimPrefix(version, "v"),
		Bashrc:   bashrc,
		HookPath: setup.HookPath,
	})
	t, err := term.Open(os.Stdin, os.Stdout)
	if err != nil {
		return fail(err)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Restore()
			panic(r)
		}
	}()
	err = ui.Run(t, model)
	t.Restore()
	if err != nil {
		return fail(err)
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintf(os.Stderr, "%salias-manager: %v%s\n", term.Red, err, term.Reset)
	return 1
}
