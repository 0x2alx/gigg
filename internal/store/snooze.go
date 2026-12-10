package store

import "context"

// Snooze: a user's own hide on a gig, for their board and table views only. WakeSnoozes ends every
// snooze on a gig when something happens to it (a comment, a status change, a run starting or
// ending); a timed snooze also ends at its time (activeSnooze leaves it out from then on).

// Snooze is one user's snooze on a gig. Until is nil for "until something changes".
type Snooze struct {
	GigID       int64  `json:"gig_id"`
	WorkspaceID int64  `json:"workspace_id"`
	ProjectID   int64  `json:"project_id"`
	Until       *int64 `json:"until"`
	SnoozedAt   int64  `json:"snoozed_at"`
}

// activeSnooze: the condition for a gig_snoozes row s that still holds (the caller passes now).
const activeSnooze = "(s.until IS NULL OR s.until > ?)"

// SnoozeGig snoozes the gig for user (replacing an earlier snooze). The caller checked that the user
// can view it.
func SnoozeGig(ctx context.Context, q Q, user int64, gig *Gig, until *int64) (*Snooze, error) {
	now := Now()
	if until != nil && *until <= now {
		return nil, Invalid("until must be in the future")
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO gig_snoozes (gig_id, user_id, until, snoozed_at) VALUES (?,?,?,?)
		ON CONFLICT (gig_id, user_id) DO UPDATE SET until = excluded.until, snoozed_at = excluded.snoozed_at`, gig.ID, user, nullInt(until), now); err != nil {
		return nil, err
	}
	return &Snooze{GigID: gig.ID, WorkspaceID: gig.WorkspaceID, ProjectID: gig.ProjectID, Until: until, SnoozedAt: now}, nil
}

// UnsnoozeGig ends user's snooze on the gig (none: nothing to do).
func UnsnoozeGig(ctx context.Context, q Q, user, gig int64) error {
	_, err := q.ExecContext(ctx, `DELETE FROM gig_snoozes WHERE gig_id = ? AND user_id = ?`, gig, user)
	return err
}

// WakeSnoozes ends every snooze on the gig.
func WakeSnoozes(ctx context.Context, q Q, gig int64) error {
	_, err := q.ExecContext(ctx, `DELETE FROM gig_snoozes WHERE gig_id = ?`, gig)
	return err
}

// Snoozes lists user's snoozes still in force on gigs out of the trash, with each gig's workspace and
// project (for the caller's visibility check).
func Snoozes(ctx context.Context, q Q, user int64) ([]Snooze, error) {
	rows, err := q.QueryContext(ctx, `SELECT s.gig_id, t.workspace_id, t.project_id, s.until, s.snoozed_at FROM gig_snoozes s
		JOIN gigs t ON t.id = s.gig_id WHERE s.user_id = ? AND t.deleted_at IS NULL AND `+activeSnooze+` ORDER BY s.gig_id`, user, Now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Snooze
	for rows.Next() {
		var s Snooze
		if err := rows.Scan(&s.GigID, &s.WorkspaceID, &s.ProjectID, &s.Until, &s.SnoozedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
