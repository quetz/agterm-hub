package sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/claude"
	"github.com/umputun/agterm-hub/app/config"
)

func TestSessions_StartsThePanesOfASessionAfresh(t *testing.T) {
	settings := func() config.Settings {
		return config.Settings{Claude: []string{"work=~/.work", "claude2=~/.claude2"}, Codex: "codex2 --fast", Agy: "agy", PermissionMode: "plan"}
	}
	coder := claude.New(claude.Params{Home: "/home/user", Settings: settings})
	s := New(Params{Agents: agent.NewRegistry(coder), Home: "/home/user", Settings: settings})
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
			left, err := coder.Launcher(t.Context(), program(node, agterm.Left), nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, left)
			assert.Equal(t, tt.peer, s.peer(node))
		})
	}
}
