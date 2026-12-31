package main

import (
	"fmt"
	"knifedrop/engine"
)

func roomDetail(c engine.Room) string {
	switch c.Kind {
	case "shop":
		return fmt.Sprintf("%s · %s", c.Prize, engine.Count(c.Price, "coin"))
	case "bargain":
		return fmt.Sprintf("%s · +1 threat or −%d max HP at cap", c.Prize, c.MaxCost)
	}
	if c.Danger != "" {
		return c.Danger
	}
	return c.Benefit
}

// Keep the price visible while hover and keyboard focus refine its
// consequences. Legality comes from the current list of commands.
func (a *screens) offerPrice() string {
	v := a.view
	terms := engine.Terms(v)
	if v.Active.Kind == "shop" && !a.available("buy") && v.Active.Price > v.Coins {
		return terms + " · Short by " + engine.Count(v.Active.Price-v.Coins, "coin")
	}
	return terms
}

func (a *screens) choiceHelp() string {
	v := a.view
	if a.highlighted("leave", 0) {
		return "Leave this room available. Nothing is spent."
	}
	switch v.Active.Kind {
	case "camp":
		return a.campHelp()
	case "shop":
		return a.serviceHelp("buy", "You need more coins to buy this.")
	case "bargain":
		return a.serviceHelp("accept", "You need at least 1 maximum health left.")
	}
	return ""
}

// Format only the disclosed result. A purchase can return coins and a
// health cap can also lower current health, even on an otherwise simple offer.
func (a *screens) serviceHelp(action, unavailable string) string {
	v := a.view
	cmd, ok := a.action(action, v.Active.ID)
	if !ok {
		return unavailable
	}
	after := a.forecast(cmd)
	if after.Uncertain {
		return ""
	}
	switch action {
	case "buy":
		return fmt.Sprintf("After purchase · %s left", engine.Count(after.Coins, "coin"))
	case "rest":
		return fmt.Sprintf("Rest here once · Health   %d → %d", v.HP, after.HP)
	}
	if after.Threat != v.Threat {
		return fmt.Sprintf("Threat   %d → %d   ·   Exposed rooms stay the same.", v.Threat, after.Threat)
	}
	text := fmt.Sprintf("Maximum health   %d → %d", v.MaxHP, after.MaxHP)
	if after.HP != v.HP {
		text += fmt.Sprintf("   ·   Health   %d → %d", v.HP, after.HP)
	}
	return text
}

func (a *screens) campHelp() string {
	if a.highlighted("forgetting", 0) {
		return "Choose one card to remove from your deck instead of resting."
	}
	if a.highlighted("rest", a.view.Active.ID) || !a.available("forget") {
		return a.serviceHelp("rest", "")
	}
	return "Rest here once or remove one card from your deck."
}

// The recipe list remains a browse action. Only the comparison can
// submit the command for both ingredients.
func (a *screens) blacksmith(p pen) {
	if a.inspect.kind == "forge" && a.validPair() {
		a.dialogue(p, "merge", 0)
		return
	}
	a.dialogue(p, "recipes", len(a.view.Merges))
}
