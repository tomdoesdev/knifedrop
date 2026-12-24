package sim

import (
	"fmt"
	"slices"
)

// readGroundCard reads a card that comes from the ground you're fighting on.
func (in *interpreter) readGroundCard(d *definition, c *CardKind) {
	c.Ground = true
	if d.has("catches") {
		in.readCatches(d, c)
		return
	}
	in.readUse(d, c)
	if d.has("springs") {
		in.readSprings(d, c)
	}
}

// readCatches reads a bad one. Playing it does nothing, apart from getting past it.
func (in *interpreter) readCatches(d *definition, c *CardKind) {
	c.catches = &catch{}
	for _, t := range d.tables("catches", "catches") {
		a, _ := in.auraNamed(t, "aura", true)
		*c.catches = catch{damage: t.number("damage", 1), threat: t.number("threat", 1), aura: a}
		t.finish()
	}
	does := c.catches.describe()
	if does == "" {
		d.fail("catches needs damage, threat, or an aura")
	}
	c.Play = func(*Fight, Rank) {}
	c.Text = fmt.Sprintf("If you're holding it when your turn ends, %s. Play it to step around it", does)
}

// readSprings reads what a good one does if you set it, on top of what it does if you
// play it on someone.
func (in *interpreter) readSprings(d *definition, c *CardKind) {
	c.springs = in.readBlow(d, "springs")
	if !c.Targeted {
		d.fail("springs is for a card you can aim")
		return
	}
	c.Play = orSet(c.Play)
	c.Text += fmt.Sprintf(". Or set it in an empty rank: %s to whoever you move there", c.springs.describe())
}

// readPlaced reads a card that only goes in the line. It reaches anywhere, because it's
// the place you're aiming at.
func (in *interpreter) readPlaced(d *definition, c *CardKind) {
	c.Targeted, c.Reach = true, true
	if d.has("strikes") {
		c.strikes, c.Play = in.readBlow(d, "strikes"), (*Fight).callDown
		c.Text = fmt.Sprintf("strikes any rank next turn: %s to whoever's there", c.strikes.describe())
		return
	}
	c.stands, c.Play = in.readBlow(d, "stands"), (*Fight).set
	c.Text = fmt.Sprintf("stands in an empty rank: %s to the ranks either side, each turn. An enemy in its rank knocks it down", c.stands.describe())
}

// readBlow reads what something in the line does to an enemy.
func (in *interpreter) readBlow(d *definition, field string) *blow {
	b := &blow{}
	for _, t := range d.tables(field, field) {
		b.damage = t.number("damage", 1)
		b.aura, _ = in.auraNamed(t, "aura", false)
		t.finish()
	}
	if b.describe() == "" {
		d.fail("%s needs damage or an aura", field)
	}
	return b
}

// checkGroundCards makes sure an aura's cards for one fight are from the ground, and
// writes what the aura does, now that they've all been read.
func (in *interpreter) checkGroundCards(a Aura) error {
	i := slices.IndexFunc(a.cards, func(id CardID) bool { return !in.cards[id].Ground })
	if i >= 0 {
		return fmt.Errorf("there's no card from the ground called %q", a.cards[i])
	}
	a.Text = "In your deck for this fight: " + cardNames(a.cards, in.cards)
	in.auras[a.ID] = a
	return nil
}
