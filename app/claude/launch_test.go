package claude

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agent"
	agentmocks "github.com/umputun/agterm-hub/app/agent/mocks"
	"github.com/umputun/agterm-hub/app/config"
)

func with(set config.Settings) *Agent {
	return New(Params{Settings: func() config.Settings { return set }, Home: "/home/user"})
}

func TestAgent_CommandStartsAndResumes(t *testing.T) {
	for _, tt := range []struct{ mode, start, resume string }{
		{"", "claude2 --fast", "claude2 --fast --resume abab-1"},
		{"own", "claude2 --fast", "claude2 --fast --resume abab-1"},
		{"plan", "claude2 --fast --permission-mode plan", "claude2 --fast --permission-mode plan --resume abab-1"},
		{"a b", "claude2 --fast --permission-mode 'a b'", "claude2 --fast --permission-mode 'a b' --resume abab-1"},
	} {
		t.Run(tt.mode, func(t *testing.T) {
			a := with(config.Settings{PermissionMode: tt.mode})
			assert.Equal(t, tt.start, a.Command(agent.Launch{Launcher: "claude2 --fast"}))
			assert.Equal(t, tt.resume, a.Command(agent.Launch{Launcher: "claude2 --fast", ConversationID: "abab-1"}))
		})
	}
}

func TestAgent_SupervisorHasItsOwnModel(t *testing.T) {
	for _, tt := range []struct{ model, effort, want string }{
		{"", "", "claude"},
		{"", "low", "claude --effort low"},
		{"sonnet", "", "claude --model sonnet"},
		{"opus[1m]", "medium", "claude --model 'opus[1m]' --fallback-model sonnet --effort medium"},
	} {
		a := with(config.Settings{Claude: []string{"claude"}, SupervisorModel: tt.model, SupervisorEffort: tt.effort, PermissionMode: "plan"})
		got, err := a.Supervisor("claude", agent.Brief{})
		require.NoError(t, err)
		assert.Equal(t, tt.want, got.Command)
	}
}

func TestAgent_FilesOfASupervisor(t *testing.T) {
	a := with(config.Settings{Claude: []string{"claude"}})
	got, err := a.Supervisor("claude", agent.Brief{Rules: "the rules", Chats: "the chats"})
	require.NoError(t, err)
	settings := got.Files[".claude/settings.json"]
	assert.JSONEq(t, `{"env":{"AGTERM_STATUS_WRAPPER":"/usr/bin/true"},"permissions":{"allow":["Read","Grep","Glob"]}}`, settings)
	assert.Equal(t, map[string]string{"CLAUDE.md": "the rules", ".claude/agents/chat.md": chatHead + "the chats", ".claude/settings.json": settings}, got.Files)
}

func TestAgent_Readiness(t *testing.T) {
	a := with(config.Settings{})
	const box = "────\n❯ \n────\n"
	for _, tt := range []struct {
		name, screen string
		column       int
		want         agent.Readiness
	}{
		{"nothing yet", "", 2, agent.Starting},
		{"an input box", box, 2, agent.Ready},
		{"a text in its box", box, 5, agent.Starting},
		{"a menu", " Pick one:\n ❯ 1. Yes\n   2. No\n", 2, agent.Starting},
		{"a menu under an input box", "❯ hi\n ❯ 1. Yes\n", 2, agent.Starting},
		{"the question about the folder", "❯ 1. Yes, I trust this folder\n  2. No, exit\n", 2, agent.AsksTrust},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := a.Readiness(t.Context(), &agentmocks.TerminalMock{TextFunc: func(context.Context) (string, error) { return tt.screen, nil },
				CaretFunc: func(context.Context) (int, error) { return tt.column, nil }})
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
	_, err := a.Readiness(t.Context(), &agentmocks.TerminalMock{TextFunc: func(context.Context) (string, error) { return "", assert.AnError }})
	require.ErrorIs(t, err, assert.AnError)
	_, err = a.Readiness(t.Context(), &agentmocks.TerminalMock{TextFunc: func(context.Context) (string, error) { return box, nil },
		CaretFunc: func(context.Context) (int, error) { return 0, assert.AnError }})
	require.ErrorIs(t, err, assert.AnError)
}

func TestQuoted(t *testing.T) {
	for text, want := range map[string]string{"plan": "plan", "claude-opus-5-6[1m]": "'claude-opus-5-6[1m]'", "a'b; c": `'a'\''b; c'`, "": "''"} {
		assert.Equal(t, want, quoted(text))
	}
}
