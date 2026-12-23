# Content in Lua

*Part of the [Knifedrop design](../DESIGN.md). Cards, items, abilities, and enemies are files that are quick to read and change, and not Go code. This is how to write them.*

**Goal:** adding or changing a card, item, ability, or enemy means editing a Lua file, and never the rules. Everything except the run of eight fights works this way now, including the test dungeon.

## The approach

**Data first, scripts second.** Most cards only need numbers, so they're plain data with no code in them. Only something unusual gets a Lua function.

| | Written as | Example |
|---|---|---|
| Ordinary cards and items | Fields | 6 damage. 7 block. Heal 12 |
| Unusual cards and items | A `play` function | Drag an enemy to the front |
| Passives, and items applied to gear | Fields, or functions the game calls at set moments | Attacks do 2 more damage. Heal 1 when you block |
| Enemies | A list of moves, with a function to choose between them if they need to think | Hit, hit, then daze |

- **One place for each number.** A card's text is written from its fields, so the two can't disagree.
- **Go still owns the rules:** turns, exertion, rows, weight, attention, and what can be played. It also names the few things the rules depend on, such as Strain, Exhaustion, Well Rested, and the idol.
- **It all ships in one file.** The Lua files are built into the program.

## What it looks like

All of these are in `sim/content/`. Every `.lua` file there is read when the game starts, so how you split them up is only for tidiness.

```lua
-- Plain data. The slot comes from the gear, and the text from the numbers.
card { id = "cleave", name = "Cleave", cost = 4, damage = 7, row = true }
card { id = "bash",   name = "Bash",   cost = 1, damage = 3, block = 3 }

gear {
  id = "rusty_sword", name = "Rusty sword", slot = "weapon",
  type = "sword", signature = "cleave", makes_way = "slash",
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
  id = "bandage", name = "Bandage", applies_to = { "offhand", "armour" },
  text = "apply to your shield or armour: its block cards also heal " .. healing,
  on_block = function(game) game:heal(healing) end,
}
```

### Fields

| Field | For | What it does |
|---|---|---|
| `id`, `name` | Everything | The `id` is what files and recordings use |
| `cost` | Cards | Exertion. Only negative cards can leave it out |
| `pay` | Cards | Health it costs, once, even if it happens twice. You can't play it with your last health |
| `loud` | Cards | Adds 1 attention when played |
| `long_reach` | Cards | Ignores enemies in the way |
| `clear` | Cards | Makes it a negative card, which can't be played, and says what it costs to get rid of: `{ attacks = 3 }` for attack cards costing that much in total, `{ cards = 1 }` for that many others you could play, or `{ unplayed = 2 }` for ending your turn with that many cards from your gear unplayed. Needs `text` |
| `lasts` | Cards | Stays in your deck from fight to fight. If you can play it, that uses it up for good |
| `choose` | Cards | Lets you choose one of at least two things: `{ find = 2, clear = 1, heal = 8 }`. `find` is cards from your draw pile, and `clear` is Strains. Its text is written for you |
| `stuck` | Negative cards | Stays in your hand when your turn ends |
| `no_breath` | Negative cards | While you hold it, leaving cards unplayed recovers nothing |
| `charges` | Items | How many uses it has, if it's more than one |
| `weight` | Items | 1 if left out |
| `reusable` | Items | Never runs out |
| `baggage` | Items | Can't be used in a fight, such as a ration. Needs `text`, unless it has `while_carried` or `rested` |
| `rested` | Baggage | How many Well Rested cards you get for eating it |
| `while_carried` | Items | Gives you an [aura](#while-you-carry-it) for as long as you have it |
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

### Gear

`gear` has an `id`, a `name`, a `slot`, and its list of `cards`. The first weapon and offhand are the starting ones. Weapons and offhands also have:

| Field | What it does |
|---|---|
| `type` | What classes know it as, such as `"sword"`. Everything of one type goes in the same slot |
| `signature` | The card no [technique](gear-and-deck.md#techniques-direction) can replace |
| `makes_way` | The plain card that a class card takes the place of |
| `found` | Nobody can start with it, so it's only in dungeons |

### Classes

```lua
class {
  id = "warlock", name = "Warlock", text = "Spends health, then steals it back",
  skills = {
    { type = "sword", card = "drain", techniques = { "blood_price", "wither", "siphon" } },
    -- and one for every other type
  },
}
```

- **`card`** is always on that type of gear in their hands. **`techniques`** are what they can learn to do with it.
- **Loading fails if a class is missing a type,** or if a card belongs to two classes, or to a class and some gear.
- **To add a type of gear,** every class needs a skill for it.

### What a script can do

`game:damage(target, n)`, `game:damage_row(target, n)`, `game:push(target)`, `game:drag(target)`, `game:grant(who, aura, n)`, `game:spend(who, aura, n)`, `game:cure(who, effect)`, `game:gain_block(n)`, `game:heal(n)`, `game:recover(n)`, `game:draw(n)`, `game:mend(who, n)`, `game:add_card(id)`, and `game:quiet_next_rummage()`, which is Pip's ability. `mend` heals anyone, up to their usual health. `add_card` puts a negative card in your discard pile until the fight ends. `who` is `target` or `game.you`, and `n` is 1 if left out for `grant` and `spend`. `spend` returns how many there were to use up. `cure` ends every aura with an effect. Auras can also use `game:hurt(who, n)`, for damage that isn't a hit. To add another action, put it in `actions` in `sim/scripts_game.go`.

## Adventurers

```lua
adventurer {
  id = "marta", name = "Marta", class = "guardian",
  belt = { "potion", "fireball", "flash_powder" },
  passive = "Attacks do 1 more damage for every 4 full pips",
  recovery = 1,
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", recover = 4 },
}
```

- **An ability works like a card.** It has the same effects and `play` script, and its text is written from the numbers in the same way. It can't be aimed at an enemy yet.
- **`class`** is one of the [classes](#classes).
- **`belt`** lists what they start with, which also decides how many belt slots they have.
- **`recovery`** is how much exertion they get back each turn, before counting unplayed cards.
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
| `front` | It has to be in the front row, or the [front two ranks](combat-prototype.md#ranks), and moves there first if it isn't. A step with `prepare` can have this too |
| `card` | Puts a negative card in your discard pile if any damage gets through, such as `"daze"` |
| `retreat` | Slips to the back row afterwards, or behind everyone in ranks |
| `aura` | Gives you a [condition](#auras) if any damage gets through. With `prepare` instead of damage, every other enemy gets it |
| `stacks` | How many of that aura. 1 if left out |
| `act` | A [script](#moves-with-scripts) for anything else. Works with `prepare` too. Needs `text` |

### Moves with scripts

```lua
{ damage = 7, front = true, text = "heals for what gets through",
  act = function(game, me, through) game:mend(me, through) end },
{ prepare = "digs up a grave", text = "a Skeleton joins",
  act = function(game) game:summon("skeleton") end },
```

- **`through`** is how much damage got past your block.
- **`text` is shown in its plan,** so you always know what's coming. Damage from an attack belongs in `damage`, so the plan always has the right number.
- **It runs last,** apart from `retreat`. If something has already killed the enemy, it doesn't run.
- **`game:summon(id)`** is only for these scripts. Whoever joins waits until the next turn, so you see its plan first. It returns `false` if there's no room.
- The Ghoul and Gravedigger use these. Both are **[Example]**s.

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
- The Stalker is an **[Example]**.

## Auras

[Auras](auras.md) are conditions, such as burning. **An effect says what happens. An aura says how much, and for how long.** They're in `effects.lua` and `auras.lua`, which are always read first, in that order.

```lua
effect { id = "burning",   name = "Burning",   text = "{n} damage a turn", on_turn = "damage" }
effect { id = "screaming", name = "Screaming", text = "screams for {n} attention", on_applied = "attention" }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }

aura { id = "immolated",   name = "Immolated",   lasts = 3,        effects = { burning = 2, screaming = 1 } }
aura { id = "off_balance", name = "Off balance", spent_by = "hit", effects = { exposed = 3 } }
```

**The number after each effect is its strength,** for each stack. It's `{n}` in the effect's text, and what its hooks use. An aura's text is written from its effects.

### Effects

| Field | What it does |
|---|---|
| `text` | What to tell the player. `{n}` becomes the strength |
| `adds` | Adds the strength to a number: `damage_taken` by every hit on them, or `damage_dealt` by theirs. On you, that's attacks from your gear, not items. `max_health_lost` takes a percentage off your maximum health, but does nothing to enemies |
| `loses_turn` | They lose their next action. Only for enemies |
| `marker` | It does nothing itself, because something else looks for it |
| Any [hook](#hooks) | Something happens at that moment |

Effects happen in the order they're written in the file.

### Auras

| Field | What it does |
|---|---|
| `effects` | Which ones, and how strong. `true` means 1 |
| `lasts` | How many of your turns. If it's left out, time doesn't end it |
| `spent_by` | What uses up a stack: `"hit"`, or `"lost_turn"` |
| `held` | Ends when the enemy who gave it dies |
| `ends` | Makes it outlast the fight: until you `"rest"`, or for the rest of the `"run"`. It can't have `lasts`, `held`, or a removal hook |
| `max_stacks` | The most that count. 1 if left out |
| `card`, and `text` | Each stack puts this negative card in your deck as a fight starts. The aura has to outlast a fight, or come from something you carry |
| Any [hook](#hooks), and `text` | For something only this aura does |

### Hooks

`before_applied`, `on_applied`, `on_turn`, `before_removed`, and `after_removed`. [Auras](auras.md#when-things-can-react) explains when each one happens.

**A hook can be a word or a script.** The words are `"damage"` and `"attention"`, and they use the effect's strength. To add another, put it in `deeds` in `sim/grants.go`.

```lua
effect {
  id = "explosive", name = "Explosion", text = "then {n} damage",
  before_removed = function(game, who, aura)
    if aura.why == "time" then game:hurt(who, aura.amount) end
  end,
}
```

- **`who`** is whoever has the aura.
- **`aura`** has `stacks`, `amount` (the strength for every stack), and `why` when it's being removed: `"time"`, `"spent"`, `"cured"`, `"death"`, `"giver_died"`, or `"dropped"`.
- **`before_applied` is a question,** so it can only look, and has to return `true` or `false`. It can't be a word.
- **Auras that keep setting each other off** stop the game, and say which one it was.

### While you carry it

An item with `while_carried` gives you an aura for as long as you have it, wherever it is in your pack or your deck.

```lua
item { id = "seers_gem", name = "Seer's gem", baggage = true, while_carried = "true_sight" }
```

The aura can't run out or be used up.

## Dungeons

A dungeon is a plan for each floor. It says what should be there, and `dig.go` draws a new layout from the run's seed. The prototype has one, in `dungeons.lua`. **[Example]**

```lua
dungeon {
  id = "cellars", name = "The old cellars",
  floors = {
    {
      name = "Vault", packs = 4, loot = 4, shrine = true,
      enemies = { { "skeleton", "archer" }, { "stalker" } },
      items = { "ration", "potion", "potion" },
      locked = { "idol" }, guards = { "ogre", "archer" }, hidden = { "fireball" },
    },
  },
}
```

| Part | What it does |
|---|---|
| `packs`, `enemies` | How many packs to put here, and which to choose from. About half of them are asleep |
| `loot`, `items` | How many items to leave lying around, and which to choose from. Listing one twice makes it likelier |
| `always` | Items that are always here somewhere |
| `locked`, `guards` | Items behind an iron door, and who's asleep in there with them. A key is always somewhere else on the floor |
| `hidden` | Items behind a fake wall. Make sure there's a way to see through it somewhere |
| `gear` | One of these is lying around |
| `shrine` | Whether there's a shrine |

- **Everyone lines up by themselves.** Anyone with a move that needs the front row starts there, and everyone else starts at the back.
- **A test tries hundreds of seeds,** to make sure that everything can be reached, and that there's more than one way round.

## The row

A dungeon can also be [a row of cards](combat-prototype.md#the-row). These are in `delve.lua`, with a comment above each group. There are no scripts in them: **what a card does to a fight is always an [aura](#auras)**, so a new one never needs new combat rules.

```lua
delve_card {
  id = "rats", name = "Rats", kind = "monster", grows = "round", becomes = "trinket",
  enemies = { { "rat", "rat" }, { "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat" } },
  loves_treasure = "greedy",
  merged = { { name = "Pack of Rats", aura = "swarming", joined_by = { "rat" } } },
}
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", aura = "led" }
delve_ground { id = "floor", name = "Loose Floor", kind = "bane", aura = "off_balance" }
```

| Kind | What it is |
|---|---|
| `delve_card` | Anything that can be in the row, or on top of something in it |
| `delve_pair` | What fighting two kinds of monster together does, and to which of them |
| `delve_ground` | What can be in the background of an empty place: a `bane` or a `boon` |
| `delve` | A dungeon: its `keeper`, the `nasty` cards that threat adds, what you `pack` and have on your `belt`, the items you can find, and its `levels` |

**A list of three numbers is for a card at levels 1, 2, and 3.** These are the fields of a `delve_card` that reach into a fight:

| Field | What it does |
|---|---|
| `enemies` | Who you fight, with a list for each level. Only for monsters and Keepers |
| `merged` | What two of them become, then three: a `name`, an `aura`, its `stacks`, and who else is `joined_by` |
| `beside_monsters` | The aura that monsters beside this card start with |
| `loves_treasure` | The aura this monster gets, once for each treasure beside it |
| `monsters_get`, `you_get` | The aura a tool gives to the monsters it's on, or to you |
| `aura` | One you get straight away. It has to outlast a fight |
| `noisy` | Monsters beside it count as a level higher |

## Two kinds of script

| Kind | Functions | Can |
|---|---|---|
| **Actions** | `play`, `on_block`, `act`, and every hook except `before_applied` | Read the fight, and change it |
| **Questions** | `attack_bonus`, `choose`, `before_applied` | Only read it |

Questions get asked at any time, even just to draw a card on the page, so they can't be allowed to change anything.

**Both can read** `game.round`, `game.health`, `game.max_health`, `game.block`, `game.exertion`, `game.strains`, and `game.winded`, and use `math.floor`. They can also count someone's aura with `game:stacks(who, aura)`, or look for an effect with `game:has(who, effect)`, where `who` is `target`, `game.you`, or `me`. **Look for the effect if you can,** so it works wherever it came from. **Nothing hidden from the player is ever added to this list,** such as the draw pile, so enemies can't cheat.

## Rules for scripts

- **They ask, and Go does it.** Everything a script does goes through `game`, so it makes events, and can be tested and replayed.
- **They remember nothing.** A script can read a number or some text from outside its function, but can't change it, and can't use a table from outside at all. Otherwise replays would drift, and working out what a card would do could change the real fight.
- **They can't reach anything else:** no files, clock, random numbers, or `pairs`, which has no promised order. If a card needs luck, `game` will offer it from the fight's seed.
- **They have to end.** A script that runs for more than 100,000 instructions is stopped, and named in the error. It counts instructions instead of time, so it's the same on every computer.
- **Mistakes stop the game from starting.** An unknown field, a missing name, or gear that lists a card that doesn't exist is an error that says where to look, such as `weapons.lua:7: card "slash": damge isn't something this can have`. A script that goes wrong while you play also stops the game, so **play each new script in a headless fight**.

## Left for later

- **The run of eight fights, starting packs, and who ambushes you** are still in Go, in `encounters.go`, `items.go`, and `run.go`. Moving them has to leave the game playing exactly the same: run every scenario before and after, recorded runs included.
- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as on how much memory a script can use.
