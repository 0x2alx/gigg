package store

import (
	"context"
	"strings"
)

// SetSummary replaces a gig's summary ("" clears it). Setting it stamps summary_at and summary_by,
// even with the same text (the writer confirms it is still current); clearing empties all three.
// The text's changes get an activity entry; no notification goes out, and neither the version nor
// last_progress_at moves (a summary never conflicts with someone's edit of the gig).
func SetSummary(ctx context.Context, q Q, a Actor, t *Gig, md string) (*Gig, error) {
	md = strings.TrimSpace(md)
	var at, by any
	if md != "" {
		at, by = Now(), a.UserID
	}
	if _, err := q.ExecContext(ctx, `UPDATE gigs SET summary_md = ?, summary_at = ?, summary_by = ?, updated_at = ? WHERE id = ?`,
		md, at, by, Now(), t.ID); err != nil {
		return nil, err
	}
	after, err := GetGig(ctx, q, t.ID)
	if err != nil {
		return nil, err
	}
	if diff := AuditDiff("gig", t, after); len(diff) > 0 {
		if _, err := Activity(ctx, q, a, &t.WorkspaceID, &t.ProjectID, "gig.updated", "gig", t.ID, diff); err != nil {
			return nil, err
		}
	}
	return after, nil
}
