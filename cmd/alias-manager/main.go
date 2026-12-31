package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jhelfh/alias-manager/internal/launcher"
	"github.com/jhelfh/alias-manager/internal/setup"
	"github.com/jhelfh/alias-manager/internal/store"
	"github.com/jhelfh/alias-manager/internal/term"
	"github.com/jhelfh/alias-manager/internal/ui"
)

var version = "dev"

const usage = `usage: alias-manager [--here] [--version]

  (no option)  open Alias Manager in a new window of your terminal
  --here       run in the current terminal (SSH, TTY, fallback)
  --version    print version`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	here, tui, ready := false, false, ""
	for _, a := range args {
		switch {
		case a == "--version" || a == "-V":
			fmt.Println("alias-manager " + version)
			return 0
		case a == "--help" || a == "-h":
			fmt.Println(usage)
			return 0
		case a == "--here":
			here = true
		case a == "--tui":
			tui = true
		case strings.HasPrefix(a, "--ready="):
			ready = strings.TrimPrefix(a, "--ready=")
		default:
			fmt.Fprintf(os.Stderr, "%salias-manager: unknown option %s%s\n%s\n", term.Red, a, term.Reset, usage)
			return 2
		}
	}
	if tui {
		launcher.SignalReady(ready)
		return runHere()
	}
	if here {
		return runHere()
	}
	return openWindow()
}

func openWindow() int {
	self, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	c, err := launcher.Launch(launcher.Options{
		System:  launcher.Host(),
		Environ: os.Environ(),
		Command: []string{self, "--tui"},
	})
	if err == nil {
		fmt.Printf("%s[ OK ] opened in %s%s\n", term.Green, c.Adapter.Name, term.Reset)
		return 0
	}
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	if errors.Is(err, launcher.ErrNoGraphicalSession) {
		if interactive {
			fmt.Printf("%s%v, running in this terminal%s\n", term.Green, err, term.Reset)
			return runHere()
		}
		return fail(fmt.Errorf("%v; run alias-manager --here from a terminal", err))
	}
	fmt.Fprintf(os.Stderr, "%salias-manager: %v%s\n", term.Red, err, term.Reset)
	if !interactive {
		fmt.Fprintln(os.Stderr, "run alias-manager --here from a terminal instead")
		return 1
	}
	fmt.Printf("%sRun in this terminal instead? [Y/n] %s", term.Green, term.Reset)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a == "" || a == "y" || a == "yes" {
		return runHere()
	}
	return 1
}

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
