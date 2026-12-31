package sessions

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/store"
	"github.com/umputun/agterm-hub/app/transcript"
)

var errNoLog = refused("Its conversation cannot be found, so it could not go on later")

// Reopen is how the conversation of a task at work can be opened again, read from its session while that is there.
func (s *Sessions) Reopen(node agterm.Session, task store.Task) (store.Reopen, error) {
	own, err := s.launchers()
	if err != nil {
		return store.Reopen{}, err
	}
	accounts := s.p.Agent.Accounts(task.Conversation)
	if len(accounts) == 0 {
		return store.Reopen{}, errNoLog
	}
	// a command that cannot be told from its process is that of the account the conversation is with
	run := accounts[0]
	if left := own.fresh(node).Line; slices.Contains(accounts, left) {
		run = left
	}
	cwd, err := s.p.Agent.Folder(task.Conversation)
	if err != nil {
		return store.Reopen{}, fmt.Errorf("find the folder of the conversation: %w", err)
	}
	return store.Reopen{Conversation: task.Conversation, Launcher: run, Peer: own.peer(node),
		Cwd: transcript.Top(cmp.Or(cwd, node.Cwd, task.Project), task.Project)}, nil
}
