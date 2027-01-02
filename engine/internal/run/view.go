package run

import (
	"slices"
	"strings"

	core "knifedrop/content"
	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/words"
	"knifedrop/engine/player"
)

func (r *Run) View() View { return r.live.view(r.content.p, r.start) }
func (s *state) view(p *core.Pack, start Start) View {
	h := p.Classes[start.Class]
	ch := p.Chapters[start.Chapter]
	v := View{
		Number: s.Number, Decision: s.Decision, LastEnemy: s.LastEnemy,
		Name: h.Name, Title: h.Title, Art: h.Art, HP: s.Hero.HP, MaxHP: s.Hero.MaxHP, Coins: s.Hero.Coins,
		Chapter: ch.Name, Hall: ch.Hall, Phase: s.Board.Phase + 1, Phases: len(ch.Phases),
		Wins: s.Wins, Upgrades: s.Hero.Upgrades,
	}
	for i, pile := range s.Board.Stacks {
		if len(pile) > 0 {
			v.Stacks[i] = s.roomView(p, pile, start)
		}
	}
	v.Deck, v.Dice = s.cards(s.Hero.Deck, p), s.dice(s.Hero.Dice, p)
	journey(&v, s, p, start)
	v.Offers = s.offered(p, start.Class)
	v.Threat, v.MaxThreat = s.Board.Threat, len(ch.Danger)
	if v.Threat < v.MaxThreat {
		v.NextDanger = consequence(p, ch.Danger[v.Threat])
	}
	if s.Combat != nil {
		v.Combat = s.combatView(p, start)
		if s.Combat.Pending != nil {
			v.Offers = s.cards(s.Combat.Pending.Cards, p)
		}
	}
	return v
}

// A card on offer has no copy until the player takes it, so a negative
// ID tells lookalikes apart. It is the place in the list, as in "claim".
func (s *state) offered(p *core.Pack, class string) []Card {
	if s.Decision != Reward && s.Decision != Visit {
		return nil
	}
	var out []Card
	for i, key := range s.offers(p, class) {
		out = append(out, s.cardView(copyID{ID: ID(-i - 1), Key: key}, p))
	}
	return out
}

func (s *state) visibleRoom(p *core.Pack, pile []copyID, class string) Room {
	r := p.Rooms[pile[0].Key]
	room := Room{ID: pile[0].ID, Kind: r.Kind, Name: r.Name, Count: len(pile)}
	if e, ok := p.Encounters[r.Encounter]; ok {
		room.Name = e.Name
		for _, key := range e.Team {
			room.Team = append(room.Team, p.Enemies[key].Art)
		}
	}
	room.Text = r.Text
	all := s.prize(p, pile[0])
	benefit(&room, p, all)
	if !s.taken(pile[0]) {
		room.Price, room.MaxCost = r.Price, r.MaxCost
	}
	var names []string
	for _, key := range all.Cards[class] {
		names = append(names, p.Cards[key].Name)
	}
	room.Benefit = strings.TrimSpace(strings.Join(names, " or ") + " " + strings.TrimSpace(room.Benefit))
	return room
}

// Resolve the same physical card in every panel. A paid charge follows
// its copy through redraw and discard, even while it is out of the hand.
func (s *state) cards(list []copyID, p *core.Pack) []Card {
	out := make([]Card, len(list))
	for i, x := range list {
		out[i] = s.cardView(x, p)
	}
	return out
}

// Branch previews show the authored alternatives. Charge applies only
// to the actual copy in this encounter, never to a hypothetical branch.
func (s *state) cardView(x copyID, p *core.Pack) Card {
	c := s.Hero.Card(x, p)
	card := face(x.ID, c, p, s.progress(p, x.ID, c.Effects)...)
	if s.Combat != nil {
		card.Charged = s.Combat.Charged(x.ID, p)
	}
	if s.Hero.Branches[x.ID] == 0 {
		for i := range c.Branches {
			card.Upgrades = append(card.Upgrades, face(x.ID, p.With(c, i+1), p))
		}
	}
	return card
}

func face(id ID, c core.Card, p *core.Pack, now ...words.Now) Card {
	return Card{
		Explains: words.Explain(p, c.Effects),
		Effects:  words.Effects(p, c.Effects, now...), EffectSigns: words.Signs(p, c.Effects), Delay: c.Delay, Interrupt: c.Interrupt, Dispel: c.Dispel,
		Cover: p.Marks[c.Cover].Name, Ranks: slices.Clone(c.Ranks), BonusRanks: slices.Clone(c.BonusRanks), RankBonus: c.RankBonus,
		ID: id, Name: c.Name, Art: c.Art, Cost: c.Cost, Mark: p.Marks[c.Mark].Name, MarkID: c.Mark,
		Damage: c.Damage, Hits: c.Strikes(), Everyone: c.Sweeps(), Block: c.Block, Bonus: c.Bonus, ExtraDice: c.ExtraDice,
		ThenBlock: c.ThenBlock, Reveals: reveals(c, p), Stays: c.Stays, Starts: c.Starts, Once: c.Once,
	}
}

func reveals(c core.Card, p *core.Pack) int {
	if len(c.Reveal) == 0 {
		return 0
	}
	return p.Rules.Reveal
}

// A borrow shows permanent markings even on spent dice. Both that view
// and the actual roll ask the simulation which mark shows.
func rollView(r combat.Result, p *core.Pack) Roll {
	die := p.Dice[r.Die.Key]
	mark := r.Mark()
	return Roll{
		ID: r.ID, Die: r.Die.ID, Face: r.Face, Value: r.Value(p), Faces: [6]int(die.Faces),
		MarkID: mark, Mark: p.Marks[mark].Name, EnchantID: r.Enchant(), Enchant: p.Enchants[r.Enchant()].Name,
		Binding: p.Bindings[r.Die.Binding].Name, Held: r.Held, Growth: r.Growth,
	}
}

func (s *state) dice(pool []die, p *core.Pack) []player.Die {
	dice := make([]player.Die, len(pool))
	for i, d := range pool {
		now := s.progress(p, d.ID, p.Bindings[d.Binding].Effects)
		dice[i] = player.Die{ID: d.ID, Name: p.Dice[d.Key].Name, Binding: p.Bindings[d.Binding].Name, Explains: words.ExplainDie(p, d, now...)}
		if s.Combat != nil {
			dice[i].Resting, dice[i].Spent = d.ID == s.Combat.Resting, s.Combat.Spent(d)
		}
		for j := range dice[i].Faces {
			dice[i].Faces[j] = rollView(combat.Result{Die: d, Face: j + 1}, p)
		}
	}
	return dice
}

func (s *state) combatView(p *core.Pack, start Start) *Combat {
	b, ability := s.Combat, p.AbilityFor(start.Class)
	c := &Combat{
		Turn: b.Turn, Block: b.Block, Lasting: b.Lasting, Hand: s.cards(b.Hand, p),
		Rolls: make([]Roll, len(b.Rolled)), Draw: len(b.Draw), Discard: len(b.Discard),
	}
	c.Auras = s.conditions(p, b.Auras, false)
	c.Ability = player.Ability{
		Name: ability.Name, Text: ability.Text, Hint: ability.Hint,
		Action: ability.Action, Cost: ability.Cost, Refresh: ability.Refresh,
		Charges: ability.Charges, Remaining: ability.Charges - b.AbilityUses,
	}
	for i, r := range b.Rolled {
		c.Rolls[i] = rollView(r, p)
		c.Rolls[i].AbilityValue = b.AbilityValue(r, p, ability)
		c.Rolls[i].CanHold = r.Held || b.Holdable(r, p)
		c.Rolls[i].BindingCounts = slices.ContainsFunc(p.Bindings[r.Die.Binding].Effects, core.Effect.Counts)
	}
	c.NextDice, c.ToRoll, c.Gone = len(b.Returning()), len(b.Rolling()), len(b.Gone)
	c.Pool, c.LoanOpen = s.dice(b.Pool, p), len(b.Loanable(s.Hero.Dice)) > 0
	c.Foes = s.foes(p, start)
	return c
}

// A hidden aura never leaves the run. Players see what it changes instead.
func (s *state) conditions(p *core.Pack, auras []combat.Aura, enemy bool) []Condition {
	var out []Condition
	for _, a := range auras {
		if def := p.Auras[a.Key]; !def.Hidden {
			out = append(out, Condition{ID: a.ID, Name: def.Name, Turns: a.Turns, Stacks: a.Stacks, Harmful: def.Harmful, Effects: words.Aura(p, def, a.Stacks, enemy, s.progress(p, a.ID, def.Effects)...)})
		}
	}
	return out
}

// The numbers on a move already count what would change them, so they're what
// the player has to block.
func (s *state) foes(p *core.Pack, start Start) []Enemy {
	rules := s.rules(p, start)
	warnings := rules.Warnings()
	b := s.Combat
	var out []Enemy
	for _, e := range b.Foes {
		d, m := p.Enemies[e.Key], e.Intent(p)
		enemy := Enemy{
			ID: e.ID, Name: d.Name, Art: d.Art, HP: e.HP, MaxHP: d.HP, Block: e.Block, Lasting: e.Lasting,
			Guarding: e.Guard.Target, ProtectedRank: b.Rank(e.Guard.Target), Protection: e.Guard.Percent, GuardTurns: e.Guard.Turns, Removable: e.Guard.Removable,
			MoveTargets: rules.MoveTargets(e.ID, m),
			Intent:      m.Name, Due: e.Due, Break: max(0, m.Threshold-e.Taken), Preventable: m.Preventable, Steady: m.Steady, Releases: m.Releases,
			Attack: m.Attacks(), Stopped: warnings[e.ID].Stopped, Parts: words.MoveParts(p, m, warnings[e.ID].Hits), Explains: words.ExplainMove(p, m),
			Effects: words.Foe(p, d, s.progress(p, e.ID, d.Effects)...), Plans: words.Plans(p, d, e.Plan, e.Stays), Auras: s.conditions(p, e.Auras, true),
		}
		for i, x := range enemy.Parts {
			enemy.Parts[i].Vain = words.Vain(x, b.Rank(e.ID), b.Stands(x.Rank))
			for _, n := range x.Hits {
				enemy.Damage += n
			}
		}
		out = append(out, enemy)
	}
	return out
}

// Keep empty and spent slots in place. Only public labels and counts leave the run.
func (s *state) tools(p *core.Pack) []player.Tool {
	if s.Decision != Table {
		return nil
	}
	out := make([]player.Tool, len(s.Board.Belt))
	for i, tool := range s.Board.Belt {
		if tool.ID != 0 {
			d := p.Tools[tool.Key]
			out[i] = player.Tool{ID: tool.ID, Name: d.Name, Text: d.Text, Art: d.Art, Remaining: tool.Remaining, Charges: d.Charges}
		}
	}
	return out
}

func journey(v *View, s *state, p *core.Pack, start Start) {
	v.Heal = s.recovery()
	v.Belt = s.tools(p)
	if s.Decision != Table {
		v.Active = v.Stacks[s.Board.Active]
	}
	if v.Active.Kind == "smith" {
		v.Merges = merges(s, p, start.Class)
	}
	v.Gear, v.Containers, v.Inventory = s.gear(p), containers(p, start.Class), p.Classes[start.Class].Inventory
	for i, pile := range s.Board.Stacks {
		if len(pile) > 1 && s.Board.Seen[i] == pile[1].ID {
			v.Below[i] = s.roomView(p, pile[1:], start)
		}
	}
}

func (s *state) gear(p *core.Pack) []Item {
	var out []Item
	for _, x := range s.Hero.Gear {
		g := p.Gear[x.Key]
		out = append(out, Item{ID: x.ID, Name: g.Name, Text: itemText(p, g, s.progress(p, x.ID, g.Effects)...), Art: g.Art, Kind: g.Kind,
			Turns: g.Cells().Turns(), Place: s.Hero.Places[x.ID]})
	}
	return out
}

func containers(p *core.Pack, class string) []player.Container {
	var out []player.Container
	for _, key := range p.Classes[class].Containers {
		c := p.Containers[key]
		box := player.Container{Key: key, Name: c.Name, Slot: c.Slot, Columns: 1, Rows: 1, Cells: c.Cells()}
		if !c.Slot {
			box.Columns, box.Rows = len(c.Rows[0]), len(c.Rows)
		}
		out = append(out, box)
	}
	return out
}

// Benefit says what you would get, and then what that does.
func benefit(r *Room, p *core.Pack, all core.Reward) {
	r.Prize = all.Name
	if all.Gear != "" {
		r.Benefit, r.Details = about(p, p.Gear[all.Gear])
	}
	if all.Coins > 0 {
		r.Benefit += " +" + words.Count(all.Coins, "coin")
	}
	if all.Upgrades > 0 {
		r.Benefit += " +" + words.Count(all.Upgrades, "card upgrade")
	}
	r.Carving = player.Carving{Mark: p.Marks[all.Mark].Name, MarkID: all.Mark, EnchantID: all.Enchant, Enchant: p.Enchants[all.Enchant].Name, Binding: p.Bindings[all.Binding].Name}
	r.Benefit += " " + words.Carves(r.Carving)
	r.Details = strings.TrimSpace(r.Details + " " + words.ExplainCarving(p, all.Carving))
}
