# Authoring content

Give lasting behavior an aura. Use a hook when something happens. Prefer a shared effect such as Fierce and a list of deeds. Use a function for a calculation. Look up effects with `game:has` so a different source works too. If a moment is missing, add a general hook. Keep single-item flags, stats and formulas out of Go.

The [Lua reference](../assets/content/README.md) lists calls and arguments. [Reference tests](../sim/reference_test.go) compare it to the registered API. The loader reports a file and line for bad definitions. Run `mise run headless -- scenarios/equipment-buckler.jsonl` to exercise a hook.

## Where everything goes

Group a talent, enemy or item with its own support cards and effects. Keep shared conditions in [conditions](../assets/content/conditions/). Files load in path order. Cross-file references work in either direction. Use `after` for effects whose relative order matters.

### Adding an ability

| To add | Write | And name it in |
|---|---|---|
| A card for a talent | A `card`, next to the talent | The talent's `cards` or `swaps` |
| A talent | A `talent`, and an `effect` if it needs a new one | The keystone's `majors` or `paths`, or `minors` in `tree.lua` |
| A keystone | A file in the tree's folder | `keystones` in `tree.lua` |
| A tree | A folder in `talents/`, with a `tree.lua` | Nothing |
| A card for anyone to find | A `card` with `suits`, in `cards/unknown_memories.lua` | Nothing |
| Equipment | A file in `items/` | `finds` in `dungeons.lua` |
| An enemy | An `enemy`, in the file for its kind | That file's `enemies` lists |
| A card on the board | A `delve_card`, in `monsters/` or `board/` | A `deck` in `dungeons.lua` |

**A card can have its own moves,** such as a swing for each blow, or a finisher. They're in Lua too, but not in this folder. [How you move](look/building.md#how-you-move) explains them.

### Fields

`mise run fields` lists the top-level fields and types the readers request when loading the shipped definitions. This includes optional fields and depends on which branches those definitions exercise. Use the readers below for nested fields and constraints.

| Definition | Reader and validation | Working example |
|---|---|---|
| Combat cards | [Cards](../sim/content_cards.go), [traps](../sim/content_traps.go) | [Bare hands](../assets/content/talents/bare_hands.lua) |
| Equipment | [Items](../sim/content_items.go) | [Buckler](../assets/content/items/buckler.lua) |
| Talent paths and swaps | [Talents](../sim/content_talents.go) | [Striker](../assets/content/talents/brawler/striker/striker.lua) |
| Chains | [Chains](../sim/content_chains.go) | [Boxer](../assets/content/talents/brawler/striker/boxing.lua) |
| Adventurers and enemy plans | [People](../sim/content_people.go) | [Adventurers](../assets/content/adventurers.lua), [Rats](../assets/content/monsters/rats.lua) |

### Card descriptions

Use a placeholder once for the quantity and its unit. `critical` shows the positional bonus separately. Use `{range}` to include ranks in the main sentence instead. See [Jab](../assets/content/talents/brawler/striker/boxing.lua), [placeholder resolution](../sim/descriptions.go), [live values](../sim/descriptions_test.go) and [writing for players](writing.md).

### Deeds

[Combat deeds](../sim/content_deeds.go) determine aiming, signs and generated text. Use [board deeds](../sim/content_delve_deeds.go) outside a fight.

## Enemies

Use a plan for a cycle and `choose` for a decision. [Enemy tests](../sim/content_test.go) cover first moves, memory, summons and moves that use scripts.

## Auras

[Effects, stacking and duration](../sim/content_auras.go) · [sources](../sim/grants.go) · [hooks and markers](../sim/content_policy_test.go) · [design intent](auras.md)

### Signs

Supply `signs` when the engine cannot infer them from deeds. Each string is a line. Put the quantity before its symbol. Use `n` for strength and `>` between a condition and its result. [Sign tests](../sim/signs_test.go) check coverage. Type `signs` in the terminal to inspect a fight.

### Moments

[Moment definitions](../sim/moments.go) name each hook and the meaning of its amount. [Lifecycle tests](../sim/auras_test.go) cover expiry, removal and reapplication.

### Stopping something

Use [stoppable moments](../assets/content/README.md#stop-something) with a list containing `stop()`. The preview must recognize a stop without executing an action.

## The board

[Cards, stops, teams and dungeons](../sim/content_delve.go) · [arrival rules](../sim/delve_rules.go) · [Lua callbacks](../sim/scripts_row.go) · [stair restrictions](../sim/stair_deal.go)

## Rules for scripts

Queries may run repeatedly during previews. [The sandbox](../sim/scripts.go) restricts state and counts instructions so replay stays deterministic. [The API](../sim/scripts_game.go) separates read-only questions from actions. Exercise callbacks in a scenario because a bad branch can fail only when it runs.

## Left for later

- **Some numbers are still in Go:** how much experience brings back a memory, how much threat resting or preparing equipment adds, and what each threat level changes.
- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as on how much memory a script can use.
