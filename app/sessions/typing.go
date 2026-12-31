package sessions

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/screen"
)

// Typing tells whether the input box of an agent in the session holds a text of the user that was not sent. Each pane is
// read as that of the agent in it. One that nobody knows can be a wrapper around any of them, and is read too.
func (s *Sessions) Typing(ctx context.Context, at Place, node agterm.Session) (bool, error) {
	set := s.p.Settings()
	box := screen.New(Terminal(s.at(at)), nil, "")
	for _, slot := range []string{agterm.Left, agterm.Right} {
		name := program(node, slot)
		if name == "" {
			continue
		}
		kind, a := screen.Claude, s.p.Agents.Running(name)
		switch {
		case a != nil:
			kind = screen.Named(a.Name())
		case name == agyName || name == config.ProgramOf(set.Agy):
			kind = screen.Agy
		case name == codexName || name == config.ProgramOf(set.Codex):
			kind = screen.Codex
		}
		typed, err := box.Typing(ctx, screen.Pane{Window: at.Window, Session: node.ID, Slot: slot, ID: node.PaneID(slot)}, kind)
		if err != nil {
			return false, fmt.Errorf("look for a text in the session: %w", err)
		}
		if typed {
			return true, nil
		}
	}
	return false, nil
}

// Trust tells whether the agent of a session, by its name, asks whether to trust its folder.
func (s *Sessions) Trust(ctx context.Context, at Place, with, session string) (bool, error) {
	is, err := s.p.Agents.Of(with).Readiness(ctx, paneOf{site: s.at(at), session: session})
	if err != nil {
		return false, fmt.Errorf("look whether its agent asks something: %w", err)
	}
	return is == agent.AsksTrust, nil
}

// Terminal reads the panes of an agterm as the screen package does. It types nothing.
func Terminal(a Agterm) screen.Terminal { return terminal{a} }

type terminal struct{ Agterm }

// Text is what is on the screen of a pane.
func (t terminal) Text(ctx context.Context, p screen.Pane) (string, error) { return t.read(ctx, p, 0) }

// Tail is the last lines of a pane.
func (t terminal) Tail(ctx context.Context, p screen.Pane, lines int) (string, error) {
	return t.read(ctx, p, lines)
}

func (t terminal) read(ctx context.Context, p screen.Pane, lines int) (string, error) {
	text, err := t.Agterm.Text(ctx, agterm.TextRequest{Window: p.Window, Session: p.Session, Pane: cmp.Or(p.ID, p.Slot), Lines: lines})
	if err != nil {
		return "", fmt.Errorf("read the pane: %w", err)
	}
	return text, nil
}

// Caret is the column of the caret.
func (t terminal) Caret(ctx context.Context, p screen.Pane) (int, error) {
	column, err := t.Cursor(ctx, p.Window, p.Session, cmp.Or(p.ID, p.Slot))
	if err != nil {
		return 0, fmt.Errorf("read the caret: %w", err)
	}
	return column, nil
}

// Type refuses, since a look for a text types nothing.
func (t terminal) Type(context.Context, screen.Pane, string) error {
	return fmt.Errorf("nothing is typed here: %w", errors.ErrUnsupported)
}
