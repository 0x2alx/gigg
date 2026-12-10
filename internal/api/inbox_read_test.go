package api

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/0x2alx/gigg/internal/store"
)

// TestInboxRead: each user marks Inbox items read or unread for themselves (REST and MCP); the
// unread count follows; Mark all read names its gigs, so a later arrival stays unread; a new question
// or report, or a new wait, makes an item unread again (a plain comment doesn't); a gig the caller
// can't view is refused and nothing is marked.
func TestInboxRead(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	bob := e.loginAs("bob", "bob's long password")
	csrf := map[string]string{"X-Gigg-CSRF": "1"}
	type inbox struct {
		Items []struct {
			Gig  store.Gig `json:"gig"`
			Read bool      `json:"read"`
		} `json:"items"`
		Unread int `json:"unread"`
	}
	get := func(c cred) (map[string]bool, int) {
		t.Helper()
		code, out, _ := e.req("GET", "/inbox", "", c)
		e.ok(code, out, 200)
		var in inbox
		_ = json.Unmarshal(out, &in)
		m, n := map[string]bool{}, 0
		for _, it := range in.Items {
			m[it.Gig.Key] = it.Read
			if !it.Read {
				n++
			}
		}
		if n != in.Unread {
			t.Fatalf("unread %d, but %d items unread: %s", in.Unread, n, out)
		}
		return m, in.Unread
	}
	mark := func(c cred, read bool, keys ...string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"gigs": keys, "read": read})
		code, out, _ := e.reqH("POST", "/inbox/read", string(b), c, csrf)
		e.ok(code, out, 200)
	}
	move := func(key, cat string) {
		t.Helper()
		code, out, _ := e.req("POST", "/gigs/"+key+"/move", `{"category":"`+cat+`"}`, ada)
		e.ok(code, out, 200)
	}
	waiting := func(title string) string {
		t.Helper()
		code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p"]), `{"title":"`+title+`"}`, ada)
		e.ok(code, out, 201)
		var g store.Gig
		_ = json.Unmarshal(out, &g)
		move(g.Key, "waiting")
		return g.Key
	}
	g1, g2 := waiting("first question"), waiting("second question")
	m, n0 := get(ada)
	if m[g1] || m[g2] || n0 < 2 {
		t.Fatalf("new items read: %v %d", m, n0)
	}

	// one item: read, then unread again; bob's state is his own
	mark(ada, true, g1)
	if m, n := get(ada); !m[g1] || m[g2] || n != n0-1 {
		t.Fatalf("after mark read: %v %d", m, n)
	}
	if m, _ := get(bob); m[g1] {
		t.Fatal("ada's mark reached bob")
	}
	mark(ada, false, g1)
	if m, n := get(ada); m[g1] || n != n0 {
		t.Fatalf("after mark unread: %v %d", m, n)
	}

	// mark all read with the ids listed; a gig that arrived later stays unread
	mark(ada, true, g1, g2)
	g3 := waiting("arrived later")
	if m, _ := get(ada); !m[g1] || !m[g2] || m[g3] {
		t.Fatalf("mark all: %v", m)
	}

	// a new question makes it unread again; a plain comment doesn't; nor does staying in waiting
	code, out, _ := e.req("POST", "/gigs/"+g1+"/comments", `{"body_md":"one more thing?","kind":"question"}`, e.key("scout"))
	e.ok(code, out, 201)
	code, out, _ = e.req("POST", "/gigs/"+g2+"/comments", `{"body_md":"noted"}`, ada)
	e.ok(code, out, 201)
	if m, _ := get(ada); m[g1] || !m[g2] {
		t.Fatalf("after a question and a comment: %v", m)
	}
	// a new wait does
	move(g2, "doing")
	move(g2, "waiting")
	if m, _ := get(ada); m[g2] {
		t.Fatalf("a new wait kept the mark: %v", m)
	}

	// deny: a gig the caller can't view (alone or in a list) is refused, nothing marked
	if code, _, _ := e.req("POST", "/inbox/read", `{"gigs":["`+g2+`"],"read":true}`, e.key("atlas")); code != 404 {
		t.Fatalf("atlas marked a scout gig: %d", code)
	}
	if code, _, _ := e.req("POST", "/inbox/read", fmt.Sprintf(`{"gigs":["%s","%d"],"read":true}`, g2, e.ids["atlas.gig"]), ada); code != 200 {
		t.Fatalf("admin marking a visible atlas gig: %d", code) // ada sees every workspace
	}
	mark(ada, false, g2)
	if code, _, _ := e.reqH("POST", "/inbox/read", fmt.Sprintf(`{"gigs":["%s","%d"],"read":true}`, g2, e.ids["atlas.gig"]), bob, csrf); code != 404 {
		t.Fatalf("bob marked a list with a gig he can't view: %d", code)
	}
	if m, _ := get(bob); m[g2] {
		t.Fatal("a refused list still marked a gig")
	}
	if code, _, _ := e.req("POST", "/inbox/read", `{"gigs":[],"read":true}`, ada); code != 422 {
		t.Fatalf("empty list: %d", code)
	}

	// MCP: the same through inbox and mark_inbox_read
	call, names := e.mcpTools(t, e.keys["scout"])
	if !names["inbox"] || !names["mark_inbox_read"] {
		t.Fatalf("MCP tools missing: %v", names)
	}
	if r := call("mark_inbox_read", map[string]any{"gigs": []string{g3}, "read": true}); r.IsError {
		t.Fatalf("mark_inbox_read: %s", text(r))
	}
	var in inbox
	decode(t, call("inbox", map[string]any{}), &in)
	for _, it := range in.Items {
		if it.Gig.Key == g3 && !it.Read || it.Gig.Key == g1 && it.Read {
			t.Fatalf("MCP inbox: %+v", in)
		}
	}
	if m, _ := get(ada); m[g3] {
		t.Fatal("the scout's mark reached ada")
	}
	if r := call("mark_inbox_read", map[string]any{"gigs": []string{fmt.Sprint(e.ids["atlas.gig"])}, "read": true}); !r.IsError {
		t.Fatal("MCP marked a gig the key can't view")
	}
}
