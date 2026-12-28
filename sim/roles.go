package sim

// CombatRole describes how an action or aura counts for rules. It is
// independent of who it targets, whether it moves anyone and who benefits.
type CombatRole string

const (
	Neutral   CombatRole = "neutral"
	Offensive CombatRole = "offensive"
	Defensive CombatRole = "defensive"
	Both      CombatRole = "both"
)

// An omitted role keeps automatic classification for existing content.
func readRole(d *definition) CombatRole {
	r := CombatRole(d.text("role"))
	switch r {
	case "", Neutral, Offensive, Defensive, Both:
		return r
	}
	d.fail("role must be neutral, offensive, defensive or both")
	return ""
}

func (r CombatRole) includes(want CombatRole) bool { return r == Both || r == want }

// A card can have one frame but qualify for both sets of rules. Keep
// ordinary frame filters unchanged when the author hasn't chosen a role.
func (c CardKind) CountsAs(shape Shape) bool {
	switch shape {
	case Attack:
		return c.Role.includes(Offensive) || c.Shape() == Attack
	case Defend:
		return c.Role.includes(Defensive) || c.Shape() == Defend
	}
	return c.Shape() == shape
}

// Using an item or ability exposes its role on its own event. It never creates
// an extra card play or spends the player's next-attack bonuses.
func (c CardKind) actionRole() CombatRole {
	if c.Role != "" {
		return c.Role
	}
	switch {
	case c.attack():
		return Offensive
	case c.CountsAs(Defend):
		return Defensive
	}
	return Neutral
}
