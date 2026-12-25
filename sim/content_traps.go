package sim

import (
	"fmt"
	"slices"
)

// These are what a card can do apart from when you use it.
const (
	onCaught = "on_caught" // you're still holding it as your turn ends
	onSpring = "on_spring" // you've moved someone onto it
)

// readGroundCard reads a card that comes from the ground you're fighting on.
func (in *interpreter) readGroundCard(d *definition, c *CardKind) {
	c.Ground = true
	if d.has(onCaught) {
		in.readCatches(d, c)
		return
	}
	in.readUse(d, c)
	readReach(d, c)
	if d.has(onSpring) {
		in.readSprings(d, c)
	}
}

// readCatches reads a bad one. Playing it does nothing, apart from getting past it.
func (in *interpreter) readCatches(d *definition, c *CardKind) {
	c.catches = in.onCard(d, in.readDeeds(d, onCaught))
	does := tell(d, c.catches, func(do deed) (string, bool) {
		if do.caught == nil {
			return "", false
		}
		return do.caught(&in.content), true
	})
	c.Play = func(*Fight, Rank) {}
	c.Signs = in.signing().when(means(SignHoldingOn), c.catches)
	c.Text = fmt.Sprintf("If you're holding it when your turn ends, %s. Play it to step around it", does)
}

// readSprings reads what a good one does if you set it, on top of what it does if you
// play it on someone.
func (in *interpreter) readSprings(d *definition, c *CardKind) {
	c.springs = in.readBlow(d, onSpring)
	if !c.Targeted {
		d.fail("%s is for a card you can aim", onSpring)
		return
	}
	c.Play = orSet(c.Play)
	c.Signs = append(c.Signs, in.signing().when(means(SignSpringing), c.springs.deeds)...)
	c.Text += fmt.Sprintf(". Or set it in an empty rank: %s to whoever you move there", c.springs.text)
}

// readPlaced reads a card that only goes in the line. It reaches anywhere, because it's
// the place you're aiming at.
func (in *interpreter) readPlaced(d *definition, c *CardKind) {
	c.Targeted = true
	if d.has(string(onStrike)) {
		c.strikes, c.Play = in.readBlow(d, string(onStrike)), (*Fight).callDown
		c.Signs = in.signing().when(means(SignLater), c.strikes.deeds)
		c.Text = fmt.Sprintf("strikes any rank next turn: %s to whoever's there", c.strikes.text)
		return
	}
	c.stands, c.Play = in.readBlow(d, string(onTurn)), (*Fight).set
	c.Signs = in.signing().when(means(SignEachTurn), c.stands.deeds)
	c.Text = fmt.Sprintf("stands in an empty rank: %s to the ranks either side, each turn. An enemy in its rank knocks it down", c.stands.text)
}

// readBlow reads what something in the line does to an enemy.
func (in *interpreter) readBlow(d *definition, field string) *blow {
	u := use{deeds: in.onCard(d, in.readDeeds(d, field))}
	if u.any(func(do deed) bool { return do.to != toThem || do.evades != nil && do.evades(&in.content) }) {
		d.fail("%s is only for what happens to an enemy, such as damage", field)
	}
	return &blow{u, u.describe(d, &in.content, CardKind{})}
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
