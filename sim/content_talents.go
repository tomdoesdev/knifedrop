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
	a := Aura{ID: AuraID(d.id), Name: t.Name, MaxStacks: 1}
	a.Text = sentences(in.readParts(d, &a)).text()
	if t.helps = a.parts != nil; t.helps {
		if _, taken := in.auras[a.ID]; taken {
			d.fail("there's already an aura with this ID")
		}
		in.auras[a.ID] = a
	}
	if !t.helps && t.Cards == nil {
		d.fail("needs cards or effects")
	}
	return t
}

func readTree(d *definition) Tree {
	d.need("text", "steps")
	t := Tree{ID: TreeID(d.id), Name: d.text("name"), Text: d.text("text")}
	for _, step := range d.lists("steps") {
		t.Steps = append(t.Steps, ids[TalentID](step))
	}
	return t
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

// plant puts a tree's talents where they go. Each can only be in one place.
func (in *interpreter) plant(tree Tree) error {
	for step, choices := range tree.Steps {
		for _, id := range choices {
			t, ok := in.talents[id]
			switch {
			case !ok:
				return fmt.Errorf("there's no talent called %q", id)
			case t.Tree != "":
				return fmt.Errorf("%q is somewhere else already", id)
			case id == BareHands:
				return fmt.Errorf("everyone starts with %q", id)
			}
			t.Tree, t.Step = tree.ID, step
			in.talents[id] = t
		}
	}
	return nil
}

func (in *interpreter) finishTalent(id TalentID) error {
	t := in.talents[id]
	if t.Tree == "" && id != BareHands {
		return errors.New("it isn't in a tree")
	}
	var s sentences
	if t.Cards != nil {
		if err := in.teach(t); err != nil {
			return err
		}
		s.say(true, "for your deck: %s", cardNames(t.Cards, in.cards))
	}
	if t.helps {
		s.say(true, "%s", in.auras[AuraID(id)].Text)
	}
	t.Text = s.text()
	in.talents[id] = t
	return nil
}

// teach makes sure a talent's cards are ones you could keep.
func (in *interpreter) teach(t Talent) error {
	for _, id := range t.Cards {
		c, ok := in.cards[id]
		if !ok || !c.yours() {
			return fmt.Errorf("there's no card called %q that could be yours", id)
		}
		c.taught = true
		in.cards[id] = c
	}
	return nil
}
