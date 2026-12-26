# Add a card, enemy or ability

Start with a [scenario](tech.md#runs-as-files) that shows what the player should see. Write the rule in [Lua](../assets/content/). Then run the scenario and try it in the terminal.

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

### Power budget

Run `mise run budget` to compare what every card does with what it costs. It lists the weakest and strongest cards first. Name a card to see how its points add up, such as `mise run budget -- flurry_of_blows`.

Change the prices to suit the game you want, in the card builder’s Prices tab or in [the file](../cmd/budget/prices.lua). A card can’t be scored until everything it does has a price. If a card should break the budget, add an `exception` to the file and say why. A score is a reason to look at a card. [Play](plan.md) decides whether it’s right.

### Card builder

Run `mise run cards` to change your cards, or make new ones, on a page in your browser. It needs Bun. The wording and score update as you type, using the game’s own rules and the same prices as `mise run budget`. Nothing goes in a file until you save. Then only the lines you changed are rewritten. Run `mise run check` after you save, because recorded runs may no longer work.

Choose “New card” to make one. Every card has to come from somewhere, so say whether an unknown memory offers it or a talent gives it to you. The builder works out its ID from its name. Until you [draw its picture](look/building.md#change-a-picture), the game shows a placeholder. To put a new card in a chain or a swap, edit the Lua.

The Prices tab sets what auras, damage and everything else are worth. If a card can’t be scored, choose “Set a price” on that card. The tab shows which scores would change before you save. Prices don’t change the rules, so recorded runs still work.

You can’t change parts written as code, such as what Rupture does. To offer a new kind of effect, add it to the [builder’s list](../cmd/cards/deeds.go).

Next, build a deck builder. Cards that are fair by themselves can make a deck that’s too strong or too weak together. A deck’s score needs to look at how its cards work together and how often you draw them, so adding up the cards’ scores isn’t enough.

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

[Example] `on_dodge` runs when a Blinded enemy misses. [Fleet Footwork](../sim/dodging.go) can prevent damage without triggering that hook.

### Stopping something

For a [move you can stop](../assets/content/README.md#stop-something), use a list with `stop()`. This lets the preview show the result without performing the action.

## The board

Check [which cards the stair can deal](../sim/stair_deal.go) before adding one to a dungeon. A card in a deck can still be ineligible. For example, the stair leaves out terrain and events that need a gamble or a card exchange.

[Board cards, stops and teams](../sim/content_delve.go) · [Arrival rules](../sim/delve_rules.go) · [Board actions in Lua](../sim/scripts_row.go)

## Rules for scripts

A preview may ask the same question several times. Keep [queries](../sim/scripts_game.go) free of changes to the game. The [script runner](../sim/scripts.go) limits what scripts can access and how long they run. Test each branch in a scenario. An error can stay hidden until the game takes that branch.
