package sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/claude"
	"github.com/umputun/agterm-hub/app/config"
)

func TestProgram(t *testing.T) {
	for want, all := range map[string][][]string{
		"": {nil, {"/bin/sh", "-c", ""}, {"/bin/sh", "-c", "env A=1"}},
		"claude2": {{"claude2"}, {"/bin/sh", "/usr/local/bin/claude2", "--resume", "x"}, {"/bin/bash", "-c", "exec env A=1 '/opt/claude2' --x"},
			{"/bin/sh", "-c", `A="a b" '/opt/a folder/claude2' --x`}},
		"vim":  {{"/usr/bin/vim", "/home/user/claude"}},
		"zsh":  {{"/bin/zsh"}},
		"node": {{"node", "claude"}},
	} {
		for _, args := range all {
			assert.Equal(t, want, program(args), "%v", args)
		}
	}
}

func TestSessions_CommandsOfTheSettings(t *testing.T) {
	r := newRig(t)
	r.set.Claude = []string{"claude", "claude2=~/.claude2", "/opt/bin/claude3 --effort=high = /srv/claude3", "claude4 --model=x"}
	own, err := r.launchers()
	require.NoError(t, err)
	assert.Equal(t, []config.Account{
		{Line: "claude", Name: "claude", Folder: r.p.Home + "/.claude"},
		{Line: "claude2", Name: "claude2", Folder: r.p.Home + "/.claude2"},
		{Line: "/opt/bin/claude3 --effort=high", Name: "claude3", Folder: "/srv/claude3"},
		{Line: "claude4 --model=x", Name: "claude4", Folder: r.p.Home + "/.claude"},
	}, own.claude)
	// regression: the folder of an option was taken for the config folder, and a quote ended the name of the program
	r.set.Claude = []string{"claude --settings=/etc/s.json", `A="a b" '/opt/a folder/claude2'=~/.claude2`}
	own, err = r.launchers()
	require.NoError(t, err)
	assert.Equal(t, []config.Account{
		{Line: "claude --settings=/etc/s.json", Name: "claude", Folder: r.p.Home + "/.claude"},
		{Line: `A="a b" '/opt/a folder/claude2'`, Name: "claude2", Folder: r.p.Home + "/.claude2"},
	}, own.claude)
	r.set.Claude = nil
	_, err = r.launchers()
	require.ErrorContains(t, err, "no command for Claude Code is set")
}

func TestLaunchers_StartThePanesOfASessionAfresh(t *testing.T) {
	settings := func() config.Settings {
		return config.Settings{Claude: []string{"work=~/.work", "claude2=~/.claude2"}, Codex: "codex2 --fast", Agy: "agy", PermissionMode: "plan"}
	}
	s := New(Params{Agent: claude.New(claude.Params{Home: "/home/user", Settings: settings}), Home: "/home/user", Settings: settings})
	own, err := s.launchers()
	require.NoError(t, err)
	tests := []struct {
		name        string
		left, right []string
		want, peer  string
	}{
		{"a shell", nil, nil, "work", ""},
		{"a second account with its arguments", []string{"/bin/sh", "/opt/claude2", "--resume", "x"}, []string{"codex", "resume"}, "claude2", "codex2 --fast"},
		{"the program behind any of them", []string{"claude", "-c"}, []string{"codex2"}, "work", "codex2 --fast"},
		{"another program", []string{"vim", "claude2"}, []string{"agy"}, "work", "agy"},
		{"a second claude", []string{"work"}, []string{"claude2", "x"}, "work", "claude2 --permission-mode plan"},
		{"no agent beside it", []string{"work"}, []string{"htop"}, "work", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := agterm.Session{Foreground: tt.left, SplitForeground: tt.right}
			assert.Equal(t, tt.want, own.fresh(node).Line)
			assert.Equal(t, tt.peer, own.peer(node))
		})
	}
}
