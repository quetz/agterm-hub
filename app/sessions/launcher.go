package sessions

import (
	"path/filepath"
	"slices"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
)

const (
	claudeName = "claude"
	codexName  = "codex"
	agyName    = "agy"
)

var (
	errNoClaude = refused("no command for Claude Code is set. Name the one that starts it in the settings of the hub, such as claude")

	shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish"}
)

// launchers are the commands of the settings that start agents.
type launchers struct {
	claude     []config.Account // never empty
	supervisor string           // name of the program of its own command, "" without one
	codex, agy string
	agent      agent.Agent
}

func (s *Sessions) launchers() (launchers, error) {
	set := s.p.Settings()
	res := launchers{claude: set.Accounts(s.p.Home), codex: set.Codex, agy: set.Agy, agent: s.p.Agent,
		supervisor: nameOf(set.SupervisorCommand)}
	if len(res.claude) == 0 {
		return launchers{}, errNoClaude
	}
	return res, nil
}

// known finds the command of a program. A plain claude can be the program behind any of them and counts as the first.
func (l launchers) known(program string) (config.Account, bool) {
	if i := slices.IndexFunc(l.claude, func(own config.Account) bool { return own.Name == program }); i >= 0 {
		return l.claude[i], true
	}
	return l.claude[0], program == claudeName
}

// isClaude tells whether a program is one of the commands that start Claude Code.
func (l launchers) isClaude(program string) bool {
	_, ok := l.known(program)
	return ok || program != "" && program == l.supervisor
}

// fresh is the Claude command of a session's left pane, the first one when it runs none.
func (l launchers) fresh(node agterm.Session) config.Account {
	own, _ := l.known(program(node.Program(agterm.Left)))
	return own
}

// peer is the command that starts the agent of the right pane again, "" when none runs there.
func (l launchers) peer(node agterm.Session) string {
	switch name := program(node.Program(agterm.Right)); {
	case name == "":
		return ""
	case name == codexName || name == nameOf(l.codex):
		return l.codex
	case name == agyName || name == nameOf(l.agy):
		return l.agy
	default:
		if own, ok := l.known(name); ok {
			return l.agent.Command(agent.Launch{Account: own.Line})
		}
		return ""
	}
}

// program names what runs in a pane: the program, or the script behind its shell. No other argument counts, since a
// prompt or a path can name an agent too.
func program(args []string) string {
	if len(args) == 0 {
		return ""
	}
	head := filepath.Base(args[0])
	if !slices.Contains(shells, head) || len(args) < 2 {
		return head
	}
	if args[1] == "-c" && len(args) > 2 {
		return nameOf(args[2])
	}
	return filepath.Base(args[1])
}

// nameOf is the program that a command line starts, "" for none.
func nameOf(line string) string {
	if words := config.Command(line); len(words) > 0 {
		return filepath.Base(words[0])
	}
	return ""
}
