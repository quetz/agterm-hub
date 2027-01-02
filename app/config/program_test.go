package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProgram(t *testing.T) {
	for want, all := range map[string][][]string{
		"": {nil, {"/bin/sh", "-c", ""}, {"/bin/sh", "-c", "env A=1"}},
		"claude2": {{"claude2"}, {"/bin/sh", "/usr/local/bin/claude2", "--resume", "x"}, {"/bin/bash", "-c", "exec env A=1 '/opt/claude2' --x"},
			{"/bin/sh", "-c", `A="a b" '/opt/a folder/claude2' --x`}, {"node", "/usr/local/bin/claude2", "--resume"}, {"node", "claude2"}, {"python3.13", "claude2"},
			{"/opt/Python.app/Contents/MacOS/Python", "/usr/local/bin/claude2", "-p"}, {"perl", "/opt/claude2"}, {"tcsh", "-c", "claude2 x"}, {"csh", "-c", "node /opt/claude2"},
			{"/bin/zsh", "-lc", "claude2"}, {"bun", "/opt/claude2"}, {"bun", "./claude2"}, {"deno", "../claude2"}, {"/usr/bin/expect", "/opt/claude2"}, {"expect", "-f", "/opt/claude2"},
			{"node", "--inspect", "-r", "/opt/hook.js", "/opt/claude2"}, {"python3", "-I", "-X", "dev", "/opt/claude2"}, {"ruby", "-I", "lib", "/opt/claude2"}, {"bash", "-e", "/opt/claude2"}},
		"vim":  {{"/usr/bin/vim", "/home/user/claude"}, {"vim", "claude"}},
		"cat":  {{"/bin/sh", "-c", "cat claude"}},
		"zsh":  {{"/bin/zsh"}, {"zsh", "-l"}},
		"node": {{"node"}, {"node", "-e", "claude"}, {"node", "--inspect"}},
		"bun":  {{"bun", "run", "claude"}},
	} {
		for _, args := range all {
			assert.Equal(t, want, Program(args), "%v", args)
		}
	}
}

func TestProgramOf_IsTheNameOfWhatRuns(t *testing.T) {
	for line, want := range map[string]string{
		"": "", "claude 'x": "", "work claude": "work", "env A=1 node /opt/tools/cli.js --fast": "cli.js", "python3 -m agent": "agent", "node $(which boss)": "node", "python3 -m $AGENT": "python3", "pythonjs /opt/agent": "pythonjs", "nodejs /opt/agent": "agent",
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
		{"any word behind the wrapper of codex alone", Settings{Codex: "work codex"}, []string{"work", "other"}, "codex"},
		{"codex in the home folder", home, []string{"/home/user/bin/work"}, "codex"},
		{"claude of the same name elsewhere", home, []string{"/opt/bin/work"}, ""},
		{"codex in a framework of python", script, []string{"/opt/Python.app/Contents/MacOS/Python", "/opt/tools/codex-session.py", "resume", "x"}, "codex"},
		{"codex in a python of a version", script, []string{"/usr/bin/python3.13", "/opt/tools/codex-session.py"}, "codex"},
		{"a shell", wrapped, nil, ""},
		{"one command for both", Settings{SupervisorCommand: "work", Codex: "work"}, []string{"work"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.set.Beside(tt.args, "/home/user", false)) })
	}
}

func TestFits(t *testing.T) {
	for _, tt := range []struct {
		name, line string
		args       []string
		want       bool
	}{
		{"a folder with a variable", `sandbox "${HOME}/agents" claude`, []string{"sandbox", "/home/user/agents", "claude"}, true},
		{"a variable", "work $PROFILE", []string{"work", "second"}, true},
		{"a folder with a slash", "sandbox ~/work/ claude", []string{"sandbox", "/home/user/work/", "claude"}, true},
		{"a script only a shell knows", "node --max-old-space-size=8192 $(which boss)", []string{"node", "--max-old-space-size=8192", "/opt/boss"}, true},
		{"that of another interpreter", "node $(which boss)", []string{"python3", "/opt/boss"}, false},
		{"an option before its word", "work codex", []string{"work", "-v", "codex"}, true},
		{"options of the interpreter", "node /opt/cli.js", []string{"node", "--max-old-space-size=4096", "/opt/cli.js"}, true},
		{"none of them", "node --max-old-space-size=4096 /opt/cli.js", []string{"node", "/opt/cli.js"}, true},
		{"fewer values", "claude2 --add-dir /a /b", []string{"claude2", "--add-dir", "/a"}, true},
		{"a variable in an option before its script", "node --max-old-space-size=$MEM /opt/cli.js", []string{"node", "--max-old-space-size=4096", "/opt/cli.js"}, true},
		{"another script after such an option", "node --max-old-space-size=$MEM /opt/cli.js", []string{"node", "/opt/server.js"}, false},
		{"a variable in code", "node -e '$foo'", []string{"node", "/opt/server.js"}, false},
		{"a variable after the script", "node /opt/cli.js $PROFILE", []string{"node", "/opt/server.js"}, false},
		{"a variable of a wrapper", "work $PROFILE", []string{"node", "/opt/server.js"}, false},
		{"a module only a shell knows", "python3 -m $AGENT", []string{"python3", "-m", "agent"}, true},
		{"another script", "node /opt/cli.js", []string{"node", "/opt/server.js"}, false},
		{"a module", "python3 -m agent", []string{"/opt/Python.app/Contents/MacOS/Python", "-m", "agent", "x"}, true},
		{"another module", "python3 -m agent", []string{"/opt/Python.app/Contents/MacOS/Python", "-m", "http.server"}, false},
		{"a script in the home folder", "python3 -u ~/agent.py", []string{"/opt/Python.app/Contents/MacOS/Python", "-u", "/home/user/agent.py"}, true},
		{"the interpreter alone", "python3 -i", []string{"/opt/Python.app/Contents/MacOS/Python"}, true},
		{"nothing set", "", []string{"claude"}, false},
		{"a shell", "claude", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Fits(tt.line, tt.args, "/home/user").Any()) })
	}
}

func TestSettings_BesideInEachPane(t *testing.T) {
	for _, tt := range []struct{ name, own, codex, agy, run, left, right string }{
		{"only the environment differs", "env ROLE=claude work", "env ROLE=codex work", "", "work", "", "codex"},
		{"agy by its environment", "env ROLE=claude work", "", "env ROLE=agy work", "work", "", "agy"},
		{"another profile", "work --profile a claude", "work --profile a codex", "", "work --profile b codex", "codex", "codex"},
		{"another profile of agy", "work --profile a claude", "work --profile a codex", "work --profile a agy", "work --profile b agy codex", "agy", "agy"},
		{"a prompt after the profile", "work --profile a claude", "work --profile a codex", "", "work --profile b codex claude", "codex", "codex"},
		{"a profile with the name of an agent", "work --profile a claude", "work --profile a codex", "", "work --profile codex claude", "", ""},
		{"a prompt after a flag", "work claude", "work codex", "", "work -v claude codex", "", ""},
		{"a flag", "work claude", "work codex", "", "work -v codex claude", "codex", "codex"},
		{"a prompt", "work claude", "work codex", "", "work claude codex", "", ""},
		{"a prompt after another word", "work claude", "work codex", "", "work -v other codex", "", "codex"},
		{"a prompt of claude after another word", "work claude", "work codex", "", "work -v other claude", "", "codex"},
		{"an environment", "work claude", "work codex", "", "work --env b codex", "codex", "codex"},
		{"the path first", "/opt/claude/work --fast", "/opt/codex/work", "", "/opt/codex/work --fast", "codex", "codex"},
		{"the other path", "/opt/claude/work --fast", "/opt/codex/work", "", "/opt/claude/work", "", ""},
		{"codex after a folder", "sandbox ~/work/ claude", "sandbox ~/work/ codex", "", "sandbox /home/user/work/ codex", "codex", "codex"},
		{"claude after it", "sandbox ~/work/ claude", "sandbox ~/work/ codex", "", "sandbox /home/user/work/ claude", "", ""},
		{"a script only a shell knows", "node $(which boss)", "codex", "", "node /usr/local/bin/codex", "codex", "codex"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			set := Settings{Claude: []string{"claude"}, SupervisorCommand: tt.own, Codex: tt.codex, Agy: tt.agy}
			assert.Equal(t, tt.left, set.Beside(strings.Fields(tt.run), "/home/user", false), "left")
			assert.Equal(t, tt.right, set.Beside(strings.Fields(tt.run), "/home/user", true), "right")
		})
	}
}
