package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0x2alx/gigg/internal/store"
)

// TestSummary: whoever may work on a gig sets its summary (PUT and MCP set_summary), get and list
// return it, an empty value clears it, the text's changes are in the activity without a notification
// or a version bump, and the deny paths hold: a viewer, a key without gigs:work, and a text too long.
func TestSummary(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	gig := func(b []byte) store.Gig {
		var g store.Gig
		_ = json.Unmarshal(b, &g)
		return g
	}
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p"]), fmt.Sprintf(`{"title":"long haul","assignees":[%d]}`, e.ids["ada"]), ada)
	e.ok(code, out, 201)
	g := gig(out)
	G := fmt.Sprintf("/gigs/%d", g.ID)
	if g.SummaryMD != "" || g.SummaryAt != nil || g.SummaryBy != nil {
		t.Fatalf("new gig has a summary: %s", out)
	}
	_, notes, _ := e.req("GET", "/me/notifications", "", ada)

	// the runner's key (Work on gigs) sets it
	code, out, _ = e.req("PUT", G+"/summary", `{"summary_md":"  Built the API; the UI is left.  "}`, e.key("scout"))
	e.ok(code, out, 200)
	s := gig(out)
	if s.SummaryMD != "Built the API; the UI is left." || s.SummaryAt == nil || s.SummaryBy == nil || *s.SummaryBy == 0 || s.Version != g.Version {
		t.Fatalf("set: %s", out)
	}
	code, out, _ = e.req("GET", G, "", ada)
	e.ok(code, out, 200)
	if gig(out).SummaryMD != s.SummaryMD {
		t.Fatalf("get_gig lacks it: %s", out)
	}
	code, out, _ = e.req("GET", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p"]), "", ada)
	e.ok(code, out, 200)
	if !strings.Contains(string(out), `"summary_md":"Built the API; the UI is left."`) {
		t.Fatalf("list lacks it: %s", out)
	}
	code, out, _ = e.req("GET", G+"/activity", "", ada)
	e.ok(code, out, 200)
	if !strings.Contains(string(out), `summary_md`) {
		t.Fatalf("activity doesn't name the summary: %s", out)
	}
	if _, after, _ := e.req("GET", "/me/notifications", "", ada); string(after) != string(notes) {
		t.Fatalf("a summary notified: %s", after)
	}

	// deny: a viewer, a key without gigs:work, too long
	bob := e.loginAs("bob", "bob's long password")
	if code, out, _ = e.reqH("PUT", G+"/summary", `{"summary_md":"mine"}`, bob, map[string]string{"X-Gigg-CSRF": "1"}); code != 403 {
		t.Fatalf("viewer set it: %d %s", code, out)
	}
	code, out, _ = e.req("POST", "/me/keys", `{"name":"talker","reach":["scout"],"scopes":["gigs:read","comments:write"]}`, e.key("scout"))
	e.ok(code, out, 201)
	var kc KeyCreated
	_ = json.Unmarshal(out, &kc)
	if code, out, _ = e.req("PUT", G+"/summary", `{"summary_md":"mine"}`, cred{token: kc.Token, listener: "internal"}); code != 403 {
		t.Fatalf("key without gigs:work set it: %d %s", code, out)
	}
	long, _ := json.Marshal(map[string]string{"summary_md": strings.Repeat("é", 1501)})
	if code, out, _ = e.req("PUT", G+"/summary", string(long), ada); code != 422 {
		t.Fatalf("1501 characters: %d %s", code, out)
	}
	ok, _ := json.Marshal(map[string]string{"summary_md": strings.Repeat("é", 1500)})
	code, out, _ = e.req("PUT", G+"/summary", string(ok), ada)
	e.ok(code, out, 200)

	// MCP set_summary, then clear
	call, names := e.mcpTools(t, e.keys["scout"])
	if !names["set_summary"] {
		t.Fatal("no set_summary tool")
	}
	r := call("set_summary", map[string]any{"gig": g.Key, "summary_md": "Waiting for review."})
	if r.IsError || !strings.Contains(text(r), `"summary_md":"Waiting for review."`) {
		t.Fatalf("set_summary: %s", text(r))
	}
	r = call("get_gig", map[string]any{"gig": g.Key})
	if !strings.Contains(text(r), `Waiting for review.`) {
		t.Fatalf("MCP get_gig lacks it: %s", text(r))
	}
	code, out, _ = e.req("PUT", G+"/summary", `{"summary_md":""}`, ada)
	e.ok(code, out, 200)
	if c := gig(out); c.SummaryMD != "" || c.SummaryAt != nil || c.SummaryBy != nil {
		t.Fatalf("not cleared: %s", out)
	}
}
