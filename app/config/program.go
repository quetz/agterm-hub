package config

import (
	"path/filepath"
	"slices"
)

var (
	shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish"}
	// runtimes run a script that is installed as a program, which they are given with its full path
	runtimes = []string{"node", "bun", "deno", "python", "python3", "ruby"}
)

// Program names what runs in a pane by its arguments: the program, or the script behind its shell or its runtime. No
// other argument counts, since a prompt or a path can name an agent too.
func Program(args []string) string {
	if len(args) == 0 {
		return ""
	}
	head := filepath.Base(args[0])
	if len(args) < 2 {
		return head
	}
	switch {
	case slices.Contains(shells, head) && args[1] == "-c" && len(args) > 2:
		return ProgramOf(args[2])
	case slices.Contains(shells, head), slices.Contains(runtimes, head) && filepath.IsAbs(args[1]):
		return filepath.Base(args[1])
	}
	return head
}

// ProgramOf is the program that a line for a shell starts, "" for none.
func ProgramOf(line string) string {
	if words := Command(line); len(words) > 0 {
		return filepath.Base(words[0])
	}
	return ""
}
