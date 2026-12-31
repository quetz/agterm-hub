package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/umputun/agterm-hub/app/agent"
)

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
	res := l.Account
	if mode := a.p.Settings().PermissionMode; mode != "" && mode != ownMode {
		res += " --permission-mode " + quoted(mode)
	}
	if l.Conversation != "" {
		res += " --resume " + quoted(l.Conversation)
	}
	return res
}

// Supervisor has the model and the effort of the settings. As project instructions its rules stay over a compaction, and
// the settings in its folder hold however that Claude is started again.
func (a *Agent) Supervisor(account string, b agent.Brief) (agent.Supervisor, error) {
	settings, err := json.MarshalIndent(map[string]any{
		"env": map[string]string{"AGTERM_STATUS_WRAPPER": noStatus},
		// it looks into projects outside its own folder. What goes out, such as WebFetch, still asks: it reads strangers' words
		"permissions": map[string][]string{"allow": {"Read", "Grep", "Glob"}},
	}, "", "  ")
	if err != nil {
		return agent.Supervisor{}, fmt.Errorf("make the settings of the supervisor: %w", err)
	}
	return agent.Supervisor{Command: a.supervise(account), Files: map[string]string{"CLAUDE.md": b.Rules, ".claude/agents/chat.md": b.Chats,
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
