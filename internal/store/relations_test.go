package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
)

// TestRelationsAcrossWorkspaces: a link may join gigs of two workspaces; a blocker in the other
// workspace counts, a cycle through both is refused, the activity entry goes on both gigs (each in
// its workspace, with the link seen from it), and Redact leaves nothing of the other side but
// whether it blocks and is open.
func TestRelationsAcrossWorkspaces(t *testing.T) {
	f := newFixture(t)
	var other *Project
	f.tx(t, func(tx *sql.Tx) error {
		w, err := CreateWorkspace(f.ctx, tx, f.a, "atlas", "Atlas", nil)
		if err != nil {
			return err
		}
		other, err = CreateProject(f.ctx, tx, f.a, w.ID, "main", "Main", "ATL", nil)
		return err
	})
	held := f.gig(t, NewGig{ProjectID: f.p1.ID, Title: "held here"})
	blocker := f.gig(t, NewGig{ProjectID: other.ID, Title: "blocker there"})
	if held.WorkspaceID == blocker.WorkspaceID {
		t.Fatal("fixture: both gigs in one workspace")
	}

	// held is the changed gig: "blocked_by blocker"
	f.tx(t, func(tx *sql.Tx) error { return AddRelation(f.ctx, tx, f.a, blocker, held, held, "blocks") })
	if got := f.get(t, held.ID); got.BlockedBy != 1 {
		t.Fatalf("blocked_by = %d, want 1 (blocker in another workspace)", got.BlockedBy)
	}
	// across workspaces the link is recorded on both gigs, each in its workspace, seen from it
	both := func(action string) {
		t.Helper()
		rows, err := f.s.R.Query(`SELECT workspace_id, entity_id, data FROM activity WHERE action = ? ORDER BY id`, action)
		must(t, err)
		defer rows.Close()
		want := map[int64][3]any{
			held.ID:    {held.WorkspaceID, "blocked_by", blocker},
			blocker.ID: {blocker.WorkspaceID, "blocks", held},
		}
		seen := 0
		for rows.Next() {
			var ws, gig int64
			var data string
			must(t, rows.Scan(&ws, &gig, &data))
			var d map[string]any
			_ = json.Unmarshal([]byte(data), &d)
			w, ok := want[gig]
			other := w[2].(*Gig)
			if !ok || ws != w[0] || d["kind"] != w[1] || d["to"] != other.Key || d["to_id"] != float64(other.ID) {
				t.Fatalf("%s on gig %d, ws %d: %s", action, gig, ws, data)
			}
			seen++
		}
		if seen != 2 {
			t.Fatalf("%s: %d entries, want one per gig", action, seen)
		}
	}
	both("relation.added")

	// the reverse link would close a cycle across the two workspaces
	err := f.s.Tx(f.ctx, func(tx *sql.Tx) error { return AddRelation(f.ctx, tx, f.a, held, blocker, blocker, "blocks") })
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("cycle across workspaces: %v", err)
	}

	rs, err := GigRelations(f.ctx, f.s.R, held.ID)
	must(t, err)
	if len(rs) != 1 || rs[0].WorkspaceID != blocker.WorkspaceID || rs[0].FromKey != blocker.Key || !rs[0].Open {
		t.Fatalf("relations: %+v", rs)
	}
	r := rs[0]
	r.Redact(held.ID)
	if !r.Hidden || r.From != 0 || r.FromKey != "" || r.Title != "" || r.StatusName != "" || r.StatusCategory != "" || r.WorkspaceID != 0 ||
		r.To != held.ID || r.ToKey != held.Key || !r.Open {
		t.Fatalf("redacted blocker: %+v", r)
	}
	// seen from the blocker, the hidden side is the gig it blocks: open isn't told
	r = rs[0]
	r.Redact(blocker.ID)
	if !r.Hidden || r.To != 0 || r.ToKey != "" || r.Open || r.From != blocker.ID {
		t.Fatalf("redacted blocked gig: %+v", r)
	}

	// removing it records on both gigs too
	f.tx(t, func(tx *sql.Tx) error { return RemoveRelation(f.ctx, tx, f.a, blocker, held, blocker, "blocks") })
	both("relation.removed")
	if got := f.get(t, held.ID); got.BlockedBy != 0 {
		t.Fatalf("blocked_by = %d after unlinking", got.BlockedBy)
	}
}
