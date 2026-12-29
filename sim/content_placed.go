package sim

import "fmt"

// readPlaced reads a card that only goes in the line. You aim it at a
// place, and not at anyone.
func (in *interpreter) readPlaced(d *definition, c *CardKind) {
	c.Targeted = true
	if d.has(string(onStrike)) {
		c.strikes, c.Play = in.readBlow(d, string(onStrike)), (*Fight).callDown
		c.Signs = in.signing().when(means(SignLater), c.strikes.deeds)
		c.Acts = in.signing().acts(SignLater, c.strikes.deeds)
		c.Text = "choose a rank"
		if c.strikes.text != "" {
			c.Text += fmt.Sprintf(". Next turn: %s to the enemy there", c.strikes.text)
		}
		return
	}
	c.stands, c.Play = in.readBlow(d, string(onTurn)), (*Fight).set
	c.Signs = in.signing().when(means(SignEachTurn), c.stands.deeds)
	c.Acts = in.signing().acts(SignEachTurn, c.stands.deeds)
	c.Text = "place in an empty rank"
	if c.stands.text != "" {
		c.Text += fmt.Sprintf(". Each turn: %s to each side", c.stands.text)
	}
	c.Text += ". Lost if an enemy steps there"
}

// readBlow reads what something in the line does to an enemy.
func (in *interpreter) readBlow(d *definition, field string) *blow {
	u := use{deeds: in.onCard(d, in.readDeeds(d, field))}
	if u.any(func(do Deed) bool { return do.to() != toThem || do.kind().passes || do.timed(&in.content) }) {
		d.fail("%s is only for what happens to an enemy, such as damage", field)
	}
	return &blow{u, u.describe(d, &in.content, CardKind{})}
}
