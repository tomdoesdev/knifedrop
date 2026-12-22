package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/sim"
)

func TestPlayingOverHTTP(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(42, headless.Choice{Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	h := s.handler()
	request := func(method, path, body string, wantStatus int) view {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != wantStatus {
			t.Fatalf("%s %s %s: status %d, %s", method, path, body, w.Code, w.Body)
		}
		var v view
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	first := request("GET", "/fight", "", http.StatusOK)
	if len(first.Hand) != 5 || len(first.Enemies) != 1 || first.Seed != 42 {
		t.Fatalf("unexpected fight: %+v", first)
	}
	request("POST", "/command", `{"play":"daze"}`, http.StatusUnprocessableEntity)
	request("POST", "/command", `{}`, http.StatusUnprocessableEntity)
	request("POST", "/command", `nonsense`, http.StatusBadRequest)

	v := first
	for v.Outcome == sim.Ongoing {
		v = request("POST", "/command", `{"end":true}`, http.StatusOK)
	}
	request("POST", "/command", `{"end":true}`, http.StatusUnprocessableEntity)

	// What was played in the browser runs headless, and ends the same way.
	file, err := os.Open(v.File)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	f, err := headless.Run(v.File, file)
	if err != nil || f.Outcome != v.Outcome || f.Round != v.Round {
		t.Errorf("the recording ended differently: %+v, %v", f, err)
	}

	again := request("POST", "/fight", `{"again":true}`, http.StatusOK)
	if again.Seed != 42 || again.Round != 1 || again.File == first.File {
		t.Errorf("want the same fight in a new file, got seed %d, round %d, %s", again.Seed, again.Round, again.File)
	}
	if len(again.Satchel) != 5 || len(again.Belt) != 3 || again.Attention != 0 {
		t.Fatalf("unexpected items: %+v", again)
	}
	request("POST", "/command", `{"belt":"fireball"}`, http.StatusOK) // the only enemy is the obvious target
	took := request("POST", "/command", fmt.Sprintf(`{"take":%q}`, again.Satchel[0].ID), http.StatusOK)
	if len(took.Satchel) != 4 || took.Quick || took.Enemies[0].Health != 9 {
		t.Errorf("want an item taken and the scroll used: %+v", took)
	}
	request("POST", "/command", `{"rummage":true}`, http.StatusUnprocessableEntity)
	request("POST", "/fight", `{"fight":99,"weapon":"hammer","offhand":"torch"}`, http.StatusUnprocessableEntity)
	request("POST", "/fight", `{"fight":1,"weapon":"spoon","offhand":"torch"}`, http.StatusUnprocessableEntity)
	chosen := request("POST", "/fight", `{"fight":5,"weapon":"hammer","offhand":"torch"}`, http.StatusOK)
	if len(chosen.Enemies) != 3 || chosen.Enemies[0].Name != "Ogre" || chosen.Choice.Weapon != "hammer" {
		t.Errorf("want fight 5 with the hammer, got %+v", chosen)
	}
}

func TestOtherSitesCantPlay(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(1, headless.Choice{Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/fight", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("status %d", w.Code)
	}
}
