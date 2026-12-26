package sim

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// readTalent reads something you can remember. What it does in a fight is an aura
// with the same ID, so it can have the same effects as any other aura.
func (in *interpreter) readTalent(d *definition) Talent {
	t := Talent{ID: TalentID(d.id), Name: d.text("name"), Cards: ids[CardID](d.list("cards"))}
	readTalentCards(d, &t)
	a := Aura{ID: AuraID(d.id), Name: t.Name, MaxStacks: 1}
	in.readParts(d, &a)
	a.Text = sentences(a.phrases(1, youHave)).text()
	if t.helps = a.parts != nil; t.helps {
		if _, taken := in.auras[a.ID]; taken {
			d.fail("there's already an aura with this ID")
		}
		in.auras[a.ID] = a
	}
	if !t.helps && t.Cards == nil && t.replaces() == nil && t.ReplaceWith == "" {
		d.fail("needs cards or effects")
	}
	return t
}

// readTalentCards reads deck changes and the paths offered by a keystone.
func readTalentCards(d *definition, t *Talent) {
	for _, swap := range d.pairs("swaps") {
		t.Swaps = append(t.Swaps, Swap{CardID(swap[0]), CardID(swap[1])})
	}
	t.Loses = ids[CardID](d.list("loses"))
	t.ReplaceWith = CardID(d.text("replace_with"))
	if t.ReplaceWith != "" && (t.replaces() != nil || t.Cards != nil) {
		d.fail("replace_with already exchanges one card, so it cannot accompany other deck changes")
	}

	t.Majors = ids[TalentID](d.list("majors"))
	if paths := d.namedLists("paths"); paths != nil {
		t.Paths = map[TalentID][]TalentID{}
		for from, to := range paths {
			t.Paths[TalentID(from)] = ids[TalentID](to)
		}
	}
}

func readTree(d *definition) Tree {
	d.need("text", "keystones")
	return Tree{
		ID: TreeID(d.id), Name: d.text("name"), Text: d.text("text"),
		Keystones: ids[TalentID](d.list("keystones")), Minors: ids[TalentID](d.list("minors")),
	}
}

// checkTalents gives each talent its place in a tree, and writes what it does, now
// that everything's been read. A card has to come from one of them.
func (in *interpreter) checkTalents() error {
	for _, tree := range in.trees {
		if err := in.plant(tree); err != nil {
			return in.wrong("tree", string(tree.ID), ": %v", err)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(in.talents)) {
		if err := in.finishTalent(id); err != nil {
			return in.wrong("talent", string(id), ": %v", err)
		}
	}
	return nil
}

// plant puts a tree's talents where they go. Each can only be in one place, except that
// several keystones can lead to the same major.
func (in *interpreter) plant(tree Tree) error {
	if err := in.placeAll(tree.Keystones, tree.ID, Keystone); err != nil {
		return err
	}
	for _, id := range tree.Keystones {
		if err := in.lay(in.talents[id]); err != nil {
			return fmt.Errorf("%q: %w", id, err)
		}
	}
	return in.placeAll(tree.Minors, tree.ID, Minor)
}

func (in *interpreter) placeAll(all []TalentID, tree TreeID, tier Tier) error {
	for _, id := range all {
		t, ok := in.talents[id]
		switch {
		case !ok:
			return fmt.Errorf("there's no talent called %q", id)
		case id == BareHands:
			return fmt.Errorf("everyone starts with %q", id)
		case t.Tree != "" && (tier != Major || t.Tier != Major || t.Tree != tree):
			return fmt.Errorf("%q is somewhere else already", id)
		case !t.allowsTier(tier):
			return fmt.Errorf("%q isn't a keystone or major that can make these deck changes or offer these paths", id)
		}
		t.Tree, t.Tier = tree, tier
		in.talents[id] = t
	}
	return nil
}

// allowsTier reserves paths for keystones and a player's choice of
// replacement for majors. Minors can add cards but cannot remove them.
func (t Talent) allowsTier(tier Tier) bool {
	if tier != Keystone && (t.Majors != nil || t.Paths != nil) {
		return false
	}
	if tier != Major && t.ReplaceWith != "" {
		return false
	}
	return tier != Minor || t.replaces() == nil
}

// lay checks a keystone's paths, so that whatever you choose, there's always something
// to choose next, and never something you already have.
func (in *interpreter) lay(t Talent) error {
	steps := t.Steps()
	all := slices.Concat(steps...)
	if err := in.placeAll(all, t.Tree, Major); err != nil {
		return err
	}
	if err := in.checkMajors(t, all); err != nil {
		return err
	}
	leads := func(id TalentID) bool { return len(t.Paths[id]) > 0 }
	if id, stuck := lacking(slices.Concat(steps[:majorRoom-1]...), leads); stuck {
		return fmt.Errorf("%q has to lead somewhere", id)
	}
	if id, stray := lacking(slices.Sorted(maps.Keys(t.Paths)), func(id TalentID) bool { return slices.Contains(all, id) }); stray {
		return fmt.Errorf("nothing leads to %q", id)
	}
	return nil
}

// checkMajors checks for repeated choices and invalid deck changes on this path.
func (in *interpreter) checkMajors(t Talent, all []TalentID) error {
	for i, id := range all {
		if err := checkSpecialization(t, in.talents[id]); err != nil {
			return err
		}
		if slices.Contains(all[:i], id) {
			return fmt.Errorf("%q comes up twice on the same path", id)
		}
	}
	return nil
}

// finishTalent builds the description only after all referenced cards have been checked.
func (in *interpreter) finishTalent(id TalentID) error {
	t := in.talents[id]
	if t.Tree == "" && id != BareHands {
		return errors.New("it isn't in a tree")
	}
	var s sentences
	if err := in.teach(t); err != nil {
		return err
	}
	if t.ReplaceWith != "" {
		s.say(true, "replace a card you choose with %s", in.cards[t.ReplaceWith].Name)
	}
	for _, swap := range t.Swaps {
		s.say(true, "every %s becomes %s", in.cards[swap.From].Name, in.cards[swap.To].Name)
	}
	s.say(t.Loses != nil, "removed from your deck: %s", cardNames(t.Loses, in.cards))
	s.say(t.Cards != nil, "added to your deck: %s", cardNames(t.Cards, in.cards))
	if t.helps {
		s.say(true, "%s", in.auras[AuraID(id)].Text)
	}
	t.Text = s.text()
	in.talents[id] = t
	return nil
}

// teach makes sure a talent's cards are ones you could keep.
func (in *interpreter) teach(t Talent) error {
	for _, id := range t.taughtCards() {
		c, ok := in.cards[id]
		if !ok || !c.yours() {
			return fmt.Errorf("there's no card called %q that could be yours", id)
		}
		c.taught = true
		in.cards[id] = c
	}
	if t.Tier == Major {
		return nil // checked against each keystone when laying its paths
	}
	if id, ok := lacking(t.replaces(), func(id CardID) bool { return slices.Contains(in.talents[BareHands].Cards, id) }); ok {
		return fmt.Errorf("nobody starts with a card called %q", id)
	}
	return nil
}

// checkSpecialization checks each path separately. A shared major can
// only remove or swap cards taught by every keystone offering it.
func checkSpecialization(k, major Talent) error {
	for _, id := range major.replaces() {
		if !slices.Contains(k.Cards, id) && !slices.Contains(k.swappedIn(), id) {
			return fmt.Errorf("%q does not teach %q for %q", k.ID, id, major.ID)
		}
	}
	return nil
}

// taughtCards lists every card definition that a talent can introduce.
func (t Talent) taughtCards() []CardID {
	if t.ReplaceWith != "" {
		return []CardID{t.ReplaceWith}
	}
	return slices.Concat(t.Cards, t.swappedIn())
}
