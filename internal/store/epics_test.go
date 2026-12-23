package store

import (
	"database/sql"
	"strings"
	"testing"
)

// column is the titles in a project's status of a category, in board order.
func (f *fixture) column(t *testing.T, project int64, category string) string {
	t.Helper()
	ts, _, err := ListGigs(f.ctx, f.s.R, GigFilter{WorkspaceID: f.ws.ID, Projects: []int64{project}, Limit: 100})
	must(t, err)
	var out []string
	for _, g := range ts {
		if g.StatusCategory == category {
			out = append(out, g.Title)
		}
	}
	return strings.Join(out, " ")
}

func (f *fixture) wantColumn(t *testing.T, project int64, category, want string) {
	t.Helper()
	if got := f.column(t, project, category); got != want {
		t.Fatalf("%s: %q, want %q", category, got, want)
	}
}

// under makes a gig in To-Do, below parent when there is one.
func (f *fixture) under(t *testing.T, project int64, title string, parent *Gig) *Gig {
	t.Helper()
	n := NewGig{ProjectID: project, Title: title, Epic: strings.HasPrefix(title, "E")}
	if parent != nil {
		n.ParentID = &parent.ID
	}
	return f.gig(t, n)
}

func (f *fixture) move(t *testing.T, g *Gig, m Move) {
	t.Helper()
	f.tx(t, func(tx *sql.Tx) error {
		cur, err := GetGig(f.ctx, tx, g.ID)
		if err != nil {
			return err
		}
		_, err = MoveGig(f.ctx, tx, f.a, cur, 0, m)
		return err
	})
}

func (f *fixture) reparent(t *testing.T, g, parent *Gig) {
	t.Helper()
	var id *int64
	if parent != nil {
		id = &parent.ID
	}
	f.tx(t, func(tx *sql.Tx) error {
		cur, err := GetGig(f.ctx, tx, g.ID)
		if err != nil {
			return err
		}
		_, err = PatchGig(f.ctx, tx, f.a, cur, 0, GigPatch{ParentID: &id})
		return err
	})
}

// A new gig goes right after its epic's gigs in its column: the nearest epic above it, at any depth.
// With none there it goes to the bottom, also when the epic's own card is in the column.
func TestEpicPlaceOnCreate(t *testing.T) {
	f := newFixture(t)
	p := f.p1.ID
	e := f.under(t, p, "E", nil)
	f.under(t, p, "x", nil)
	a := f.under(t, p, "a", e)
	f.wantColumn(t, p, "todo", "E x a")
	f.under(t, p, "y", nil)
	f.under(t, p, "b", e)
	f.wantColumn(t, p, "todo", "E x a b y")
	f.under(t, p, "a1", a) // a subgig's subgig is the epic's too
	f.wantColumn(t, p, "todo", "E x a b a1 y")
	// an epic below an epic: its own card belongs to the outer one, its gigs to it
	inner := f.under(t, p, "Ein", a)
	f.wantColumn(t, p, "todo", "E x a b a1 Ein y")
	f.under(t, p, "i", inner)
	f.under(t, p, "z", nil)
	f.under(t, p, "j", inner)
	f.under(t, p, "c", e)
	f.wantColumn(t, p, "todo", "E x a b a1 Ein c y i j z")
	// a parent that is no epic groups nothing
	f.under(t, p, "x1", f.under(t, p, "w", nil))
	f.under(t, p, "x2", nil)
	f.wantColumn(t, p, "todo", "E x a b a1 Ein c y i j z w x1 x2")
}

// A new parent places a gig with its new epic's gigs. A change within the same epic, leaving one, or an
// epic with no gigs in the column leaves it where it is.
func TestEpicPlaceOnReparent(t *testing.T) {
	f := newFixture(t)
	p := f.p1.ID
	e, e2 := f.under(t, p, "E", nil), f.under(t, p, "E2", nil)
	a := f.under(t, p, "a", e)
	x := f.under(t, p, "x", nil)
	y := f.under(t, p, "y", nil)
	f.under(t, p, "z", nil)
	f.reparent(t, y, a) // below the epic's subgig
	f.wantColumn(t, p, "todo", "E E2 a y x z")
	f.move(t, y, Move{Place: Place{Where: "bottom"}})
	f.reparent(t, y, e) // the same epic: the drag stands
	f.wantColumn(t, p, "todo", "E E2 a x z y")
	f.reparent(t, x, e2)
	f.wantColumn(t, p, "todo", "E E2 a x z y")
	f.reparent(t, a, nil)
	f.wantColumn(t, p, "todo", "E E2 a x z y")
	f.reparent(t, a, e2)
	f.wantColumn(t, p, "todo", "E E2 x a z y")
}

// Entering another column goes after the epic's gigs there; a picked place wins, and a gig dragged
// away stays there.
func TestEpicPlaceOnMove(t *testing.T) {
	f := newFixture(t)
	p := f.p1.ID
	e := f.under(t, p, "E", nil)
	var g []*Gig
	for _, n := range []string{"a", "b", "c", "d"} {
		g = append(g, f.under(t, p, n, e))
	}
	x := f.under(t, p, "x", nil)
	y := f.under(t, p, "y", nil)
	doing := Move{Category: "doing"}
	f.move(t, x, doing)
	f.move(t, g[0], doing) // none there yet: the bottom
	f.move(t, y, doing)
	f.wantColumn(t, p, "doing", "x a y")
	f.move(t, g[1], doing)
	f.wantColumn(t, p, "doing", "x a b y")
	f.move(t, g[2], Move{Category: "doing", Place: Place{Where: "bottom"}})
	f.wantColumn(t, p, "doing", "x a b y c")
	f.move(t, g[2], Move{Category: "doing", Place: Place{Where: "before", GigID: x.ID}})
	f.wantColumn(t, p, "doing", "c x a b y")
	f.move(t, g[2], doing) // its own column: no snapping back
	f.wantColumn(t, p, "doing", "c x a b y")
	f.move(t, g[3], doing)
	f.wantColumn(t, p, "doing", "c x a b d y")
}

// The epic may be in another project, and gigs in the trash or the archive are no company.
func TestEpicPlaceAcrossProjects(t *testing.T) {
	f := newFixture(t)
	p := f.p1.ID
	e := f.under(t, f.p2.ID, "E", nil)
	a := f.under(t, p, "a", e)
	f.under(t, p, "x", nil)
	b := f.under(t, p, "b", e)
	f.wantColumn(t, p, "todo", "a b x")
	o := f.under(t, f.p2.ID, "o", e)
	f.wantColumn(t, f.p2.ID, "todo", "E o")
	f.move(t, o, Move{ProjectID: &p})
	f.wantColumn(t, p, "todo", "a b o x")

	f.tx(t, func(tx *sql.Tx) error {
		if _, err := TrashGig(f.ctx, tx, f.a, a, false); err != nil {
			return err
		}
		if _, err := TrashGig(f.ctx, tx, f.a, o, false); err != nil {
			return err
		}
		_, err := ArchiveGig(f.ctx, tx, f.a, b, true)
		return err
	})
	c := f.under(t, p, "c", e)
	f.wantColumn(t, p, "todo", "x c")

	ts, _, err := ListGigs(f.ctx, f.s.R, GigFilter{WorkspaceID: f.ws.ID, Projects: []int64{p}, Limit: 100})
	must(t, err)
	es, err := BoardEpics(f.ctx, f.s.R, p, ts)
	must(t, err)
	if len(es) != 1 || es[0].ID != e.ID || es[0].Key != e.Key || es[0].ProjectID != f.p2.ID || es[0].Title != "E" || len(es[0].Gigs) != 1 || es[0].Gigs[0] != c.ID {
		t.Fatalf("board epics %+v", es)
	}
	// an epic in the trash groups nothing
	f.tx(t, func(tx *sql.Tx) error {
		_, err := TrashGig(f.ctx, tx, f.a, e, false)
		return err
	})
	f.under(t, p, "y", nil)
	f.under(t, p, "d", c)
	f.wantColumn(t, p, "todo", "x c y d")
	if es, err = BoardEpics(f.ctx, f.s.R, p, ts); err != nil || len(es) != 0 {
		t.Fatalf("board epics after the trash: %+v %v", es, err)
	}
}
