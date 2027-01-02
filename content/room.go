package content

import (
	"fmt"
	"slices"
	"strings"
)

// A RoomKind is what one kind of room does. The loader, the deal, the run and
// saved games all ask this list, so a new kind starts with a row here.
type RoomKind struct {
	Name, Label string
	Opens       string // the decision it leads to, which for a fight is after you win
	Fights      bool
	Sells       bool   // you pay for what's inside
	Exit        bool   // it ends the phase, so you can't pass it and it starts hidden
	Hides       bool   // a mystery can turn into it
	Uses        string // the fields it needs. A price of 0 is free
}

var roomKinds = []RoomKind{
	{Name: "fight", Label: "Fight a team for its reward", Opens: "reward", Fights: true, Hides: true, Uses: "text encounter"},
	{Name: "chest", Label: "Take a reward", Opens: "reward", Hides: true, Uses: "name text reward"},
	{Name: "event", Label: "Take a reward", Opens: "reward", Hides: true, Uses: "name text reward"},
	{Name: "shop", Label: "Buy a reward with coins", Opens: "visit", Sells: true, Hides: true, Uses: "name text reward price"},
	{Name: "bargain", Label: "Take a reward and raise the threat", Opens: "visit", Sells: true, Hides: true, Uses: "name text reward maxcost"},
	{Name: "smith", Label: "Combine equipment", Opens: "visit", Hides: true, Uses: "name text"},
	{Name: "camp", Label: "Rest, or forget a card", Opens: "camp", Uses: "name text"},
	{Name: "mystery", Label: "Becomes one of its outcomes when the stacks are dealt", Uses: "outcomes"},
	{Name: "portal", Label: "Go to the next phase", Exit: true, Uses: "name text"},
	{Name: "boss", Label: "Fight a team to win the run", Opens: "victory", Fights: true, Exit: true, Uses: "text encounter"},
}

func RoomKinds() []RoomKind { return slices.Clone(roomKinds) }

// KindOf gives an empty row for a kind that doesn't exist.
func KindOf(name string) RoomKind {
	for _, k := range roomKinds {
		if k.Name == name {
			return k
		}
	}
	return RoomKind{}
}

func (p *Pack) room(v *checks, id string, r Room) {
	kind := KindOf(r.Kind)
	if kind.Name == "" {
		v.want(false, id, "unknown room kind "+r.Kind)
		return
	}
	r.fields(v, id, strings.Fields(kind.Uses))
	p.leads(v, id, r)
	v.want(r.Price >= 0 && r.MaxCost >= 0, id, "negative price or cost")
	if kind.Sells {
		p.stock(v, id, r)
	}
}

// A field that a kind never reads would promise something that never happens.
func (r Room) fields(v *checks, id string, uses []string) {
	for _, f := range []struct {
		name string
		set  bool
	}{
		{"name", r.Name != ""}, {"text", r.Text != ""}, {"encounter", r.Encounter != ""}, {"reward", r.Reward != ""},
		{"price", r.Price != 0}, {"maxcost", r.MaxCost != 0}, {"outcomes", len(r.Outcomes) > 0},
	} {
		used := slices.Contains(uses, f.name)
		v.want(used || !f.set, id, fmt.Sprintf("%s doesn’t use %s", r.Kind, f.name))
		v.want(!used || f.set || f.name == "price", id, fmt.Sprintf("%s needs %s", r.Kind, f.name))
	}
}

func (p *Pack) leads(v *checks, id string, r Room) {
	maybe(v, id, p.Encounters, r.Encounter)
	maybe(v, id, p.Rewards, r.Reward)
	v.want(!KindOf(r.Kind).Exit || p.Encounters[r.Encounter].Reward == "", id, "nobody gets the reward of a "+r.Kind)
	refs(v, id, p.Rooms, r.Outcomes...)
	for _, key := range r.Outcomes {
		v.want(KindOf(p.Rooms[key].Kind).Hides, id, "a mystery can’t turn into "+key)
	}
}
