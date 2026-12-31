package run

import (
	"slices"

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
	v.Deck = s.cards(s.Hero.Deck, p)
	journey(&v, s, p, start)
	v.Threat, v.MaxThreat = s.Board.Threat, len(ch.Danger)
	if v.Threat < v.MaxThreat {
		v.NextDanger = consequence(p, ch.Danger[v.Threat])
	}
	if s.Combat != nil {
		v.Combat = s.combatView(p, p.AbilityFor(start.Class))
		if s.Combat.Pending != nil {
			v.Offers = s.cards(s.Combat.Pending.Cards, p)
		}
	}
	return v
}

func visibleRoom(p *core.Pack, pile []copyID, class string) Room {
	r := p.Rooms[pile[0].Key]
	room := Room{ID: pile[0].ID, Kind: r.Kind, Name: r.Name, Count: len(pile)}
	if e, ok := p.Encounters[r.Encounter]; ok {
		room.Name = e.Name
		for _, key := range e.Team {
			room.Team = append(room.Team, p.Enemies[key].Art)
		}
	}
	describe(&room, p, r)
	room.Price, room.MaxCost = price(pile[0], p).Total(), r.MaxCost
	if key := reward(p, r).Cards[class]; key != "" {
		room.Benefit = p.Cards[key].Name
	}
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
	card := face(x.ID, c, p)
	if s.Combat != nil {
		card.Charged = s.Combat.Charged(x.ID, p)
	}
	if s.Hero.Branches[x.ID] == 0 {
		for i := range c.Branches {
			card.Upgrades = append(card.Upgrades, face(x.ID, c.With(i+1), p))
		}
	}
	return card
}

func face(id ID, c core.Card, p *core.Pack) Card {
	// An upgrade can make payment free. No die bonus applies in that case.
	if c.Cost == "free" {
		c.Mark = ""
		c.Bonus = 0
	}
	return Card{
		Effects: words.Effects(p, c.Effects), EffectSigns: words.Signs(c.Effects), Delay: c.Delay, Interrupt: c.Interrupt, Dispel: c.Dispel,
		Enchant: p.Marks[c.Enchant].Name, Ranks: slices.Clone(c.Ranks), BonusRanks: slices.Clone(c.BonusRanks), RankBonus: c.RankBonus,
		ID: id, Name: c.Name, Art: c.Art, Cost: c.Cost, Mark: p.Marks[c.Mark].Name, MarkID: c.Mark,
		Damage: c.Damage, Block: c.Block, Bonus: c.Bonus, ExtraDice: c.ExtraDice,
		ThenBlock: c.ThenBlock, Reveals: len(c.Reveal) > 0,
	}
}

// A borrow shows permanent markings even on spent dice. Both that view
// and the actual roll use the simulation's face and enchantment rules.
func rollView(r combat.Result, p *core.Pack) Roll {
	die := p.Dice[r.Die.Key]
	mark := r.Mark(p)
	return Roll{ID: r.ID, Die: r.Die.ID, Face: r.Face, Value: r.Value(p), Faces: [6]int(die.Faces), MarkID: mark, Mark: p.Marks[mark].Name}
}

func ownedDice(pool []copyID, p *core.Pack) []player.Die {
	dice := make([]player.Die, len(pool))
	for i, d := range pool {
		dice[i] = player.Die{ID: d.ID, Name: p.Dice[d.Key].Name}
		for j := range dice[i].Faces {
			dice[i].Faces[j] = rollView(combat.Result{Die: d, Face: j + 1}, p)
		}
	}
	return dice
}

func (s *state) combatView(p *core.Pack, ability core.Ability) *Combat {
	b := s.Combat
	c := &Combat{
		Turn: b.Turn, Block: b.Block, Hand: s.cards(b.Hand, p),
		Rolls: make([]Roll, len(b.Rolled)), Draw: len(b.Draw), Discard: len(b.Discard),
	}
	for _, a := range b.Auras {
		c.Auras = append(c.Auras, Condition{ID: a.ID, Name: p.Auras[a.Key].Name, Turns: a.Turns, Stacks: a.Stacks})
	}
	c.Ability = player.Ability{
		Name: ability.Name, Text: ability.Text, Hint: ability.Hint,
		Action: ability.Action, Cost: ability.Cost, Refresh: ability.Refresh,
		Charges: ability.Charges, Remaining: ability.Charges - b.AbilityUses,
	}
	for i, r := range b.Rolled {
		c.Rolls[i] = rollView(r, p)
		c.Rolls[i].AbilityValue = b.AbilityValue(r, p, ability)
	}
	c.NextDice = len(b.Pool)
	c.Owned = ownedDice(s.Hero.Dice, p)
	c.LoanOpen = b.LoanOpen() && len(c.Owned) > 0
	if b.Borrowed != 0 {
		c.NextDice--
	}
	for _, e := range b.Foes {
		d, m := p.Enemies[e.Key], e.Plan(p)
		c.Foes = append(c.Foes, Enemy{Guarding: e.Guard.Target, ProtectedRank: protectedRank(b, e.Guard.Target), Protection: e.Guard.Percent, GuardTurns: e.Guard.Turns, Removable: e.Guard.Removable, GuardRank: m.Guard, PlannedProtection: m.Protection, Heal: m.Heal, Summon: p.Enemies[m.Summon].Name, Preventable: m.Preventable, Releases: m.Releases, ID: e.ID, Name: d.Name, Art: d.Art, HP: e.HP, MaxHP: d.HP, Intent: m.Name, Damage: m.Damage, Due: e.Due, Break: max(0, m.Threshold-e.Taken)})
	}
	return c
}

// Keep the actual ID for rendering links, but name the current rank when
// explaining a guard. A later summon may occupy a previously vacated rank.
func protectedRank(b *battle, id ID) int {
	for i, e := range b.Foes {
		if e.ID == id {
			return i + 1
		}
	}
	return 0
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
	v.Heal = s.recovery().Total()
	v.Belt = s.tools(p)
	if s.Decision != Table {
		v.Active = v.Stacks[s.Board.Active]
	}
	if v.Active.Kind == "smith" {
		v.Merges = merges(s, p)
	}
	for _, piece := range s.Hero.Gear {
		def := p.Gear[piece.Key]
		v.Gear = append(v.Gear, Item{ID: piece.ID, Name: def.Name, Text: def.Text})
	}
	for i, pile := range s.Board.Stacks {
		if len(pile) > 1 && s.Board.Seen[i] == pile[1].ID {
			v.Below[i] = s.roomView(p, pile[1:], start)
		}
	}
}

func describe(r *Room, p *core.Pack, def core.Room) {
	r.Text = def.Text
	prize := reward(p, def)
	r.Prize = prize.Name
	if prize.Gear != "" {
		r.Benefit = p.Gear[prize.Gear].Text
	}
	if prize.Coins > 0 {
		r.Benefit += " +" + words.Count(prize.Coins, "coin")
	}
	if prize.Upgrades > 0 {
		r.Benefit += " +" + words.Count(prize.Upgrades, "card upgrade")
	}
}

// Resolve the real command on a redacted copy. Service previews stop at
// the purchase or rest. Combat also forecasts the following enemy turn.
func (r *Run) Forecast(c Command) (Forecast, error) {
	combat := r.live.Decision == Fight || r.live.Decision == Pick
	service := c.Action == "buy" || c.Action == "accept" || c.Action == "rest"
	if (!combat && !service) || !slices.Contains(r.Choices(), c) {
		return Forecast{}, ErrInvalid
	}
	t := r.begin(true)
	if err := t.resolve(c); err != nil {
		return Forecast{Uncertain: true, UnknownTarget: true}, err
	}
	if service {
		return Forecast{Coins: t.Hero.Coins, HP: t.Hero.HP, MaxHP: t.Hero.MaxHP, Threat: t.Board.Threat}, nil
	}
	return r.consequences(t, c)
}

// Read the same cues as playback, before simulating a subsequent end turn.
// A link expiring naturally later must not look like the card dispelled it.
func (t *transaction) noteImpact(e Event) {
	switch e.Kind {
	case "delay":
		t.impact.Delay += e.Amount
	case "interrupt":
		t.impact.Interrupted = true
	case "break":
		t.impact.Break = true
	case "unguard":
		for i, f := range t.Combat.Foes {
			if f.ID == e.Source {
				t.impact.Released[i] = e.Source
			}
		}
	}
}

// Once a decision interrupts the play, anything beyond it is uncertain.
func (r *Run) consequences(t *transaction, c Command) (Forecast, error) {
	f := t.impact
	if c.Target != 0 {
		before := r.live.Combat.Health(c.Target)
		after := t.Combat.Health(c.Target)
		f.Loss, f.Kill = before-after, after == 0
	}
	if t.Decision == Pick {
		f.Uncertain = true
		return f, nil
	}
	if c.Action != "end" && t.Decision == Fight {
		if err := t.fighter().EndTurn(); err != nil {
			f.Uncertain = true
			return f, err
		}
	}
	f.Incoming = r.live.Hero.HP - t.Hero.HP
	f.Lethal = t.Hero.HP == 0
	return f, nil
}
