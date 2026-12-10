package store

import "context"

// Inbox read state: a user's mark on a waiting gig, for its current wait. ResetInboxReads clears a
// gig's marks when something new arrives (a question or report, or the gig entering a Waiting status
// again), so the item is unread for everyone.

// SetInboxRead marks gigs read (read) or unread (!read) for user. The caller checked that the user
// can view each gig.
func SetInboxRead(ctx context.Context, q Q, user int64, gigs []int64, read bool) error {
	for _, g := range gigs {
		var err error
		if read {
			_, err = q.ExecContext(ctx, `INSERT INTO inbox_reads (gig_id, user_id, read_at) VALUES (?,?,?)
				ON CONFLICT (gig_id, user_id) DO UPDATE SET read_at = excluded.read_at`, g, user, Now())
		} else {
			_, err = q.ExecContext(ctx, `DELETE FROM inbox_reads WHERE gig_id = ? AND user_id = ?`, g, user)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// InboxReads returns which of gigs user has marked read.
func InboxReads(ctx context.Context, q Q, user int64, gigs []int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	if len(gigs) == 0 {
		return out, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT gig_id FROM inbox_reads WHERE user_id = ? AND gig_id IN (`+placeholders(len(gigs))+`)`,
		append([]any{user}, int64Args(gigs)...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var g int64
		if err := rows.Scan(&g); err != nil {
			return nil, err
		}
		out[g] = true
	}
	return out, rows.Err()
}

// ResetInboxReads makes the gig unread again for every user.
func ResetInboxReads(ctx context.Context, q Q, gig int64) error {
	_, err := q.ExecContext(ctx, `DELETE FROM inbox_reads WHERE gig_id = ?`, gig)
	return err
}
