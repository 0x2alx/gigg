package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestTimingRefusesZeros: an explicit interval 0, window_minutes 0 (or under 5) or a negative
// lead_minutes is refused with a 422 naming the field, for recurring gigs and schedules alike;
// leaving the field out still means the default.
func TestTimingRefusesZeros(t *testing.T) {
	e := newEnv(t)
	ada := e.ada()
	ws, pid := e.ids["scout.ws"], e.ids["scout.p"]
	recs := fmt.Sprintf("/projects/%d/recurrences", pid)
	scheds := fmt.Sprintf("/workspaces/%d/schedules", ws)
	cases := []struct{ extra, field string }{
		{`"interval":0`, "interval"},
		{`"window_minutes":0`, "window_minutes"},
		{`"window_minutes":4`, "window_minutes"},
		{`"lead_minutes":-5`, "lead_minutes"},
	}
	for _, c := range cases {
		code, out, _ := e.req("POST", recs, `{"title":"x","freq":"daily","tz":"UTC",`+c.extra+`}`, ada)
		if code != 422 || !strings.Contains(string(out), c.field) {
			t.Fatalf("recurring with %s: %d %s", c.extra, code, out)
		}
		code, out, _ = e.req("POST", scheds, `{"name":"s","freq":"daily","tz":"UTC",`+c.extra+`}`, ada)
		if code != 422 || !strings.Contains(string(out), c.field) {
			t.Fatalf("schedule with %s: %d %s", c.extra, code, out)
		}
	}
	// omitted: every 1, all day
	code, out, _ := e.req("POST", recs, `{"title":"x","freq":"daily","tz":"UTC"}`, ada)
	e.ok(code, out, 201)
	if !strings.Contains(string(out), `"interval":1`) || !strings.Contains(string(out), `"window_minutes":1440`) {
		t.Fatalf("defaults: %s", out)
	}
}

// scoutMCP allows scout recurring gigs and returns a tool caller on scout's key.
func scoutMCP(t *testing.T, e *env) func(string, map[string]any) *mcp.CallToolResult {
	t.Helper()
	if code, out, _ := e.req("PUT", fmt.Sprintf("/users/%d/access", e.ids["scout.user"]), `{"workspace_id":null,"overrides":{"recurring_gigs":true}}`, e.ada()); code != 200 {
		t.Fatalf("grant: %d %s", code, out)
	}
	srv := e.mcpServer("internal")
	t.Cleanup(srv.Close)
	s, err := e.mcpSession(t, srv, authTransport{token: e.keys["scout"]})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		r, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return r
	}
}

// TestRecurringCreatePaused: "paused": true on create makes the recurring gig paused, over REST and MCP.
func TestRecurringCreatePaused(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.req("POST", fmt.Sprintf("/projects/%d/recurrences", e.ids["scout.p"]), `{"title":"x","freq":"daily","tz":"UTC","paused":true}`, e.ada())
	e.ok(code, out, 201)
	if !strings.Contains(string(out), `"paused":true`) {
		t.Fatalf("REST create ignored paused: %s", out)
	}
	call := scoutMCP(t, e)
	r := call("create_recurring", map[string]any{"project": e.ids["scout.p"], "title": "y", "freq": "daily", "paused": true})
	if r.IsError || !strings.Contains(text(r), `"paused":true`) {
		t.Fatalf("MCP create ignored paused: %s", text(r))
	}
}

// TestMCPTimingRefusesZeros: MCP create_recurring and save_schedule pass an explicit 0 (or a value
// under the minimum) on to the API, which refuses it naming the field, as REST does; before, MCP took
// 0 for "use the default".
func TestMCPTimingRefusesZeros(t *testing.T) {
	e := newEnv(t)
	call := scoutMCP(t, e)
	for _, c := range []struct {
		field string
		value int
	}{
		{"interval", 0},
		{"window_minutes", 0},
		{"window_minutes", 4},
		{"lead_minutes", -5},
	} {
		r := call("create_recurring", map[string]any{"project": e.ids["scout.p"], "title": "x", "freq": "daily", "tz": "UTC", c.field: c.value})
		if !r.IsError || !strings.Contains(text(r), c.field) {
			t.Fatalf("create_recurring with %s %d: %s", c.field, c.value, text(r))
		}
		r = call("save_schedule", map[string]any{"name": "s", "freq": "daily", "tz": "UTC", c.field: c.value})
		if !r.IsError || !strings.Contains(text(r), c.field) {
			t.Fatalf("save_schedule with %s %d: %s", c.field, c.value, text(r))
		}
	}
}
