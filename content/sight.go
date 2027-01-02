package content

import "knifedrop/internal/luafile"

// Sight is what a script can look at. That's what the player can see, and
// every aura, even a hidden one. It holds copies, so nothing can change. It
// has no room for a secret: only the size of the draw pile, and never a card
// in it.
type Sight struct {
	Stacks, Turn        int
	Draw, Discard, Gone int
	Coins, Threat       int
	Self, Player        Person
	Target              Person
	Enemies             []Person
	Card                string   // the one that was played
	Hand, Deck          []string // the keys of cards, as they are after an upgrade
	Items               []string // gear that works
	Dice, Paid          []Shown  // not spent yet, and the ones that this moment is about
	Unseen              bool     // one of those hasn't landed yet, so nobody knows what it shows
	Peek                func()   // hears that a script looks at cards or dice
}

// A Person is you or an enemy. The key and everything below it are only for
// an enemy.
type Person struct {
	Health, Full, Block, Lasting int
	Auras                        Auras
	Key, Move                    string
	Rank, Due, Break             int
	Damage, Hits                 int    // of its first attack
	Peek                         func() // hears that a script looks at a move that nobody has seen
}

// Auras are one character's, with the stacks and turns left of each.
type Auras map[string]Held
type Held struct{ Stacks, Turns int }

// Each name is worked out when a script first asks for it. That's how Peek
// knows what a script looked at, and it saves making what nobody reads.
func (s Sight) lua(p *Pack) luafile.Lazy {
	secret := func(v func() any) func() any { return watched(s.Peek, v) }
	paid := func() any { return each(s.Paid, Shown.lua) }
	if s.Unseen {
		paid = secret(paid)
	}
	return luafile.Lazy{
		"stacks": plain(s.Stacks), "turn": plain(s.Turn), "coins": plain(s.Coins), "threat": plain(s.Threat),
		"self":    func() any { return s.Self.lua(p) },
		"player":  func() any { return s.Player.lua(p) },
		"target":  func() any { return s.Target.lua(p) },
		"enemies": func() any { return each(s.Enemies, func(e Person) any { return e.lua(p) }) },
		"card":    func() any { return p.cardSight(s.Card) },
		"deck":    func() any { return each(s.Deck, p.cardSight) },
		"items":   func() any { return each(s.Items, p.itemSight) },
		"hand":    secret(func() any { return each(s.Hand, p.cardSight) }),
		"dice":    secret(func() any { return each(s.Dice, Shown.lua) }),
		"paid":    paid,
		"draw":    secret(plain(s.Draw)),
		"discard": secret(plain(s.Discard)),
		"gone":    plain(s.Gone),
	}
}

func plain(v any) func() any { return func() any { return v } }

func watched(peek func(), v func() any) func() any {
	return func() any {
		if peek != nil {
			peek()
		}
		return v()
	}
}

func each[T any](list []T, show func(T) any) any {
	out := make([]any, len(list))
	for i, x := range list {
		out[i] = show(x)
	}
	return out
}

func (d Shown) lua() any { return map[string]any{"value": d.Value, "mark": d.Mark} }

func (p *Pack) cardSight(key string) any {
	c, ok := p.Cards[key]
	if !ok {
		return nil
	}
	return map[string]any{"card": key, "cost": c.Cost, "damage": c.Damage, "hits": c.Strikes(), "block": c.Block}
}

func (p *Pack) itemSight(key string) any {
	return map[string]any{"item": key, "kind": p.Gear[key].Kind}
}

func (c Person) lua(p *Pack) any {
	out := c.Auras.lua(p)
	out["health"], out["maxhealth"], out["block"], out["lasting"] = plain(c.Health), plain(c.Full), plain(c.Block), plain(c.Lasting)
	if c.Key == "" {
		return out
	}
	out["enemy"], out["rank"] = plain(c.Key), plain(c.Rank)
	for name, v := range map[string]any{"move": c.Move, "turns": c.Due, "damage": c.Damage, "hits": c.Hits, "threshold": c.Break} {
		out[name] = watched(c.Peek, plain(v))
	}
	return out
}

// A script reads see.target.auras.marked, which is nil when there isn't one,
// and see.target.tags.poison, which counts the stacks of every aura with it.
func (a Auras) lua(p *Pack) luafile.Lazy {
	held, tags := map[string]any{}, map[string]any{}
	for key, h := range a {
		held[key] = map[string]any{"stacks": h.Stacks, "turns": h.Turns}
		for _, tag := range p.Auras[key].Tags {
			n, _ := tags[tag].(int)
			tags[tag] = n + h.Stacks
		}
	}
	return luafile.Lazy{"auras": plain(held), "tags": plain(tags)}
}
