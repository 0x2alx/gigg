package api

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestDisableAdminGuards: a key can't disable an admin (that takes admin rights, which change only
// from a session), and the last enabled human admin with a password can't be disabled or demoted,
// whatever agent admins or password-less admins exist.
func TestDisableAdminGuards(t *testing.T) {
	e := newEnv(t)
	user := func(id int64) string { return fmt.Sprintf("/users/%d", id) }
	// scout becomes an admin agent; carol a human admin without a password
	code, out, _ := e.req("PATCH", user(e.ids["scout.user"]), `{"is_admin":true}`, e.ada())
	e.ok(code, out, 200)
	code, out, _ = e.req("POST", "/users", `{"username":"carol","kind":"human","is_admin":true}`, e.ada())
	e.ok(code, out, 201)
	var carol struct{ ID int64 }
	_ = json.Unmarshal(out, &carol)

	code, out, _ = e.req("POST", "/keys", `{"name":"users","scopes":["admin:users"],"allowed_listeners":["internal"]}`, e.ada())
	e.ok(code, out, 201)
	var kc KeyCreated
	_ = json.Unmarshal(out, &kc)
	uk := cred{token: kc.Token, listener: "internal"}

	// through a key: no disabling an admin, human or agent
	for _, id := range []int64{e.ids["ada"], e.ids["scout.user"], carol.ID} {
		code, out, _ := e.req("PATCH", user(id), `{"disabled":true}`, uk)
		e.ok(code, out, 403)
	}
	// a non-admin still can be, and re-enabled
	code, out, _ = e.req("PATCH", user(e.ids["bob"]), `{"disabled":true}`, uk)
	e.ok(code, out, 200)
	code, out, _ = e.req("PATCH", user(e.ids["bob"]), `{"disabled":false}`, uk)
	e.ok(code, out, 200)

	// ada is the only human admin with a password: the agent admin and carol don't count
	for _, b := range []string{`{"disabled":true}`, `{"is_admin":false}`} {
		code, out, _ := e.req("PATCH", user(e.ids["ada"]), b, e.ada())
		e.ok(code, out, 409)
	}
	// the agent admin and the password-less admin can go: they aren't the last human admin
	code, out, _ = e.req("PATCH", user(e.ids["scout.user"]), `{"disabled":true}`, e.ada())
	e.ok(code, out, 200)
	code, out, _ = e.req("PATCH", user(carol.ID), `{"is_admin":false}`, e.ada())
	e.ok(code, out, 200)

	// with a second human admin, a session admin can disable the other one
	code, out, _ = e.req("PATCH", user(e.ids["bob"]), `{"is_admin":true}`, e.ada())
	e.ok(code, out, 200)
	code, out, _ = e.req("PATCH", user(e.ids["bob"]), `{"disabled":true}`, e.ada())
	e.ok(code, out, 200)
	// and then ada is the last one again
	code, out, _ = e.req("PATCH", user(e.ids["ada"]), `{"disabled":true}`, e.ada())
	e.ok(code, out, 409)
}
