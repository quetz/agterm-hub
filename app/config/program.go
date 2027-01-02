package config

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "csh", "tcsh"}
	// runners have commands of their own, so only a path is a script there
	runners = []string{"bun", "deno"}
	// interpreters run a script that is installed as a program. The name can have a version, and a framework of macOS
	// writes its own with a capital.
	interpreters = regexp.MustCompile(`(?i)^(node|nodejs|python|pypy|ruby|perl|php|lua|luajit|tclsh|expect)(\d+(\.\d+)*)?$`)

	// valueOptions take the next word with them, for an interpreter and, under "", for a wrapper
	valueOptions = map[string][]string{
		"":     {"--profile", "--account", "--config", "--model", "--env"},
		"node": {"-r", "--require", "--import", "--loader"}, "python": {"-W", "-X"}, "pypy": {"-W", "-X"},
		"ruby": {"-r", "-I"}, "perl": {"-I"}, "php": {"-d", "-c"}, "lua": {"-l"}, "luajit": {"-l"}, "bun": {"-r", "--preload"},
	}
	// codeOptions have the code itself after them in place of a script
	codeOptions = map[string][]string{
		"node": {"-e", "--eval", "-p", "--print"}, "python": {"-c"}, "pypy": {"-c"}, "ruby": {"-e"}, "perl": {"-e", "-E"},
		"php": {"-r"}, "lua": {"-e"}, "luajit": {"-e"}, "expect": {"-c"}, "bun": {"-e", "--eval"},
	}
)

// Program names what runs in a pane by its arguments: the program, or the script behind its shell or its interpreter. No
// other argument counts, since a prompt or a path can name an agent too.
func Program(args []string) string {
	if path := ProgramPath(args); path != "" {
		return filepath.Base(path)
	}
	return ""
}

// ProgramPath is what Program names, as it stands in the arguments.
func ProgramPath(args []string) string {
	if words, _ := started(args); len(words) > 0 {
		return words[0]
	}
	return ""
}

// ProgramOf is the program that a line for a shell starts, "" for none. It goes by the rule of Program, so that a command
// of the settings and what runs of it have the same name.
func ProgramOf(line string) string { return Program(Command(line)) }

// started is the program that counts with its own arguments, without the shell or the interpreter before it. That is the
// program itself when it runs no script, or one that only a shell can name, for which unknown is true.
func started(args []string) (words []string, unknown bool) {
	if len(args) == 0 {
		return nil, false
	}
	by := interpreter(args[0])
	if by == "" {
		return args, false
	}
	for i := 1; i < len(args); i++ {
		word, more := args[i], i+1 < len(args)
		switch {
		case word == "" || slices.Contains(codeOptions[by], word):
			return args, false
		case more && slices.Contains(shells, by) && strings.HasPrefix(word, "-") && !strings.HasPrefix(word, "--") && strings.HasSuffix(word, "c"):
			return started(Command(args[i+1]))
		case more && word == "-m" && strings.HasPrefix(by, "py"):
			if unfilled(args[i+1]) {
				return args, true
			}
			return args[i+1:], false
		case slices.Contains(valueOptions[by], word):
			i++
		case strings.HasPrefix(word, "-"):
		case unfilled(word):
			return args, true
		case slices.Contains(runners, by) && !isPath(word):
			return args, false
		default:
			return args[i:], false
		}
	}
	return args, false
}

// interpreter is the plain name of a shell or an interpreter, without its version, "" for another program.
func interpreter(program string) string {
	base := filepath.Base(program)
	if m := interpreters.FindStringSubmatch(base); m != nil {
		return strings.TrimSuffix(strings.ToLower(m[1]), "js")
	}
	if slices.Contains(shells, base) || slices.Contains(runners, base) {
		return base
	}
	return ""
}

func isPath(word string) bool {
	return filepath.IsAbs(word) || strings.HasPrefix(word, "./") || strings.HasPrefix(word, "../")
}

// unfilled tells whether only a shell can say what a word of the settings stands for. The hub never runs it to find out.
func unfilled(word string) bool { return strings.ContainsAny(word, "$`") }

// Beside is the command of the settings for Codex or agy that runs with these arguments, by the name codex or agy, and ""
// when none does. One program can start several agents by its arguments, and then the command that fits best counts. When
// that leaves it open, Codex and agy are what runs in the right pane, and the one that supervises or works in the left.
// home is as in Fits.
func (s Settings) Beside(args []string, home string, right bool) string {
	res, best := "", Fit{}
	for _, other := range []struct{ name, line string }{{"codex", "codex"}, {"codex", s.Codex}, {"agy", "agy"}, {"agy", s.Agy}} {
		if fit := Fits(other.line, args, home); fit.Compare(best) > 0 {
			res, best = other.name, fit
		}
	}
	// each round asks this of every pane, and most have neither of the two
	if res == "" {
		return ""
	}
	own := Fits(s.SupervisorCommand, args, home)
	for _, a := range s.Accounts(home) {
		if fit := Fits(a.Line, args, home); fit.Compare(own) > 0 {
			own = fit
		}
	}
	if n := own.Compare(best); n > 0 || n == 0 && !right {
		return ""
	}
	return res
}

// Fit is how well a process fits a command of the settings, by what counts first. The zero one is for another program.
type Fit struct {
	program int // 1 for the interpreter of a script that only a shell can name, 2 for the program
	path    int // 1 for the same absolute path
	word    int // the first plain word, which says what a wrapper starts: 0 for another, 1 for none in the command, 2 for the same
	args    int // all of the command: 0 when the process does not begin with them, 1 for none in the command, 2 when it does
}

// Any tells whether the process runs the program of the command at all.
func (f Fit) Any() bool { return f.program > 0 }

// Other tells whether the process runs that program with another word than the command, such as codex for "work claude".
func (f Fit) Other() bool { return f.program == 2 && f.word == 0 }

// Compare is above 0 when this one fits better.
func (f Fit) Compare(than Fit) int {
	return slices.Compare([]int{f.program, f.path, f.word, f.args}, []int{than.program, than.path, than.word, than.args})
}

// Fits is how well the arguments of a process fit a command of the settings. The program alone says whether they do, since
// the user can start one by hand with other arguments. The rest is there to choose between commands of one program. home
// stands for ~ and $HOME at the start of a word, and "" leaves them as they are.
func Fits(line string, args []string, home string) Fit {
	words, unknown := started(inHome(Command(line), home))
	runs, _ := started(args)
	runs = inHome(runs, home)
	if len(words) == 0 || len(runs) == 0 {
		return Fit{}
	}
	by := interpreter(words[0])
	if unknown {
		if by == interpreter(args[0]) {
			return Fit{program: 1}
		}
		return Fit{}
	}
	// without a script the interpreter is the program, and has other names on macOS
	if filepath.Base(words[0]) != filepath.Base(runs[0]) && (by == "" || by != interpreter(runs[0])) {
		return Fit{}
	}
	res := Fit{program: 2, word: 1, args: 1}
	if filepath.IsAbs(words[0]) && words[0] == runs[0] {
		res.path = 1
	}
	same := func(word, run string) bool { return word == run || unfilled(word) }
	if word := firstPlain(words); word != "" && !unfilled(word) {
		res.word = 0
		if word == firstPlain(runs) {
			res.word = 2
		}
	}
	if len(words) > 1 {
		res.args = 0
		if len(runs) >= len(words) && slices.EqualFunc(words[1:], runs[1:len(words)], same) {
			res.args = 2
		}
	}
	return res
}

// firstPlain is the first argument that is no option and no value of a known one. What follows it can be a prompt.
func firstPlain(words []string) string {
	for i := 1; i < len(words); i++ {
		if slices.Contains(valueOptions[""], words[i]) {
			i++
			continue
		}
		if !strings.HasPrefix(words[i], "-") {
			return words[i]
		}
	}
	return ""
}

// inHome puts the home folder in as a shell does, which a process no longer shows. Nothing else of a shell is filled in.
func inHome(words []string, home string) []string {
	if home == "" {
		return words
	}
	res := slices.Clone(words)
	for i, word := range res {
		for _, prefix := range []string{"~/", "$HOME/", "${HOME}/"} {
			if rest, ok := strings.CutPrefix(word, prefix); ok {
				res[i] = home + "/" + rest
			}
		}
	}
	return res
}
