package fight

import (
	"slices"

	core "knifedrop/content"
)

// Enumerate each physical set once in tray order. Which die goes in which
// socket is a separate question, and the cost answers it.
func (o *options) payments(id ID, def core.Card, b *battle, p *core.Pack) {
	cost, _ := core.ParseCost(def.Cost)
	choose(b.Rolled, len(cost.Sockets), nil, func(paid []result) {
		if !cost.Pays(shown(paid, p)) {
			return
		}
		c := Command{Action: "play", Source: id}
		for i, d := range paid {
			c.SetPayment(i, d.ID)
		}
		if cost.Charge > 0 && b.Charged(id, p)+paid[0].Value(p) < cost.Charge {
			c.Action = "charge"
			o.add(c)
			return
		}
		o.modifiers(c, def, b)
	})
}

func choose(all []result, n int, paid []result, offer func([]result)) {
	if n == 0 {
		offer(paid)
		return
	}
	for i := 0; i <= len(all)-n; i++ {
		choose(all[i+1:], n-1, append(paid, all[i]), offer)
	}
}

func shown(paid []result, p *core.Pack) (all [3]core.Shown) {
	for i, d := range paid {
		all[i] = core.Shown{Value: d.Value(p), Mark: d.Mark()}
	}
	return all
}

// A card that covers a die needs an unspent roll that isn't part of the
// payment. A matching value alone never chooses which one.
func (o *options) modifiers(c Command, def core.Card, b *battle) {
	if def.Cover == "" {
		o.targets(c, def, b.Foes)
		return
	}
	for _, r := range b.Rolled {
		if !c.Pays(r.ID) {
			c.Modify = r.ID
			o.targets(c, def, b.Foes)
		}
	}
}

func (t *Resolver) take(id ID) result {
	b := t.Combat
	i := slices.IndexFunc(b.Rolled, func(d result) bool { return d.ID == id })
	d := b.Rolled[i]
	b.Rolled = slices.Delete(b.Rolled, i, i+1)
	d.Held = false
	return d
}

type Charge struct{ Source, Roll ID }

func (c Charge) Apply(t *Resolver) error {
	b := t.Combat
	if b.Charges == nil {
		b.Charges = map[ID][]result{}
	}
	b.Charges[c.Source] = append(b.Charges[c.Source], t.take(c.Roll))
	t.Emit(Event{Kind: "charge", Source: c.Source, Target: c.Roll, Amount: b.Charged(c.Source, t.Pack)})
	return nil
}

// Cover hides the mark on a roll with another one, until the die is spent or
// rolled again. What's on the die itself stays as it is.
func (t *Resolver) cover(source, roll ID, mark string, parent int) {
	if roll == 0 {
		return
	}
	t.inTray(roll).Cover = mark
	t.Emit(Event{Kind: "cover", Source: source, Target: roll, Parent: parent})
}
