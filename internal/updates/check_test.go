package updates

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReleaseChannels(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"tag_name":"v0.1.10","prerelease":true},{"tag_name":"v0.1.7"}]`)
			return
		}
		if r.Header.Get("If-None-Match") == `"cache"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"cache"`)
		fmt.Fprint(w, `[`, strings.Repeat(`{"tag_name":"v0.1.5"},`, 97),
			`{"tag_name":"v2.0.0","draft":true},{"tag_name":"v9.9.9/other"},{"tag_name":"v0.1.9"}]`)
	}))
	defer s.Close()
	var c Checker
	for _, tc := range []struct {
		current string
		preview bool
		want    string
	}{{"0.1.6", true, "v0.1.10"}, {"0.1.6", false, "v0.1.9"}, {"0.1.10", true, ""}, {"0.2.0", false, ""}} {
		r, err := c.check(t.Context(), s.URL, tc.current, tc.preview)
		if err != nil || r.Tag != tc.want {
			t.Fatalf("%+v: got %q, %v", tc, r.Tag, err)
		}
	}
}

func TestCheckFailures(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/limit":
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(429)
		case "/broken":
			fmt.Fprint(w, `[{`)
		default:
			w.WriteHeader(503)
		}
	}))
	defer s.Close()
	var c Checker
	for _, path := range []string{"/broken", "/offline", "/limit", "/offline"} {
		limited := path == "/limit" || !c.retry.IsZero()
		_, err := c.check(t.Context(), s.URL+path, "0.1.6", true)
		if err == nil || (err == ErrLimited) != limited {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
