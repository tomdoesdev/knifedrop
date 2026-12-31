package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// Unavailable purchases are inspectable with keyboard and pointer, but
// even pressing Enter repeatedly cannot turn them into game commands.
func TestUnaffordablePurchase(t *testing.T) {
	var a app
	a.view = engine.View{Decision: engine.Visit, Active: engine.Room{ID: 3, Kind: "shop", Price: 5}, Coins: 2}
	a.choices = []engine.Command{{Action: "leave"}}
	if !strings.Contains(a.offerPrice(), "Short by 3 coins") || a.enabled(zone{kind: "buy", id: 3}) {
		t.Fatal(a.offerPrice())
	}
	a.area("disabled", 3, 0, 0, 10, 10)
	a.area("leave", 0, 20, 0, 10, 10)
	a.focusControls(0)
	a.key(ebiten.KeyTab)
	a.key(ebiten.KeyEnter)
	a.click(a.under())
	a.key(ebiten.KeyArrowRight)
	if !a.highlighted("leave", 0) || !strings.Contains(a.choiceHelp(), "Nothing is spent") {
		t.Fatal("lost exit")
	}
}

func TestBargainPrices(t *testing.T) {
	var a app
	a.view = engine.View{Decision: engine.Visit, Active: engine.Room{ID: 1, Kind: "bargain", MaxCost: 10}, Threat: 4, MaxThreat: 5, MaxHP: 36, NextDanger: "archers fire twice"}
	a.choices = []engine.Command{{Action: "accept", Source: 1}}
	a.forecasts = map[engine.Command]engine.Forecast{a.choices[0]: {Threat: 5, MaxHP: 36}}
	if !strings.Contains(a.offerPrice(), "archers fire twice") || !strings.Contains(a.choiceHelp(), "4 → 5") {
		t.Fatal(a.offerPrice())
	}
	a.view.Threat++
	a.forecasts[a.choices[0]] = engine.Forecast{Threat: 5, MaxHP: 26}
	if !strings.Contains(a.offerPrice(), "10 maximum health") || !strings.Contains(a.choiceHelp(), "36 → 26") {
		t.Fatal(a.offerPrice())
	}
	a.choices = nil
	if a.enabled(zone{kind: "accept", id: 1}) {
		t.Fatal("price granted an illegal action")
	}
}

func TestSingleCampActionReflows(t *testing.T) {
	a := sandboxGame(t)
	sheet := testSheet(t, "camp")
	plan := sheet.Visible(a.available).Compose(0)
	for _, c := range plan.Cells {
		if c.Node.Action == "forgetting" {
			t.Fatal("unavailable action still present")
		}
		if c.Node.Action == "rest" && c.X+c.W/2 != plan.Width/2 {
			t.Fatal("rest off centre")
		}
	}
	a.choices = []engine.Command{{Action: "rest", Source: 5}}
	if !a.enabled(zone{kind: "rest", id: 5}) {
		t.Fatal("view must not forbid resting at full health")
	}
}

// The offer can grant coins in addition to its equipment. The displayed
// result must follow the engine, including when that exactly offsets cost.
func TestTraderUsesNetReward(t *testing.T) {
	var a app
	buy := engine.Command{Action: "buy", Source: 3}
	a.view = engine.View{Decision: engine.Visit, Coins: 1, Active: engine.Room{Kind: "shop", ID: 3, Price: 1}}
	a.choices = []engine.Command{buy}
	a.forecasts = map[engine.Command]engine.Forecast{buy: {Coins: 1}}
	if got := a.choiceHelp(); !strings.Contains(got, "1 coin left") {
		t.Fatal(got)
	}
}
