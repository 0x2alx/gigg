package api

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestReorderFields: managers set the order of a workspace's custom fields with every id, in order;
// the list comes back in that order. A partial list, a foreign field or an agent is refused.
func TestReorderFields(t *testing.T) {
	e := newEnv(t)
	ada, scout := e.ada(), e.key("scout")
	for _, n := range []string{"Alpha", "Beta", "Gamma"} {
		code, out, _ := e.req("POST", "/workspaces/scout/fields", fmt.Sprintf(`{"name":%q,"kind":"text"}`, n), ada)
		e.ok(code, out, 201)
	}
	type field struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	list := func() []field {
		code, out, _ := e.req("GET", "/workspaces/scout/fields", "", ada)
		e.ok(code, out, 200)
		var r struct {
			Items []field `json:"items"`
		}
		if err := json.Unmarshal(out, &r); err != nil {
			t.Fatal(err)
		}
		return r.Items
	}
	fs := list()
	if len(fs) < 3 {
		t.Fatalf("fields: %v", fs)
	}
	// reversed
	ids := make([]int64, len(fs))
	for i, f := range fs {
		ids[len(fs)-1-i] = f.ID
	}
	body := func(ids []int64) string {
		b, _ := json.Marshal(map[string]any{"ids": ids})
		return string(b)
	}
	if code, _, _ := e.req("POST", "/workspaces/scout/fields/reorder", body(ids), scout); code != 403 {
		t.Fatalf("agent reorders fields: %d", code)
	}
	if code, _, _ := e.req("POST", "/workspaces/scout/fields/reorder", body(ids[1:]), ada); code != 422 {
		t.Fatalf("partial list: %d", code)
	}
	bad := append([]int64{e.ids["atlas.field"]}, ids[1:]...)
	if code, _, _ := e.req("POST", "/workspaces/scout/fields/reorder", body(bad), ada); code != 422 {
		t.Fatalf("another workspace's field: %d", code)
	}
	dup := append([]int64{ids[1]}, ids[1:]...)
	if code, _, _ := e.req("POST", "/workspaces/scout/fields/reorder", body(dup), ada); code != 422 {
		t.Fatalf("a field listed twice: %d", code)
	}
	code, out, _ := e.req("POST", "/workspaces/scout/fields/reorder", body(ids), ada)
	e.ok(code, out, 204)
	got := list()
	for i, f := range got {
		if f.ID != ids[i] {
			t.Fatalf("order after reorder: %v, want ids %v", got, ids)
		}
	}
}

// TestMCPReorderFields: reorder_fields is listed only to a key with workspace:write whose user may
// manage custom fields, and goes through the same route (a partial list is refused).
func TestMCPReorderFields(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	code, out, _ := e.req("POST", "/workspaces/scout/fields", `{"name":"Alpha","kind":"text"}`, ada)
	e.ok(code, out, 201)
	type fieldList struct {
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	code, out, _ = e.req("GET", "/workspaces/scout/fields", "", ada)
	e.ok(code, out, 200)
	var fs fieldList
	_ = json.Unmarshal(out, &fs)
	var ids []int64 // every field, reversed
	for _, f := range fs.Items {
		ids = append([]int64{f.ID}, ids...)
	}
	if len(ids) < 2 {
		t.Fatalf("fields: %s", out)
	}
	access := func(allow bool) {
		t.Helper()
		code, out, _ := e.req("PUT", fmt.Sprintf("/users/%d/access", e.ids["scout.user"]),
			fmt.Sprintf(`{"workspace_id":%d,"preset":"member","overrides":{"custom_fields":%t}}`, e.ids["scout.ws"], allow), ada)
		e.ok(code, out, 200)
	}
	access(false)
	code, out, _ = e.req("POST", "/keys", fmt.Sprintf(`{"name":"fields","user_id":%d,"reach":["scout"],"scopes":["workspace:read","workspace:write","gigs:read"],"allowed_listeners":["internal"]}`,
		e.ids["scout.user"]), ada)
	e.ok(code, out, 201)
	var kc KeyCreated
	_ = json.Unmarshal(out, &kc)
	if _, names := e.mcpTools(t, kc.Token); names["reorder_fields"] {
		t.Fatal("reorder_fields listed without the custom fields permission")
	}
	access(true)
	if _, names := e.mcpTools(t, e.keys["scout"]); names["reorder_fields"] {
		t.Fatal("reorder_fields listed to a key without workspace:write")
	}
	call, names := e.mcpTools(t, kc.Token)
	if !names["reorder_fields"] {
		t.Fatal("reorder_fields not listed")
	}
	if r := call("reorder_fields", map[string]any{"ids": ids[1:]}); !r.IsError {
		t.Fatalf("partial list accepted: %s", text(r))
	}
	if r := call("reorder_fields", map[string]any{"ids": ids}); r.IsError {
		t.Fatalf("reorder_fields: %s", text(r))
	}
	r := call("list_fields", map[string]any{})
	var got fieldList
	decode(t, r, &got)
	if len(got.Items) != len(ids) {
		t.Fatalf("order after reorder_fields: %s, want ids %v", text(r), ids)
	}
	for i, f := range got.Items {
		if f.ID != ids[i] {
			t.Fatalf("order after reorder_fields: %s, want ids %v", text(r), ids)
		}
	}
}
