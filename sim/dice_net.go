package sim

import "slices"

// DieNet is everything there is to know about a die, as if you'd opened it out flat.
type DieNet struct {
	Kind  DieKindID         `json:"kind"`
	Name  string            `json:"name"`            // of the kind
	Up    int               `json:"up,omitempty"`    // the side that's up, or 0 if you haven't rolled it
	Own   int               `json:"own,omitempty"`   // which of yours it is, or 0 if it's only for now
	Marks []DieMark         `json:"marks,omitempty"` // on the whole die
	Sides [dieSides]DieSide `json:"sides"`
	Room  int               `json:"room,omitempty"` // for more enchantments, during a run
}

// DieSide is one side of it.
type DieSide struct {
	Shows int       `json:"shows"`
	Marks []DieMark `json:"marks,omitempty"`
}

// DieMark is an enchantment on it.
type DieMark struct {
	ID     EnchantmentID `json:"id"`
	Name   string        `json:"name"`
	Text   string        `json:"text"`
	Symbol string        `json:"symbol,omitempty"`
	Bad    bool          `json:"bad,omitempty"`
	Turns  int           `json:"turns,omitempty"` // how many are left, with this one, or 0 if it doesn't end this fight
}

// Working is what's on the whole die, and then what's on the side that's up.
func (n DieNet) Working() []DieMark {
	if n.Up == 0 {
		return n.Marks
	}
	return slices.Concat(n.Marks, n.Sides[n.Up-1].Marks)
}

// EveryMark is each different enchantment on some dice.
func EveryMark(dice ...DieNet) []DieMark {
	var all []DieMark
	for _, n := range dice {
		for _, m := range n.marks() {
			if !slices.ContainsFunc(all, func(o DieMark) bool { return o.ID == m.ID && o.Turns == m.Turns }) {
				all = append(all, m)
			}
		}
	}
	return all
}

func (n DieNet) marks() []DieMark {
	all := n.Marks
	for _, s := range n.Sides {
		all = slices.Concat(all, s.Marks)
	}
	return all
}

// Net opens out a die that you've rolled.
func (f *Fight) Net(d Die) DieNet {
	net := d.net(f.Catalog)
	net.Up = d.up
	f.countDown(&net, d.Num, f.Round)
	return net
}

// Net opens out one of your dice between fights.
func (o OwnDie) Net(cat *Catalog) DieNet {
	net := o.die(cat).net(cat)
	net.Room = o.Room(cat)
	return net
}

func (f *Fight) netOf(d upcomingDie, round int) DieNet {
	net := d.Net(f.Catalog)
	net.Own = d.own
	f.countDown(&net, 0, round)
	return net
}

// ComingDice is what you'd roll next turn. It doesn't count any you've kept, because you won't roll those.
func (f *Fight) ComingDice() []DieNet {
	if !f.RollsDice() {
		return nil
	}
	dice := f.upcoming(f.yoursIn(f.Round+1), diceBetween(f.comingDice()+f.later), f.Kept)
	return project(dice, func(d upcomingDie) DieNet { return f.netOf(d, f.Round+1) })
}

func (d Die) net(cat *Catalog) DieNet {
	net := DieNet{Kind: d.Kind, Name: d.Kind.kind(cat).Name, Own: d.own}
	for i := range net.Sides {
		net.Sides[i].Shows = d.number(i + 1)
	}
	for _, e := range d.On {
		k := e.ID.kind(cat)
		if k.spreads() {
			continue // you can see what it put on each side
		}
		on := net.on(e.Side)
		*on = append(*on, k.Mark(cat))
	}
	return net
}

// Mark is how it looks on any die.
func (e Enchantment) Mark(cat *Catalog) DieMark {
	return DieMark{ID: e.ID, Name: e.Name, Text: e.Words(cat), Symbol: e.Symbol, Bad: e.Bad}
}

// EveryDie is each kind of die, with nothing added. It leaves out the ones that are only for testing.
func (cat *Catalog) EveryDie() []DieNet {
	return collect(every(cat.dieKinds), func(id DieKindID) (DieNet, bool) {
		return OwnDie{Kind: id}.Net(cat), !cat.dieKinds[id].debug
	})
}

func (n *DieNet) on(side int) *[]DieMark {
	if side == 0 {
		return &n.Marks
	}
	return &n.Sides[side-1].Marks
}

// countDown says how long each has left. The ones that end were added last, so it starts from the end.
func (f *Fight) countDown(net *DieNet, num, round int) {
	for _, p := range slices.Backward(f.passing) {
		if !p.on(net.Own, num) || p.until == 0 || p.over(round) {
			continue
		}
		if m := uncounted(*net.on(p.Side), p.ID); m != nil {
			m.Turns = p.until - round + 1
		}
	}
}

// on is whether it's on one of your own dice, or on the die with that number if it isn't one.
func (p fleetingEnchantment) on(own, num int) bool {
	return p.own == own && (own > 0 || p.num == num)
}

// uncounted is the last mark like this that doesn't say how long it has.
func uncounted(marks []DieMark, id EnchantmentID) *DieMark {
	for i := range slices.Backward(marks) {
		if marks[i].ID == id && marks[i].Turns == 0 {
			return &marks[i]
		}
	}
	return nil
}
