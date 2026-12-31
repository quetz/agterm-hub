package sessions

import (
	"context"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
)

// agents beside those of the registry, which a session can have in its right pane
const (
	codexName = "codex"
	agyName   = "agy"
)

// program names what runs in a pane of a session, "" for a shell alone.
func program(node agterm.Session, slot string) string { return config.Program(node.Program(slot)) }

// peer is the command that starts the agent of the right pane again, "" when none runs there. That can be another one
// than works in the left pane.
func (s *Sessions) peer(node agterm.Session) string {
	name := program(node, agterm.Right)
	if a := s.p.Agents.Running(name); a != nil {
		return a.Again(name)
	}
	set := s.p.Settings()
	switch {
	case name == "":
		return ""
	case name == codexName || name == config.ProgramOf(set.Codex):
		return set.Codex
	case name == agyName || name == config.ProgramOf(set.Agy):
		return set.Agy
	}
	return ""
}

// limits reads the limits for the choice of an account, nil when the settings do not want that.
func (s *Sessions) limits() func(ctx context.Context) (agent.Limits, error) {
	set := s.p.Settings()
	if set.AccountFull == 0 || set.LimitsCommand == "" {
		return nil
	}
	return func(ctx context.Context) (agent.Limits, error) {
		rows, err := s.readLimits(ctx, set.LimitsCommand)
		if err != nil {
			return agent.Limits{}, err
		}
		return agent.Limits{Used: usedNow(rows), Full: float64(set.AccountFull)}, nil
	}
}
