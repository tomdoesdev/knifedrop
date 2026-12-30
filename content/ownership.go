package content

// An unscoped definition is neutral. Its nested grants must also be neutral.
// Scripts request only registered operations and never receive a mutable deck.
func (p *Pack) ownership(v *checks) {
	for key, c := range p.Cards {
		if c.Class != "" {
			refs(v, key, p.Classes, c.Class)
		}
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
		v.want(a.Class == "" || a.Class == key, key, "foreign class ability")
		for _, grant := range h.Deck {
			p.allow(v, key, key, grant)
		}
	}
}
func (p *Pack) allow(v *checks, where, class, id string) {
	owner := p.Cards[id].Class
	v.want(owner == "" || owner == class, where, "foreign class card "+id)
}
func (p *Pack) grants(v *checks) {
	for id, r := range p.Rewards {
		v.want(r.Coins >= 0, id, "negative coins")
		for class, card := range r.Cards {
			refs(v, id, p.Classes, class)
			refs(v, id, p.Cards, card)
			p.allow(v, id, class, card)
		}
		v.want(len(r.Cards) == 0 || len(r.Cards) == len(p.Classes), id, "supply a card for every class")
	}
	seen := map[[2]string]bool{}
	for _, r := range p.Recipes {
		refs(v, "recipe", p.Gear, r.Left, r.Right, r.Result)
		pair := [2]string{min(r.Left, r.Right), max(r.Left, r.Right)}
		v.want(!seen[pair], "recipe", "duplicate ingredient pair")
		seen[pair] = true
	}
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
