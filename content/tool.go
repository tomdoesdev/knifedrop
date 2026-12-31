package content

import "io/fs"

// BeltSize counts physical slots. A definition can be used in more than one.
const BeltSize = 6

// A tool names a stack operation. Its art, wording and number of uses
// belong to the item, so a second item can reuse the same operation.
type Tool struct {
	Name, Art, Text, Action string
	Charges                 int
}

// Accepts applies to a stack with at least two cards. A previous look
// saves the player from paying to reveal the very same card again.
func (d Tool) Accepts(known bool) bool {
	switch d.Action {
	case "peek":
		return !known
	case "swap":
		return true
	}
	return false
}

// Check even unequipped definitions so an author sees errors at load time.
func (p *Pack) tools(v *checks) {
	v.want(len(p.Belt) <= BeltSize, "belt", "at most six exploration items")
	refs(v, "belt", p.Tools, p.Belt...)
	for id, d := range p.Tools {
		where := "tools." + id
		v.want(id != "" && d.Name != "" && d.Text != "", where, "need a name and description")
		v.want(fs.ValidPath(d.Art) && d.Art != ".", where, "need an icon under stacks/gear")
		v.want(d.Charges > 0, where, "need positive tool charges")
		v.want(d.Accepts(false), where, "unknown stack action "+d.Action)
	}
}
