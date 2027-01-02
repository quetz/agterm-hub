package config

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "csh", "tcsh"}
	// interpreters run a script that is installed as a program. The name can have a version, and a framework of macOS
	// writes its own with a capital.
	interpreters = regexp.MustCompile(`(?i)^(node|nodejs|python|pypy|ruby|perl|php|lua|luajit|tclsh)(\d+(\.\d+)*)?$`)
	// runners have commands of their own, so only a full path is a script there
	runners = []string{"bun", "deno"}
)

// Program names what runs in a pane by its arguments: the program, or the script behind its shell or its interpreter. No
// other argument counts, since a prompt or a path can name an agent too.
func Program(args []string) string {
	if words := started(args); len(words) > 0 {
		return filepath.Base(words[0])
	}
	return ""
}

// ProgramOf is the program that a line for a shell starts, "" for none. It goes by the rule of Program, so that a command
// of the settings and what runs of it have the same name.
func ProgramOf(line string) string { return Program(Command(line)) }

// started is the program that counts with its own arguments, without the shell or the interpreter before it.
func started(args []string) []string {
	if len(args) < 2 {
		return args
	}
	head, next := filepath.Base(args[0]), args[1]
	shell := slices.Contains(shells, head)
	switch {
	case shell && len(args) > 2 && strings.HasPrefix(next, "-") && !strings.HasPrefix(next, "--") && strings.HasSuffix(next, "c"):
		return started(Command(args[2]))
	case next == "" || strings.HasPrefix(next, "-"):
		return args
	case shell, interpreters.MatchString(head), slices.Contains(runners, head) && filepath.IsAbs(next):
		return args[1:]
	}
	return args
}

// Beside is the command of the settings for Codex or agy that runs with these arguments, by the name codex or agy, and ""
// when none does. One program can start several agents by its arguments. Then the command that fits best counts, and in
// doubt it is the one that supervises or works. home is as in Fits.
func (s Settings) Beside(args []string, home string) string {
	words := inHome(started(args), home)
	res, best := "", 0
	for _, other := range []struct{ name, line string }{{"codex", "codex"}, {"codex", s.Codex}, {"agy", "agy"}, {"agy", s.Agy}} {
		if n := fits(other.line, words, home); n > best {
			res, best = other.name, n
		}
	}
	// each round asks this of every pane, and most have neither of the two
	if res == "" || fits(s.SupervisorCommand, words, home) >= best {
		return ""
	}
	for _, own := range s.Accounts(home) {
		if fits(own.Line, words, home) >= best {
			return ""
		}
	}
	return res
}

// Fits is how well the arguments of a process fit a command of the settings, 0 when it is another one. Each word that both
// begin with counts, then the same path and not only the same name, then a command that has no other words. The user can
// start one by hand without its options or with others, but a plain word such as the claude of "work claude" says what runs.
// home stands for ~ and $HOME at the start of a word, and "" leaves them as they are.
func Fits(line string, args []string, home string) int {
	return fits(line, inHome(started(args), home), home)
}

// fits is Fits for what started gives with its home folder put in, which is the same for each command that a process is compared with.
func fits(line string, running []string, home string) int {
	words := started(inHome(Command(line), home))
	if len(words) == 0 || len(running) == 0 || filepath.Base(words[0]) != filepath.Base(running[0]) {
		return 0
	}
	same, path := 1, 0
	if words[0] == running[0] {
		path = 2
	}
	for same < min(len(words), len(running)) && words[same] == running[same] {
		same++
	}
	if same == len(words) {
		return 4*same + path + 1
	}
	head := filepath.Base(words[0])
	switch {
	case interpreters.MatchString(head), slices.Contains(runners, head):
		// what it runs stands somewhere in its options, so a part of them says nothing
		return 0
	case !strings.HasPrefix(words[same], "-") && !strings.HasPrefix(words[same-1], "-"):
		return 0
	}
	// an option says nothing when what follows it differs, such as the name of another model
	for same > 1 && strings.HasPrefix(words[same-1], "-") {
		same--
	}
	return 4*same + path
}

// inHome puts the home folder in as a shell does, which a process no longer shows. Nothing else of a shell is filled in.
func inHome(words []string, home string) []string {
	if home == "" {
		return words
	}
	res := slices.Clone(words)
	for i, word := range res {
		for _, prefix := range []string{"~/", "$HOME/"} {
			if rest, ok := strings.CutPrefix(word, prefix); ok {
				res[i] = filepath.Join(home, rest)
			}
		}
	}
	return res
}
