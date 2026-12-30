package sim

import (
	"fmt"
	"strings"
)

// Victory is what a dungeon can go by, to reward you for a fight.
type Victory struct{ Danger int }

// StackClash shares one opening calculation between inspection, execution
// and save validation. It only accepts a disclosed card, or the Keeper on
// approach. Private identities supplied by a caller are never enough.
func (r *Run) StackClash(c *DelveCard) Clash {
	d := r.Delve
	if d == nil {
		return Clash{}
	}
	if c == nil {
		c = d.Stacks.Keeper
	}
	if c == nil || d.Find(c.Num) != c || !c.kind(r.Catalog).fights() {
		return Clash{}
	}
	return d.stackClash(c)
}

// A held team keeps its difficulty even if a different fight ends the
// introductory period. Rest and surviving summons still apply on entry.
func (d *Delve) stackClash(c *DelveCard) Clash {
	fought := d.Fought
	if known, ok := d.Stacks.Known[c.Num]; ok {
		fought = known.Fought
	}
	return d.clash(c, fought)
}

func (v *delver) startStackFight(c *DelveCard) {
	clash := v.Delve.stackClash(c)
	v.Delve.Stacks.Pending = freeze(clash)
	v.met = &clash
}

// beatStack settles a single source exactly once. Death is handled by
// Run.catchUp before any win hook, including lethal opening effects.
func (v *delver) beatStack(standing []CardID) {
	d := v.Delve
	s := d.Stacks
	victory := Victory{Danger: s.Pending.Danger}
	s.Pending = nil
	if d.Door {
		v.outcome = Won
		return
	}
	c := d.StackTop(s.Active)
	s.Echoes, d.Rested = nil, false
	for _, id := range standing {
		v.queueStanding(id)
	}
	s.LastDanger = victory.Danger
	s.Wins++
	if !c.kind(v.Catalog).elite() {
		d.Fought++
	}
	v.addThreat(d.roomThreat(c))
	d.plan().onWin(v, victory)
	v.pass(c)
	if loot := c.kind(v.Catalog).Becomes; loot != "" {
		v.take((&DelveCard{ID: loot, Level: c.Level}).worth(v.Catalog))
	}
	s.remove(s.Active)
	s.Active = 0
	v.afterStack()
}

// StackReward evaluates the same authored hooks on disposable state. Only
// quantities reach the table, never the identity of a future loot choice.
func (r *Run) StackReward(c *DelveCard) string {
	d := r.Delve
	if c == nil || d == nil || d.Find(c.Num) != c {
		return ""
	}
	if c.kind(r.Catalog).Kind != Monsters {
		return ""
	}
	preview := newDelver(r.Person.clone(), d.clone(), 0)
	d.plan().onWin(preview, Victory{Danger: c.Level})
	return preview.stackBenefits(c, r.Memories)
}

func (v *delver) stackBenefits(c *DelveCard, before int) string {
	var rewards []string
	if n := v.Memories - before; n > 0 {
		rewards = append(rewards, fmt.Sprintf("+%d memories", n))
	}
	past := c.promised(v.Catalog)
	if doing(past, "offer_fragments") {
		rewards = append(rewards, "Fragment")
	}
	if doing(past, "imbue_slot") {
		rewards = append(rewards, "Imbue slot")
	}
	if loot := c.kind(v.Catalog).Becomes; loot != "" {
		rewards = append(rewards, loot.kind(v.Catalog).Name)
	}
	if len(rewards) < 2 && len(v.Delve.Found) > 0 {
		rewards = append(rewards, "Card choice")
	}
	return strings.Join(rewards, " · ")
}

// queueStanding is for something of yours that survived the fight. It helps you in the next one.
func (v *delver) queueStanding(id CardID) {
	k, ok := v.Catalog.standing(id)
	if !ok {
		return
	}
	c := v.Delve.newCard(k, 1)
	v.Delve.Stacks.Echoes = append(v.Delve.Stacks.Echoes, c)
	v.happen(c.kind(v.Catalog).onReach, 1, passing{from: c.Name(v.Catalog)})
	v.emit(Event{Kind: CardStands, Name: id.kind(v.Catalog).Name})
}

// Earned choices always come before a change of location. The last
// choice calls settle via lookInside, including an explicit decline.
func (v *delver) afterStack() {
	if v.outcome != Ongoing {
		return
	}
	v.heedThreat()
	if !v.offerLoot() {
		v.settle()
	}
}

// settle is the only normal exit from an action. A full meter wins
// over Camp even on the last victory. No room can open behind a reward.
func (v *delver) settle() {
	d := v.Delve
	s := d.Stacks
	switch {
	case v.outcome != Ongoing || d.Door || d.Phase == Choosing || s.Pending != nil:
		return
	case v.Threat >= FullThreat:
		v.approachKeeper()
	case d.Phase == Visiting:
		return
	case s.Camped:
		v.leaveCamp()
	case s.Wins >= s.Goal:
		v.reachCamp()
	default:
		v.showTops()
	}
}

// Expiry is irreversible. Retire covered shops and reminders together
// without removing a surviving summon or a bonus for the next fight.
func (s *StackState) expire() {
	s.Active = 0
	clear(s.Piles[:])
	clear(s.Known)
	clear(s.Shops)
	clear(s.Paid)
}

// The route to a Keeper is identical for interruption and the final exit.
// Leave one opportunity to change gear before freezing the opening.
func (v *delver) approachKeeper() {
	d := v.Delve
	d.Stacks.expire()
	d.Door, d.Visit, d.Phase = true, nil, Approaching
	d.Stacks.Keeper = d.newCard(d.plan().Keeper, TopLevel)
	v.emit(Event{Kind: KeeperMet, Name: d.Stacks.Keeper.Name(v.Catalog)})
}

func (v *delver) reachCamp() {
	d := v.Delve
	d.Stacks.expire()
	k := d.plan().Stacks.Camp.kind(v.Catalog)
	d.Phase = Visiting
	v.openVisit(k)
	v.emit(Event{Kind: StopReached, Name: k.Name})
}

func (v *delver) leaveCamp() {
	d := v.Delve
	v.emit(Event{Kind: LevelDone, Amount: d.Level})
	if d.LastLevel() {
		v.approachKeeper()
		return
	}
	for _, id := range v.forget(atLevelEnd) {
		v.emit(Event{Kind: AuraEnded, Aura: id, Text: id.Kind(v.Catalog).Name})
	}
	echoes := d.Stacks.Echoes
	d.Level++
	v.enterLevel([3][]*DelveCard{})
	d.Stacks.Echoes = echoes
}

// The test menu replaces one face so even a remembered second card stays
// in place. Keep enough reserve fights for the level to remain finishable.
func (v *delver) testStackRoom(id DelveCardID) {
	d := v.Delve
	s := d.Stacks
	c := d.newCard(id, 1)
	if top := d.StackTop(1); top != nil {
		if top.kind(v.Catalog).fights() && !c.kind(v.Catalog).fights() {
			s.Piles[0] = append(s.Piles[0], d.newCard(d.plan().Stacks.Padding, 1))
		}
		s.remove(1)
	}
	s.Piles[0] = append([]*DelveCard{c}, s.Piles[0]...)
	v.showTops()
	v.enterRoom(1)
}
