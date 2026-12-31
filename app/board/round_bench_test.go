package board

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
	"github.com/umputun/agterm-hub/app/sessions"
	"github.com/umputun/agterm-hub/app/store"
)

// BenchmarkRound measures the same window with a warm record and after a change invalidates the store's cache.
func BenchmarkRound(b *testing.B) {
	for _, size := range []struct{ active, filed, pending int }{
		{10, 0, 0}, {10, 2000, 0}, {10, 10000, 0},
		{100, 0, 0}, {100, 2000, 0}, {100, 2000, 100},
		{500, 50000, 0},
	} {
		for _, changed := range []bool{false, true} {
			name := fmt.Sprintf("active=%d/filed=%d/pending=%d/change=%t", size.active, size.filed, size.pending, changed)
			b.Run(name, func(b *testing.B) {
				w := newBench(b, agtermtest.Start(b))
				b.Cleanup(w.stop)
				seedRound(b, w, size.active, size.filed, size.pending)
				ctx := b.Context()
				for range 2 {
					require.NoError(b, w.Round(ctx))
				}
				require.Len(b, w.rows, size.active)
				require.Len(b, w.last.Load().older, size.filed)
				for _, r := range w.rows {
					require.Equal(b, store.StageImplementing, r.State)
				}
				mail, err := w.Store.Undelivered(ctx, w.id)
				require.NoError(b, err)
				require.Len(b, mail, size.pending)
				rev := w.Store.Rev()
				var writes uint64
				b.ReportAllocs()
				for b.Loop() {
					if changed {
						b.StopTimer()
						reply := fmt.Sprintf("progress %d", writes)
						require.NoError(b, w.Store.ChangeTask(ctx, 1, store.Change{Reply: &reply}))
						writes++
						b.StartTimer()
					}
					if err := w.Round(ctx); err != nil {
						b.Fatal(err)
					}
				}
				require.Equal(b, rev+writes, w.Store.Rev(), "unexpected writes during the measured rounds")
			})
		}
	}
}

// seedRound populates the temporary SQLite database before the first read. Each active task has its own running
// session. Old results stay outside the recent list so the cost of history can be measured separately.
func seedRound(b *testing.B, w *bench, active, filed, pending int) {
	b.Helper()
	db, err := sql.Open("sqlite", filepath.Join(w.dir, "hub.db"))
	require.NoError(b, err)
	defer db.Close()
	tx, err := db.Begin()
	require.NoError(b, err)
	defer func() { _ = tx.Rollback() }()
	now := w.now()
	archived := now - 365*24*60*60
	for id := 1; id <= active; id++ {
		title := fmt.Sprintf("Implement feature %d", id)
		var s sessions.Opened
		s, err = w.open(b.Context(), sessions.Opening{Title: title, Project: w.project})
		require.NoError(b, err)
		w.works(store.Task{Session: s.Session, Pane: s.PaneID})
		_, err = tx.Exec(`INSERT INTO tasks(id,window,machine,project,title,session,pane,conversation,created,stage,reported)
            VALUES(?,?,?,?,?,?,?,?,?,?,?)`, id, w.id, w.Hub.Machine, w.project, title, s.Session, s.PaneID, w.talk(s.PaneID), now-60, store.StageImplementing, now-30)
		require.NoError(b, err)
	}
	_, err = tx.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 WHERE ? > 0 UNION ALL SELECT i+1 FROM n WHERE i < ?)
        INSERT INTO tasks(id,window,machine,project,title,session,pane,conversation,created,reported,archived,result,seen)
        SELECT ?+i,?,?,?,'Completed feature '||i,'old-'||i,'pane-'||i,'conversation-'||i,?-i-60,?-i,?-i,?+i,?+i FROM n`,
		filed, filed, active, w.id, w.Hub.Machine, w.project, archived, archived, archived, active, active)
	require.NoError(b, err)
	_, err = tx.Exec(`INSERT INTO log(id,window,machine,view,task,author,kind,text,created)
        SELECT id,window,machine,?,id,?,CASE WHEN archived=0 THEN ? ELSE ? END,title,reported FROM tasks`,
		store.ViewTasks, store.AuthorSession, store.KindStage, store.KindResult)
	require.NoError(b, err)
	// These messages are already released. The stub hooks leave them waiting between rounds.
	_, err = tx.Exec(`INSERT INTO messages(id,machine,task,kind,text,session,pane,conversation,created,out)
        SELECT 'user-'||id,machine,id,?,'Check progress',session,pane,conversation,?,1 FROM tasks WHERE id<=?`,
		store.MailUser, now, pending)
	require.NoError(b, err)
	require.NoError(b, tx.Commit())
}
