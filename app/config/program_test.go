package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNameOf(t *testing.T) {
	for line, want := range map[string]string{
		"": "", "claude 'x": "", "env A=1": "", "claude2": "claude2", "work claude": "work", "~/bin/work codex": "work",
		"env A=1 '/opt/a folder/claude2' --x": "claude2", "exec codex --no-daemon": "codex",
	} {
		assert.Equal(t, want, NameOf(line), line)
	}
}

func TestSettings_Program(t *testing.T) {
	set := Settings{Claude: []string{"claude", "claude2=~/.claude2"}, SupervisorCommand: "env ROLE=boss /opt/boss --fast", Codex: "/opt/tools/codex-session.py", Agy: "agy2"}
	for want, all := range map[string][][]string{
		"claude": {{"claude"}, {"/usr/bin/claude", "--resume", "x"}, {"claude", "codex"}, {"claude", "/src/codex"}, {"claude", "-c", "codex stops"}, {"node", "/opt/claude"}},
		"claude2": {{"/bin/sh", "/usr/local/bin/claude2", "x"}, {"claude2", "codex"}, {"zsh", "-c", "exec env A=1 claude2 --x"}, {"nu", "-c", "claude2"},
			{"nu", "/opt/claude2"}, {"bun", "bin/claude2"}, {"sudo", "claude2"}},
		"boss":             {{"/opt/boss"}, {"/opt/Python.app/Contents/MacOS/Python", "/opt/boss"}},
		"codex":            {{"codex", "claude"}, {"bunx", "codex"}},
		"codex-session.py": {{"/opt/Python.app/Contents/MacOS/Python", "/opt/tools/codex-session.py", "resume", "x"}, {"/usr/bin/python3.13", "/opt/tools/codex-session.py"}},
		"agy":              {{"agy"}},
		"agy2":             {{"agy2", "agy"}},
		"": {nil, {"/bin/zsh"}, {"zsh", "-l"}, {"sh", "-c", ""}, {"vim", "a.go"}, {"vim", "a.go", "claude"}, {"sh", "-c", "cat claude"}, {"node"},
			{"node", "--inspect", "/opt/claude2"}},
	} {
		for _, args := range all {
			assert.Equal(t, want, set.Program(args), "%v", args)
		}
	}
	assert.Empty(t, Settings{}.Program([]string{""}))
}

func TestSettings_Beside(t *testing.T) {
	set := Settings{Claude: []string{"claude"}, SupervisorCommand: "work claude", Codex: "work codex", Agy: "agy2 --fast"}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"vim", "a.go"}, ""},
		{[]string{"claude", "codex"}, ""},
		{[]string{"codex"}, "codex"},
		{[]string{"sh", "/opt/work", "other"}, "codex"},
		{[]string{"agy"}, "agy"},
		{[]string{"agy2"}, "agy"},
	} {
		assert.Equal(t, tt.want, set.Beside(tt.args), "%v", tt.args)
	}
	assert.Empty(t, Settings{}.Beside([]string{"vim"}))
}
