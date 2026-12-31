// Package agent is what the hub wants of a coding agent, whichever it is. How one is started, where it keeps its
// conversations and what its screen looks like is known only to the package behind Agent.
package agent

import "context"

//go:generate moq -out mocks/agent.go -pkg mocks -skip-ensure -fmt goimports . Agent
//go:generate moq -out mocks/terminal.go -pkg mocks -skip-ensure -fmt goimports . Terminal

// Agent is a coding agent that works on tasks and supervises them. A conversation is named by the id the agent gave it,
// and an account by the command of the settings that starts the agent on it. It is safe for concurrent use.
type Agent interface {
	// Command is the line for a shell that starts the agent.
	Command(l Launch) string
	// Supervisor is how to start one that supervises, with its instructions.
	Supervisor(account string, b Brief) (Supervisor, error)
	// Readiness is how far an agent that was just started has come, by its terminal.
	Readiness(ctx context.Context, t Terminal) (Readiness, error)

	// Turn is the last turn of a conversation, an empty one before the first. typed is for when it matters what the user
	// wrote last, which can take a longer look back.
	Turn(conversation string, typed bool) (Turn, error)
	// SubagentSeen is when a subagent of a conversation last did something, in seconds since 1970, 0 when nobody knows.
	SubagentSeen(conversation, subagent string) float64
	// Skills are those of the first of these conversations that has any. When none has, those of the conversation before
	// the last one count.
	Skills(conversations ...string) ([]Skill, error)

	// Facts are how the work in the spans went, false when these conversations have nothing from then.
	Facts(ctx context.Context, conversations []string, spans []Span) (Facts, bool, error)
	// Record is a file with all of a conversation, for another agent to search, "" when it is gone.
	Record(conversation string) string
	// Accounts are those that can go on with a conversation later, none when that is not possible.
	Accounts(conversation string) []string
	// Folder is the one a conversation was in last, "" when it names none.
	Folder(conversation string) (string, error)
}

// Launch is what an agent is started for.
type Launch struct {
	Account      string
	Conversation string // the one to go on with, "" for a new one
}

// Brief is what a supervisor is told.
type Brief struct {
	Rules string
	Chats string // for the subagents that answer in the chats
}

// Supervisor is how a supervisor is started. Two that are equal need no new start.
type Supervisor struct {
	Command string            `json:"command"`
	Files   map[string]string `json:"files"` // the texts it finds in its folder, by their path there with slashes
}

// Terminal is the pane an agent runs in.
type Terminal interface {
	Text(ctx context.Context) (string, error)
	Caret(ctx context.Context) (column int, err error)
}

// Readiness is how far an agent has come after its start.
type Readiness int

// steps of a start
const (
	Starting  Readiness = iota
	AsksTrust           // it asks the user whether to trust its folder
	Ready               // its input box is empty and takes a text
)

// Skill is one a session can run.
type Skill struct {
	Name  string `json:"name"`
	About string `json:"about"`
}

// Span is a time a task was worked on, in seconds since 1970, both ends included.
type Span struct{ Since, Until float64 }

// Facts are how the work on a task went. Lists are in the order things came.
type Facts struct {
	Answered []string // ids of the dialogs and of the review pages the user answered, sorted
	Rounds   int      // review rounds, one started again counts once
	PRs      []string // links of those its sessions opened or wrote to
	Models   []string
	Efforts  []string
	Accounts []string // names of the commands its conversations ran with
	Tokens   int      // that the agent wrote
}
