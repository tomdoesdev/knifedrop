package sim

// Victory keeps the edges and danger of a fight after its monsters turn into loot.
type Victory struct {
	Danger int `json:"danger"`
	From   int `json:"from"`
	Last   int `json:"last"`
}

// A prize uses the danger of the fight that follows it.
type Payout struct {
	Place, Danger int
	Gives         []string // nothing, if it precedes no fight
}

func (v *delver) payDanger(p Payout) {
	d, i := v.Delve, p.Place
	if p.Danger > 0 {
		k := d.Row[i].Kind()
		v.emit(Event{Kind: TreasureGathered, Name: k.Name})
		v.gives = nil
		k.onClaim(v, p.Danger)
		p.Gives = v.gives
	}
	v.prizes = append(v.prizes, p)
}
