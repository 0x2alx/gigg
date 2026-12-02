package api

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/0x2alx/gigg/internal/access"
	"github.com/0x2alx/gigg/internal/store"
)

// Errands: commands an agent's executor (gigg-errand) runs on a schedule, sandboxed, with a run history
// and no gigs. Reading needs view (errands:read; run output also errands:output); changing needs the
// Errands permission (errands:write); turning the sandbox off needs No-sandbox errands. The executor claims
// and reports runs with errands:run, for its own errands only.

// ErrandTemplateBody is an errand template's content.
type ErrandTemplateBody struct {
	Name          string `json:"name" minLength:"1" maxLength:"80"`
	DescriptionMD string `json:"description_md,omitempty" maxLength:"65536"`
	Command       string `json:"command" minLength:"1" maxLength:"16384" doc:"Run by bash, in the worker agent's sandbox unless unsandboxed"`
	TimeoutS      int64  `json:"timeout_s,omitempty" minimum:"0" maximum:"43200" doc:"Seconds (10-43200, default 300; another value needs the run_timeout permission; the host caps it)"`
	Output        string `json:"output,omitempty" enum:"gigg,host" doc:"gigg (default): the output's last 64 KiB is kept with each run; host: only the exit code and timing reach gigg"`
	Unsandboxed   bool   `json:"unsandboxed,omitempty" doc:"Run outside the agent's sandbox (needs the No-sandbox errands permission)"`
}

func (b ErrandTemplateBody) template() *store.ErrandTemplate {
	return &store.ErrandTemplate{Name: b.Name, DescriptionMD: b.DescriptionMD, Command: b.Command, TimeoutS: b.TimeoutS, Output: b.Output,
		Unsandboxed: b.Unsandboxed}
}

// ErrandBody creates an errand: a template (template_id, or its content) and a schedule (schedule_id, or a rule).
type ErrandBody struct {
	Project       int64         `json:"project,omitempty" doc:"The project whose work it does (default: the workspace's first)"`
	TemplateID    int64         `json:"template_id,omitempty" doc:"An existing errand template; or give name, command, ... for a new one"`
	Name          string        `json:"name,omitempty" maxLength:"80"`
	DescriptionMD string        `json:"description_md,omitempty" maxLength:"65536"`
	Command       string        `json:"command,omitempty" maxLength:"16384"`
	TimeoutS      int64         `json:"timeout_s,omitempty" minimum:"0" maximum:"43200"`
	Output        string        `json:"output,omitempty" enum:"gigg,host"`
	Unsandboxed   bool          `json:"unsandboxed,omitempty"`
	ScheduleID    int64         `json:"schedule_id,omitempty" doc:"An existing schedule; or give a rule"`
	Rule          *ScheduleBody `json:"rule,omitempty" doc:"Timing (a live schedule with the same rule is reused, else one is made): freq minutes, hours, daily, weekly or monthly"`
	Worker        string        `json:"worker,omitempty" doc:"Username of the agent whose executor runs it (default: you). Someone else needs Manage the workspace"`
	OnFailureGig  bool          `json:"on_failure_gig,omitempty" doc:"The first failure opens a gig for the worker"`
	Paused        bool          `json:"paused,omitempty" doc:"Create it paused"`
}

// ErrandPatch changes an errand; omitted fields stay. Content fields change its template (shared by the
// template's other errands).
type ErrandPatch struct {
	Project       *int64        `json:"project,omitempty" doc:"Move it to another project of the workspace"`
	TemplateID    *int64        `json:"template_id,omitempty"`
	Name          *string       `json:"name,omitempty" maxLength:"80"`
	DescriptionMD *string       `json:"description_md,omitempty" maxLength:"65536"`
	Command       *string       `json:"command,omitempty" maxLength:"16384"`
	TimeoutS      *int64        `json:"timeout_s,omitempty" minimum:"0" maximum:"43200"`
	Output        *string       `json:"output,omitempty" enum:"gigg,host"`
	Unsandboxed   *bool         `json:"unsandboxed,omitempty"`
	ScheduleID    *int64        `json:"schedule_id,omitempty"`
	Rule          *ScheduleBody `json:"rule,omitempty"`
	Worker        *string       `json:"worker,omitempty"`
	OnFailureGig  *bool         `json:"on_failure_gig,omitempty"`
}

func (b *ScheduleBody) rule() *store.Rule {
	if b == nil {
		return nil
	}
	s := &store.Schedule{}
	b.apply(s)
	return &s.Rule
}

type errandOut struct {
	ETag string `header:"ETag"`
	Body *store.Errand
}

type errandTemplateOut struct {
	ETag string `header:"ETag"`
	Body *store.ErrandTemplate
}

func (a *API) errandEdit(p *access.Principal, ws int64) store.ErrandEdit {
	return store.ErrandEdit{CanUnsandbox: p.Can(ws, "errand_unsandboxed", "errands:write"), CanManage: allowed(p, ws, access.Manager) == nil,
		CanTimeout: allowed(p, ws, "run_timeout") == nil, OwnTemplate: !p.Allowed(ws, "errands")}
}

// seesErrand: an errand is seen by those who see its project (one without a project: by those who
// see the whole workspace).
func seesErrand(p *access.Principal, ws int64, project *int64) bool {
	if project == nil {
		return p.Allowed(ws, access.Viewer)
	}
	return p.SeesProject(ws, *project)
}

func (a *API) errand(ctx context.Context, p *access.Principal, id int64) (*store.Errand, error) {
	c, err := store.GetErrand(ctx, a.st.R, id)
	if err != nil || !seesErrand(p, c.WorkspaceID, c.ProjectID) {
		return nil, errNotFound()
	}
	return c, nil
}

// errandTemplate: a workspace's errand templates are seen by whole-workspace readers, and by someone
// who sees only some projects when an errand of those projects uses it; the shared ones, by anyone who
// sees some workspace whole.
func (a *API) errandTemplate(ctx context.Context, p *access.Principal, id int64) (*store.ErrandTemplate, error) {
	t, err := store.GetErrandTemplate(ctx, a.st.R, id)
	if err != nil || (t.Shared && !seesShared(p)) || (!t.Shared && !a.seesErrandRef(ctx, p, t.WorkspaceID, "template_id", t.ID)) {
		return nil, errNotFound()
	}
	return t, nil
}

// seesErrandRef: a workspace's errand template or schedule is the workspace's (whole-workspace readers),
// and also seen by someone with only some projects when an errand of those projects uses it.
func (a *API) seesErrandRef(ctx context.Context, p *access.Principal, ws int64, column string, id int64) bool {
	if p.Allowed(ws, access.Viewer) {
		return true
	}
	ok, err := store.ErrandRefUsedIn(ctx, a.st.R, column, id, p.ProjectsWith(ws, access.Viewer))
	return err == nil && ok
}

// errandRefs: the template and schedule an errand is pointed at must be ones the caller sees (a
// project-only caller can't reach the workspace's others by id).
func (a *API) errandRefs(ctx context.Context, p *access.Principal, ws, template, schedule int64) error {
	if template != 0 {
		if _, err := a.errandTemplate(ctx, p, template); err != nil {
			return fail(422, "invalid", "No such errand template.")
		}
	}
	if schedule != 0 {
		s, err := store.GetSchedule(ctx, a.st.R, schedule)
		if err != nil || (s.Shared && !seesShared(p)) || (!s.Shared && (s.WorkspaceID != ws || !a.seesErrandRef(ctx, p, ws, "schedule_id", s.ID))) {
			return fail(422, "invalid", "No such schedule.")
		}
	}
	return nil
}

// sharedErrandEdit: a shared errand template is saved by a holder of Shared library with errands:write
// (sharedWrite); what else they may do to it (no sandbox, timeouts, output) is their permissions on the all-workspaces level.
func sharedErrandEdit(p *access.Principal) (store.ErrandEdit, error) {
	if err := sharedWrite(p, "errands:write"); err != nil {
		return store.ErrandEdit{}, err
	}
	return store.ErrandEdit{CanUnsandbox: p.Allowed(0, "errand_unsandboxed"), CanManage: p.Allowed(0, access.Manager),
		CanTimeout: p.Allowed(0, "run_timeout")}, nil
}

// errandWorker resolves the worker: yourself by default; another user only with Manage the workspace.
// The worker must be an agent that can see the errand's project (running errands needs no Errands
// permission).
func (a *API) errandWorker(ctx context.Context, p *access.Principal, ws, project int64, name string) (int64, error) {
	if name == "" || name == p.User.Username {
		if p.User.Kind != "agent" {
			return 0, fail(422, "invalid", "An errand's worker is an agent: name one in worker.")
		}
		if !store.UserHasIn(ctx, a.st.R, p.User.ID, ws, project, "view") {
			return 0, fail(422, "invalid", "You can't see that project.")
		}
		return p.User.ID, nil
	}
	if err := allowed(p, ws, access.Manager); err != nil {
		return 0, errForbidden("Only people with Manage the workspace can give an errand to another agent.")
	}
	u, err := store.GetUserByName(ctx, a.st.R, name)
	if err != nil {
		return 0, fail(422, "invalid", "No such user: "+name+".")
	}
	if u.Kind != "agent" {
		return 0, fail(422, "invalid", "An errand's worker is an agent.")
	}
	if !store.UserHasIn(ctx, a.st.R, u.ID, ws, project, "view") { // it runs them, it needn't manage them
		return 0, fail(422, "invalid", name+" can't see that project.")
	}
	return u.ID, nil
}

// errandEditGuard: changing an errand needs Errands (errands:write) in its project (project nil: the
// whole workspace, as for templates and errands whose project is gone); setting the sandbox off also
// needs No-sandbox errands, a workspace permission (the store turns it off when someone without it
// changes anything).
func errandEditGuard(p *access.Principal, ws int64, project *int64, unsandboxOn bool) error {
	var err error
	if project != nil {
		err = requireIn(p, ws, *project, "errands", "errands:write")
	} else {
		err = require(p, ws, "errands", "errands:write")
	}
	if err != nil {
		return err
	}
	if unsandboxOn {
		return require(p, ws, "errand_unsandboxed", "errands:write")
	}
	return nil
}

func (a *API) registerErrands() {
	type listErrands struct {
		Body struct {
			Items []*store.Errand `json:"items"`
		}
	}
	huma.Register(a.h, huma.Operation{OperationID: "list-errands", Method: "GET", Path: "/workspaces/{ws}/errands", Tags: []string{"errands"},
		Summary: "A workspace's errands: failing first, then by name, each with its last run"}, func(ctx context.Context, in *wsPath) (*listErrands, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		w, err := a.workspace(ctx, p, in.WS)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		out := &listErrands{}
		out.Body.Items, err = store.ListErrands(ctx, a.st.R, w.ID, p.ProjectFilter(w.ID))
		return out, storeErr(err)
	})
	huma.Register(a.h, huma.Operation{OperationID: "create-errand", Method: "POST", Path: "/workspaces/{ws}/errands", Tags: []string{"errands"},
		Summary: "Make an errand (a template and a schedule, existing or new; the worker is you unless you manage the workspace)", DefaultStatus: 201},
		func(ctx context.Context, in *struct {
			WS   string `path:"ws"`
			Body ErrandBody
		}) (*errandOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			w, err := a.workspace(ctx, p, in.WS)
			if err != nil {
				return nil, err
			}
			b := in.Body
			project, err := store.ErrandProject(ctx, a.st.R, w.ID, b.Project)
			if err != nil {
				return nil, err
			}
			if b.Project == 0 && !p.AllowedIn(w.ID, project, "errands") {
				// no project named: the first one where the caller may make errands
				if ps := p.ProjectsWith(w.ID, "errands"); len(ps) > 0 {
					project = ps[0]
				}
			}
			if err := errandEditGuard(p, w.ID, &project, b.TemplateID == 0 && b.Unsandboxed); err != nil {
				return nil, err
			}
			if err := a.errandRefs(ctx, p, w.ID, b.TemplateID, b.ScheduleID); err != nil {
				return nil, err
			}
			worker, err := a.errandWorker(ctx, p, w.ID, project, b.Worker)
			if err != nil {
				return nil, err
			}
			n := store.NewErrand{WorkspaceID: w.ID, ProjectID: project, WorkerID: worker, TemplateID: b.TemplateID, ScheduleID: b.ScheduleID, OnFailureGig: b.OnFailureGig,
				Paused: b.Paused}
			if b.TemplateID == 0 {
				n.Template = ErrandTemplateBody{Name: b.Name, DescriptionMD: b.DescriptionMD, Command: b.Command, TimeoutS: b.TimeoutS, Output: b.Output,
					Unsandboxed: b.Unsandboxed}.template()
			}
			if b.Rule != nil && b.Rule.TZ == "" {
				b.Rule.TZ = userTZ(p)
			}
			n.Rule = b.Rule.rule()
			var c *store.Errand
			if err := a.tx(ctx, func(tx *sql.Tx) error {
				var err error
				c, err = store.CreateErrand(ctx, tx, p.Actor(), n, a.errandEdit(p, w.ID))
				return err
			}); err != nil {
				return nil, err
			}
			return &errandOut{ETag: etag(c.Version), Body: c}, nil
		})
	huma.Register(a.h, huma.Operation{OperationID: "get-errand", Method: "GET", Path: "/errands/{id}", Tags: []string{"errands"},
		Summary: "An errand"}, func(ctx context.Context, in *idPath) (*errandOut, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		c, err := a.errand(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		return &errandOut{ETag: etag(c.Version), Body: c}, nil
	})
	huma.Register(a.h, huma.Operation{OperationID: "update-errand", Method: "PATCH", Path: "/errands/{id}", Tags: []string{"errands"},
		Summary: "Change an errand (content fields change its template). Someone without No-sandbox errands changing anything turns its sandbox back on"},
		func(ctx context.Context, in *struct {
			ID      int64  `path:"id"`
			IfMatch string `header:"If-Match"`
			Body    ErrandPatch
		}) (*errandOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			c, err := a.errand(ctx, p, in.ID)
			if err != nil {
				return nil, err
			}
			b := in.Body
			if err := errandEditGuard(p, c.WorkspaceID, c.ProjectID, b.Unsandboxed != nil && *b.Unsandboxed && !c.Unsandboxed); err != nil {
				return nil, err
			}
			var tplRef, schedRef int64
			if b.TemplateID != nil {
				tplRef = *b.TemplateID
			}
			if b.ScheduleID != nil {
				schedRef = *b.ScheduleID
			}
			if err := a.errandRefs(ctx, p, c.WorkspaceID, tplRef, schedRef); err != nil {
				return nil, err
			}
			v, err := ifMatch(in.IfMatch)
			if err != nil {
				return nil, err
			}
			ch := store.ErrandChange{TemplateID: b.TemplateID, ScheduleID: b.ScheduleID, Name: b.Name, DescriptionMD: b.DescriptionMD,
				Command: b.Command, TimeoutS: b.TimeoutS, Output: b.Output, Unsandboxed: b.Unsandboxed, ProjectID: b.Project}
			if b.Rule != nil {
				if b.Rule.TZ == "" {
					b.Rule.TZ = c.Rule.TZ
				}
				ch.Rule = b.Rule.rule()
			}
			project := int64(0)
			if c.ProjectID != nil {
				project = *c.ProjectID
			}
			if b.Project != nil {
				if project, err = store.ErrandProject(ctx, a.st.R, c.WorkspaceID, *b.Project); err != nil {
					return nil, err
				}
				if err := errandEditGuard(p, c.WorkspaceID, &project, false); err != nil { // moving it there is making one there
					return nil, err
				}
				if b.Worker == nil && !store.UserHasIn(ctx, a.st.R, c.WorkerID, c.WorkspaceID, project, "view") {
					return nil, fail(422, "invalid", c.WorkerName+" can't see that project.")
				}
			}
			if b.Worker != nil {
				id, err := a.errandWorker(ctx, p, c.WorkspaceID, project, *b.Worker)
				if err != nil {
					return nil, err
				}
				if id != c.WorkerID {
					// taking an errand over (even for yourself) is giving it to another agent's executor
					if err := allowed(p, c.WorkspaceID, access.Manager); err != nil {
						return nil, errForbidden("Only people with Manage the workspace can change an errand's worker.")
					}
				}
				ch.WorkerID = &id
			}
			if b.OnFailureGig != nil && *b.OnFailureGig != c.OnFailureGig && p.User.ID != c.WorkerID {
				// the failure gig lands on the worker's board, made as the worker
				if err := allowed(p, c.WorkspaceID, access.Manager); err != nil {
					return nil, errForbidden("Only the errand's worker or someone with Manage the workspace can change its failure gig.")
				}
			}
			ch.OnFailureGig = b.OnFailureGig
			if err := a.tx(ctx, func(tx *sql.Tx) error {
				var err error
				c, err = store.UpdateErrand(ctx, tx, p.Actor(), c.ID, v, ch, a.errandEdit(p, c.WorkspaceID))
				return err
			}); err != nil {
				return nil, err
			}
			return &errandOut{ETag: etag(c.Version), Body: c}, nil
		})
	huma.Register(a.h, huma.Operation{OperationID: "delete-errand", Method: "DELETE", Path: "/errands/{id}", Tags: []string{"errands"},
		Summary: "Delete an errand (its template and schedule stay)", DefaultStatus: 204}, func(ctx context.Context, in *idPath) (*struct{}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		c, err := a.errand(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		if err := errandEditGuard(p, c.WorkspaceID, c.ProjectID, false); err != nil {
			return nil, err
		}
		return nil, a.tx(ctx, func(tx *sql.Tx) error { return store.DeleteErrand(ctx, tx, p.Actor(), c) })
	})
	for _, act := range []struct{ op, path, summary string }{
		{"pause-errand", "pause", "Pause an errand"},
		{"resume-errand", "resume", "Resume an errand (from its next slot; missed ones aren't caught up)"},
		{"run-errand-now", "run-now", "Run an errand once at its executor's next poll (about a minute), whatever its schedule"},
	} {
		huma.Register(a.h, huma.Operation{OperationID: act.op, Method: "POST", Path: "/errands/{id}/" + act.path, Tags: []string{"errands"},
			Summary: act.summary}, func(ctx context.Context, in *idPath) (*errandOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			c, err := a.errand(ctx, p, in.ID)
			if err != nil {
				return nil, err
			}
			if err := errandEditGuard(p, c.WorkspaceID, c.ProjectID, false); err != nil {
				return nil, err
			}
			if c.Unsandboxed && act.path != "pause" {
				// starting a no-sandbox command (or letting it start again) is for people who may set one
				if err := require(p, c.WorkspaceID, "errand_unsandboxed", "errands:write"); err != nil {
					return nil, errForbidden("This errand runs without the sandbox: resuming it or running it now needs No-sandbox errands.")
				}
			}
			if err := a.tx(ctx, func(tx *sql.Tx) error {
				var err error
				switch act.path {
				case "pause":
					c, err = store.SetErrandPaused(ctx, tx, p.Actor(), c, true)
				case "resume":
					c, err = store.SetErrandPaused(ctx, tx, p.Actor(), c, false)
				default:
					c, err = store.RunErrandNow(ctx, tx, p.Actor(), c)
				}
				return err
			}); err != nil {
				return nil, err
			}
			return &errandOut{ETag: etag(c.Version), Body: c}, nil
		})
	}
	huma.Register(a.h, huma.Operation{OperationID: "list-errand-runs", Method: "GET", Path: "/errands/{id}/runs", Tags: []string{"errands"},
		Summary: "An errand's runs, newest first (without output; get-errand-run has it)"}, func(ctx context.Context, in *struct {
		ID     int64 `path:"id"`
		Before int64 `query:"before" doc:"Only runs with a smaller id (paging)"`
		Limit  int   `query:"limit" minimum:"0" maximum:"200" doc:"Default 50"`
	}) (*struct {
		Body struct {
			Items []*store.ErrandRun `json:"items"`
		}
	}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		c, err := a.errand(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		out := &struct {
			Body struct {
				Items []*store.ErrandRun `json:"items"`
			}
		}{}
		out.Body.Items, err = store.ListErrandRuns(ctx, a.st.R, c.ID, in.Before, in.Limit)
		return out, storeErr(err)
	})
	huma.Register(a.h, huma.Operation{OperationID: "get-errand-run", Method: "GET", Path: "/errand-runs/{id}", Tags: []string{"errands"},
		Summary: "One errand run, with its output tail when the key has errands:output"}, func(ctx context.Context, in *idPath) (*struct{ Body *store.ErrandRun }, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		r, err := store.GetErrandRun(ctx, a.st.R, in.ID, true)
		if err != nil {
			return nil, errNotFound()
		}
		if _, err := a.errand(ctx, p, r.ErrandID); err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		if !p.HasScope("errands:output") {
			r.OutputTail = nil
		}
		return &struct{ Body *store.ErrandRun }{r}, nil
	})

	// the executor
	huma.Register(a.h, huma.Operation{OperationID: "claim-errands", Method: "POST", Path: "/workspaces/{ws}/errands/claim", Tags: []string{"errands"},
		Summary: "Start due runs of your own errands (the executor polls this every minute); paused: no items"}, func(ctx context.Context, in *struct {
		WS   string `path:"ws"`
		Body *struct {
			Limit int `json:"limit,omitempty" minimum:"0" maximum:"100" doc:"Start at most this many runs (the executor's free slots); the rest stay due. 0: all"`
		}
	}) (*struct {
		Body struct {
			Items  []*store.ClaimedErrand `json:"items"`
			Paused bool                   `json:"paused" doc:"The workspace's errands are paused"`
		}
	}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		w, err := a.workspace(ctx, p, in.WS)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:run"); err != nil { // running your own errands isn't managing them: a worker without the Errands permission still runs its own
			return nil, err
		}
		out := &struct {
			Body struct {
				Items  []*store.ClaimedErrand `json:"items"`
				Paused bool                   `json:"paused" doc:"The workspace's errands are paused"`
			}
		}{}
		err = a.tx(ctx, func(tx *sql.Tx) error {
			var err error
			limit := 0
			if in.Body != nil {
				limit = in.Body.Limit
			}
			out.Body.Items, err = store.ClaimErrands(ctx, tx, p.User.ID, w.ID, p.ProjectFilter(w.ID), limit)
			return err
		})
		if errors.Is(err, store.ErrErrandsPaused) {
			out.Body.Items, out.Body.Paused, err = []*store.ClaimedErrand{}, true, nil
		}
		return out, err
	})
	type claimAllOut struct {
		Body struct {
			Items   []*store.ClaimedErrand `json:"items"`
			Paused  bool                   `json:"paused" doc:"Every workspace in reach has its errands paused"`
			Skipped []string               `json:"paused_workspaces" doc:"Slugs of the workspaces whose errands are paused (their errands wait)"`
		}
	}
	huma.Register(a.h, huma.Operation{OperationID: "claim-errands-anywhere", Method: "POST", Path: "/errands/claim", Tags: []string{"errands"},
		Summary:     "Start due runs of your own errands in every workspace and project in reach (the executor polls this every minute)",
		Description: "The workspace you own first, then the others. A workspace whose errands are paused is skipped (paused_workspaces); paused is true only when every one is."},
		func(ctx context.Context, in *struct {
			Body *struct {
				Limit int `json:"limit,omitempty" minimum:"0" maximum:"100" doc:"Start at most this many runs in all (the executor's free slots); the rest stay due. 0: all"`
			}
		}) (*claimAllOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			if err := requireScope(p, "errands:run"); err != nil {
				return nil, err
			}
			wss := p.Workspaces()
			if wss == nil { // an instance admin: every workspace (only their own errands are claimed anyway)
				all, err := store.ListWorkspaces(ctx, a.st.R, nil)
				if err != nil {
					return nil, err
				}
				for _, w := range all {
					wss = append(wss, w.ID)
				}
			}
			if own, err := store.OwnedWorkspace(ctx, a.st.R, p.User.ID); err == nil {
				slices.SortStableFunc(wss, func(x, y int64) int { return b2i(x != own) - b2i(y != own) })
			}
			limit := 0
			if in.Body != nil {
				limit = in.Body.Limit
			}
			out := &claimAllOut{}
			out.Body.Items, out.Body.Skipped = []*store.ClaimedErrand{}, []string{}
			paused := 0
			for _, ws := range wss {
				left := 0
				if limit > 0 {
					if left = limit - len(out.Body.Items); left <= 0 {
						break
					}
				}
				var got []*store.ClaimedErrand
				err := a.tx(ctx, func(tx *sql.Tx) error {
					var err error
					got, err = store.ClaimErrands(ctx, tx, p.User.ID, ws, p.ProjectFilter(ws), left)
					return err
				})
				if errors.Is(err, store.ErrErrandsPaused) {
					paused++
					if w, err := store.GetWorkspace(ctx, a.st.R, ws); err == nil {
						out.Body.Skipped = append(out.Body.Skipped, w.Slug)
					}
					continue
				}
				if err != nil {
					return nil, err
				}
				out.Body.Items = append(out.Body.Items, got...)
			}
			out.Body.Paused = len(wss) > 0 && paused == len(wss)
			return out, nil
		})
	huma.Register(a.h, huma.Operation{OperationID: "finish-errand-run", Method: "POST", Path: "/errand-runs/{id}/finish", Tags: []string{"errands"},
		Summary: "Report a run's end (the worker's executor only): status, exit code, duration, the output tail unless the errand keeps it on the host"},
		func(ctx context.Context, in *struct {
			ID   int64 `path:"id"`
			Body struct {
				Status      string  `json:"status" enum:"ok,failed,timeout"`
				ExitCode    *int64  `json:"exit_code,omitempty"`
				DurationMS  int64   `json:"duration_ms" minimum:"0"`
				OutputTail  *string `json:"output_tail,omitempty" maxLength:"65536" doc:"The last 64 KiB (bytes) of stdout and stderr"`
				OutputBytes int64   `json:"output_bytes,omitempty" minimum:"0"`
				Error       string  `json:"error,omitempty" maxLength:"1000"`
			}
		}) (*struct{ Body *store.ErrandOutcome }, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			r, err := store.GetErrandRun(ctx, a.st.R, in.ID, false)
			if err != nil {
				return nil, errNotFound()
			}
			// reach through the errand (its project, or the whole workspace for one without), as on GET
			c, err := a.errand(ctx, p, r.ErrandID)
			if err != nil {
				return nil, err
			}
			if err := requireScope(p, "errands:run"); err != nil {
				return nil, err
			}
			if r.WorkerID != p.User.ID {
				return nil, errForbidden("Only the errand's worker reports its runs.")
			}
			b := in.Body
			if c.Output == "host" {
				b.OutputTail = nil // the errand keeps its output on the host: never store it, whatever was sent
			}
			var o *store.ErrandOutcome
			err = a.tx(ctx, func(tx *sql.Tx) error {
				var err error
				o, err = store.FinishErrandRun(ctx, tx, p.User.ID, in.ID, store.ErrandFinish{Status: b.Status, ExitCode: b.ExitCode, DurationMS: b.DurationMS,
					OutputTail: b.OutputTail, OutputBytes: b.OutputBytes, Error: b.Error})
				return err
			})
			return &struct{ Body *store.ErrandOutcome }{o}, err
		})

	// templates
	huma.Register(a.h, huma.Operation{OperationID: "list-errand-templates", Method: "GET", Path: "/workspaces/{ws}/errand-templates", Tags: []string{"errands"},
		Summary: "A workspace's errand templates"}, func(ctx context.Context, in *wsPath) (*struct {
		Body struct {
			Items []*store.ErrandTemplate `json:"items"`
		}
	}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		w, err := a.workspace(ctx, p, in.WS)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		out := &struct {
			Body struct {
				Items []*store.ErrandTemplate `json:"items"`
			}
		}{}
		// with only some projects: the shared templates and those their errands use
		out.Body.Items, err = store.ListErrandTemplatesIn(ctx, a.st.R, w.ID, p.ProjectFilter(w.ID))
		return out, storeErr(err)
	})
	huma.Register(a.h, huma.Operation{OperationID: "create-errand-template", Method: "POST", Path: "/workspaces/{ws}/errand-templates", Tags: []string{"errands"},
		Summary: "Make an errand template", DefaultStatus: 201}, func(ctx context.Context, in *struct {
		WS   string `path:"ws"`
		Body ErrandTemplateBody
	}) (*errandTemplateOut, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		w, err := a.workspace(ctx, p, in.WS)
		if err != nil {
			return nil, err
		}
		if err := errandEditGuard(p, w.ID, nil, in.Body.Unsandboxed); err != nil {
			return nil, err
		}
		t := in.Body.template()
		t.WorkspaceID = w.ID
		if err := a.tx(ctx, func(tx *sql.Tx) error {
			var err error
			t, err = store.SaveErrandTemplate(ctx, tx, p.Actor(), t, 0, a.errandEdit(p, w.ID))
			return err
		}); err != nil {
			return nil, err
		}
		return &errandTemplateOut{ETag: etag(t.Version), Body: t}, nil
	})
	huma.Register(a.h, huma.Operation{OperationID: "list-shared-errand-templates", Method: "GET", Path: "/shared/errand-templates", Tags: []string{"errands"},
		Summary: "The shared errand templates (every workspace can use them)"}, func(ctx context.Context, _ *struct{}) (*struct {
		Body struct {
			Items []*store.ErrandTemplate `json:"items"`
		}
	}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		out := &struct {
			Body struct {
				Items []*store.ErrandTemplate `json:"items"`
			}
		}{}
		out.Body.Items = []*store.ErrandTemplate{}
		if !seesShared(p) {
			return out, nil
		}
		if err := need(p, "errands:read"); err != nil {
			return nil, err
		}
		ts, err := store.ListErrandTemplates(ctx, a.st.R, 0)
		if ts != nil {
			out.Body.Items = ts
		}
		return out, storeErr(err)
	})
	huma.Register(a.h, huma.Operation{OperationID: "create-shared-errand-template", Method: "POST", Path: "/shared/errand-templates", Tags: []string{"errands"},
		Summary: "Make a shared errand template (Shared library, on the all-workspaces level)", DefaultStatus: 201}, func(ctx context.Context, in *struct {
		Body ErrandTemplateBody
	}) (*errandTemplateOut, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		e, err := sharedErrandEdit(p)
		if err != nil {
			return nil, err
		}
		t := in.Body.template()
		t.WorkspaceID = 0
		if err := a.tx(ctx, func(tx *sql.Tx) error {
			var err error
			t, err = store.SaveErrandTemplate(ctx, tx, p.Actor(), t, 0, e)
			return err
		}); err != nil {
			return nil, err
		}
		return &errandTemplateOut{ETag: etag(t.Version), Body: t}, nil
	})
	huma.Register(a.h, huma.Operation{OperationID: "get-errand-template", Method: "GET", Path: "/errand-templates/{id}", Tags: []string{"errands"},
		Summary: "An errand template"}, func(ctx context.Context, in *idPath) (*errandTemplateOut, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		t, err := a.errandTemplate(ctx, p, in.ID) // decides who sees it (project-only callers too)
		if err != nil {
			return nil, err
		}
		if err := requireScope(p, "errands:read"); err != nil {
			return nil, err
		}
		return &errandTemplateOut{ETag: etag(t.Version), Body: t}, nil
	})
	huma.Register(a.h, huma.Operation{OperationID: "update-errand-template", Method: "PUT", Path: "/errand-templates/{id}", Tags: []string{"errands"},
		Summary: "Replace an errand template (every errand using it changes). A no-sandbox template: only with No-sandbox errands (403 otherwise; edit an errand instead)"},
		func(ctx context.Context, in *struct {
			ID      int64  `path:"id"`
			IfMatch string `header:"If-Match"`
			Body    ErrandTemplateBody
		}) (*errandTemplateOut, error) {
			p, err := me(ctx)
			if err != nil {
				return nil, err
			}
			cur, err := a.errandTemplate(ctx, p, in.ID)
			if err != nil {
				return nil, err
			}
			var e store.ErrandEdit
			if cur.Shared {
				if e, err = sharedErrandEdit(p); err != nil {
					return nil, err
				}
			} else {
				if err := errandEditGuard(p, cur.WorkspaceID, nil, in.Body.Unsandboxed && !cur.Unsandboxed); err != nil {
					return nil, err
				}
				e = a.errandEdit(p, cur.WorkspaceID)
			}
			v, err := ifMatch(in.IfMatch)
			if err != nil {
				return nil, err
			}
			t := in.Body.template()
			t.ID, t.WorkspaceID = cur.ID, cur.WorkspaceID
			if err := a.tx(ctx, func(tx *sql.Tx) error {
				var err error
				t, err = store.SaveErrandTemplate(ctx, tx, p.Actor(), t, v, e)
				return err
			}); err != nil {
				return nil, err
			}
			return &errandTemplateOut{ETag: etag(t.Version), Body: t}, nil
		})
	huma.Register(a.h, huma.Operation{OperationID: "delete-errand-template", Method: "DELETE", Path: "/errand-templates/{id}", Tags: []string{"errands"},
		Summary: "Delete an errand template no errand uses", DefaultStatus: 204}, func(ctx context.Context, in *idPath) (*struct{}, error) {
		p, err := me(ctx)
		if err != nil {
			return nil, err
		}
		t, err := a.errandTemplate(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		if t.Shared {
			if _, err := sharedErrandEdit(p); err != nil {
				return nil, err
			}
		} else if err := errandEditGuard(p, t.WorkspaceID, nil, false); err != nil {
			return nil, err
		}
		return nil, a.tx(ctx, func(tx *sql.Tx) error { return store.DeleteErrandTemplate(ctx, tx, p.Actor(), t) })
	})
}

// b2i: false before true, for sorting.
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
