package sim

// Victory keeps the edges and danger of a fight after its monsters turn into loot.
type Victory struct {
	Danger int `json:"danger"`
	From   int `json:"from"`
	Last   int `json:"last"`
}

// Payout uses the last victory, or the first win for a prize before the first fight.
type Payout struct {
	Place, Danger int
	Name          string
	Gives         []string // empty if the route has no fights
}

func (v *delver) payDanger(p Payout) {
	d, i := v.Delve, p.Place
	p.Name = d.Row[i].Name(v.Catalog)
	if p.Danger > 0 {
		k := d.Row[i].kind(v.Catalog)
		v.emit(Event{Kind: TreasureGathered, Name: k.Name})
		v.gives = nil
		k.onClaim(v, p.Danger)
		p.Gives = v.gives
	}
	v.prizes = append(v.prizes, p)
}
