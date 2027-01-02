package config

import (
	"path/filepath"
	"slices"
)

// NameOf is the name of the program that a command line starts, "" for none.
func NameOf(line string) string {
	if words := Command(line); len(words) > 0 {
		return filepath.Base(words[0])
	}
	return ""
}

// Program is the command of the settings that runs with these arguments, by the name of its program, and "" for any other
// one. It is the program itself or the script it runs. No other argument counts, since a prompt or a path can name an
// agent too.
func (s Settings) Program(args []string) string {
	if len(args) == 0 {
		return ""
	}
	names := []string{filepath.Base(args[0])}
	switch {
	case len(args) > 2 && args[1] == "-c":
		names = append(names, NameOf(args[2]))
	case len(args) > 1:
		names = append(names, filepath.Base(args[1]))
	}
	known := []string{"claude", "codex", "agy", NameOf(s.SupervisorCommand), NameOf(s.Codex), NameOf(s.Agy)}
	for _, own := range s.Accounts("") {
		known = append(known, own.Name)
	}
	for _, name := range names {
		if name != "" && slices.Contains(known, name) {
			return name
		}
	}
	return ""
}

// Beside is the second agent that runs with these arguments, by the name codex or agy, and "" when none does.
func (s Settings) Beside(args []string) string {
	switch s.Program(args) {
	case "":
		return ""
	case "codex", NameOf(s.Codex):
		return "codex"
	case "agy", NameOf(s.Agy):
		return "agy"
	}
	return ""
}
