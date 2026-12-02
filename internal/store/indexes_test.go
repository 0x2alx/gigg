package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

// The queries that run every minute (Housekeeping) and on every gig history open read through
// migration 0024's indexes instead of the whole run and comment history, on SQLite and PostgreSQL.
// PostgreSQL plans an empty table as a sequential scan, so seq scans are switched off there: the test
// asks whether the planner can use the index, which it then does once the table is large.
func TestHistoryIndexesUsed(t *testing.T) {
	f := newFixture(t)
	for _, c := range []struct{ query, index string }{
		// the progress purge in Housekeeping
		{`DELETE FROM activity WHERE entity_type = 'run' AND action = 'run.progress' AND at < 1`, "activity_progress"},
		// closeStaleRuns
		{`SELECT r.id, r.workspace_id, r.gig_id, t.project_id, r.started_at FROM runs r JOIN gigs t ON t.id = r.gig_id
			WHERE r.status = 'running' AND r.heartbeat_at < 1`, "runs_running"},
		// a gig's history (the api's activity query), inside the OR
		{`SELECT id, data FROM activity WHERE ` + strings.ReplaceAll(GigHistoryWhere, "?", "1") + ` ORDER BY id DESC LIMIT 500`, "activity_gig"},
	} {
		plan := explain(t, f.ctx, f.s, c.query)
		if !strings.Contains(plan, c.index) {
			t.Errorf("%s not used:\n%s\nplan:\n%s", c.index, c.query, plan)
		}
	}
}

// explain returns the query plan as text, one line per row.
func explain(t *testing.T, ctx context.Context, s *Store, query string) string {
	t.Helper()
	var b strings.Builder
	must(t, s.Tx(ctx, func(tx *sql.Tx) error {
		prefix := "EXPLAIN QUERY PLAN "
		if s.Postgres() {
			prefix = "EXPLAIN "
			if _, err := tx.ExecContext(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
				return err
			}
		}
		rows, err := tx.QueryContext(ctx, prefix+query)
		if err != nil {
			return err
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return err
		}
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return err
			}
			fmt.Fprintln(&b, vals...)
		}
		return rows.Err()
	}))
	return b.String()
}
