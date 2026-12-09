package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0x2alx/gigg/internal/store"
)

// TestCrossWorkspaceLinks: a dependency may join gigs of two workspaces when the caller sees both and
// may edit the gig it changes. A gig the caller can't see is refused exactly like a missing one; a
// reader who sees one side only gets the other as a hidden entry (no id, key, title, status or
// workspace) in REST, MCP and the activity feeds, while a hidden open blocker still blocks.
func TestCrossWorkspaceLinks(t *testing.T) {
	e := newEnv(t)
	ada, scout := e.ada(), e.key("scout")
	ctx := context.Background()
	admin := store.Actor{UserID: e.ids["ada"]}
	var zed int64
	// bob edits in scout and only views atlas; atlas gets a project whose key exists nowhere else
	if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		if err := store.SetMembership(ctx, tx, admin, e.ids["scout.ws"], e.ids["bob"], "member"); err != nil {
			return err
		}
		if err := store.SetMembership(ctx, tx, admin, e.ids["atlas.ws"], e.ids["bob"], "viewer"); err != nil {
			return err
		}
		p, err := store.CreateProject(ctx, tx, admin, e.ids["atlas.ws"], "zed", "Zed", "ZED", nil)
		zed = p.ID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	bob := e.loginAs("bob", "bob's long password")
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", zed), `{"title":"atlas hidden blocker"}`, ada)
	e.ok(code, out, 201)
	var ag store.Gig
	_ = json.Unmarshal(out, &ag)
	if ag.Key != "ZED-1" {
		t.Fatalf("atlas gig key %q", ag.Key)
	}
	sg := e.ids["scout.gig"]
	S, A := fmt.Sprintf("/gigs/%d", sg), fmt.Sprintf("/gigs/%d", ag.ID)
	leaks := func(where, s string) {
		t.Helper()
		for _, x := range []string{"ZED-1", "atlas hidden blocker", "atlas secret", fmt.Sprintf(`"workspace_id":%d`, e.ids["atlas.ws"])} {
			if strings.Contains(s, x) {
				t.Fatalf("%s leaks %q: %s", where, x, s)
			}
		}
	}
	detail := func(b []byte) string {
		var p struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(b, &p)
		return p.Detail
	}

	// deny: scout's key doesn't reach atlas. By key and by id, the answer is the one for a gig that
	// isn't there, so the key learns nothing about atlas
	for _, ref := range [][2]string{{"ZED-1", "ZED-9"}, {fmt.Sprint(ag.ID), "987654"}} {
		c1, o1, _ := e.req("POST", S+"/relations", `{"gig":"`+ref[0]+`","direction":"blocked_by"}`, scout)
		c2, o2, _ := e.req("POST", S+"/relations", `{"gig":"`+ref[1]+`","direction":"blocked_by"}`, scout)
		if c1 != 422 || c1 != c2 || strings.Replace(detail(o1), ref[0], "X", 1) != strings.Replace(detail(o2), ref[1], "X", 1) {
			t.Fatalf("probe %s: %d %s / %d %s", ref[0], c1, o1, c2, o2)
		}
		if strings.Contains(string(o1), "atlas hidden blocker") {
			t.Fatalf("refusal names the gig: %s", o1)
		}
		c1, o1, _ = e.req("DELETE", S+"/relations?gig="+ref[0]+"&direction=blocked_by", "", scout)
		c2, o2, _ = e.req("DELETE", S+"/relations?gig="+ref[1]+"&direction=blocked_by", "", scout)
		if c1 != 422 || c1 != c2 {
			t.Fatalf("unlink probe %s: %d %s / %d %s", ref[0], c1, o1, c2, o2)
		}
	}
	// deny: bob only views atlas, so he can't change its gig
	if code, out, _ := e.req("POST", A+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"blocks"}`, sg), bob); code != 403 {
		t.Fatalf("link changing a gig bob only views: %d %s", code, out)
	}

	// allow: bob edits the scout gig and sees the atlas one
	code, out, _ = e.req("POST", S+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"blocked_by"}`, ag.ID), bob)
	e.ok(code, out, 200)
	if !strings.Contains(string(out), `"blocked_by":1`) {
		t.Fatalf("blocked by the atlas gig: %s", out)
	}
	code, out, _ = e.req("GET", S+"/relations", "", bob)
	if code != 200 || !strings.Contains(string(out), `"from_key":"ZED-1"`) || !strings.Contains(string(out), fmt.Sprintf(`"workspace_id":%d`, e.ids["atlas.ws"])) ||
		strings.Contains(string(out), `"hidden"`) {
		t.Fatalf("bob's relations: %d %s", code, out)
	}
	// a cycle through both workspaces is refused
	if code, out, _ := e.req("POST", A+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"blocked_by"}`, sg), ada); code != 409 || !strings.Contains(string(out), "cycle") {
		t.Fatalf("cycle across workspaces: %d %s", code, out)
	}

	// deny: making the atlas gig blocked is a change to it, and bob only views atlas; a relates link
	// and a link that blocks only his own gig need just the view
	if code, out, _ := e.req("POST", S+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"blocks"}`, ag.ID), bob); code != 403 {
		t.Fatalf("bob blocks a gig he only views: %d %s", code, out)
	}
	if code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p2"]), fmt.Sprintf(`{"title":"blocks atlas","relations":[{"gig":"%d","direction":"blocks"}]}`, ag.ID), bob); code != 403 {
		t.Fatalf("bob creates a gig blocking one he only views: %d %s", code, out)
	}
	code, out, _ = e.req("POST", S+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"relates"}`, ag.ID), bob)
	e.ok(code, out, 200)
	csrf := map[string]string{"X-Gigg-CSRF": "1"}
	code, out, _ = e.reqH("DELETE", S+fmt.Sprintf("/relations?gig=%d&direction=relates", ag.ID), "", bob, csrf)
	e.ok(code, out, 200)
	// ... and he can't remove a block on the atlas gig either: only who edits it can
	code, out, _ = e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p2"]), `{"title":"held atlas"}`, ada)
	e.ok(code, out, 201)
	var hold store.Gig
	_ = json.Unmarshal(out, &hold)
	code, out, _ = e.req("POST", A+"/relations", fmt.Sprintf(`{"gig":"%d","direction":"blocked_by"}`, hold.ID), ada)
	e.ok(code, out, 200)
	if code, out, _ := e.reqH("DELETE", fmt.Sprintf("/gigs/%d/relations?gig=%d&direction=blocks", hold.ID, ag.ID), "", bob, csrf); code != 403 {
		t.Fatalf("bob unblocks a gig he only views: %d %s", code, out)
	}
	code, out, _ = e.reqH("DELETE", fmt.Sprintf("/gigs/%d/relations?gig=%d&direction=blocks", hold.ID, ag.ID), "", ada, csrf)
	e.ok(code, out, 200)
	// a link across workspaces is in both gigs' history, so the other workspace sees who linked it
	_, out, _ = e.req("GET", A+"/activity", "", ada)
	if !strings.Contains(string(out), `"relation.added"`) || !strings.Contains(string(out), `"kind":"blocks"`) || !strings.Contains(string(out), fmt.Sprintf(`"to_id":%d`, sg)) {
		t.Fatalf("atlas gig history: %s", out)
	}

	// scout's key sees the scout gig only: the blocker is hidden but still blocks
	code, out, _ = e.req("GET", S+"/relations", "", scout)
	var rel struct {
		Items []store.Relation `json:"items"`
	}
	_ = json.Unmarshal(out, &rel)
	if code != 200 || len(rel.Items) != 1 {
		t.Fatalf("scout relations: %d %s", code, out)
	}
	if r := rel.Items[0]; !r.Hidden || r.From != 0 || r.FromKey != "" || r.Title != "" || r.StatusName != "" || r.WorkspaceID != 0 || r.To != sg || !r.Open || r.Kind != "blocks" {
		t.Fatalf("hidden blocker: %s", out)
	}
	leaks("relations", string(out))
	code, out, _ = e.req("GET", S, "", scout)
	if code != 200 || !strings.Contains(string(out), `"blocked_by":1`) {
		t.Fatalf("scout gig: %d %s", code, out)
	}
	if code, out, _ := e.req("GET", "/workspaces/scout/gigs?blocked=true", "", scout); code != 200 || !strings.Contains(string(out), fmt.Sprintf(`"id":%d,`, sg)) {
		t.Fatalf("blocked filter: %d %s", code, out)
	}
	for i := 0; i < 5; i++ {
		code, out, _ := e.req("POST", "/workspaces/scout/gigs/claim", `{}`, scout)
		if code == 204 {
			break
		}
		e.ok(code, out, 200)
		if strings.Contains(string(out), fmt.Sprintf(`"id":%d,`, sg)) {
			t.Fatalf("claimed a gig with a hidden open blocker: %s", out)
		}
	}
	// the link's activity is on the scout gig and names the atlas gig only to who sees it
	_, out, _ = e.req("GET", S+"/activity", "", scout)
	if !strings.Contains(string(out), `"relation.added"`) || !strings.Contains(string(out), `"hidden":true`) {
		t.Fatalf("gig history: %s", out)
	}
	leaks("gig history", string(out))
	_, out, _ = e.req("GET", "/workspaces/scout/activity", "", scout)
	leaks("workspace activity", string(out))
	if !strings.Contains(string(out), `"hidden":true`) {
		t.Fatalf("workspace activity: %s", out)
	}
	for _, it := range e.allChanges("scout", scout, 100) {
		b, _ := json.Marshal(it)
		leaks("change feed", string(b))
	}
	_, out, _ = e.req("GET", S+"/activity", "", bob)
	if !strings.Contains(string(out), `"to":"ZED-1"`) {
		t.Fatalf("bob's gig history: %s", out)
	}
	_, out, _ = e.req("GET", "/me/notifications", "", scout)
	leaks("notifications", string(out))
	// MCP reads the same
	call, _ := e.mcpTools(t, e.keys["scout"])
	for _, tool := range []string{"list_relations", "get_gig"} {
		r := call(tool, map[string]any{"gig": fmt.Sprint(sg)})
		if r.IsError {
			t.Fatalf("%s: %s", tool, text(r))
		}
		leaks("mcp "+tool, text(r))
	}
	if r := call("list_relations", map[string]any{"gig": fmt.Sprint(sg)}); !strings.Contains(text(r), `"hidden":true`) {
		t.Fatalf("mcp list_relations: %s", text(r))
	}
	if r := call("link_gigs", map[string]any{"gig": fmt.Sprint(sg), "other": "ZED-1", "direction": "relates"}); !r.IsError || !strings.Contains(text(r), `no such gig`) {
		t.Fatalf("mcp link_gigs to an unseen gig: %s", text(r))
	}

	// moving the gig to another project keeps the link
	code, out, _ = e.req("POST", S+"/move", fmt.Sprintf(`{"project":%d}`, e.ids["scout.p2"]), ada)
	e.ok(code, out, 200)
	if !strings.Contains(string(out), `"blocked_by":1`) {
		t.Fatalf("after the move: %s", out)
	}

	// losing the view of atlas turns the link into a hidden entry, not an error
	if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		return store.SetMembership(ctx, tx, admin, e.ids["atlas.ws"], e.ids["bob"], "")
	}); err != nil {
		t.Fatal(err)
	}
	code, out, _ = e.req("GET", S+"/relations", "", bob)
	if code != 200 || !strings.Contains(string(out), `"hidden":true`) {
		t.Fatalf("after losing access: %d %s", code, out)
	}
	leaks("relations after losing access", string(out))
	// ... and he can no longer unlink it, with the answer for a gig that isn't there
	if code, out, _ := e.reqH("DELETE", S+fmt.Sprintf("/relations?gig=%d&direction=blocked_by", ag.ID), "", bob, csrf); code != 422 {
		t.Fatalf("unlink after losing access: %d %s", code, out)
	}

	// a deleted blocker's link goes away and no longer blocks
	code, out, _ = e.reqH("DELETE", A, "", ada, csrf)
	if code != 200 && code != 204 {
		t.Fatalf("delete: %d %s", code, out)
	}
	code, out, _ = e.req("GET", S+"/relations", "", ada)
	if code != 200 || strings.Contains(string(out), `"from_gig_id"`) {
		t.Fatalf("relations after the blocker was deleted: %d %s", code, out)
	}
	if _, out, _ := e.req("GET", S, "", ada); !strings.Contains(string(out), `"blocked_by":0`) {
		t.Fatalf("still blocked after the blocker was deleted: %s", out)
	}
}

// TestOldLinkEntryRedacted: link entries written before links could cross workspaces have no to_id;
// the key they name is resolved in the entry's workspace and hidden from a reader who can't see it.
func TestOldLinkEntryRedacted(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	ctx := context.Background()
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/gigs", e.ids["scout.p2"]), `{"title":"side gig"}`, ada)
	e.ok(code, out, 201)
	var side store.Gig
	_ = json.Unmarshal(out, &side)
	main, err := store.GetGig(ctx, e.st.R, e.ids["scout.gig"])
	if err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := store.Activity(ctx, tx, store.Actor{UserID: e.ids["ada"]}, &side.WorkspaceID, &side.ProjectID, "relation.added", "gig", side.ID,
			map[string]any{"to": main.Key, "kind": "blocks"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"name":"narrow","user_id":%d,"reach":["scout/%d"],"scopes":["workspace:read","gigs:read","comments:read"]}`, e.ids["scout.user"], e.ids["scout.p2"])
	code, out, _ = e.req("POST", "/keys", body, ada)
	e.ok(code, out, 201)
	var kc KeyCreated
	_ = json.Unmarshal(out, &kc)
	narrow := cred{token: kc.Token, listener: "main"}
	path := fmt.Sprintf("/gigs/%d/activity", side.ID)
	_, out, _ = e.req("GET", path, "", narrow)
	if strings.Contains(string(out), `"to":"`+main.Key+`"`) || !strings.Contains(string(out), `"hidden":true`) {
		t.Fatalf("old entry for a narrowed key: %s", out)
	}
	_, out, _ = e.req("GET", path, "", ada)
	if !strings.Contains(string(out), `"to":"`+main.Key+`"`) {
		t.Fatalf("old entry for the admin: %s", out)
	}
}
