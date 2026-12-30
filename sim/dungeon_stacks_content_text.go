package sim

// A prize can say exactly what it's worth after a fight of each danger, because a function can't be described.
type prizeTier struct {
	text string
	own  ownSigns
}

func readPrizeTiers(d *definition) []prizeTier {
	var tiers []prizeTier
	for _, t := range d.records("tiers", "tier") {
		t.need("text", "signs")
		tiers = append(tiers, prizeTier{t.text("text"), t.signsIn("signs")})
		t.finish()
	}
	d.reject(len(tiers) != 0 && len(tiers) != TopLevel, "tiers needs one entry per danger level")
	return tiers
}

func (k DelveCardKind) prizeAt(danger int) prizeTier {
	if len(k.tiers) == 0 {
		return prizeTier{k.Says, k.own}
	}
	return k.tiers[min(TopLevel, max(1, danger))-1]
}

// PrizeText uses the danger recorded when the prize became known.
func (c *DelveCard) PrizeText(cat *Catalog, danger int) string {
	return capital(c.kind(cat).prizeAt(danger).text)
}

func (c *DelveCard) PrizeSigns(cat *Catalog, danger int) []Signs {
	return c.kind(cat).prizeAt(danger).own.at(0)
}
