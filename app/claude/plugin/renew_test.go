package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (d *desk) codex() string { return filepath.Join(d.Home, ".codex", "skills", name, skillFile) }

func upToDate(t *testing.T) *desk {
	t.Helper()
	d := newDesk(t)
	d.Version = "1.2.0"
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".codex"), 0o750))
	d.install()
	require.NoError(t, d.Renew(t.Context()))
	d.ran = nil
	return d
}

// updated is the next release, whose files all differ.
func (d *desk) updated() {
	d.Version, d.now = d.Version+"1", d.now.Add(time.Hour)
	d.Program += "-2"
}

func TestPlugin_RenewBringsWhatSetupInstalledUpToDateOnce(t *testing.T) {
	d := upToDate(t)
	keys := d.text(filepath.Join(d.conf, keymapFile))
	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, []string{". plugin marketplace update " + name, ". plugin update " + pluginID}, d.ran)
	assert.Contains(t, d.text(d.codex()), d.Program)
	assert.Contains(t, d.text(d.at().files()[2].path), d.Program)
	assert.Equal(t, d.at().written(), d.claudes[""].version)
	assert.Equal(t, keys, d.text(filepath.Join(d.conf, keymapFile)), "a file of agterm is the user's")
	assert.Empty(t, d.Edited())

	calls := len(d.runner.RunCalls())
	require.NoError(t, d.Renew(t.Context()))
	assert.Len(t, d.runner.RunCalls(), calls, "the next start asks nobody")
}

func TestPlugin_RenewLeavesWhatTheUserChanged(t *testing.T) {
	d := upToDate(t)
	hooks := d.at().files()[2].path
	mine := d.text(d.codex()) + "\nmine\n"
	d.put(d.codex(), mine)
	d.put(hooks, "{}")
	assert.Empty(t, d.Edited(), "there is nothing newer")
	old, err := d.Outdated(t.Context())
	require.NoError(t, err)
	assert.False(t, old)

	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, mine, d.text(d.codex()))
	assert.Equal(t, "{}", d.text(hooks))
	assert.Contains(t, d.text(d.at().files()[3].path), d.Program, "the other files are renewed")
	assert.Equal(t, []string{hooks, d.codex()}, d.Edited())

	require.NoError(t, d.Keep())
	assert.Empty(t, d.Edited())
	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, mine, d.text(d.codex()))
	assert.Equal(t, []string{hooks, d.codex()}, d.Edited(), "there is something newer again")

	plan, err := d.Plan(t.Context())
	require.NoError(t, err)
	assert.Contains(t, kinds(plan), "leave hooks.json")
	assert.Contains(t, kinds(plan), "leave SKILL.md")

	require.NoError(t, os.Remove(d.codex()))
	d.install()
	assert.Contains(t, d.text(d.codex()), d.Program)
	assert.Equal(t, []string{hooks}, d.Edited())
}

// claude code reads the version in both, and saw the old one in the list for good
func TestPlugin_BothFilesWithTheVersionAreRenewed(t *testing.T) {
	d := upToDate(t)
	market := d.at().files()[0].path
	d.put(market, d.text(market)+"\n")
	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.Contains(t, d.text(market), d.at().written())
	assert.Empty(t, d.Edited())
}

// the page compares the plan the user saw with the one of the moment he says yes, and the first setup never passed
func TestPlugin_TheReceiptInAPlanDoesNotDependOnTheTime(t *testing.T) {
	d := newDesk(t)
	receipt := func() string {
		plan, err := d.Plan(t.Context())
		require.NoError(t, err)
		require.Equal(t, d.receiptPath(), plan[0].Path)
		return plan[0].Text
	}
	first := receipt()
	d.now = d.now.Add(time.Second)
	assert.Equal(t, first, receipt())
}

// files that setup wrote before it noted their sums passed for changed by the user, and stayed old for good
func TestPlugin_RenewTakesUpWhatAReceiptWithoutSumsNames(t *testing.T) {
	d := upToDate(t)
	d.note(func(r map[string]any) { delete(r, "sums"); delete(r, "version") })
	require.NoError(t, d.Renew(t.Context()))
	d.updated()
	assert.Empty(t, d.Edited())
	require.NoError(t, d.Renew(t.Context()))
	assert.Contains(t, d.text(d.codex()), d.Program)
	assert.Contains(t, d.text(d.at().files()[2].path), d.Program)
}

// the plugin of an account that left the settings stayed old, and each start tried to renew all again
func TestPlugin_RenewLeavesAnAccountThatIsNoMoreInTheSettings(t *testing.T) {
	d := newDesk(t)
	d.Version = "1.2.0"
	other := filepath.Join(d.Home, ".claude-work")
	require.NoError(t, os.MkdirAll(other, 0o750))
	d.claudes[other] = &claudeState{out: "yes"}
	d.settings.Claude = []string{"claude", "claude-work=" + other}
	d.install()
	was := d.claudes[other].version
	require.NotEmpty(t, was)
	d.settings.Claude = []string{"claude"}
	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, was, d.claudes[other].version)
	assert.Equal(t, d.Version, d.noted()["version"])
}

func TestPlugin_RenewAddsNothing(t *testing.T) {
	d := newDesk(t)
	d.Version = "1.2.0"
	before := d.all()
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, before, d.all(), "setup never ran")

	d = upToDate(t)
	require.NoError(t, os.MkdirAll(filepath.Join(d.Home, ".gemini", "config"), 0o750))
	require.NoError(t, os.Remove(d.codex()))
	d.claudes[""].version = ""
	d.updated()
	require.NoError(t, d.Renew(t.Context()))
	assert.NoFileExists(t, d.codex())
	assert.NoFileExists(t, filepath.Join(d.Home, ".gemini", "config", "skills", name, skillFile))
	assert.Empty(t, d.claudes[""].version)

	d = upToDate(t)
	d.updated()
	d.Version = ""
	require.NoError(t, d.Renew(t.Context()))
	assert.Empty(t, d.ran, "a build of somebody’s own")
}

func TestPlugin_RenewTriesAgainAfterAnError(t *testing.T) {
	d := upToDate(t)
	d.updated()
	d.failing = "plugin update"
	require.Error(t, d.Renew(t.Context()))
	d.failing = ""
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, d.at().written(), d.claudes[""].version)

	d.updated()
	d.programs = nil
	require.Error(t, d.Renew(t.Context()), "Claude Code is not found")
	d.programs = []string{"claude"}
	require.NoError(t, d.Renew(t.Context()))
	assert.Equal(t, d.at().written(), d.claudes[""].version)
}

func TestPlugin_ApplyLeavesAFileThatWasChangedSinceThePlan(t *testing.T) {
	d := upToDate(t)
	d.updated()
	plan, err := d.Plan(t.Context())
	require.NoError(t, err)
	d.put(d.codex(), "mine "+skillMarker)
	require.ErrorContains(t, d.Apply(t.Context(), plan), "changed meanwhile")
	assert.Equal(t, "mine "+skillMarker, d.text(d.codex()))
}
