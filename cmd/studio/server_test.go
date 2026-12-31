package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

func send(s *server, method, address, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest(method, address, strings.NewReader(body)))
	return w
}

// ask is what Studio says about its project.
func ask(t *testing.T, s *server, method string) (now projectState) {
	t.Helper()
	check.NoError(t, json.Unmarshal(send(s, method, "/project", "").Body.Bytes(), &now))
	return now
}

func TestAddresses(t *testing.T) {
	s := &server{notes: t.TempDir()}
	for address, want := range map[string]int{
		"/": 200, "/studio.js": 200, "/fields.js": 200, "/style.css": 200, "/codemirror.js": 200, "/codemirror-LICENSE.txt": 200,
		"/project": 200, "/pack": 400, "/nothing.js": 404,
	} {
		if got := send(s, "GET", address, "").Code; got != want {
			t.Errorf("%s: got %d, want %d", address, got, want)
		}
	}
}

func TestOnlyItsOwnPageCanAsk(t *testing.T) {
	s := &server{notes: t.TempDir()}
	for origin, want := range map[string]int{"http://example.com": 200, "http://evil.test": 403} {
		r := httptest.NewRequest("POST", "http://example.com/project", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		check.ErrorIf(t, w.Code != want, "from %s: got %d, want %d", origin, w.Code, want)
	}
}
