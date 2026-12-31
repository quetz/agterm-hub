package claude

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/agent"
	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/store"
)

// Name is what the record and the settings call Claude Code.
const Name = "claude"

const errNoCommand = store.RefusedError("no command for Claude Code is set. Name the one that starts it in the settings of the hub, such as claude")

const (
	ownMode = "own" // the permission mode of the user's Claude settings

	// noStatus takes the place of the program with which agterm's hooks for Claude Code set the status of a session. The
	// hub sets that of its own row, so this one does nothing. It has to be the path of a program: agterm gives it arguments.
	noStatus = "/usr/bin/true"

	// fallbackModel is what Claude Code goes on with by itself for an account that cannot use the model of the settings.
	fallbackModel = "sonnet"

	// trusts is the answer Claude Code offers before its first start in a folder. No hook runs before that.
	trusts = "Yes, I trust this folder"

	boxColumn = 2 // of the caret in an empty input box
)

var (
	plain  = regexp.MustCompile(`^[\w@%+=:,./-]+$`)
	marked = regexp.MustCompile(`(?m)^[ \t]*❯`)
)

// Command is the command of an account, in the permission mode of the settings.
func (a *Agent) Command(l agent.Launch) string {
	res := l.Launcher
	if mode := a.p.Settings().PermissionMode; mode != "" && mode != ownMode {
		res += " --permission-mode " + quoted(mode)
	}
	if l.ConversationID != "" {
		res += " --resume " + quoted(l.ConversationID)
	}
	return res
}

// Name is what the record and the settings call Claude Code.
func (a *Agent) Name() string { return Name }

// Interactive tells whether a command is from a Claude in a terminal. Its subagents have the same entry point.
func (a *Agent) Interactive(entrypoint string) bool { return entrypoint == "cli" }

// Runs tells whether a program is claude, one of the commands of the settings, or that of the supervisor alone.
func (a *Agent) Runs(program string) bool {
	if program == "" {
		return false
	}
	set := a.p.Settings()
	_, ok := known(set.Accounts(a.p.Home), program)
	return ok || program == config.ProgramOf(set.SupervisorCommand)
}

// known finds the account of a program. A plain claude can be the program behind any of them and counts as the first.
func known(accounts []config.Account, program string) (config.Account, bool) {
	if i := slices.IndexFunc(accounts, func(own config.Account) bool { return own.Name == program }); i >= 0 {
		return accounts[i], true
	}
	if len(accounts) == 0 {
		return config.Account{}, program == Name
	}
	return accounts[0], program == Name
}

// Launcher is the account of the program beside the new work, or the first one with room once the week of that is full.
func (a *Agent) Launcher(ctx context.Context, program string, limits func(ctx context.Context) (agent.Limits, error)) (string, error) {
	accounts := a.accounts()
	if len(accounts) == 0 {
		return "", errNoCommand
	}
	own, _ := known(accounts, program)
	if limits == nil || len(accounts) == 1 {
		return own.Line, nil
	}
	l, err := limits(ctx)
	if err != nil {
		log.Printf("[WARN] the limits cannot be read, a new session stays on %s: %v", own.Name, err)
		return own.Line, nil
	}
	return withRoom(accounts, own, l).Line, nil
}

// withRoom goes by what is known. An account without a number counts as one with room, and is never switched to.
func withRoom(accounts []config.Account, own config.Account, l agent.Limits) config.Account {
	if l.Used[own.Name] < l.Full {
		return own
	}
	for _, other := range accounts {
		if percent, ok := l.Used[other.Name]; ok && percent < l.Full {
			return other
		}
	}
	return own
}

// Instead is the account that new tasks of a full one start on.
func (a *Agent) Instead(l agent.Limits) map[string]string {
	res, accounts := map[string]string{}, a.accounts()
	for _, own := range accounts {
		if other := withRoom(accounts, own, l); other.Name != own.Name {
			res[own.Name] = other.Name
		}
	}
	return res
}

// Again starts the same account anew.
func (a *Agent) Again(program string) string {
	accounts := a.accounts()
	own, ok := known(accounts, program)
	if !ok || len(accounts) == 0 {
		return ""
	}
	return a.Command(agent.Launch{Launcher: own.Line})
}

// supervises is what starts the supervisor: its own command, else on the account it had, else with the first one.
func (a *Agent) supervises(had string) (string, error) {
	accounts := a.accounts()
	if len(accounts) == 0 {
		return "", errNoCommand
	}
	line := accounts[0].Line
	if slices.ContainsFunc(accounts, func(own config.Account) bool { return own.Line == had }) {
		line = had
	}
	return cmp.Or(a.p.Settings().SupervisorCommand, line), nil
}

// Supervisor has the model and the effort of the settings. As project instructions its rules stay over a compaction, and
// the settings in its folder hold however that Claude is started again.
func (a *Agent) Supervisor(had string, b agent.Brief) (agent.Supervisor, error) {
	line, err := a.supervises(had)
	if err != nil {
		return agent.Supervisor{}, err
	}
	settings, err := json.MarshalIndent(map[string]any{
		"env": map[string]string{"AGTERM_STATUS_WRAPPER": noStatus},
		// it looks into projects outside its own folder. What goes out, such as WebFetch, still asks: it reads strangers' words
		"permissions": map[string][]string{"allow": {"Read", "Grep", "Glob"}},
	}, "", "  ")
	if err != nil {
		return agent.Supervisor{}, fmt.Errorf("make the settings of the supervisor: %w", err)
	}
	return agent.Supervisor{Command: a.supervise(line), Files: map[string]string{"CLAUDE.md": b.Rules, ".claude/agents/chat.md": definition(b.Chats),
		".claude/settings.json": string(settings) + "\n"}}, nil
}

func (a *Agent) supervise(line string) string {
	set := a.p.Settings()
	if set.SupervisorModel != "" {
		line += " --model " + quoted(set.SupervisorModel)
		if set.SupervisorModel != fallbackModel {
			line += " --fallback-model " + fallbackModel
		}
	}
	if set.SupervisorEffort != "" {
		line += " --effort " + quoted(set.SupervisorEffort)
	}
	return line
}

// Readiness looks for the question about the folder and for an empty input box.
func (a *Agent) Readiness(ctx context.Context, t agent.Terminal) (agent.Readiness, error) {
	text, err := t.Text(ctx)
	if err != nil {
		return agent.Starting, err //nolint:wrapcheck // the terminal says what it read
	}
	// its answers have the mark of an input box, so it comes first
	if strings.Contains(text, trusts) {
		return agent.AsksTrust, nil
	}
	// the picked row of a menu holds the caret in the column of an empty input box, but it is indented
	rows := marked.FindAllString(text, -1)
	if len(rows) == 0 || rows[len(rows)-1] != "❯" {
		return agent.Starting, nil
	}
	column, err := t.Caret(ctx)
	if err != nil || column != boxColumn {
		return agent.Starting, err //nolint:wrapcheck // the terminal says what it read
	}
	return agent.Ready, nil
}

// quoted makes one word of a text for a shell.
func quoted(text string) string {
	if plain.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
