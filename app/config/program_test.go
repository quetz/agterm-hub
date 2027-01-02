package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProgram(t *testing.T) {
	for want, all := range map[string][][]string{
		"": {nil, {"/bin/sh", "-c", ""}, {"/bin/sh", "-c", "env A=1"}},
		"claude2": {{"claude2"}, {"/bin/sh", "/usr/local/bin/claude2", "--resume", "x"}, {"/bin/bash", "-c", "exec env A=1 '/opt/claude2' --x"},
			{"/bin/sh", "-c", `A="a b" '/opt/a folder/claude2' --x`}, {"node", "/usr/local/bin/claude2", "--resume"}, {"node", "claude2"}, {"python3.13", "claude2"},
			{"/opt/Python.app/Contents/MacOS/Python", "/usr/local/bin/claude2", "-p"}, {"perl", "/opt/claude2"}, {"tcsh", "-c", "claude2 x"}, {"csh", "-c", "node /opt/claude2"},
			{"/bin/zsh", "-lc", "claude2"}, {"bun", "/opt/claude2"}},
		"vim":  {{"/usr/bin/vim", "/home/user/claude"}, {"vim", "claude"}},
		"cat":  {{"/bin/sh", "-c", "cat claude"}},
		"zsh":  {{"/bin/zsh"}, {"zsh", "-l"}},
		"node": {{"node"}, {"node", "--inspect", "/usr/local/bin/claude"}, {"node", "-e", "claude"}},
		"bun":  {{"bun", "run", "claude"}},
	} {
		for _, args := range all {
			assert.Equal(t, want, Program(args), "%v", args)
		}
	}
}

func TestProgramOf_IsTheNameOfWhatRuns(t *testing.T) {
	for line, want := range map[string]string{
		"": "", "claude 'x": "", "work claude": "work", "env A=1 node /opt/tools/cli.js --fast": "cli.js", "python3 -m agent": "python3",
	} {
		assert.Equal(t, want, ProgramOf(line), line)
		assert.Equal(t, want, Program([]string{"/bin/sh", "-c", line}), line)
	}
}

func TestSettings_Beside(t *testing.T) {
	wrapped := Settings{Claude: []string{"claude"}, SupervisorCommand: "work claude", Codex: "work codex", Agy: "work agy --fast"}
	account := Settings{Claude: []string{"claude", "work claude=/some/folder"}, Codex: "work codex", Agy: "agy"}
	optional := Settings{Claude: []string{"claude", "work second --fast"}, SupervisorCommand: "work claude --fast", Codex: "work codex --fast", Agy: "agy"}
	plain := Settings{Claude: []string{"claude"}, SupervisorCommand: "work --model opus", Codex: "work", Agy: "agy"}
	home := Settings{Claude: []string{"/opt/bin/work"}, Codex: "~/bin/work"}
	script := Settings{Claude: []string{"claude"}, Codex: "/opt/tools/codex-session.py", Agy: "agy"}
	for _, tt := range []struct {
		name string
		set  Settings
		args []string
		want string
	}{
		{"the supervisor", wrapped, []string{"/bin/sh", "/opt/work", "claude", "--effort", "low"}, ""},
		{"codex behind the same wrapper", wrapped, []string{"/bin/sh", "/opt/work", "codex", "resume"}, "codex"},
		{"agy behind it", wrapped, []string{"work", "agy", "--fast"}, "agy"},
		{"as a line of a shell", wrapped, []string{"zsh", "-c", "exec work codex"}, "codex"},
		{"agy without its option", wrapped, []string{"work", "agy"}, "agy"},
		{"agy with another option", wrapped, []string{"work", "agy", "--other"}, "agy"},
		{"codex without its option", optional, []string{"sh", "/opt/work", "codex"}, "codex"},
		{"codex with another option", optional, []string{"work", "codex", "resume"}, "codex"},
		{"the supervisor without its option", optional, []string{"work", "claude"}, ""},
		{"an account without its option", optional, []string{"work", "second", "codex"}, ""},
		{"only the wrapper", optional, []string{"work"}, ""},
		{"with other arguments", wrapped, []string{"work", "--help"}, ""},
		{"a prompt that names one", wrapped, []string{"work", "claude", "codex"}, ""},
		{"an account", account, []string{"work", "claude", "work", "codex"}, ""},
		{"codex beside an account", account, []string{"python3.13", "/opt/work", "codex"}, "codex"},
		{"the longer command", plain, []string{"work", "--model", "opus", "--effort", "low"}, ""},
		{"the shorter one", plain, []string{"work", "--model", "gpt"}, "codex"},
		{"codex by its own name", wrapped, []string{"node", "/usr/local/bin/codex"}, "codex"},
		{"agy by its own name", wrapped, []string{"agy", "claude"}, "agy"},
		{"a prompt for claude", wrapped, []string{"claude", "codex"}, ""},
		{"another program", wrapped, []string{"vim", "codex"}, ""},
		{"claude behind the wrapper of codex alone", Settings{Codex: "work codex"}, []string{"work", "claude"}, ""},
		{"codex in the home folder", home, []string{"/home/user/bin/work"}, "codex"},
		{"claude of the same name elsewhere", home, []string{"/opt/bin/work"}, ""},
		{"codex in a framework of python", script, []string{"/opt/Python.app/Contents/MacOS/Python", "/opt/tools/codex-session.py", "resume", "x"}, "codex"},
		{"codex in a python of a version", script, []string{"/usr/bin/python3.13", "/opt/tools/codex-session.py"}, "codex"},
		{"a shell", wrapped, nil, ""},
		{"one command for both", Settings{SupervisorCommand: "work", Codex: "work"}, []string{"work"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.set.Beside(tt.args, "/home/user")) })
	}
}

func TestFits(t *testing.T) {
	for _, tt := range []struct {
		name, line string
		args       []string
		want       bool
	}{
		{"other arguments after it", "work claude", []string{"sh", "/opt/work", "claude", "--resume", "x"}, true},
		{"another plain word", "work claude", []string{"work", "codex"}, false},
		{"only the wrapper", "work claude", []string{"work"}, false},
		{"without its option", "claude2 --fast", []string{"claude2"}, true},
		{"another value of an option", "claude --model opus", []string{"claude", "--model", "sonnet"}, true},
		{"a module", "python3 -m agent", []string{"python3", "-m", "agent", "x"}, true},
		{"another module", "python3 -m agent", []string{"python3", "-m", "http.server"}, false},
		{"a script in the home folder", "python3 -u ~/agent.py", []string{"python3", "-u", "/home/user/agent.py"}, true},
		{"one by the variable", "python3 -u $HOME/agent.py", []string{"python3", "-u", "/home/user/agent.py"}, true},
		{"the same path in another folder", "python3 -u ~/bin/agent.py", []string{"python3", "-u", "/tmp/bin/agent.py"}, false},
		{"an argument in another folder", "work ~/one", []string{"work", "/tmp/one"}, false},
		{"nothing set", "", []string{"claude"}, false},
		{"a shell", "claude", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Fits(tt.line, tt.args, "/home/user") > 0) })
	}
}
