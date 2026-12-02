package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// countingBody hands out n bytes and records how many were read.
type countingBody struct{ n, read int }

func (b *countingBody) Read(p []byte) (int, error) {
	if b.read >= b.n {
		return 0, io.EOF
	}
	k := min(len(p), b.n-b.read)
	for i := range p[:k] {
		p[i] = 'a'
	}
	b.read += k
	return k, nil
}

// rawReq sends body (unknown length unless size >= 0) and returns the status.
func (e *env) rawReq(method, path string, body io.Reader, size int64, c cred, hdr map[string]string) int {
	e.t.Helper()
	r := httptest.NewRequest(method, "https://board.example"+Prefix+path, body)
	r.ContentLength = size
	if c.token != "" {
		r.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.cookie != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-gigg_session", Value: c.cookie})
		r.Header.Set("Origin", c.origin)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	r = r.WithContext(WithInfo(r.Context(), RequestInfo{Listener: c.listener, RequestID: "test"}))
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w.Code
}

// An Idempotency-Key doesn't make the server buffer more than the route itself takes.
func TestIdempotencyBodyLimitIsTheRoutes(t *testing.T) {
	e := newEnv(t)
	k := e.key("scout")
	path := fmt.Sprintf("/gigs/%d/comments", e.ids["scout.gig"])
	hdr := map[string]string{"Idempotency-Key": "big-1", "Content-Type": "application/json"}

	// unknown length: read up to the JSON route's 1 MiB (+1 to see it's over), then 413
	b := &countingBody{n: 8 << 20}
	if code := e.rawReq("POST", path, b, -1, k, hdr); code != 413 {
		t.Fatalf("oversized comment: %d", code)
	}
	if b.read > defaultMaxBody+1 {
		t.Fatalf("read %d bytes for a 1 MiB route", b.read)
	}
	// announced length over the limit: refused unread
	b = &countingBody{n: 8 << 20}
	hdr["Idempotency-Key"] = "big-2"
	if code := e.rawReq("POST", path, b, int64(b.n), k, hdr); code != 413 || b.read != 0 {
		t.Fatalf("announced oversize: %d, read %d", code, b.read)
	}
	// the upload route keeps its own, larger limit: a 2 MiB file with a key is taken
	ak := attachKey(e, "scout")
	file := bytes.Repeat([]byte("x"), 2<<20)
	code := e.rawReq("POST", fmt.Sprintf("/gigs/%d/attachments?filename=big.txt", e.ids["scout.gig"]), bytes.NewReader(file), int64(len(file)), ak,
		map[string]string{"Idempotency-Key": "up-1", "Content-Type": "application/octet-stream"})
	if code != 201 {
		t.Fatalf("2 MiB upload with a key: %d", code)
	}
}

// A caller who may not attach is refused before the upload body is read, with or without a key.
func TestUploadRefusedBeforeBodyRead(t *testing.T) {
	e := newEnv(t)
	gig := e.ids["scout.gig"]
	path := fmt.Sprintf("/gigs/%d/attachments?filename=x.bin", gig)
	bob := e.loginAs("bob", "bob's long password") // a viewer there
	const ct = "application/octet-stream"
	for _, tc := range []struct {
		name string
		c    cred
		hdr  map[string]string
	}{
		{"viewer", bob, map[string]string{"Content-Type": ct, "X-Gigg-CSRF": "1"}},
		{"viewer, idempotent", bob, map[string]string{"Content-Type": ct, "X-Gigg-CSRF": "1", "Idempotency-Key": "v-1"}},
		{"key without attachments:write", e.key("scout"), map[string]string{"Content-Type": ct}},
		{"key without attachments:write, idempotent", e.key("scout"), map[string]string{"Content-Type": ct, "Idempotency-Key": "s-1"}},
	} {
		b := &countingBody{n: 20 << 20}
		if code := e.rawReq("POST", path, b, int64(b.n), tc.c, tc.hdr); code != 403 || b.read != 0 {
			t.Fatalf("%s: %d, read %d bytes", tc.name, code, b.read)
		}
	}
}
