# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/). Use [debug content](tech.md#runs-as-files) in it, so that changing real cards or talents later won't break it. Then run the scenario and try it in the terminal.

[Example] To see how an item responds to a missed attack, open the [Buckler](../assets/content/items/buckler.lua). Run `mise run headless -- scenarios/equipment-buckler.jsonl`. Two attacks miss in one turn. The shield gives block once.

## Where everything goes

Keep each talent, enemy or item in the same file as its own cards and effects. Put shared effects in [conditions](../assets/content/conditions/). Files load in path order. They can refer to one another in either direction. Use `after` when the order of effects matters.

### Adding an ability

| To add | Write | Where to register it |
|---|---|---|
| A card for a talent | A `card`, next to the talent | The talent's `cards` or `swaps` |
| A talent | A `talent`, and an `effect` if it needs a new one | The keystone's `majors` or `paths`, or `minors` in `tree.lua` |
| A keystone | A file in the tree's folder | `keystones` in `tree.lua` |
| A tree | A folder in `talents/`, with a `tree.lua` | Nothing |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds` in `dungeons.lua` |
| An enemy | An `enemy`, in the file for its kind | The monster card’s `teams` for the stair and `enemies` for other encounters |
| A card on the board | A `delve_card`, in `monsters/` or `board/` | A `deck` in `dungeons.lua` |

See [how to animate a swing or finisher](look/building.md#how-you-move).

### Fields

Run `mise run fields` to list the top-level Lua fields and types the game checks when loading the current content. The list includes optional fields. For nested fields or cases the current content doesn’t use, check the readers below.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/content_cards.go), [traps](../sim/content_traps.go) | [Bare hands](../assets/content/talents/bare_hands.lua) |
| Equipment | [Items](../sim/content_items.go) | [Buckler](../assets/content/items/buckler.lua) |
| Talent paths and swaps | [Talents](../sim/content_talents.go) | [Striker](../assets/content/talents/brawler/striker/striker.lua) |
| Chains | [Chains](../sim/content_chains.go) | [Boxer](../assets/content/talents/brawler/striker/boxing.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder for both the value and the unit. For example, `Deal {damage}.` shows the damage the attack would deal. If the card gives a bonus in certain ranks, use `critical` for the extra line or `{range}` in the main sentence.

[Example card](../assets/content/talents/brawler/striker/boxing.lua) · [How the game fills in values](../sim/descriptions.go) · [Preview tests](../sim/descriptions_test.go) · [Writing for players](writing.md)

### Keywords

List a card’s [keywords](combat.md#keywords) in `keywords`, such as `keywords = { "retain" }`. The game puts them on the card as labels and explains them, so leave them out of the description. A card can’t have both Retain and Ethereal, or both Expend and Purge.

An effect can change the keywords on your cards, so a talent, an item or an aura can too. Say which cards: a shape, such as `"attack"`, one card’s ID, or `"all"` for everything except bad cards. If one effect gives a keyword and another takes it away, the card doesn’t have it.

```lua
effect {
  id = "steady_hands", name = "Steady hands", text = "you keep your attacks when your turn ends",
  give_keywords = { retain = "attack" },
}
```

[Every keyword](../sim/keywords.go) · [Working example](../assets/content/board/terrain/heavy_silence.lua)

### Power budget

Run `mise run budget` to compare what every card does with what it costs. It lists the weakest and strongest cards first. Name a card to see how its points add up, such as `mise run budget -- flurry_of_blows`.

Change the prices to suit the game you want, in the card builder’s Prices tab or in [the file](../cmd/budget/prices.lua). A card can’t be scored until everything it does has a price. If a card should break the budget, add an `exception` to the file and say why. A score is a reason to look at a card. [Play](plan.md) decides whether it’s right.

### Card builder

Run `mise run cards` to change your cards, or make new ones. It opens in its own window. The wording and score update as you type, using the game’s own rules and the same prices as `mise run budget`. Nothing goes in a file until you save. A saved card is in the game straight away, and only the lines you changed are rewritten. Run `mise run check` after you save, because recorded runs may no longer work.

Choose “New card” to make one. Every card has to come from somewhere, so say whether an unknown memory offers it or a talent gives it to you. The builder works out its ID from its name. Until you [draw its picture](look/building.md#change-a-picture), the game shows a placeholder. To put a new card in a chain or a swap, edit the Lua.

The Prices tab sets what auras, damage and everything else are worth. If a card can’t be scored, choose “Set a price” on that card. The tab shows which scores would change before you save. Prices don’t change the rules, so recorded runs still work.

If you close the window, your unsaved work comes back next time. A change is only left out if its card, price or deck has changed in its file since.

`mise run cards-app` makes an app that you can open from Finder. The rules are built into it, so make it again after you change any Go code. If you forget, the app tells you that it’s old. `mise run cards` is always up to date. To use the builder in a browser, run `mise run cards-web`.

Tick a card’s [keywords](combat.md#keywords) in its form. The score changes too, because each keyword has a price. An effect that gives or takes away keywords has to be written in Lua.

You can’t change parts written as code, such as what Rupture does.

For each effect, choose what happens, then who it happens to or how. You can deal damage to the target, the target and both sides, any ranks in a row, or every enemy. You can give an aura to the same choices, apart from both sides, or to yourself. If you change your mind, the numbers you’ve filled in stay.

To offer a new kind of effect, add it to the [builder’s list](../cmd/cards/deeds.go).

### Deck builder

Choose the Decks tab in the card builder to see how strong a deck is and which cards hold it back. You can change any deck in the game, or make a new one. When you add a talent, it swaps and adds cards as it would in the game. [Judge a deck](decks.md) explains the scores.

“Play test fights” compares 2 decks. “Test each card” plays the same fights with 1 fewer of each card.

Your decks are saved in [their own file](../cmd/budget/decks.lua), apart from the game. To use one in the game, choose “Put it in the game”. You’ll see every line that would change before anything is saved. Run `mise run check` afterwards, because recorded runs may no longer work.

- **A deck with no talents** becomes what everyone starts with. This changes every class.
- **A deck with just a keystone** becomes that class’s deck. The builder changes what the keystone swaps, loses and adds. If someone takes it as their second keystone, they get its added cards and 1 of each card it swaps in.
- **A deck with other talents** can’t go in, because those change the cards again. Take them out first.

If nothing else gives you a card that you’ve dropped, an unknown memory offers it instead. The card moves to [that file](../assets/content/cards/unknown_memories.lua), and the builder says so before you confirm.

### Talent editor

Choose the Talents tab in the card builder to see a tree and change it. Each keystone has a map, with lines that show which talent leads to which. Click a talent to change its name, cards and effects, and where it leads. You can also add talents, delete them, or change their order.

Your changes stay together until you save, and you save a whole tree at once. The builder shows every line that would change, and any problem the game would have with it. Run `mise run check` after you save, because recorded runs may no longer work.

- **A new keystone** starts with the same cards, swaps and paths as the one you’re looking at, so that it works straight away. It doesn’t copy the effects.
- **An effect** is what a talent does all the time, such as healing you after a kill. You can make a new one from a moment and what happens then. If an effect is written as code, you can only change how strong it is, and the builder names its file.
- **If you delete a talent**, its effects stay in the file. If nothing else gives you one of its cards, that card moves to [unknown memories](../assets/content/cards/unknown_memories.lua).

To make a whole new tree, [write it in Lua](#adding-an-ability). To offer a new moment, add it to the [builder’s list](../cmd/cards/moments.go).

### Deeds

A deed is one action, such as dealing damage or drawing a card. List deeds in the order they should happen. Use a function when you need a calculation. See the [Lua reference](../assets/content/README.md) for arguments and the [combat](../sim/content_deeds.go) and [board](../sim/content_delve_deeds.go) readers for checks.

## Enemies

Use `plan` for a repeating sequence of moves. Use `choose` when the enemy needs to decide what to do. [Enemy tests](../sim/content_test.go) cover the first move, memory, summoning and scripted moves.

## Auras

Give an [aura](auras.md) to someone who gains an ability or condition for a time. An effect says what it does. The aura groups effects and sets how they combine. Each source specifies how much it gives and for how long.

Use `game:has` to check for an effect. For example, [Burning](../assets/content/conditions/harm.lua) checks whether its source is wet. Any ability that makes the source wet can prevent Burning.

[Fields and duration](../sim/content_auras.go) · [How sources combine](../sim/grants.go) · [Content checks](../sim/content_policy_test.go)

### Signs

The game works out symbols from deeds when it can. Otherwise supply `signs`, one string per line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. Type `signs` in a terminal fight to [check the result](../sim/signs_test.go).

### Moments

A hook runs when an event happens. Check the [list of moments](../sim/moments.go) for the event and what its amount means. If no hook fits, add one that other content can use. Keep rules for a single item in Lua.

[Example] `on_dodge` runs when a Blinded enemy misses. [Dodging with exertion](../sim/dodging.go) can prevent damage without triggering that hook.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

Check [which cards the stair can deal](../sim/stair_deal.go) before adding one to a dungeon. A card in a deck can still be ineligible. For example, the stair leaves out terrain and events that need a gamble or a card exchange.

[Board cards, stops and teams](../sim/content_delve.go) · [Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go)

## Rules for scripts

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
