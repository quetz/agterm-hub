package board

import (
	"context"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/screen"
)

// Turns reads the turns of the panes for the driver of their dialogs.
type Turns struct {
	Agent agent.Agent
	Hooks Hooks
}

// Turn is what the Claude in a pane does or did last, an empty one while none is known there.
func (t Turns) Turn(_ context.Context, p screen.Pane) (screen.Turn, error) {
	conversation := t.Hooks.Conversation(p.ID)
	if conversation == "" {
		return screen.Turn{}, nil
	}
	turn, err := t.Agent.Turn(conversation, false)
	if err != nil {
		return screen.Turn{}, err //nolint:wrapcheck // the driver says what it read
	}
	return screenTurn(conversation, turn), nil
}
