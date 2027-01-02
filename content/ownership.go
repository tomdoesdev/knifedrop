package content

import "slices"

// An unscoped definition is neutral. Its nested grants must also be neutral.
// Scripts request only registered operations and never receive a mutable deck.
func (p *Pack) ownership(v *checks) {
	for key, c := range named("cards", p.Cards) {
		maybe(v, key, p.Classes, c.Class)
		for _, grant := range c.Reveal {
			p.allow(v, key, c.Class, grant)
		}
	}
	p.classDecks(v)
	p.grants(v)
	p.progression(v)
}
func (p *Pack) classDecks(v *checks) {
	for key, h := range p.Classes {
		a := p.Abilities[h.Ability]
		at := "classes." + key
		v.want(a.Class == "" || a.Class == key, at, "foreign class ability")
		for _, grant := range h.Deck {
			p.allow(v, at, key, grant)
		}
	}
}
func (p *Pack) allow(v *checks, where, class, id string) {
	owner := p.Cards[id].Class
	v.want(owner == "" || owner == class, where, "foreign class card "+id)
}
func (p *Pack) grants(v *checks) {
	for id, r := range named("rewards", p.Rewards) {
		v.want(r.Coins >= 0, id, "negative coins")
		p.offers(v, id, r)
	}
	seen := map[[2]string]bool{}
	for _, r := range p.Recipes {
		refs(v, "recipes", p.Gear, r.Left, r.Right, r.Result)
		pair := [2]string{min(r.Left, r.Right), max(r.Left, r.Right)}
		v.want(!seen[pair], "recipes", "duplicate ingredient pair")
		seen[pair] = true
	}
}

func (p *Pack) offers(v *checks, id string, r Reward) {
	for class, cards := range r.Cards {
		refs(v, id, p.Classes, class)
		refs(v, id, p.Cards, cards...)
		v.want(len(cards) >= 1 && len(cards) <= 3, id, "offer one to three cards")
		v.want(len(slices.Compact(slices.Sorted(slices.Values(cards)))) == len(cards), id, "offer different cards")
		for _, card := range cards {
			p.allow(v, id, class, card)
		}
	}
	v.want(len(r.Cards) == 0 || p.supplied(r), id, "supply a card for every class")
}

// Supplied lets a scene add a class of its own. The pack's rewards can't know
// about that class, so it gets no cards from them.
func (p *Pack) supplied(r Reward) bool {
	for class := range p.Classes {
		if _, ok := r.Cards[class]; !ok && p.from["classes."+class] != scene {
			return false
		}
	}
	return true
}

// Paying is the choice, so there is nothing left to pick from afterwards.
// The window shows only the card, so nothing else can be sold with it.
func (p *Pack) stock(v *checks, id string, r Room) {
	reward := p.Rewards[r.Reward]
	for _, cards := range reward.Cards {
		v.want(len(cards) == 1, id, "a "+r.Kind+" sells one card")
	}
	extras := reward.Gear != "" || reward.Coins > 0 || reward.Upgrades > 0 || reward.Carving != Carving{}
	v.want(len(reward.Cards) == 0 || !extras, id, "a "+r.Kind+" can't add anything to a card")
}

// Combination is commutative. The caller must supply two distinct copies.
func (p *Pack) Combination(a, b string) string {
	for _, r := range p.Recipes {
		if (r.Left == a && r.Right == b) || (r.Left == b && r.Right == a) {
			return r.Result
		}
	}
	return ""
}

// Progression is a chain. Unreachable chapters and cycles would leave the
// title menu with no valid starting chapter or a permanently locked one.
func (p *Pack) progression(v *checks) {
	children := map[string]bool{}
	for _, ch := range p.Chapters {
		children[ch.Next] = true
	}
	root := ""
	for k := range p.Chapters {
		if !children[k] {
			root = k
		}
	}
	visited := map[string]bool{}
	for root != "" && !visited[root] {
		visited[root] = true
		root = p.Chapters[root].Next
	}
	v.want(root == "" && len(visited) == len(p.Chapters), "chapters", "need one connected progression without cycles")
}
