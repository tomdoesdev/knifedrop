package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// Both individual lookups and lists cross the same ownership boundary.
// Edit the returned definitions as a builder draft might, then read again.
func TestCatalogOwnsDefinitions(t *testing.T) {
	active := CardKind{Description: Description{{Text: "hit"}}}
	cat := &Catalog{content: content{
		cards: map[CardID]CardKind{"gear": {
			Gear: &Equipment{Active: active}, Signs: []Signs{{{N: 2}}}, Keywords: []Keyword{Retain},
		}},
		classes:     []Class{{ID: "class", Deck: []CardID{"gear"}}},
		adventurers: []Adventurer{{ID: "player", Active: active}},
		chains:      []Chain{{Cards: []CardID{"gear"}}},
		fragments:   map[FragmentID]Fragment{"memory": {Fits: []string{"gear"}}},
	}}
	card := CardID("gear").Kind(cat)
	card.Signs[0][0].N, card.Keywords[0] = 8, Purge
	card.Gear.Active.Description[0].Text = "edited"
	cat.Classes()[0].Deck[0] = "edited"
	cat.Adventurers()[0].Active.Description[0].Text = "edited"
	cat.EveryChain()[0].Cards[0] = "edited"
	cat.EveryFragment()[0].Fits[0] = "edited"
	got := (Card{ID: "gear"}).Kind(cat)
	check.ErrorIf(t, got.Signs[0][0].N != 2 || got.Keywords[0] != Retain || got.Gear.Active.Description[0].Text != "hit", "card leaked into the catalog")
	check.ErrorIf(t, ClassID("class").Kind(cat).Deck[0] != "gear" || AdventurerID("player").Kind(cat).Active.Description[0].Text != "hit", "changed a starting class")
	check.ErrorIf(t, cat.EveryChain()[0].Cards[0] != "gear" || FragmentID("memory").Kind(cat).Fits[0] != "gear", "changed a chain or fragment")
}

func TestCatalogOwnsDungeon(t *testing.T) {
	cat := &Catalog{content: content{
		delveCards: map[DelveCardID]DelveCardKind{"band": {ID: "band", Kind: Monsters, Teams: [][]EnemyID{{"rat"}}}},
		stops:      map[StopID]StopKind{"camp": {Offers: []Offer{{Name: "rest"}}}},
		delves:     []DelvePlan{{ID: "dungeon", Levels: []DelveLevel{{Deck: []DelveCardID{"band"}, Meets: []DelveCardID{"band"}, Grids: GridPlan{LedBy: []DelveCardID{"band"}}}}}},
	}}
	cat.DelveCards()[0].Teams[0][0] = "edited"
	dungeon := &Delve{Catalog: cat}
	card := dungeon.newCard("band", 1)
	newDelver(&Person{Catalog: cat}, dungeon, 1).stairTeam(card)
	card.Band[0] = "edited"
	cat.Stops()[0].Offers[0].Name = "edited"
	d := cat.Delves()[0]
	d.Levels[0].Deck[0], d.Levels[0].Meets[0], d.Levels[0].Grids.LedBy[0] = "edited", "edited", "edited"
	plan, ok := cat.FindDelve("dungeon")
	check.FatalIf(t, !ok || plan.Levels[0].Deck[0] != "band" || plan.Levels[0].Meets[0] != "band" || plan.Levels[0].Grids.LedBy[0] != "band", "mutated the level")
	check.ErrorIf(t, DelveCardID("band").Kind(cat).Teams[0][0] != "rat" || StopID("camp").Kind(cat).Offers[0].Name != "rest", "mutated an encounter or shop")
}
