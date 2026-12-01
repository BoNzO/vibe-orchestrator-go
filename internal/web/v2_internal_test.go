package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMissionControlShellServed(t *testing.T) {
	s := &Server{}
	s.routes()
	cases := []struct{ path, ctype, marker string }{
		{"/v2", "text/html; charset=utf-8", `id="workspace"`},
		{"/v2/app.js", "application/javascript; charset=utf-8", "openStream"},
		{"/v2/style.css", "text/css; charset=utf-8", "--explorer-w"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != tc.ctype {
			t.Fatalf("%s content-type=%q", tc.path, got)
		}
		if !strings.Contains(rec.Body.String(), tc.marker) {
			t.Fatalf("%s missing marker %q", tc.path, tc.marker)
		}
	}
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v2/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown v2 path status=%d", rec.Code)
	}
}

func TestMissionControlHasNoExternalRequests(t *testing.T) {
	for _, name := range []string{"v2.html", "v2.js", "v2.css"} {
		data, err := staticFS.ReadFile("static/" + name)
		if err != nil {
			t.Fatal(err)
		}
		body := string(data)
		for _, bad := range []string{"http://", "https://", "//cdn"} {
			if strings.Contains(body, bad) {
				t.Fatalf("%s references external resource %q", name, bad)
			}
		}
	}
}
