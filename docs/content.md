# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/). Use [debug content](tech.md#runs-as-files) in it, so that changing real cards or classes later won't break it. Then run the scenario and try it in the terminal.

[Example] To see how an item responds to a missed attack, open the [Buckler](../assets/content/items/buckler.lua). Run `mise run headless -- scenarios/equipment-buckler.jsonl`. Two attacks miss in one turn. The shield gives block once.

## Where everything goes

Keep each enemy or item in the same file as its own cards and effects. A class has a folder, with a file for its cards and another for its fragments. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order. They can refer to one another in either direction. Use `after` when the order of effects matters.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A card for a class | A `card` with a `class`, in the class’s `cards.lua` | Nothing, or the class’s `deck` to start with it |
| A star | An entry in the card’s `stars`, with only what’s different | Nothing |
| A memory fragment | A `fragment` with a `class`, in the class’s `fragments.lua` | Nothing |
| A class | A folder in `classes/`, with a `class` and at least 3 fragments | An adventurer’s `class`, to start as one. An elite’s `classes`, to win its fragments |
| An elite | A `delve_card` with `classes`, and an `enemy` | `led_by` in `dungeons.lua` |
| A stop on the map | A `delve_stop`, in `board/stops.lua` | `loud` or `quiet` in `dungeons.lua`, or `one_of` for an event |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds` in `dungeons.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` for the stair and `enemies` for other encounters |
| A card on the board | A `delve_card`, in `monsters/` or `board/` | A `deck` in `dungeons.lua` |

See [how to animate a swing or finisher](look/building.md#how-you-move).

### Fields

Run `mise run fields` to list the top-level Lua fields and types the game checks when loading the current content. The list includes optional fields. For nested fields or cases the current content doesn’t use, check the readers below.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/content_cards.go), [strikes and totems](../sim/content_placed.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Equipment | [Items](../sim/content_items.go) | [Buckler](../assets/content/items/buckler.lua) |
| Classes and what’s always true | [Classes](../sim/classes.go) | [The Pugilist](../assets/content/classes/pugilist/class.lua) |
| Fragments | [Fragments](../sim/fragments.go) | [The Pugilist’s fragments](../assets/content/classes/pugilist/fragments.lua) |
| Stars | [Stars](../sim/growth.go) | [The Pugilist’s cards](../assets/content/classes/pugilist/cards.lua) |
| Maps and what a stop offers | [Maps](../sim/map_plan.go), [offers](../sim/offers.go) | [Dungeons](../assets/content/dungeons.lua), [stops](../assets/content/board/stops.lua) |
| Chains | [Chains](../sim/content_chains.go) | [A debug chain](../scenarios/content/debug.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence.

[Example cards](../assets/content/classes/pugilist/cards.lua) · [How the game fills in values](../sim/descriptions.go) · [Preview tests](../sim/descriptions_test.go) · [Writing for players](writing.md)

### Keywords

List a card’s [keywords](combat.md#keywords) in `keywords`, such as `keywords = { "retain" }`. The game puts them on the card as labels and explains them, so leave them out of the description. A card can’t have both Retain and Ethereal, or both Expend and Purge.

An effect can change the keywords on your cards, so a fragment, an item or an aura can too. Say which cards: a shape, such as `"attack"`, one card’s ID, or `"all"` for everything except bad cards. If one effect gives a keyword and another takes it away, the card doesn’t have it.

```lua
effect {
  id = "steady_hands", name = "Steady hands", text = "you keep your attacks when your turn ends",
  give_keywords = { retain = "attack" },
}
```

[Every keyword](../sim/keywords.go)

### Power budget

Run `mise run budget` to compare what every card does with what it costs. It lists the weakest and strongest cards first. Name a card to see how its points add up, such as `mise run budget -- flurry_of_blows`.

Change the prices to suit the game you want, in the card builder’s Prices tab or in [the file](../cmd/budget/prices.lua). A card can’t be scored until everything it does has a price. If a card should break the budget, add an `exception` to the file and say why. A memory fragment has a price too, for what it adds each time you use its card. You set that by hand, because it depends on the card. A score is a reason to look at a card. [Play](plan.md) decides whether it’s right.

### Card builder

Run `mise run cards` to change your cards, or make new ones. It opens in its own window. The wording and score update as you type, using the game’s own rules and the same prices as `mise run budget`. Nothing goes in a file until you save. A saved card is in the game straight away, and only the lines you changed are rewritten. Run `mise run check` after you save, because recorded runs may no longer work.

Choose “New card” to make one. Every card has to come from somewhere, so say whether an unknown memory offers it or it belongs to a class. A class can start with some copies too. The builder works out its ID from its name. Until you [draw its picture](look/building.md#change-a-picture), the game shows a placeholder. To put a new card in a chain, edit the Lua.

The Prices tab sets what auras, damage and everything else are worth. If a card can’t be scored, choose “Set a price” on that card. The tab shows which scores would change before you save. Prices don’t change the rules, so recorded runs still work.

If you close the window, your unsaved work comes back next time. A change is only left out if its card, price or deck has changed in its file since.

`mise run cards-app` makes an app that you can open from Finder. The rules are built into it, so make it again after you change any Go code. If you forget, the app tells you that it’s old. `mise run cards` is always up to date. To use the builder in a browser, run `mise run cards-web`.

**Stars** are at the top of a card. Choose ★, ★★ or ★★★ to change what the card does with that many. Each has its own preview, and its score says how much better it is than the one before. If you change something with 1 star, any later star that was the same changes too. The file only says what’s different.

Type in **Keywords** to find a [keyword](combat.md#keywords) by name or description. Choose a suggestion or press Enter to add it. If it replaces another keyword, the suggestion says which one. Click × to remove a tag or press Backspace in the empty field to remove the last tag. Each keyword changes the card’s score. An effect that gives or takes away keywords has to be written in Lua.

You can’t change parts written as code, such as what Rupture does.

For each effect, choose what happens, then who it happens to or how. You can deal damage to the target, the target and both sides, any ranks in a row, or every enemy. You can give an aura to the same choices, apart from both sides, or to yourself. If you change your mind, the numbers you’ve filled in stay.

To offer a new kind of effect, add it to the [builder’s list](../cmd/cards/deeds.go).

### Deck builder

Choose the Decks tab in the card builder to see how strong a deck is and which cards hold it back. You can change any deck in the game, or make a new one. [Judge a deck](decks.md) explains the scores.

“Play test fights” compares 2 decks. “Test each card” plays the same fights with 1 fewer of each card.

Your decks are saved in [their own file](../cmd/budget/decks.lua), apart from the game. To use one in the game, choose “Put it in the game”. You’ll see every line that would change before anything is saved. Run `mise run check` afterwards, because recorded runs may no longer work.

The deck becomes what everyone who starts as that class has.

If you drop a card that has no class, and nothing else gives you it, an unknown memory offers it instead. The card moves to [that file](../assets/content/cards/unknown_memories.lua), and the builder says so before you confirm.

### Class editor

Choose the Classes tab in the card builder to change a class’s name, what’s always true of it, and its fragments. It shows the class’s starting deck and cards too, with links to change them.

Your changes stay together until you save. The builder shows every line that would change, and any problem the game would have with it. Run `mise run check` after you save, because recorded runs may no longer work.

- **For a fragment**, choose which cards it fits, a moment, and what happens then. The builder can suggest the wording.
- **If a fragment is written as code**, the builder names its file, and you change it there.
- **A class needs at least 3 fragments**, so that an elite always has something to offer.

To make a whole new class, [write it in Lua](#adding-an-ability). To offer a new moment, add it to the [builder’s list](../cmd/cards/moments.go).

### Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. Use a function when you need a calculation. See the [Lua reference](../assets/content/README.md) for arguments and the [combat](../sim/content_deeds.go) and [board](../sim/content_delve_deeds.go) readers for checks.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/content_test.go) cover the first move, memory, summoning and scripted moves.

## Auras

Give an [aura](auras.md) to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source specifies how much it gives and for how long.

Use `game:has` to check for an effect. For example, [Stunned](../assets/content/conditions/control.lua) checks for `unshaken` before it takes effect.

[Fields and duration](../sim/content_auras.go) · [How sources combine](../sim/grants.go) · [Content checks](../sim/content_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

[Example] `on_dodge` runs when a Blinded enemy misses. [Dodging with exertion](../sim/dodging.go) can prevent damage without triggering that hook.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

A level deck can contain ordinary monsters, prizes and events. [The loader](../sim/content_delve.go) checks that the Stair can deal a hand and link each row at every alert level. Keepers, elites, loot and surviving summons enter separately.

[Board cards, stops and teams](../sim/content_delve.go) · [Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go)

## Rules for scripts

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
