package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/0x2alx/gigg/internal/store"
)

// TestSnooze: a user snoozes a gig for themselves (REST and MCP); the list filter's three values;
// another user unaffected; each wake (a comment, a status change, a run starting, a run ending, the
// time passing); bad times; a gig the caller can't view is refused; and nothing else reads it: the
// runner's claim still takes a snoozed gig and the lists include it by default.
func TestSnooze(t *testing.T) {
	e := newEnv(t)
	ada, scout := e.ada(), e.key("scout")
	bob := e.loginAs("bob", "bob's long password")
	csrf := map[string]string{"X-Gigg-CSRF": "1"}
	e.req("POST", fmt.Sprintf("/gigs/%d/move", e.ids["scout.gig"]), `{"category":"done"}`, ada) // out of the claim's way
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p"]), `{"title":"quiet one","priority":4,"category":"todo"}`, ada)
	e.ok(code, out, 201)
	var g store.Gig
	_ = json.Unmarshal(out, &g)
	G := fmt.Sprintf("/gigs/%d", g.ID)
	list := func(c cred, snoozed string) bool {
		t.Helper()
		q := ""
		if snoozed != "" {
			q = "?snoozed=" + snoozed
		}
		code, out, _ := e.req("GET", fmt.Sprintf("/projects/%d/gigs%s", e.ids["scout.p"], q), "", c)
		e.ok(code, out, 200)
		return strings.Contains(string(out), `"title":"quiet one"`)
	}
	snoozes := func(c cred) []store.Snooze {
		t.Helper()
		code, out, _ := e.req("GET", "/me/snoozes", "", c)
		e.ok(code, out, 200)
		var r struct{ Items []store.Snooze }
		_ = json.Unmarshal(out, &r)
		return r.Items
	}
	snooze := func(c cred, body string) {
		t.Helper()
		code, out, _ := e.reqH("PUT", G+"/snooze", body, c, csrf)
		e.ok(code, out, 200)
	}
	asleep := func() bool { return len(snoozes(ada)) == 1 && !list(ada, "hide") }

	// round trip, with the filter's three values; bob's view is his own
	until := store.Now() + 3600_000
	snooze(ada, fmt.Sprintf(`{"until":%d}`, until))
	if s := snoozes(ada); len(s) != 1 || s[0].GigID != g.ID || s[0].Until == nil || *s[0].Until != until {
		t.Fatalf("snoozes: %+v", s)
	}
	if list(ada, "hide") || !list(ada, "only") || !list(ada, "include") || !list(ada, "") {
		t.Fatal("filter values")
	}
	if !list(bob, "hide") || list(bob, "only") || len(snoozes(bob)) != 0 {
		t.Fatal("ada's snooze reached bob")
	}
	if code, out, _ := e.reqH("DELETE", G+"/snooze", "", ada, csrf); code != 204 {
		t.Fatalf("unsnooze: %d %s", code, out)
	}
	if len(snoozes(ada)) != 0 || !list(ada, "hide") {
		t.Fatal("still snoozed")
	}

	// nothing else reads it: the default list and the runner's claim still have it
	snooze(scout, `{}`)
	if !list(scout, "") {
		t.Fatal("the default list hides a snoozed gig")
	}
	code, out, _ = e.req("POST", "/workspaces/current/gigs/claim", `{"dry_run":true}`, scout)
	if code != 200 || !strings.Contains(string(out), `"title":"quiet one"`) {
		t.Fatalf("claim skipped a snoozed gig: %d %s", code, out)
	}

	// wakes: a comment (any kind), a status change, a run starting, a run ending, the time passing
	snooze(ada, `{}`)
	if code, _, _ := e.reqH("POST", G+"/comments", `{"body_md":"a note"}`, bob, csrf); code != 403 || !asleep() {
		t.Fatalf("a refused comment (bob is a viewer): %d, or it woke the gig", code)
	}
	code, out, _ = e.req("POST", G+"/comments", `{"body_md":"a note"}`, ada)
	e.ok(code, out, 201)
	if len(snoozes(ada)) != 0 || len(snoozes(scout)) != 0 {
		t.Fatal("a comment didn't wake it for everyone")
	}
	snooze(ada, `{}`)
	code, out, _ = e.req("POST", G+"/move", `{"category":"doing"}`, ada)
	e.ok(code, out, 200)
	if len(snoozes(ada)) != 0 {
		t.Fatal("a status change didn't wake it")
	}
	snooze(ada, `{}`)
	code, out, _ = e.req("POST", G+"/runs", `{"mode":"new"}`, scout)
	e.ok(code, out, 201)
	var run store.Run
	_ = json.Unmarshal(out, &run)
	if len(snoozes(ada)) != 0 {
		t.Fatal("a run starting didn't wake it")
	}
	snooze(ada, `{}`)
	code, out, _ = e.req("POST", fmt.Sprintf("/runs/%d/finish", run.ID), `{"status":"error","error_reason":"x"}`, scout)
	e.ok(code, out, 200)
	if len(snoozes(ada)) != 0 {
		t.Fatal("a run ending didn't wake it")
	}
	snooze(ada, fmt.Sprintf(`{"until":%d}`, store.Now()+300))
	if !asleep() {
		t.Fatal("not snoozed")
	}
	time.Sleep(400 * time.Millisecond)
	if len(snoozes(ada)) != 0 || list(ada, "only") || !list(ada, "hide") {
		t.Fatal("a timed snooze outlived its time")
	}

	// bad times; deny: a gig the caller can't view
	for _, b := range []string{fmt.Sprintf(`{"until":%d}`, store.Now()-1000), fmt.Sprintf(`{"until":%d}`, store.Now()+400*86400_000)} {
		if code, out, _ := e.req("PUT", G+"/snooze", b, ada); code != 422 {
			t.Fatalf("until %s: %d %s", b, code, out)
		}
	}
	for _, m := range []string{"PUT", "DELETE"} {
		if code, _, _ := e.req(m, G+"/snooze", `{}`, e.key("atlas")); code != 404 {
			t.Fatalf("atlas %s a scout gig's snooze: %d", m, code)
		}
	}
	if code, _, _ := e.reqH("PUT", fmt.Sprintf("/gigs/%d/snooze", e.ids["atlas.gig"]), `{}`, bob, csrf); code != 404 {
		t.Fatalf("bob snoozed a gig he can't view: %d", code)
	}

	// MCP: snooze_gig, list_gigs snoozed, unsnooze_gig
	call, names := e.mcpTools(t, e.keys["scout"])
	if !names["snooze_gig"] || !names["unsnooze_gig"] {
		t.Fatalf("MCP tools missing: %v", names)
	}
	if r := call("snooze_gig", map[string]any{"gig": g.Key}); r.IsError {
		t.Fatalf("snooze_gig: %s", text(r))
	}
	has := func(snoozed string) bool {
		args := map[string]any{"workspace": "scout"}
		if snoozed != "" {
			args["snoozed"] = snoozed
		}
		r := call("list_gigs", args)
		if r.IsError {
			t.Fatalf("list_gigs: %s", text(r))
		}
		return strings.Contains(text(r), `"title":"quiet one"`)
	}
	if !has("") || !has("only") || has("hide") {
		t.Fatal("MCP list_gigs snoozed")
	}
	if r := call("unsnooze_gig", map[string]any{"gig": g.Key}); r.IsError {
		t.Fatalf("unsnooze_gig: %s", text(r))
	}
	if has("only") || !has("hide") {
		t.Fatal("MCP unsnooze")
	}
	if r := call("snooze_gig", map[string]any{"gig": fmt.Sprint(e.ids["atlas.gig"])}); !r.IsError {
		t.Fatal("MCP snoozed a gig the key can't view")
	}

	// a gig in the trash drops out of your snoozes (and comes back with it when restored)
	snooze(ada, `{}`)
	if code, out, _ := e.reqH("DELETE", G, "", ada, csrf); code/100 != 2 {
		t.Fatalf("delete: %d %s", code, out)
	}
	if s := snoozes(ada); len(s) != 0 {
		t.Fatalf("a trashed gig's snooze listed: %+v", s)
	}
	if code, out, _ := e.reqH("POST", G+"/restore", "", ada, csrf); code != 200 {
		t.Fatalf("restore: %d %s", code, out)
	}
	if len(snoozes(ada)) != 1 {
		t.Fatal("the snooze didn't come back with the restored gig")
	}
}
