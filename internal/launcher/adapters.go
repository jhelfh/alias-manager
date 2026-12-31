package launcher

import "strings"

type Adapter struct {
	Name     string
	Binaries []string
	Args     func(cmd []string) []string
}

func after(prefix ...string) func([]string) []string {
	return func(cmd []string) []string {
		return append(append([]string(nil), prefix...), cmd...)
	}
}

func shellString(cmd []string) string {
	q := make([]string, len(cmd))
	for i, c := range cmd {
		q[i] = "'" + strings.ReplaceAll(c, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

var (
	xdgTerminalExec = Adapter{Name: "xdg-terminal-exec", Binaries: []string{"xdg-terminal-exec"}, Args: after()}
	gnomeWrapper    = Adapter{Name: "gnome-terminal.wrapper", Binaries: []string{"gnome-terminal.wrapper"}, Args: after("-e")}
	xtermStyle      = Adapter{Name: "x-terminal-emulator", Args: after("-e")}
)

var Known = []Adapter{
	{Name: "ptyxis", Binaries: []string{"ptyxis"}, Args: after("--new-window", "--")},
	{Name: "gnome-terminal", Binaries: []string{"gnome-terminal"}, Args: after("--wait", "--")},
	{Name: "konsole", Binaries: []string{"konsole"}, Args: after("-e")},
	{Name: "kitty", Binaries: []string{"kitty"}, Args: after()},
	{Name: "alacritty", Binaries: []string{"alacritty"}, Args: after("-e")},
	{Name: "foot", Binaries: []string{"foot"}, Args: after()},
	{Name: "wezterm", Binaries: []string{"wezterm"}, Args: after("start", "--")},
	{Name: "xfce4-terminal", Binaries: []string{"xfce4-terminal"}, Args: after("-x")},
	{Name: "mate-terminal", Binaries: []string{"mate-terminal"}, Args: after("-x")},
	{Name: "terminator", Binaries: []string{"terminator"}, Args: after("-x")},
	{Name: "tilix", Binaries: []string{"tilix"}, Args: func(cmd []string) []string { return []string{"-e", shellString(cmd)} }},
	{Name: "xterm", Binaries: []string{"xterm"}, Args: after("-e")},
}

func byBinary(name string) (Adapter, bool) {
	if name == "gnome-terminal.wrapper" {
		return gnomeWrapper, true
	}
	for _, a := range Known {
		for _, b := range a.Binaries {
			if b == name {
				return a, true
			}
		}
	}
	return Adapter{}, false
}
