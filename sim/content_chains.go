package sim

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func readChain(d *definition) Chain {
	d.need("cards", "earns")
	c := Chain{Consecutive: d.flag("consecutive"), ID: ChainID(d.id), Name: d.text("name"), Cards: ids[CardID](d.list("cards")), Earns: CardID(d.text("earns"))}
	if len(c.Cards) < 2 {
		d.fail("needs at least two cards")
	}
	return c
}

// checkChains tells each card about the chains it's in, now that they've all been read.
func (in *interpreter) checkChains() error {
	for _, c := range in.chains {
		if err := in.link(c); err != nil {
			return in.wrong("chain", string(c.ID), ": %v", err)
		}
	}
	return nil
}

func (in *interpreter) link(c Chain) error {
	untaught := func(id CardID) bool { return !in.cards[id].taught && !in.cards[id].debug }
	if i := slices.IndexFunc(c.Cards, untaught); i >= 0 {
		return fmt.Errorf("no class starts with a card called %q", c.Cards[i])
	}
	earned, ok := in.cards[c.Earns]
	switch {
	case !ok || !earned.yours():
		return fmt.Errorf("there's no card called %q that you could earn", c.Earns)
	case earned.taught:
		return errors.New("a class already starts with the card it earns")
	}
	earned.earned = true
	earned.ChainText = "This card lasts until the end of your turn"
	earned.Text += ". " + earned.ChainText
	in.cards[c.Earns] = earned

	var names []string
	for _, id := range c.Cards {
		names = append(names, in.cards[id].Name)
	}
	order := strings.Join(names, ", ")
	if c.Consecutive {
		order += " in a row"
	}
	in.describeLinks(c, fmt.Sprintf(". Chain: play %s to earn %s", order, earned.Name))
	return nil
}

// describeLinks adds a chain to the text of each card in it, once each.
func (in *interpreter) describeLinks(c Chain, text string) {
	told := map[CardID]bool{}
	for _, id := range c.Cards {
		if card := in.cards[id]; !told[id] {
			told[id] = true
			card.ChainText = strings.TrimSpace(card.ChainText + " " + strings.TrimPrefix(text, ". Chain: ") + ".")
			card.Text += text
			in.cards[id] = card
		}
	}
}
