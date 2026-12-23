package store

import (
	"context"
	"database/sql"
	"errors"
)

// A gig belongs to its nearest epic ancestor, at any depth and in any project of the workspace. An epic
// in the trash doesn't count, and an epic doesn't belong to itself.

const liveEpic = `CASE WHEN a.epic = 1 AND a.deleted_at IS NULL THEN 1 ELSE 0 END`

// epicWalk starts at each gig whose id matches starts (a condition on it) and walks up its parents to
// the nearest epic, the start included. In its rows (start_id, id, epic) the walk ends at an epic, so
// each start has at most one row with epic = 1. A gig's own epic is the walk from its parent.
func epicWalk(starts string) string {
	return `WITH RECURSIVE up(start_id, id, parent_id, epic) AS (
		SELECT a.id, a.id, a.parent_id, ` + liveEpic + ` FROM gigs a WHERE a.id ` + starts + `
		UNION SELECT up.start_id, a.id, a.parent_id, ` + liveEpic + ` FROM up JOIN gigs a ON a.id = up.parent_id WHERE up.epic = 0) `
}

// epicUnder is the epic a gig with this parent belongs to (0: none).
func epicUnder(ctx context.Context, q Q, parent *int64) (int64, error) {
	if parent == nil {
		return 0, nil
	}
	var id int64
	err := q.QueryRowContext(ctx, epicWalk("= ?")+`SELECT id FROM up WHERE epic = 1`, *parent).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// epicPlace is where a gig (0: one not made yet) of an epic goes in status column st when nobody picked
// a place: right after the last of the epic's gigs there, else fallback.
func epicPlace(ctx context.Context, q Q, st, gig, epic int64, fallback Place) (Place, error) {
	if epic == 0 {
		return fallback, nil
	}
	var last int64
	err := q.QueryRowContext(ctx, epicWalk(`IN (SELECT parent_id FROM gigs WHERE status_id = ?)`)+`SELECT c.id FROM gigs c JOIN up ON up.start_id = c.parent_id
		WHERE up.epic = 1 AND up.id = ? AND c.status_id = ? AND c.id != ? AND c.deleted_at IS NULL AND c.archived_at IS NULL
		ORDER BY c.position DESC, c.id DESC LIMIT 1`, st, epic, st, gig).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	return Place{Where: "after", GigID: last}, err
}

// BoardEpic is an epic that gigs on a project's board belong to; it may be in another project.
type BoardEpic struct {
	ID        int64   `json:"id"`
	Key       string  `json:"key"`
	ProjectID int64   `json:"project_id"`
	Title     string  `json:"title"`
	Color     *string `json:"color"`
	Gigs      []int64 `json:"gigs" doc:"Ids of the board's gigs whose nearest epic this is, at any depth"`
}

// BoardEpics groups a project's gigs (as its board lists them) by the epic they belong to.
func BoardEpics(ctx context.Context, q Q, project int64, gigs []*Gig) ([]*BoardEpic, error) {
	rows, err := q.QueryContext(ctx, epicWalk(`IN (SELECT parent_id FROM gigs WHERE project_id = ? AND deleted_at IS NULL AND archived_at IS NULL)`)+
		`SELECT up.start_id, t.id, p.key || '-' || t.number, t.project_id, t.title, t.color
		FROM up JOIN gigs t ON t.id = up.id JOIN projects p ON p.id = t.project_id WHERE up.epic = 1 ORDER BY t.id`, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*BoardEpic{}
	byParent := map[int64]*BoardEpic{}
	for rows.Next() {
		var parent int64
		var color sql.NullString
		e := &BoardEpic{Gigs: []int64{}}
		if err := rows.Scan(&parent, &e.ID, &e.Key, &e.ProjectID, &e.Title, &color); err != nil {
			return nil, err
		}
		e.Color = ptrStr(color)
		if n := len(out); n > 0 && out[n-1].ID == e.ID {
			e = out[n-1]
		} else {
			out = append(out, e)
		}
		byParent[parent] = e
	}
	for _, t := range gigs {
		if t.ParentID == nil {
			continue
		}
		if e := byParent[*t.ParentID]; e != nil {
			e.Gigs = append(e.Gigs, t.ID)
		}
	}
	return out, rows.Err()
}
