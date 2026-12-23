package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0x2alx/gigg/internal/store"
)

// TestEpic: the epic flag is set on create and by PATCH (edit rights), cleared again, filtered by the
// lists, kept by clone, recorded in the gig's activity, and the same over MCP. A viewer can't set it.
func TestEpic(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	gig := func(b []byte) store.Gig {
		var g store.Gig
		_ = json.Unmarshal(b, &g)
		return g
	}
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p"]), `{"title":"big one","epic":true}`, ada)
	e.ok(code, out, 201)
	g := gig(out)
	if !g.Epic {
		t.Fatalf("created without epic: %s", out)
	}
	G := fmt.Sprintf("/gigs/%d", g.ID)
	keys := func(q string) string {
		t.Helper()
		code, out, _ := e.req("GET", fmt.Sprintf("/projects/%d/gigs?%s", e.ids["scout.p"], q), "", ada)
		e.ok(code, out, 200)
		var l struct{ Items []store.Gig }
		_ = json.Unmarshal(out, &l)
		var ks []string
		for _, x := range l.Items {
			ks = append(ks, x.Key)
		}
		return strings.Join(ks, ",")
	}
	if got := keys("epic=only"); got != g.Key {
		t.Fatalf("epic=only: %q", got)
	}
	if got := keys("epic=hide"); strings.Contains(got, g.Key) || got == "" {
		t.Fatalf("epic=hide: %q", got)
	}
	if got := keys(""); !strings.Contains(got, g.Key) || !strings.Contains(got, ",") {
		t.Fatalf("no filter: %q", got)
	}

	// clone keeps it
	code, out, _ = e.req("POST", G+"/clone", `{}`, ada)
	e.ok(code, out, 201)
	if !gig(out).Epic {
		t.Fatalf("clone dropped epic: %s", out)
	}

	// deny: bob only views scout
	bob := e.loginAs("bob", "bob's long password")
	code, out, _ = e.reqH("PATCH", G, `{"epic":false}`, bob, map[string]string{"X-Gigg-CSRF": "1"})
	if code != 403 {
		t.Fatalf("viewer patched epic: %d %s", code, out)
	}

	// clear, with an activity entry
	code, out, _ = e.req("PATCH", G, `{"epic":false}`, ada)
	e.ok(code, out, 200)
	if gig(out).Epic {
		t.Fatalf("not cleared: %s", out)
	}
	if n := e.actions("gig.updated"); n == 0 {
		t.Fatal("no gig.updated entry")
	}
	code, out, _ = e.req("GET", G+"/activity", "", ada)
	e.ok(code, out, 200)
	if !strings.Contains(string(out), `epic`) {
		t.Fatalf("activity doesn't name epic: %s", out)
	}

	// MCP: update_gig sets it, list_gigs filters by it
	call, _ := e.mcpTools(t, e.keys["scout"])
	r := call("update_gig", map[string]any{"gig": g.Key, "epic": true})
	if r.IsError || !strings.Contains(text(r), `"epic":true`) {
		t.Fatalf("update_gig epic: %s", text(r))
	}
	r = call("list_gigs", map[string]any{"project": e.ids["scout.p"], "epic": "only"})
	if r.IsError || !strings.Contains(text(r), g.Key) || strings.Contains(text(r), "GIG-1\"") {
		t.Fatalf("list_gigs epic=only: %s", text(r))
	}
}

// TestBoardEpics: a project's board names the epics its gigs belong to, also one of another project; a
// reader who can't see that project gets the board without it.
func TestBoardEpics(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	side, main := e.ids["atlas.p2"], e.ids["atlas.p"]
	mk := func(project int64, body string) store.Gig {
		t.Helper()
		code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", project), body, ada)
		e.ok(code, out, 201)
		var g store.Gig
		_ = json.Unmarshal(out, &g)
		return g
	}
	board := func(c cred) (Board, string) {
		t.Helper()
		code, out, _ := e.req("GET", fmt.Sprintf("/projects/%d/board", side), "", c)
		e.ok(code, out, 200)
		var b Board
		_ = json.Unmarshal(out, &b)
		return b, string(out)
	}
	hidden := mk(main, `{"title":"main secret epic","epic":true,"color":"#8E4EC6"}`)
	seen := mk(side, `{"title":"side epic","epic":true}`)
	far := mk(side, fmt.Sprintf(`{"title":"far","parent_id":%d}`, hidden.ID))
	near := mk(side, fmt.Sprintf(`{"title":"near","parent_id":%d}`, seen.ID))
	if code, out, _ := e.reqH("PUT", fmt.Sprintf("/projects/%d/members/%d", side, e.ids["bob"]), `{"role":"viewer"}`, ada, map[string]string{"X-Gigg-CSRF": "1"}); code != 204 {
		t.Fatalf("grant: %d %s", code, out)
	}

	b, out := board(ada)
	if len(b.Epics) != 2 || b.Epics[0].ID != hidden.ID || b.Epics[0].Color == nil || fmt.Sprint(b.Epics[0].Gigs) != fmt.Sprint([]int64{far.ID}) ||
		b.Epics[1].Key != seen.Key || fmt.Sprint(b.Epics[1].Gigs) != fmt.Sprint([]int64{near.ID}) {
		t.Fatalf("ada's board epics: %s", out)
	}
	b, out = board(e.loginAs("bob", "bob's long password"))
	if len(b.Epics) != 1 || b.Epics[0].ID != seen.ID || strings.Contains(out, "main secret epic") {
		t.Fatalf("bob's board epics: %s", out)
	}
}
