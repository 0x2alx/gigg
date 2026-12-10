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
