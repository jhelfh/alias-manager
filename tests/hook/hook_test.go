package hook_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jhelfh/alias-manager/internal/store"
)

type env struct {
	t     *testing.T
	home  string
	dir   string
	steps int
}

func newEnv(t *testing.T) *env {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "alias-manager")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return &env{t: t, home: home, dir: dir}
}

func hookPath(t *testing.T) string {
	p, err := filepath.Abs("../../share/hook.bash")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *env) publish(aliases ...store.Alias) string {
	e.steps++
	name := filepath.Join(e.home, "step"+strconv.Itoa(e.steps)+".bash")
	if err := os.WriteFile(name, []byte(store.Export(aliases)), 0o600); err != nil {
		e.t.Fatal(err)
	}
	return "cp " + store.Quote(name) + " " + store.Quote(filepath.Join(e.dir, store.ExportFile)) +
		"; echo " + strconv.Itoa(e.steps) + " > " + store.Quote(filepath.Join(e.dir, store.GenerationFile))
}

func (e *env) raw(content string) string {
	e.steps++
	name := filepath.Join(e.home, "raw"+strconv.Itoa(e.steps))
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		e.t.Fatal(err)
	}
	return "cp " + store.Quote(name) + " " + store.Quote(filepath.Join(e.dir, store.ExportFile)) +
		"; echo " + strconv.Itoa(e.steps) + " > " + store.Quote(filepath.Join(e.dir, store.GenerationFile))
}

func (e *env) run(lines ...string) string {
	e.t.Helper()
	cmd := exec.Command("bash", "--norc", "--noprofile", "-i")
	cmd.Env = []string{"HOME=" + e.home, "PATH=" + os.Getenv("PATH"), "TERM=dumb", "PS1=", "PS2="}
	cmd.Dir = e.home
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\nexit\n")
	out, err := cmd.Output()
	if err != nil {
		e.t.Fatalf("bash: %v\n%s", err, out)
	}
	return string(out)
}

func (e *env) source() string {
	return ". " + store.Quote(hookPath(e.t))
}

func show(name string) string {
	return `printf '%s=[%s]\n' ` + name + ` "${BASH_ALIASES[` + name + `]-UNSET}"`
}

func expect(t *testing.T, out string, want ...string) {
	t.Helper()
	got := strings.Split(strings.TrimSpace(out), "\n")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAppliesAndUpdates(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		e.source(),
		e.publish(store.Alias{Name: "ll", Command: "ls -la"}),
		show("ll"),
		e.publish(store.Alias{Name: "ll", Command: "ls -alh"}, store.Alias{Name: "gs", Command: "git status"}),
		show("ll"), show("gs"),
		e.publish(store.Alias{Name: "gs", Command: "git status"}),
		show("ll"),
	)
	expect(t, out, "ll=[ls -la]", "ll=[ls -alh]", "gs=[git status]", "ll=[UNSET]")
}

func TestRestoresUserAlias(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		"alias ll='ls --mine'",
		e.source(),
		e.publish(store.Alias{Name: "ll", Command: "ls -la"}),
		show("ll"),
		e.publish(store.Alias{Name: "ll", Command: "ls -A"}),
		show("ll"),
		e.publish(),
		show("ll"),
	)
	expect(t, out, "ll=[ls -la]", "ll=[ls -A]", "ll=[ls --mine]")
}

func TestBrokenExportKeepsAliases(t *testing.T) {
	e := newEnv(t)
	good := e.publish(store.Alias{Name: "ll", Command: "ls -la"})
	full := store.Export([]store.Alias{{Name: "ll", Command: "BROKEN"}})
	out := e.run(
		e.source(),
		good,
		show("ll"),
		e.raw(strings.TrimSuffix(full, store.ExportSentinel+"\n")),
		show("ll"),
		e.raw("__alias_manager_export=( 'unterminated\n"+store.ExportSentinel+"\n"),
		show("ll"),
		e.raw("__alias_manager_export=( 'odd' )\n"+store.ExportSentinel+"\n"),
		show("ll"),
		"rm "+store.Quote(filepath.Join(e.dir, store.ExportFile))+"; echo 99 > "+store.Quote(filepath.Join(e.dir, store.GenerationFile)),
		show("ll"),
	)
	expect(t, out, "ll=[ls -la]", "ll=[ls -la]", "ll=[ls -la]", "ll=[ls -la]", "ll=[ls -la]")
}

func TestSameGenerationIsNotReapplied(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		e.source(),
		e.publish(store.Alias{Name: "ll", Command: "ls -la"}),
		"alias ll='manual'",
		show("ll"),
		"true",
		show("ll"),
	)
	expect(t, out, "ll=[manual]", "ll=[manual]")
}

func TestKeepsExitStatusForOtherHandlers(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		"PROMPT_COMMAND='__seen=$?'",
		e.source(),
		e.publish(store.Alias{Name: "ll", Command: "ls"}),
		"(exit 7)",
		`echo "seen=$__seen last=$?"`,
	)
	expect(t, out, "seen=7 last=7")
}

func TestStringPromptCommandPreserved(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		"PROMPT_COMMAND='__other=$((__other+1))'",
		e.source(),
		e.source(),
		"unset __alias_manager_hook_loaded; "+e.source(),
		`echo "$PROMPT_COMMAND"`,
		`(( __other > 0 )) && echo other_ran`,
	)
	expect(t, out, "__alias_manager_prompt;__other=$((__other+1))", "other_ran")
}

func TestArrayPromptCommandPreserved(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		"PROMPT_COMMAND=('__a=1' '__b=2')",
		e.source(),
		"unset __alias_manager_hook_loaded; "+e.source(),
		`printf '%s|' "${PROMPT_COMMAND[@]}"; echo`,
		`echo "$__a$__b"`,
	)
	expect(t, out, "__alias_manager_prompt|__a=1|__b=2|", "12")
}

func TestCommandsAreNotExecuted(t *testing.T) {
	e := newEnv(t)
	marker := filepath.Join(e.home, "pwned")
	cmdText := "echo $(touch " + marker + ") `touch " + marker + "`; touch " + marker
	out := e.run(
		e.source(),
		e.publish(store.Alias{Name: "x", Command: cmdText}),
		show("x"),
	)
	expect(t, out, "x=["+cmdText+"]")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("command executed")
	}
}

func TestAliasActuallyWorks(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		e.source(),
		e.publish(store.Alias{Name: "hi", Command: "echo hello"}),
		"hi world",
	)
	expect(t, out, "hello world")
}

func TestNonInteractiveIsNoop(t *testing.T) {
	out, err := exec.Command("bash", "--norc", "--noprofile", "-c", ". "+store.Quote(hookPath(t))+`; echo "[${PROMPT_COMMAND-}][${__alias_manager_hook_loaded-}]"`).Output()
	if err != nil {
		t.Fatal(err)
	}
	expect(t, string(out), "[][]")
}

func TestRelativeXDGIgnored(t *testing.T) {
	e := newEnv(t)
	out := e.run(
		"XDG_CONFIG_HOME=relative; "+e.source(),
		`echo "$__alias_manager_dir"`,
	)
	expect(t, out, filepath.Join(e.home, ".config", "alias-manager"))
}
