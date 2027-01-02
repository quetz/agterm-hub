package sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agent"
	agentmocks "github.com/umputun/agterm-hub/app/agent/mocks"
	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/screen"
)

func TestSessions_TypingSeesATextInEitherBox(t *testing.T) {
	const survey = "How is the CLI so far?\n   [1] Good   [2] Fine   [3] Bad   [0] Skip\n\n  ? for shortcuts\n"
	claude := agtermtest.Pane{Foreground: []string{"claude"}, Screen: box, Cursor: 2}
	for _, tt := range []struct {
		name  string
		left  agtermtest.Pane
		right *agtermtest.Pane
		want  bool
	}{
		{"an empty box", claude, nil, false},
		{"a shell", agtermtest.Pane{Screen: "$ ls", Cursor: 9}, nil, false},
		{"a text", agtermtest.Pane{Foreground: []string{"claude"}, Screen: "❯ and\n", Cursor: 5}, nil, true},
		{"a folded paste", agtermtest.Pane{Foreground: []string{"claude"}, Screen: "────────────\n❯ [Pasted text #1 +9 lines]\n────────────\n", Cursor: 2}, nil, true},
		{"a text beside it", claude, &agtermtest.Pane{Foreground: []string{"codex"}, Screen: "› and", Cursor: 5}, true},
		{"a survey of agy", claude, &agtermtest.Pane{Foreground: []string{"agy"}, Screen: survey, Cursor: 7}, false},
		{"a text in agy", claude, &agtermtest.Pane{Foreground: []string{"agy"}, Screen: "> and", Cursor: 5}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			id := r.app.AddSession(agtermtest.Session{Left: tt.left, Right: tt.right})
			got, err := r.Typing(t.Context(), r.at(), r.node(t, id))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSessions_TypingThatCannotBeReadIsAnError(t *testing.T) {
	for _, cmd := range []string{"surface.cursor", "session.text"} {
		r := newRig(t)
		id := r.app.AddSession(agtermtest.Session{Left: agtermtest.Pane{Foreground: []string{"claude"}, Screen: box, Cursor: 2}})
		node := r.node(t, id)
		r.app.Fail(agtermtest.Fault{Cmd: cmd, Refuse: "busy"})
		_, err := r.Typing(t.Context(), r.at(), node)
		require.ErrorContains(t, err, "busy")
	}
}

func TestSessions_Trust(t *testing.T) {
	r := newRig(t)
	id := r.app.AddSession(agtermtest.Session{Left: agtermtest.Pane{Screen: trustScreen}})
	got, err := r.Trust(t.Context(), r.at(), "claude", id)
	require.NoError(t, err)
	assert.True(t, got)
	assert.Empty(t, r.app.Requests("surface.cursor"))
	r.app.ChangeSession(id, func(s *agtermtest.Session) { s.Left.Screen = box })
	got, err = r.Trust(t.Context(), r.at(), "claude", id)
	require.NoError(t, err)
	assert.False(t, got, "an empty input box")
	r.app.Fail(agtermtest.Fault{Cmd: "surface.cursor", Times: -1, Refuse: "busy"})
	got, err = r.Trust(t.Context(), r.at(), "claude", id)
	require.NoError(t, err, "the text has answered it")
	assert.False(t, got)
	_, err = r.Trust(t.Context(), r.at(), "robot", id)
	require.ErrorIs(t, err, agent.ErrUnknown)
	_, err = r.Trust(t.Context(), r.at(), "claude", "gone")
	require.Error(t, err)
	require.Error(t, terminal{}.Type(t.Context(), screen.Pane{}, "x"))
}

func TestSessions_TypingReadsEachPaneAsItsAgent(t *testing.T) {
	r := newRig(t)
	robot := &agentmocks.AgentMock{NameFunc: func() string { return "robot" }, RunsFunc: func(args []string) bool { return args[0] == "robot" }}
	r.p.Agents = agent.NewRegistry(append([]agent.Agent{robot}, r.p.Agents.All()...)...)
	idle := agtermtest.Pane{Foreground: []string{"claude"}, Screen: box, Cursor: 2}
	for name, tt := range map[string]struct {
		pane agtermtest.Pane
		want bool
	}{
		"a text beside a robot":     {agtermtest.Pane{Foreground: []string{"claude"}, Screen: "❯ and\n", Cursor: 5}, true},
		"a text behind a wrapper":   {agtermtest.Pane{Foreground: []string{"wrapper"}, Screen: "❯ and\n", Cursor: 5}, true},
		"nothing in either of them": {idle, false},
	} {
		id := r.app.AddSession(agtermtest.Session{Left: agtermtest.Pane{Foreground: []string{"robot"}, Screen: box, Cursor: 2}, Right: &tt.pane})
		got, err := r.Typing(t.Context(), r.at(), r.node(t, id))
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, name)
	}
}

func TestSessions_TypingTellsTheAgentsOfOneWrapperApart(t *testing.T) {
	r := newRig(t)
	r.set.SupervisorCommand, r.set.Codex, r.set.Agy = "work claude", "work codex", "work agy"
	for _, tt := range []struct {
		name, screen string
	}{
		{"claude", "❯ and\n"}, {"codex", "› and"}, {"agy", "> and"},
	} {
		pane := agtermtest.Pane{Foreground: []string{"sh", "/opt/work", tt.name}, Screen: tt.screen, Cursor: 5}
		id := r.app.AddSession(agtermtest.Session{Left: agtermtest.Pane{Foreground: []string{"claude"}, Screen: box, Cursor: 2}, Right: &pane})
		got, err := r.Typing(t.Context(), r.at(), r.node(t, id))
		require.NoError(t, err)
		assert.True(t, got, tt.name)
	}
}
