package sessions

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/sessions/mocks"
)

const trustScreen = " " + trusts + "\n"

// pane is what a supervisor shows after some time.
type pane struct {
	after  time.Duration
	runs   []string
	screen string
	column int
}

func play(steps ...pane) (*mocks.AgtermMock, site) {
	began := time.Now()
	m, w := still(agterm.Session{})
	now := func() pane {
		res := steps[0]
		for _, s := range steps {
			if time.Since(began) >= s.after {
				res = s
			}
		}
		return res
	}
	m.TreeFunc = func(context.Context, string) (agterm.Tree, error) {
		node := agterm.Session{ID: "S", Foreground: now().runs}
		if len(node.Foreground) == 0 {
			node.LeftShell = "zsh"
		}
		return agterm.Tree{Workspaces: []agterm.Workspace{{Sessions: []agterm.Session{node}}}}, nil
	}
	m.TextFunc = func(context.Context, agterm.TextRequest) (string, error) { return now().screen, nil }
	m.CursorFunc = func(context.Context, string, string, string) (int, error) { return now().column, nil }
	return m, w
}

func start() starting {
	return starting{agent: anAgent(fixed("claude2")), session: "S", command: "claude2 --supervise", awaited: true}
}

func TestSite_ReadyWaitsForTheInputBox(t *testing.T) {
	claude := []string{"sh", "/opt/claude2"}
	tests := []struct {
		name  string
		steps []pane
		took  time.Duration
		want  string
	}{
		{"its box", []pane{{}, {after: time.Second, runs: claude}, {after: 3 * time.Second, runs: claude, screen: box, column: 2}}, 3 * time.Second, ""},
		{"a prompt of the shell", []pane{{screen: "❯ ", column: 2}}, readyWait,
			"the supervisor did not start with claude2 --supervise. Try that command in a terminal, then open the hub again"},
		{"a program nobody knows", []pane{{runs: []string{"wrapper"}}}, readyWait,
			"the supervisor was not ready within 30 seconds. Look at what it asks in the session agterm-hub, then open the hub again"},
		{"no such command", []pane{{screen: "$ "}, {after: time.Second, screen: "zsh: command not found: claude2\n$ "}}, time.Second,
			"there is no command claude2 in your shell. Install the agent, or name the command that starts it in the settings of the hub"},
		{"another command is missing", []pane{{screen: "zsh: command not found: motd\n$ "}, {after: time.Second, runs: claude, screen: box, column: 2}}, time.Second, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m, w := play(tt.steps...)
				began := time.Now()
				err := w.ready(t.Context(), start())
				if tt.want == "" {
					require.NoError(t, err)
				} else {
					require.EqualError(t, err, tt.want)
				}
				assert.Equal(t, tt.took, time.Since(began))
				assert.Empty(t, m.SelectSessionCalls())
				assert.Empty(t, m.CloseHUDCalls())
			})
		})
	}
}

func TestSite_ReadyIsNotAnotherAgentOfTheSameWrapper(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, w := play(pane{runs: []string{"work", "codex"}, screen: box, column: 2})
		s := start()
		s.agent = anAgent(func() config.Settings { return config.Settings{Claude: []string{"work claude"}, Codex: "work codex"} })
		require.ErrorContains(t, w.ready(t.Context(), s), "the supervisor was not ready within 30 seconds")
	})
}

func TestStarting_NoCommandIsMissingWhenItsNameCannotBeRead(t *testing.T) {
	s := starting{command: "claude 'x"}
	require.NoError(t, s.missing(agterm.Session{LeftShell: "zsh"}, "zsh: command not found: motd\n"))
}

func TestStarting_NamesTheInterpreterOrTheScriptThatIsMissing(t *testing.T) {
	s, shell := starting{command: "node /opt/tools/cli.js --supervise"}, agterm.Session{LeftShell: "zsh"}
	require.ErrorContains(t, s.missing(shell, "zsh: command not found: node\n"), "there is no command node in your shell")
	says := func(module string) string {
		return "node:internal/modules/cjs/loader:1228\n  throw err;\n  ^\n\nError: Cannot find module '" + module + "'\n    at node:internal/main/run_main_module:36:49 {\n" +
			"  code: 'MODULE_NOT_FOUND',\n  requireStack: []\n}\n"
	}
	require.ErrorContains(t, s.missing(shell, says("/opt/tools/cli.js")), "there is no command cli.js in your shell")
	for _, other := range []string{"node-fetch", "cli.js", "./cli.js", "/opt/node/lib.js", "/opt/other/cli.js", "/opt/tools/cli.js/lib", "/opt/tools/my-cli.js"} {
		require.NoError(t, s.missing(shell, says(other)), other)
	}
	for _, command := range []string{"node ~/tools/cli.js", "node --no-warnings tools/cli.js", "node ./tools/cli.js"} {
		s.command = command
		require.ErrorContains(t, s.missing(shell, says("/home/user/tools/cli.js")), "there is no command cli.js in your shell", command)
		require.NoError(t, s.missing(shell, says("/home/user/other/cli.js")), command)
	}
	for command, script := range map[string]string{"node .tools/cli.js": "/home/user/.tools/cli.js", "node ~/.cli.js": "/home/user/.cli.js",
		"node --require /opt/other/cli.js /opt/tools/cli.js": "/opt/tools/cli.js"} {
		s.command = command
		require.ErrorContains(t, s.missing(shell, says(script)), "there is no command "+filepath.Base(script)+" in your shell", command)
		require.NoError(t, s.missing(shell, says("/home/user/tools/cli.js")), command)
		require.NoError(t, s.missing(shell, says("/opt/other/cli.js")), command)
	}
	s.command = "node $(which boss)"
	require.NoError(t, s.missing(shell, says("/opt/node")))
	require.NoError(t, s.missing(shell, "zsh: command not found: motd\n"))
	require.NoError(t, s.missing(agterm.Session{}, "zsh: command not found: node\n"))
}

func TestSite_ReadyHasTheUserAnswerWhatClaudeAsks(t *testing.T) {
	claude := []string{"claude2"}
	const late = "the supervisor was not ready within 10 minutes. Answer what it asks in the session agterm-hub, then open the hub again"
	asks := pane{runs: claude, screen: trustScreen, column: 2}
	tests := []struct {
		name  string
		steps []pane
		took  time.Duration
		want  string
	}{
		{"he trusts it", []pane{asks, {after: 5 * time.Minute, runs: claude, screen: box, column: 2}}, 5 * time.Minute, ""},
		{"he does not", []pane{asks, {after: time.Minute, screen: "$ "}}, time.Minute,
			"the supervisor ended before it was ready. Open the hub again, answer what it asks, and trust the folder of the hub"},
		{"he is away", []pane{asks}, askWait, late},
		{"a login before its box", []pane{{runs: claude, screen: "Pick a theme\n"}, {after: 3 * time.Minute, runs: claude, screen: box, column: 2}}, 3 * time.Minute, ""},
		{"a menu nobody answers", []pane{{runs: claude, screen: "Pick a theme\n", column: 2}}, readyWait + askWait, late},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m, w := play(tt.steps...)
				began := time.Now()
				err := w.ready(t.Context(), start())
				if tt.want == "" {
					require.NoError(t, err)
				} else {
					require.EqualError(t, err, tt.want)
				}
				assert.Equal(t, tt.took, time.Since(began))
				assert.Len(t, m.SelectSessionCalls(), 1)
				require.Len(t, m.OpenHUDCalls(), 1)
				assert.Equal(t, askNote, m.OpenHUDCalls()[0].H.Detail)
				assert.Len(t, m.CloseHUDCalls(), 1)
			})
		})
	}
}

func TestSite_ReadyLeavesTheUserWhereHeIsWhenNobodyOpenedTheHub(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, w := play(pane{runs: []string{"claude2"}, screen: "Loading\n"})
		s := start()
		s.awaited = false
		began := time.Now()
		require.EqualError(t, w.ready(t.Context(), s),
			"the supervisor was not ready within 30 seconds. Look at what it asks in the session agterm-hub, then open the hub again")
		assert.Equal(t, readyWait, time.Since(began))
		assert.Empty(t, m.SelectSessionCalls())
		assert.Empty(t, m.OpenHUDCalls())
	})
}

func TestSite_ReadyDoesNotWaitForAQuestionNobodySees(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, w := play(pane{runs: []string{"claude2"}, screen: trustScreen})
		m.SelectSessionFunc = func(context.Context, string, string) error { return assert.AnError }
		err := w.ready(t.Context(), start())
		require.ErrorIs(t, err, assert.AnError)
		require.ErrorContains(t, err, "the supervisor asks something in the session agterm-hub. Answer it there")
		assert.Empty(t, m.OpenHUDCalls())
	})
}

func TestSite_ReadyEndsWithWhatItCannotRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m, w := play(pane{runs: []string{"claude2"}, screen: box})
		m.CursorFunc = func(context.Context, string, string, string) (int, error) { return 0, assert.AnError }
		require.ErrorIs(t, w.ready(t.Context(), start()), assert.AnError)
		m.TextFunc = func(context.Context, agterm.TextRequest) (string, error) { return "", assert.AnError }
		require.ErrorIs(t, w.ready(t.Context(), start()), assert.AnError)
		m.TreeFunc = func(context.Context, string) (agterm.Tree, error) { return agterm.Tree{}, nil }
		require.ErrorIs(t, w.ready(t.Context(), start()), errClosed)
	})
}
