# Content in Lua

*Part of the [Knifedrop design](../DESIGN.md). Cards, items, abilities, and enemies are moving out of the Go code and into files that are quick to read and change. This is how to write them, and the plan for the rest.*

**Goal:** adding or changing a card, item, ability, or enemy means editing a Lua file, and never the rules. Everything except the fights themselves works this way now.

## The approach

**Data first, scripts second.** Most cards only need numbers, so they're plain data with no code in them. Only something unusual gets a Lua function.

| | Written as | Example |
|---|---|---|
| Ordinary cards and items | Fields | 6 damage. 7 block. Heal 12 |
| Unusual cards and items | A `play` function | Drag an enemy to the front |
| Passives, and items applied to gear | Fields, or functions the game calls at set moments | Attacks do 2 more damage. Heal 1 when you block |
| Enemies | A list of moves, with a function to choose between them if they need to think | Hit, hit, then daze |

- **One place for each number.** A card's text is written from its fields, so the two can't disagree.
- **Go still owns the rules:** turns, exertion, rows, weight, attention, and what can be played. It also names the few things the rules depend on, such as Fumble, Daze, rations, and the idol.
- **It all ships in one file.** The Lua files are built into the program.

## What it looks like

All of these are in `sim/content/`. Every `.lua` file there is read when the game starts, so how you split them up is only for tidiness.

```lua
-- Plain data. The slot comes from the gear, and the text from the numbers.
card { id = "cleave", name = "Cleave", cost = 4, damage = 7, row = true }
card { id = "bash",   name = "Bash",   cost = 1, damage = 3, block = 3 }

gear {
  id = "rusty_sword", name = "Rusty sword", slot = "weapon",
  cards = { "slash", "slash", "cleave", "fumble" },
}

-- Something unusual, so it needs a script and its own text.
item {
  id = "hook", name = "Grappling Hook", reusable = true, targeted = true,
  text = "drag an enemy to the front, reusable",
  play = function(game, target) game:drag(target) end,
}

-- Applied to gear. The game calls on_block whenever that gear's cards block.
local healing = 1
item {
  id = "bandage", name = "Bandage", attention = 1, applies_to = { "offhand", "armour" },
  text = "apply to your shield or armour: its block cards also heal " .. healing,
  on_block = function(game) game:heal(healing) end,
}
```

### Fields

| Field | For | What it does |
|---|---|---|
| `id`, `name` | Everything | The `id` is what files and recordings use |
| `cost` | Cards | Exertion. Only negative cards can leave it out |
| `loud` | Cards | Adds 1 attention when played |
| `long_reach` | Cards | Ignores enemies in the way |
| `negative` | Cards | Can't be played. Needs `text`. How to clear it is still a rule in Go |
| `attention` | Items | What it costs to take from the satchel |
| `weight` | Items | 1 if left out |
| `reusable` | Items | Goes to the discard pile, not the graveyard |
| `baggage` | Items | No use in a fight, such as a ration. Needs `text` |
| `damage`, `row` | Both | Damage to one enemy, or to its whole row |
| `push` | Both | Pushes the enemy back a row |
| `block`, `heal`, `draw` | Both | How much |
| `recover` | Both | Lowers your exertion |
| `applies_to` | Items | The slots it can go on: `weapon`, `offhand`, `armour`, or `charm`. Needs `text` |
| `attack_bonus`, `on_block` | Applied items | What it does while it's applied |
| `play` | Both | A script, which runs after any other effects. Needs `text` |
| `aura`, `stacks` | Both | Gives a [condition](#auras) to every enemy it hits, or to you if it isn't aimed. 1 stack if left out |
| `targeted` | Both | Makes you choose an enemy. Damage and pushing already do |
| `text` | Both | Only where the table says so. The rest is written for you |

Effects always happen in this order: damage, push, block, heal, recover, draw, aura. **A card you aim is an attack,** so oil helps it and it can clear a Fumble. **A card with `block` is a block card,** so a bandage helps it.

`gear` has an `id`, a `name`, a `slot`, and its list of `cards`. The first weapon and offhand are the starting ones.

### What a script can do

`game:damage(target, n)`, `game:damage_row(target, n)`, `game:push(target)`, `game:drag(target)`, `game:grant(who, aura, n)`, `game:spend(who, aura, n)`, `game:gain_block(n)`, `game:heal(n)`, `game:recover(n)`, `game:draw(n)`, and `game:snatch_next_item()`, which is Pip's ability. `who` is `target` or `game.you`, and `n` is 1 if left out. `spend` returns how many there were to use up. To add another action, put it in `actions` in `sim/content.go`.

## Adventurers

```lua
adventurer {
  id = "marta", name = "Marta",
  belt = { "potion", "fireball", "flash_powder" },
  passive = "Attacks do 1 more damage for every 3 full pips",
  attack_bonus = function(game) return math.floor(game.exertion / 3) end,
  ability = { name = "Deep breath", recover = 4 },
}
```

- **An ability works like a card.** It has the same effects and `play` script, and its text is written from the numbers in the same way. It can't be aimed at an enemy yet.
- **`belt`** lists what they start with, which also decides how many belt slots they have.
- **`attack_bonus`** is optional. It gives the extra damage for each attack.
- The first adventurer in the file is the default.

## Enemies

```lua
enemy {
  id = "ogre", name = "Ogre", health = 46, fixed_start = true,
  plan = {
    { prepare = "raises its club" },
    { damage = 18, front = true },
  },
}
```

**An enemy repeats its `plan` in order.** It starts from a random step, unless it has `fixed_start`. Each step has either `damage` or `prepare`, which only warns you about what's next. A step with damage can also have:

| Field | What it does |
|---|---|
| `front` | It has to be in the front row, and moves there first if it isn't. A step with `prepare` can have this too |
| `daze` | Adds a Daze to your discard pile if any damage gets through |
| `retreat` | Slips to the back row afterwards |
| `aura` | Gives you a [condition](#auras) if any damage gets through. With `prepare` instead of damage, every other enemy gets it |

### Enemies that think

Give each step a `name`, and add a `choose` function that returns one:

```lua
enemy {
  id = "stalker", name = "Stalker", health = 16,
  plan = {
    { name = "pounce", damage = 14, front = true },
    { name = "circle", damage = 4 },
  },
  choose = function(game, me)
    if game.winded then return "pounce" end
    return "circle"
  end,
}
```

- **It chooses as your turn starts,** after your bar recovers, so it judges exactly what you can see. The plan it shows then stays the same until it acts.
- **It only chooses again once it has used the last one up.** Moving it away delays its attack, but doesn't cancel it.
- **`me`** has `health`, `max_health`, `in_front`, and `last`, which is the name of its last step, or `nil` at first.
- The Stalker is an **[Example]**, and isn't in any of the five fights yet.

## Auras

[Auras](auras.md) are conditions, such as burning. They're in `auras.lua`, which is always read first.

```lua
aura { id = "burning",     name = "Burning",     hurts = 2, lasts = 3 }
aura { id = "off_balance", name = "Off balance", damage_taken = 3, spent_when_hit = true }
aura { id = "inspired",    name = "Inspired",    damage_dealt = 2, held = true }
```

| Field | What it does, for each stack |
|---|---|
| `damage_dealt` | Their hits do more. On you, that's attacks from your gear, not items |
| `damage_taken` | Every hit on them does more |
| `hurts` | They lose health as each of your turns starts, whatever block there is |
| `loses_turn` | They lose their next action, which uses up a stack. Only for enemies |
| `max` | The most stacks that count. 1 if left out |
| `lasts` | How many of your turns it lasts. The whole fight if left out |
| `spent_when_hit` | Each hit uses up a stack |
| `held` | Ends when the enemy who gave it dies |

## Two kinds of script

| Kind | Functions | Can |
|---|---|---|
| **Actions** | `play`, `on_block` | Read the fight, and change it |
| **Questions** | `attack_bonus`, `choose` | Only read it |

Questions get asked at any time, even just to draw a card on the page, so they can't be allowed to change anything.

**Both can read** `game.round`, `game.health`, `game.max_health`, `game.block`, `game.exertion`, `game.overexertion`, and `game.winded`, and use `math.floor`. They can also count someone's aura with `game:stacks(who, aura)`, where `who` is `target`, `game.you`, or `me`. **Nothing hidden from the player is ever added to this list,** such as the draw pile, so enemies can't cheat.

## Rules for scripts

- **They ask, and Go does it.** Everything a script does goes through `game`, so it makes events, and can be tested and replayed.
- **They remember nothing.** A script can read a number or some text from outside its function, but can't change it, and can't use a table from outside at all. Otherwise replays would drift, and the bot's imagined fights would affect the real one.
- **They can't reach anything else:** no files, clock, random numbers, or `pairs`, which has no promised order. If a card needs luck, `game` will offer it from the fight's seed.
- **Mistakes stop the game from starting.** An unknown field, a missing name, or gear that lists a card that doesn't exist is an error that says where to look, such as `weapons.lua:7: card "slash": damge isn't something this can have`. A script that goes wrong while you play also stops the game, so **play each new script in a headless fight**.

## Build order

| Step | Move | Done when |
|---|---|---|
| **1. Cards and gear** (built) | The loader, and every gear and negative card | There are no gear cards in Go |
| **2. Items** (built) | Every item, including ones applied to gear | Oil and bandages aren't mentioned in the rules |
| **3. Adventurers** (built) | Passives and abilities, and `game` fields scripts can read, such as `game.exertion` | A new adventurer needs no Go |
| **4. Enemies** (built) | Their moves as data, and an optional `choose` function for ones that think | One enemy picks its move by looking at the fight |
| **5. Fights and packs** | The five fights, starting packs, and who ambushes you | A new fight needs no Go |

**Every step has to leave the game playing exactly the same.** Before and after, compare a fingerprint of thousands of random runs, the bot's report, and every recording. New content comes afterwards, on its own.

## Left for later

- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as stopping a script that never ends.
