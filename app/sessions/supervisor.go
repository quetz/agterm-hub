package sessions

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/store"
)

const oldRules = "The supervisor keeps its old rules: "

// router is the folder a supervisor runs in. Its rules and settings are files there.
func (s *Sessions) router(window string) string { return filepath.Join(s.p.Folder, "router", window) }

func (c *Center) startedWith() string {
	return filepath.Join(c.sessions.router(c.w.window), "started.json")
}

// setup is what a new supervisor would be started with.
func (c *Center) setup(own launchers) (agent.Supervisor, error) {
	return c.sessions.p.Agent.Supervisor(c.account(own), //nolint:wrapcheck // it says what it did
		agent.Brief{Rules: c.sessions.p.Words.Supervisor(), Chats: c.sessions.p.Words.Chat()})
}

// account is what starts the supervisor: its own command, else on the account it had, else with the first one.
func (c *Center) account(own launchers) string {
	line := own.claude[0].Line
	if slices.ContainsFunc(own.claude, func(l config.Account) bool { return l.Line == c.hub.Launcher }) {
		line = c.hub.Launcher
	}
	return cmp.Or(c.sessions.p.Settings().SupervisorCommand, line)
}

// outdated tells whether the supervisor runs with another setup than a new one would get. One at work or at a dialog is
// left alone, as is one of which nobody knows.
func (c *Center) outdated(node agterm.Session) bool {
	if !slices.Contains([]string{agterm.StatusIdle, agterm.StatusCompleted}, c.sessions.p.Hooks.Status(node.ID)) {
		return false
	}
	own, err := c.sessions.launchers()
	if err != nil {
		return false
	}
	had, known := c.had()
	if !runsClaude(own, had, node) {
		return false
	}
	want, err := c.setup(own)
	return err == nil && (!known || !same(had, want))
}

func same(a, b agent.Supervisor) bool { return a.Command == b.Command && maps.Equal(a.Files, b.Files) }

// had is what the present supervisor was started with, false when nobody knows.
func (c *Center) had() (agent.Supervisor, bool) {
	var res agent.Supervisor
	text, err := os.ReadFile(c.startedWith())
	if err != nil || json.Unmarshal(text, &res) != nil {
		return agent.Supervisor{}, false
	}
	return res, true
}

// runsClaude tells whether the left pane has a Claude, also one whose command the settings no longer have.
func runsClaude(own launchers, had agent.Supervisor, node agterm.Session) bool {
	name := program(node.Program(agterm.Left))
	return own.isClaude(name) || name != "" && name == nameOf(had.Command)
}

// replace starts the supervisor. Without an error the pane has a new one that is ready, or still the old one.
func (c *Center) replace(ctx context.Context, node agterm.Session) error {
	own, err := c.sessions.launchers()
	if err != nil {
		return err
	}
	with, err := c.startClaude(ctx, node, own)
	if err != nil {
		return c.keep(ctx, own, err)
	}
	text, err := json.Marshal(with)
	if err == nil {
		err = os.WriteFile(c.startedWith(), text, 0o600)
	}
	if err != nil {
		return fmt.Errorf("remember how the supervisor was started: %w", err)
	}
	c.mu.Lock()
	c.oldRules = ""
	c.mu.Unlock()
	return c.w.ready(ctx, starting{session: c.hub.Session, command: with.Command, agent: c.sessions.p.Agent, runs: own.isClaude, awaited: c.showing.Load()})
}

// keep lets the page open over a supervisor that could not be replaced and still runs. It tells the user once for each
// reason. When nobody can tell what agterm did, the new one can have taken its place, which counts as a failure.
func (c *Center) keep(ctx context.Context, own launchers, why error) error {
	if unknown := (*agterm.UnknownError)(nil); errors.As(why, &unknown) {
		return why
	}
	node, _, err := c.w.find(ctx, c.hub.Session)
	if had, _ := c.had(); err != nil || !runsClaude(own, had, node) {
		return why
	}
	c.mu.Lock()
	told := c.oldRules == why.Error()
	c.oldRules = why.Error()
	c.mu.Unlock()
	if told {
		return nil
	}
	c.tell(ctx, oldRules+why.Error())
	return nil
}

func (c *Center) startClaude(ctx context.Context, node agterm.Session, own launchers) (agent.Supervisor, error) {
	// agterm restarts no pane without a lead, and waiting brings none to one that runs a Claude already
	if node.Shell(agterm.Left) == "" && !leads(node) {
		return agent.Supervisor{}, errors.New("agterm does not show this Mac as the one that leads its pane")
	}
	if err := c.w.attached(ctx, c.hub.Session); err != nil {
		return agent.Supervisor{}, err
	}
	with, err := c.setup(own)
	if err != nil {
		return agent.Supervisor{}, err
	}
	for name, text := range with.Files {
		if err := write(filepath.Join(c.sessions.router(c.w.window), filepath.FromSlash(name)), text); err != nil {
			return agent.Supervisor{}, err
		}
	}
	if _, err := c.w.Restart(ctx, agterm.Restart{Window: c.w.window, Session: c.hub.Session, Pane: agterm.Left,
		Command: with.Command}); err != nil {
		return agent.Supervisor{}, fmt.Errorf("start the supervisor: %w", err)
	}
	return with, nil
}

func write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("make the folder of the supervisor: %w", err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return fmt.Errorf("write the rules of the supervisor: %w", err)
	}
	return nil
}

// NewCenter opens the session of the hub in a window that has none, first among those outside of the workspaces. Its
// Claude runs on the account of the session the key was pressed in. Show starts it, and the caller keeps the hub.
func (s *Sessions) NewCenter(ctx context.Context, window, socket string, pressed agterm.Session) (store.Hub, error) {
	own, err := s.launchers()
	if err != nil {
		return store.Hub{}, err
	}
	cwd := s.router(window)
	if err = os.MkdirAll(cwd, 0o700); err != nil {
		return store.Hub{}, fmt.Errorf("make the folder of the supervisor: %w", err)
	}
	w := s.at(Place{Window: window, Socket: socket})
	id, err := w.NewSession(ctx, agterm.NewSession{Window: window, Cwd: cwd, Name: hubName, Select: true})
	if err != nil {
		return store.Hub{}, fmt.Errorf("open the session of the hub: %w", err)
	}
	node, ok, err := w.until(ctx, id, func(n agterm.Session) bool { return n.PaneID(agterm.Left) != "" })
	if err == nil && !ok {
		err = errors.New("the session of the hub got no terminal")
	}
	if err != nil {
		w.drop(ctx, id)
		return store.Hub{}, err
	}
	if err := w.MoveSession(ctx, window, id, "top"); err != nil {
		log.Printf("[WARN] move the session of the hub to the top: %v", err)
	}
	return store.Hub{Window: window, Socket: socket, Session: id, Pane: node.PaneID(agterm.Left), Launcher: own.fresh(pressed).Line}, nil
}
