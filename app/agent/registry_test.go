package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agent/mocks"
)

func named(name, pane string) *mocks.AgentMock {
	return &mocks.AgentMock{
		NameFunc: func() string { return name },
		RunsFunc: func(program string) bool { return program == name || program == "wrapper" },
		ConversationFunc: func(id string) string {
			if id == pane {
				return "of " + name
			}
			return ""
		}}
}

func TestRegistry_FindsAnAgent(t *testing.T) {
	one, two := named("one", "P1"), named("two", "P2")
	r := agent.NewRegistry(one, two)
	got, err := r.Get("two")
	require.NoError(t, err)
	assert.Same(t, two, got)
	_, err = r.Get("three")
	require.ErrorIs(t, err, agent.ErrUnknown)
	require.EqualError(t, err, `no such agent: "three"`)

	assert.Same(t, two, r.Running("two"))
	assert.Same(t, one, r.Running("wrapper"), "the first one counts")
	assert.Nil(t, r.Running("three"))
	assert.Nil(t, r.Running(""))

	in, conversation := r.In("P2")
	assert.Same(t, two, in)
	assert.Equal(t, "of two", conversation)
	in, conversation = r.In("P3")
	assert.Nil(t, in)
	assert.Empty(t, conversation)
}

func TestRegistry_AnAgentThatIsGoneHoldsUpNothing(t *testing.T) {
	for _, r := range []*agent.Registry{nil, agent.NewRegistry(named("one", "P1"))} {
		a := r.Of("three")
		assert.Equal(t, "three", a.Name())
		assert.False(t, a.Runs("three"))
		assert.Empty(t, a.Conversation("P1"))
		assert.False(t, a.Takes("P1", agent.Turn{}))
		_, err := a.Turn("C1", false)
		require.ErrorIs(t, err, agent.ErrUnknown)
		_, err = a.Launcher(t.Context(), "", nil)
		require.ErrorIs(t, err, agent.ErrUnknown)
		skills, err := a.Skills("C1")
		require.NoError(t, err)
		assert.NotNil(t, skills)
		require.ErrorIs(t, a.Answer("Q1", nil), agent.ErrNotHeld)
	}
}
