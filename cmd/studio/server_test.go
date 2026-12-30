package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"knifedrop/internal/check"
)

// serve is a server for a copy of the project.
func serve(t *testing.T) *server {
	t.Helper()
	s := &server{notes: t.TempDir()}
	b := tryOut(t)
	if err := os.CopyFS(filepath.Join(b.home, pictures), os.DirFS("../../"+pictures)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cards/test_drawn", "coins/test_drawn"} {
		put(t, filepath.Join(b.home, pictures, name+".png"), "a picture")
	}
	s.builder.Store(b)
	return s
}

func send(s *server, method, address, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest(method, address, strings.NewReader(body)))
	return w
}

func TestAddresses(t *testing.T) {
	s := serve(t)
	for address, want := range map[string]int{
		"/lua.js": 200, "/lua.css": 200, "/codemirror.js": 200, "/codemirror-LICENSE.txt": 200,
		"/": 200, "/page.js": 200, "/look.json": 200, "/pictures/cards/test_drawn": 200, "/pictures/coins/test_drawn": 200,
		"/people/skeleton/07-head.png": 200, "/people/skeleton/puppet.json": 404, "/people/..%2f../07-head.png": 404,
		"/pictures/symbols/nobody": 404, "/pictures/other/test_drawn": 404, "/pictures/cards/..%2f..%2f..%2fgo": 400, "/ask": 404,
	} {
		if got := send(s, "GET", address, "").Code; got != want {
			t.Errorf("%s: got %d, want %d", address, got, want)
		}
	}
	if drawn, not := send(s, "GET", "/pictures/cards/test_drawn", ""), send(s, "GET", "/pictures/cards/nobody", ""); not.Code != 200 || drawn.Body.String() == not.Body.String() {
		t.Error("a card without a picture should get the placeholder")
	}
}

func TestOnlyItsOwnPageCanAsk(t *testing.T) {
	s := serve(t)
	for origin, want := range map[string]int{"http://example.com": 200, "http://evil.test": 403} {
		r := httptest.NewRequest("POST", "http://example.com/ask", strings.NewReader(`{"do":"cards"}`))
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("from %s: got %d, want %d", origin, w.Code, want)
		}
	}
}

func ask(t *testing.T, s *server, q string) answer {
	t.Helper()
	var a answer
	if err := json.Unmarshal(send(s, "POST", "/ask", q).Body.Bytes(), &a); err != nil {
		t.Error(err)
	}
	return a
}

func TestAskingBadly(t *testing.T) {
	if a := ask(t, serve(t), `{"do":"try","card":{"cost":1.5}}`); !strings.Contains(a.Error, "whole number") {
		t.Errorf("got %q", a.Error)
	}
}

// A preview and the saved project must resolve the same ID independently.
func TestAskingSideBySide(t *testing.T) {
	s := serve(t)
	hit := cardsOf(t, s.builder.Load())["test_hit"]
	saved := hit.Draft.Cost
	hit.Draft.Cost = `"6"`
	try, err := json.Marshal(question{Do: "try", Card: hit.Draft, Was: hit.Lua})
	if err != nil {
		t.Fatal(err)
	}
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() { ask(t, s, string(try)) })
		all.Go(func() {
			if got := send(s, "POST", "/ask", `{"do":"cards"}`).Body.String(); costOf(t, got, "test_hit") != saved {
				t.Error("it mixed up a card you're trying with the saved one")
			}
		})
	}
	all.Wait()
}

func costOf(t *testing.T, body, id string) cost {
	t.Helper()
	var a struct{ Result page }
	if err := json.Unmarshal([]byte(body), &a); err != nil {
		t.Error(err)
	}
	for _, c := range a.Result.Cards {
		if c.Draft.ID == id {
			return c.Draft.Cost
		}
	}
	return ""
}

func TestKeepingWork(t *testing.T) {
	s := serve(t)
	if got := send(s, "GET", "/work", "").Body.String(); got != "null" {
		t.Errorf("there's no work yet, but got %s", got)
	}
	// httptest normally assumes 200, masking a missing Wails response.
	w := httptest.NewRecorder()
	w.Code = http.StatusNotImplemented
	s.handler().ServeHTTP(w, httptest.NewRequest("PUT", "/work", strings.NewReader(`{"view":"decks"}`)))
	if w.Code != http.StatusOK {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
	if w := send(s, "PUT", "/work", `{"view":`); w.Code == http.StatusOK {
		t.Error("it shouldn't keep half of your work")
	}
	again := &server{notes: s.notes}
	again.builder.Store(s.builder.Load())
	if got := send(again, "GET", "/work", "").Body.String(); got != `{"view":"decks"}` {
		t.Errorf("your work should still be there next time, but got %s", got)
	}
	again.builder.Store(&builder{home: t.TempDir()})
	if got := send(again, "GET", "/work", "").Body.String(); got != "null" {
		t.Errorf("another project has its own work, but got %s", got)
	}
}

func TestRecoveryBranches(t *testing.T) {
	s := serve(t)
	putWork := func(name string) recovery {
		w := send(s, "PUT", "/recovery/shared/work", `{"revision":"","work":{"name":"`+name+`"}}`)
		var got recovery
		check.FatalIf(t, w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil, "%s", w.Body)
		return got
	}
	first, second := putWork("A"), putWork("B")
	check.FatalIf(t, first.Copy != "shared" || second.Copy == "shared", "stale writer took over")
	for _, state := range []recovery{first, second} {
		w := send(s, "GET", "/recovery/"+state.Copy+"/work", "")
		var got recovery
		check.FatalIf(t, json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Revision != state.Revision, "lost copy %s", state.Copy)
		check.FatalIf(t, len(got.Copies) != 1 || got.Copies[0].ID != second.Copy, "copy missing from recovery list")
	}
	checkInvalidRecovery(t, s, putWork)
}
func checkInvalidRecovery(t *testing.T, s *server, putWork func(string) recovery) {
	t.Helper()
	file := s.workFile()
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if w := send(s, "GET", "/work", ""); w.Code == 200 {
		t.Fatal("malformed recovery treated as empty")
	}
	putWork("C")
	if data, _ := os.ReadFile(file); string(data) != "{" {
		t.Fatal("replaced malformed recovery")
	}
}
