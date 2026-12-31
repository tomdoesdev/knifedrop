# Add a card, enemy or chapter

All the game’s content is one Lua file, [core.lua](../assets/core/core.lua). We call it **Core**. What’s in it now is a small sample for trying out the engine, so replace it freely.

The [Lua reference](core-reference.md) lists every table, field, hook and operation. This guide covers how they fit together.

## Authoring with existing mechanics

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Authors combine existing operations in Lua. If something needs a new one, add a [general operation or hook in Go](#add-a-new-operation) that other content can use too.

A class or a whole chapter needs no Go. The [extension test](../engine/internal/run/extension_test.go) adds a class and a three-phase chapter in Lua, then plays to the boss.

1. Edit the pack in [Studio](#studio) or your own editor.
2. Load it. The loader checks names, references, costs, classes and chapters, and lists every mistake it finds.
3. Try the fight and the deal in Studio, then play it.
4. Run `mise run check`.

Use lower-case field names. Every name you refer to must be in the same file. The order of definitions doesn’t matter.

### Costs

| Write | What pays |
|---|---|
| `free` | Nothing |
| `any` | Any die |
| `high` | 4, 5 or 6 |
| `odd` or `even` | An odd or an even number |
| `5` | Only that number |
| `2-4` | A number in that range |
| `mark:ember` | A die with that mark |
| `any and any` | Two dice. You can join up to three costs with `and`. |
| `charge:8` | Any dice, one at a time, until they add up to 8 |

Set `mark` and `bonus` on a card to reward paying with a marked die without requiring it. [What a card can ask for](dice.md#what-a-card-can-ask-for).

### Cards

Set `damage`, `block` or both. A card with `class` belongs to that class. Leave it out for a neutral card. Give a card two `branches` to make it [upgradable](classes.md#upgrading-a-card).

| Field | What it does |
|---|---|
| `ranks` | The only ranks the card can reach |
| `bonusranks`, `rankbonus` | Extra damage in some ranks |
| `delay` | Put off the target’s move by this many turns |
| `interrupt` | Stop the target’s move, if the move allows it |
| `dispel` | End the target’s guard, if the guard allows it |
| `enchant` | Put this mark on another die you’ve rolled |
| `extradice` | Roll this many extra dice for the fight |
| `reveal`, `thenblock` | Offer three of these cards and keep one, then gain block |
| `effects` | Anything else, using [hooks](#effects-and-hooks) |

The game writes the card’s words from these fields, so they always match the rules.

### Effects and hooks

An effect says **when** it happens and **what** it does. Cards, dice, equipment, conditions and enemies can all have them.

```lua
effects = { { when = "turn", op = "block", amount = 2 } }
```

Each [hook](core-reference.md#hooks) allows one kind of operation. `power` changes a number, `prevent` stops a hit, and the rest make something happen afterwards. Dealing damage needs a target, so it only works on `played` and `hit`.

If plain data isn’t enough, name a function from `scripts` in place of `op`. It gets one number and returns an operation.

```lua
scripts = { thorns = function(damage) return { op = "damage", amount = 2 } end }
```

Set `aim = true` on a card if only its script needs a target.

A **condition** is an entry in `auras` with a name, a number of `turns` and effects. Use the operation `aura` to give it and `cleanse` to remove it. For now, only the player can have one.

### Enemies and their moves

An enemy goes through its list of `moves` in order and then starts again. Each move does one thing: strike, heal, guard an ally or summon.

| Field | What it does |
|---|---|
| `turns` | How many turns before it lands. 1 means the end of this turn. |
| `threshold` | How much damage breaks it. Leave it out if damage can’t. |
| `preventable` | An interrupt can stop it. |
| `guard`, `protection`, `duration` | The rank it guards, the share of damage it takes away as a percentage, and for how many turns. |
| `removable` | A card that dispels can end the guard. |
| `releases` | Breaking this move ends a guard this enemy already has up. |

`preventable` and `removable` are [separate choices](enemy-plan.md#stopping-a-taunt-or-ending-a-guard). A team in `encounters` has 1 to 6 enemies, from the front to the back.

### Classes

A class needs a name, health, a picture, a deck, an ability and exactly four dice. Its ability in `abilities` can `flip` or `rotate` a die. Set `cost` for the dice it works on, `charges`, and whether they `refresh` each `turn` or `fight`.

### Equipment and recipes

A piece in `gear` has a name, words to show and effects. A recipe names two pieces and the result. Give each pair only one recipe.

### Rooms and chapters

A room’s `kind` is `fight`, `chest`, `event`, `shop`, `smith`, `bargain`, `camp`, `mystery`, `portal` or `boss`. [What each one offers](dungeon.md#what-each-card-offers).

- A **bargain** needs a `reward` and a `maxcost`, the maximum health it takes at [maximum threat](threat.md#at-maximum-threat).
- A **mystery** lists its `outcomes`. It can’t turn into a Camp, a portal or a boss.
- A reward with a card must list one for every class.

A chapter has a name, a hall to fight in, a list of phases and the chapter it unlocks in `next`. Chapters form one line, with no branches or loops. `danger` lists the [steps of threat](threat.md#in-the-engine).

A phase lists the `cards` to deal and the three `opening` kinds you see first. Each phase before the last has exactly one portal. The last has exactly one boss, and a Camp in its opening. Neither exit can be in the opening.

Exploration items go in `tools`, with an `action` of `peek` or `swap`. List up to six in `belt`, in the order to show them.

## Checking a whole level

**[Agreed starting design](../DESIGN.md#designing-the-whole-table-decided).** Before showing a [phase](dungeon.md#phases-within-a-chapter), generate several complete deals for the three piles together, try different choices through each and select the best valid one.

**What the engine does now.** The [dealer](../engine/internal/dungeon/compare.go) makes 12 complete deals from the seed.

1. **Reject** a deal that breaks one of the phase’s `limits`, such as `shop = 1`. It counts the opening the player will see, so a mystery that becomes a shop counts as a shop.
2. **Score** the rest. The first three choices earn points for variety. `variety` sets how much that matters.
3. **Try some paths** to the exit, such as staying on one stack, taking turns or saving shops. `spacing` rewards meeting a team again after a different one.
4. **Try a swap** on each stack. `swaps` sets how much variety after that matters.
5. **Deal the best one.** The order never changes after that, unless the player changes it.

If a rule can never be met, the loader says so before you play. If all 12 deals fail, you see why the first one did.

**You can always reach the way out and a Camp.** That doesn’t depend on the score. You can clear or pass every card except the exit, and you can’t pass the exit. Camp is in the last opening, so no swap or shortcut gets round it.

**Still open.** The number of deals, how they’re scored and whether a shop the player saved should count later. A few sampled paths can’t prove that a level will be fun. [Ask players](plan.md#which-opportunities-are-worth-saving) what made them change plans.

## Studio

Run `mise run cards` to edit Core in a window, or `mise run cards-web` to use your browser. `mise run cards-app` builds an app for Finder. Build the app again after you change any Go code.

- **Forms** change the fields of something that already exists. They write each change at the end of the file, as a line you can read and tidy up later.
- **Edit Lua** changes the whole file. Use it for scripts and for anything new.
- **Validate** checks the draft with the game’s own loader.
- **Run trial** plays a fight and compares the deals for a phase. It never touches a save. It plays simply and gives up after 64 moves, so it can show you a problem but not that a fight is fair.
- **Save** writes the file. If the file has changed since you opened it, Studio stops and lets you copy your work first.

Trials also show a rough value for each card, from the numbers in [prices.lua](../cmd/studio/prices.lua). It leaves out how hard a card is to pay for, and says so when part of a card has no price. Treat it as a hint. You [play](plan.md) to decide whether a card is right.

## Add a new operation

Add a row to [the list of operations or hooks](../content/effects.go). The loader, the card’s words, Studio and the [Lua reference](core-reference.md) all read that list. Then write what it does in [the fight](../engine/internal/fight/reaction.go). Give it a price if a trial should count it.

Keep it general. If a rule belongs to a single item, put it in Lua.

For a new kind of cost, change [the one place that reads them](../content/cost.go). For a new class ability, change [the one that turns dice](../content/ability.go). Then run `mise run reference` to write the Lua reference again.

## Rules for scripts

A script gets one number and returns one operation. It can’t read the game, use a global, join strings or remember anything between calls. It stops after 50,000 instructions. If it fails, the whole move is undone. The [reader](../internal/luafile/table.go) enforces this.

These limits keep a run repeatable and catch mistakes. They don’t prove that a stranger’s script is safe to run. Loading other people’s packs is only a possibility for later.
