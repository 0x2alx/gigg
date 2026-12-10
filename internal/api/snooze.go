package api

import (
	"context"
	"database/sql"
	"time"

	"github.com/0x2alx/gigg/internal/access"
	"github.com/0x2alx/gigg/internal/store"
	"github.com/danielgtaylor/huma/v2"
)

// Snooze: a user's own hide on a gig, for their board and table views. Only the snoozing user's view
// changes: claims, notifications, the Inbox and the gig lists (unless asked with snoozed=) don't read it.

type snoozeIn struct {
	ID   string `path:"id"`
	Body struct {
		Until *int64 `json:"until,omitempty" doc:"Unix ms, in the future (at most a year ahead); null or left out: until something changes (a comment, a status change, a run starting or ending), which also ends a timed snooze early"`
	}
}

type snoozeOut struct {
	Body *store.Snooze
}

type gigRefIn struct {
	ID string `path:"id"`
}

type snoozesOut struct {
	Body struct {
		Items []store.Snooze `json:"items"`
	}
}

const snoozeMaxAhead = 366 * 24 * time.Hour

func (a *API) registerSnooze() {
	huma.Register(a.h, huma.Operation{OperationID: "snooze-gig", Method: "PUT", Path: "/gigs/{id}/snooze", Tags: []string{"gigs"},
		Summary: "Snooze a gig for yourself: it leaves your own board and table until then"},
		func(ctx context.Context, in *snoozeIn) (*snoozeOut, error) {
			p, t, err := a.snoozeGig(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if u := in.Body.Until; u != nil && *u > store.Now()+snoozeMaxAhead.Milliseconds() {
				return nil, fail(422, "invalid", "until: at most a year ahead.")
			}
			out := &snoozeOut{}
			err = a.tx(ctx, func(tx *sql.Tx) error {
				out.Body, err = store.SnoozeGig(ctx, tx, p.User.ID, t, in.Body.Until)
				return err
			})
			return out, storeErr(err)
		})
	huma.Register(a.h, huma.Operation{OperationID: "unsnooze-gig", Method: "DELETE", Path: "/gigs/{id}/snooze", Tags: []string{"gigs"},
		Summary: "End your snooze on a gig", DefaultStatus: 204},
		func(ctx context.Context, in *gigRefIn) (*struct{}, error) {
			p, t, err := a.snoozeGig(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			return nil, a.tx(ctx, func(tx *sql.Tx) error { return store.UnsnoozeGig(ctx, tx, p.User.ID, t.ID) })
		})
	huma.Register(a.h, huma.Operation{OperationID: "my-snoozes", Method: "GET", Path: "/me/snoozes", Tags: []string{"me"},
		Summary: "The gigs you snoozed (still in force), for your board and table"},
		func(ctx context.Context, _ *struct{}) (*snoozesOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			if err := need(p, "gigs:read"); err != nil {
				return nil, err
			}
			ss, err := store.Snoozes(ctx, a.st.R, p.User.ID)
			if err != nil {
				return nil, err
			}
			out := &snoozesOut{}
			out.Body.Items = []store.Snooze{}
			for _, s := range ss {
				if p.SeesProject(s.WorkspaceID, s.ProjectID) { // a gig no longer in view drops out
					out.Body.Items = append(out.Body.Items, s)
				}
			}
			return out, nil
		})
}

// snoozeGig: the caller and a live gig they can view (anything else: 404, or 409 in the trash).
func (a *API) snoozeGig(ctx context.Context, ref string) (*access.Principal, *store.Gig, error) {
	p, err := me(ctx)
	if err != nil {
		return nil, nil, err
	}
	if err := need(p, "gigs:read"); err != nil {
		return nil, nil, err
	}
	t, err := a.gig(ctx, p, ref)
	if err != nil {
		return nil, nil, err
	}
	if t.Deleted {
		return nil, nil, trashErr(t)
	}
	return p, t, nil
}
