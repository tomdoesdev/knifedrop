package content

// Ability targets a single roll. Its socket restricts the target without
// consuming that die. Charges are spent only on a legal transformation.
type Ability struct {
	Name, Text, Hint, Action, Class string
	Cost, Refresh                   string
	Charges                         int
	socket                          Socket
}

// AbilityFor is the single binding between class definitions and die actions.
func (p *Pack) AbilityFor(class string) Ability {
	return p.Abilities[p.Classes[class].Ability]
}

// NextFace operates on the physical face, even when two faces have the
// same value. Both previews and resolution use this exact transformation.
func (a Ability) NextFace(face int) int {
	switch a.Action {
	case "flip":
		return 7 - face
	case "rotate":
		return face%6 + 1
	}
	return 0
}

// Accepts tests the validated selector against the actual roll.
func (a Ability) Accepts(value int, mark string) bool { return a.socket.Fits(value, mark) }

// Only single, uncharged sockets can select one die. Use the same parser
// and mark lookup as cards so an authored restriction has one meaning.
func (a *Ability) validate(v *checks, id string, p *Pack) {
	v.want(a.Name != "" && a.Text != "", id, "missing die ability name or text")
	v.want(a.NextFace(1) != 0, id, "unsupported die ability")
	v.want(a.Charges > 0, id, "need positive ability charges")
	v.want(a.Refresh == "turn" || a.Refresh == "fight", id, "ability refresh must be turn or fight")
	cost, ok := ParseCost(a.Cost)
	v.want(ok && cost.Charge == 0 && len(cost.Sockets) == 1, id, "ability needs one die socket")
	for _, slot := range cost.Sockets {
		a.socket = slot
		if slot.Mark != "" {
			refs(v, id, p.Marks, slot.Mark)
		}
	}
}
