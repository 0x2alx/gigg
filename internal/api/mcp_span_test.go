package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A read across every workspace in reach reports a workspace whose read failed instead of dropping it.
func TestMCPSpanReportsFailedWorkspaces(t *testing.T) {
	e := newEnv(t)
	// scout reaches its own workspace and, through one project, atlas; its key follows it
	code, out, _ := e.reqH("PUT", fmt.Sprintf("/projects/%d/members/%d", e.ids["atlas.p2"], e.ids["scout.user"]), `{"role":"consumer"}`, e.ada(), map[string]string{"X-Gigg-CSRF": "1"})
	e.ok(code, out, 204)
	code, out, _ = e.req("POST", "/keys", fmt.Sprintf(`{"name":"all","user_id":%d,"scopes":["workspace:read","gigs:read"],"allowed_listeners":["internal"]}`, e.ids["scout.user"]), e.ada())
	e.ok(code, out, 201)
	var kc KeyCreated
	_ = json.Unmarshal(out, &kc)
	srv := e.mcpServer("internal")
	defer srv.Close()
	s, err := e.mcpSession(t, srv, authTransport{token: kc.Token})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// scout's field: a valid filter in scout, a 422 in atlas
	r, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_gigs",
		Arguments: map[string]any{"field": []string{fmt.Sprintf("%d:x", e.ids["scout.field"])}}})
	if err != nil || r.IsError {
		t.Fatalf("list_gigs: %v %s", err, text(r))
	}
	var got struct {
		Workspaces []struct {
			Workspace int64           `json:"workspace"`
			Result    json.RawMessage `json:"result"`
			Error     string          `json:"error"`
		} `json:"workspaces"`
	}
	if err := json.Unmarshal([]byte(text(r)), &got); err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for _, w := range got.Workspaces {
		seen[w.Workspace] = true
		switch w.Workspace {
		case e.ids["scout.ws"]:
			if w.Error != "" || len(w.Result) == 0 {
				t.Errorf("scout: %+v", w)
			}
		case e.ids["atlas.ws"]:
			if len(w.Result) != 0 || !strings.HasPrefix(w.Error, "Error 422") {
				t.Errorf("atlas: %+v", w)
			}
		}
	}
	if !seen[e.ids["scout.ws"]] || !seen[e.ids["atlas.ws"]] {
		t.Fatalf("a workspace is missing: %s", text(r))
	}
}
