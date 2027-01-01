package content

import "slices"

func (p *Pack) rules(v *checks, id string, ph Phase, h Chapter) {
	v.want(min(ph.Variety, ph.Swaps, ph.Spacing) >= 0 && max(ph.Variety, ph.Swaps, ph.Spacing) <= 100, id, "invalid preference weight")
	for kind, limit := range ph.Limits {
		count := len(ph.Opening) - len(slices.DeleteFunc(slices.Clone(ph.Opening), func(k string) bool { return k == kind }))
		v.want(count <= limit, id, "impossible opening limit for "+kind)
		room := KindOf(kind)
		v.want(room.Opens != "" && !room.Exit, id, "invalid opening limit "+kind)
	}
	if len(h.Danger) == 0 {
		p.noBargain(v, id, ph)
	}
}
func (p *Pack) noBargain(v *checks, id string, ph Phase) {
	for _, k := range ph.Cards {
		for _, room := range append(slices.Clone(p.Rooms[k].Outcomes), k) {
			v.want(p.Rooms[room].Kind != "bargain", id, "a bargain needs a threat consequence")
		}
	}
}
