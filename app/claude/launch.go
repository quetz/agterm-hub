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

// Runs tells whether a process is claude, one of the commands of the settings, or that of the supervisor alone.
func (a *Agent) Runs(args []string) bool {
	set := a.p.Settings()
	if _, ok := a.known(set, args); ok {
		return true
	}
	return config.Fits(set.SupervisorCommand, args, a.p.Home).Any() && set.Beside(args, a.p.Home, false) == ""
}

// known finds the accounts whose command fits a process best, in the order of the settings. A plain claude can be the
// program behind any of them, so all count when it fits none. ok is false for a process that is none of them, as is one
// with the word of the supervisor where the accounts have others.
func (a *Agent) known(set config.Settings, args []string) (accounts []config.Account, ok bool) {
	all, best := set.Accounts(a.p.Home), config.Fit{}
	for _, own := range all {
		fit := config.Fits(own.Line, args, a.p.Home)
		if fit.Compare(best) > 0 {
			accounts, best = nil, fit
		}
		if fit.Any() && fit == best {
			accounts = append(accounts, own)
		}
	}
	if best.Other() && config.Fits(set.SupervisorCommand, args, a.p.Home).Compare(best) > 0 {
		return nil, false
	}
	if !best.Any() {
		if config.Program(args) != Name {
			return nil, false
		}
		accounts = all
	}
	if set.Beside(args, a.p.Home, false) != "" {
		return nil, false
	}
	return accounts, true
}

// Launcher is the account of the process beside the new work, else the first one. Once the week of that is full, it is the
// first one with room.
func (a *Agent) Launcher(ctx context.Context, args []string, limits func(ctx context.Context) (agent.Limits, error)) (string, error) {
	set := a.p.Settings()
	accounts := set.Accounts(a.p.Home)
	if len(accounts) == 0 {
		return "", errNoCommand
	}
	own := accounts[0]
	if fit, ok := a.known(set, args); ok {
		own = fit[0]
	}
	if limits == nil || len(accounts) == 1 {
		return own.Line, nil
	}
	l, err := limits(ctx)
	if err != nil {
		log.Printf("[WARN] the limits cannot be read, a new session stays on %s: %v", own.Name, err)
		return own.Line, nil
	}
	return a.withRoom(accounts, own, l).Line, nil
}

// withRoom goes by what is known. An account without a number counts as one with room, and is never switched to.
func (a *Agent) withRoom(accounts []config.Account, own config.Account, l agent.Limits) config.Account {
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
		if other := a.withRoom(accounts, own, l); other.Name != own.Name {
			res[own.Name] = other.Name
		}
	}
	return res
}

// Again starts the same account anew. What the process says of it counts first, since the hooks can still tell of the one
// before it in the pane. The conversation decides what that leaves open, and else the first account does.
func (a *Agent) Again(pane string, args []string) string {
	set := a.p.Settings()
	accounts, ok := a.known(set, args)
	if !ok || len(accounts) == 0 {
		return ""
	}
	// a command that fits no better than the bare name says nothing, as each of them can end up as a plain claude
	if config.Fits(accounts[0].Line, args, a.p.Home).Compare(config.Fits(Name, args, a.p.Home)) <= 0 {
		accounts = append(accounts, set.Accounts(a.p.Home)...)
	}
	own, lines := accounts[0], a.Launchers(a.Conversation(pane))
	if i := slices.IndexFunc(accounts, func(other config.Account) bool { return slices.Contains(lines, other.Line) }); i >= 0 {
		own = accounts[i]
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
	return agent.Supervisor{Command: a.supervise(line), Files: map[string]string{"CLAUDE.md": b.Rules, ".claude/agents/chat.md": a.definition(b.Chats),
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
	if a.AsksTrust(text) {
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

// AsksTrust looks for the answer that only this question has.
func (a *Agent) AsksTrust(text string) bool { return strings.Contains(text, trusts) }

// quoted makes one word of a text for a shell.
func quoted(text string) string {
	if plain.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
