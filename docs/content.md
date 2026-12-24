# Content in Lua

*Part of the [Knifedrop design](../DESIGN.md). Cards, talents, items, abilities, and enemies are files that are quick to read and change, and not Go code. This is how to write them.*

**Goal:** adding or changing a card, talent, item, ability, or enemy means editing a Lua file, and never the rules. All of the prototype's content works this way.

## The approach

**Data first, scripts second.** Most cards only need numbers, so they're plain data with no code in them. Only something unusual gets a Lua function.

| | Written as | Example |
|---|---|---|
| Ordinary cards and items | Fields | 6 damage. 7 block. Heal 12 |
| Unusual cards and items | A `play` function | Damage equal to your exertion |
| Passives | Text, and a function the game asks for a number | Attacks do more damage the more tired you are |
| [Talents](#talents-and-trees) | The cards they give you, and effects, as an [aura](#auras) has | 3 Lightning. Breaking an attack lowers your exertion |
| Enemies | A list of moves, with a function to choose between them if they need to think | Hit, hit, then daze |

- **One place for each number.** A card's text is written from its fields, so the two can't disagree.
- **Go still owns the rules:** turns, exertion, ranks, threat, and what can be played. It also names the few things the rules depend on, such as Strain, Exhaustion, and Well Rested.
- **The Lua files ship next to the program,** and are read when it starts. [Shipping the game](tech.md#shipping-the-game-decided) has the details.

## What it looks like

All but the last of these are in `assets/content/`. Every `.lua` file there is read when the game starts, so how you split them up is only for tidiness.

```lua
-- Plain data. The text comes from the numbers.
card { id = "roundhouse", name = "Roundhouse", cost = 4, damage = 7, sweeps = true }
card { id = "headbutt",   name = "Headbutt",   cost = 1, damage = 3, block = 3, delay = true }

-- What puts them in your deck.
talent { id = "gathering_storm", name = "Gathering storm", cards = { "lightning" }, effects = { gathering = 3 } }

-- An item. What it does in the row is a delve_card, in delve.lua.
item { id = "rope", name = "Rope", drag = true }

-- Something unusual, so it needs a script and its own text.
card {
  id = "vent", name = "Vent", cost = 1, targeted = true,
  text = "damage equal to your exertion",
  play = function(game, target) game:damage(target, game.exertion) end,
}
```

### Fields

| Field | For | What it does |
|---|---|---|
| `id`, `name` | Everything | The `id` is what files and recordings use |
| `cost` | Cards | Exertion. Only negative cards can leave it out |
| `pay` | Cards | Health it costs, once, even if it happens twice. You can't play it with your last health |
| `loud` | Cards | Adds 1 threat when played |
| `long_reach` | Cards | Ignores enemies in the way |
| `clear` | Cards | Makes it a negative card, which can't be played, and says what it costs to get rid of: `{ attacks = 1 }` for that many attacks, `{ cards = 1 }` for that many others you could play, or `{ unplayed = 2 }` for ending your turn with that many of your own cards unplayed. Needs `text` |
| `lasts` | Cards | Stays in your deck from fight to fight. If you can play it, that uses it up for good |
| `ground` | Cards | It comes from [the ground you're fighting on](combat-prototype.md#cards-from-the-ground), so it's gone once you've used it. Only an aura's `cards` can put it in your deck |
| `catches` | Ground cards | Makes it a bad one: what it does if you're still holding it when your turn ends. `{ damage = 4 }`, `{ threat = 3 }`, or `{ aura = "off_balance" }`, or several. It can't do anything else |
| `strikes` | Your cards | Makes it a [strike](combat-prototype.md#cards-you-put-in-the-line), which lands on a rank next turn: `{ damage = 10 }`, an `aura`, or both. It can't do anything else |
| `stands` | Your cards | Makes it stand in an empty rank, and do this to the ranks either side each turn. It's written the same way, and can't do anything else |
| `springs` | Ground cards | Lets you set it in an empty rank: what it does to whoever you move there, with `damage`, an `aura`, or both. Only for a card you can aim |
| `choose` | Cards | Lets you choose one of at least two things: `{ find = 2, clear = 1, heal = 8 }`. `find` is cards from your draw pile, and `clear` is Strains. Its text is written for you |
| `breaks_chains` | Negative cards | Clearing it breaks any [chain](#chains) you've started |
| `no_breath` | Negative cards | While you hold it, leaving cards unplayed recovers nothing |
| `charges` | Items | How many uses it has, if it's more than one |
| `baggage` | Items | Can't be used in a fight, such as a ration. Needs `text`, unless it has `rested` |
| `rested` | Baggage | How many Well Rested cards you get for eating it |
| `damage`, `sweeps` | Both | Damage to one enemy, or also to the ranks either side |
| `hits` | Both | Does its damage this many times, at least 2, as [separate blows](combat-prototype.md#several-blows). Can't be used with `sweeps` |
| `slip` | Cards | Makes someone [miss you](combat-prototype.md#slipping-an-attack). Can't be part of an attack |
| `sidestep` | Cards | Pushes back anyone else in the front two ranks. Can't be part of an attack either |
| `push`, `drag` | Both | Pushes the enemy back, or brings it to the front |
| `delay` | Both | [Delays](combat-prototype.md#clocks) what the enemy is doing by a turn |
| `block`, `heal`, `draw` | Both | How much |
| `recover` | Both | Lowers your exertion |
| `play` | Both | A script, which runs after any other effects. Needs `text` |
| `aura`, `stacks` | Both | Gives a [condition](#auras) to every enemy it hits, or to you if it isn't aimed. 1 stack if left out |
| `everyone` | Both | Gives the `aura` to every enemy in the line, without aiming |
| `targeted` | Both | Makes you choose an enemy. Damage, moving, and delaying already do |
| `text` | Both | Only where the table says so. The rest is written for you |

Effects always happen in this order: damage, delay, push, drag, block, heal, recover, draw, aura. **A card you aim at an enemy is an attack, unless it's from the ground, or has `slip` or `sidestep`,** so oil helps it and it can clear a Fumble. A strike isn't one, because it's aimed at a rank.

### Talents and trees

[Talents](talents.md) explains how they work.

```lua
tree {
  id = "brawler", name = "Brawler", text = "The more tired you are, the more dangerous you get",
  keystones = { "boxer", "heavy_hands", "grappler" },   -- choose one of these first
  minors = { "warmed_up", "grudge" },                   -- anyone in the tree can have these
}

talent {
  id = "boxer", name = "Boxer",
  swaps = { punch = "jab", brace = "slip" },            -- every Punch becomes a Jab
  cards = { "flurry_of_blows", "flurry_of_blows" },
  effects = { relentless = 2 },
  majors = { "worked_up", "second_wind", "combination" },
  paths = {
    worked_up = { "toe_to_toe", "never_still", "keep_going" },
    -- and so on, for every major that isn't the last
  },
}

talent { id = "worked_up", name = "Worked up", effects = { worked_up = 1 } }
```

| Field | For | What it does |
|---|---|---|
| `keystones`, `minors` | Trees | The talents in it. `minors` can be left out |
| `cards` | Talents | What it adds to your deck for the rest of the run |
| `effects` | Talents | What it does in every fight, written like an [aura's](#auras). A keystone's only count if it's your first one |
| `swaps` | Keystones | Which of your starting cards turn into others. Only for your first one |
| `majors` | Keystones | The first majors it offers |
| `paths` | Keystones | What each major leads to. There have to be enough to fill all your room for majors |

- **Where a talent is listed is what makes it a keystone, a major, or a minor.** Nothing in the talent itself says so. Several keystones in a tree can lead to the same major.
- **A talent needs `cards`, `effects`, or `swaps`,** and its text is written from them.
- **With `effects`, it becomes an aura with the same `id`,** which you have in every fight. So the rules never look for a talent, only for its effect.
- **An effect that changes a rule is a `marker`,** and `talent_rules.go` in `sim/` is what it does. That's the only part of a new talent that might need Go. If its cards and effects already exist, it's only Lua.
- **`bare_hands` is the talent everyone starts with.** It's the only one that isn't in a tree.
- **Loading fails** if a talent is in two places, or isn't in a tree, or if nothing gives you a card, or lets you [earn](#chains) it. It also fails if a path stops too early, comes back to a major it's already been through, or has something that nothing leads to.

### Chains

[Chains](combat.md#chains-direction) explains how they work.

```lua
chain { id = "one_two", name = "One-two", cards = { "jab", "flurry_of_blows" }, earns = "uppercut" }
```

- **`cards` are played in that order,** and there have to be at least two. Each one's text says what the chain is.
- **`earns` is written like any other card of yours.** Only a chain can give it to you, so it's gone when your turn ends. If it should always be free, give it `long_reach` as well as no cost, or enemies in the way still add to it.
- **Loading fails** if no talent gives you one of the `cards`, or if one gives you what it earns.

### What a script can do

`game:damage(target, n)`, `game:sweep(target, n)`, `game:push(target)`, `game:drag(target)`, `game:delay(target)`, `game:grant(who, aura, n)`, `game:spend(who, aura, n)`, `game:cure(who, effect)`, `game:gain_block(n)`, `game:heal(n)`, `game:recover(n)`, `game:tire(n)`, `game:draw(n)`, `game:mend(who, n)`, `game:add_card(id)`, and `game:free_belt()`, which is Pip's ability. `mend` heals anyone, up to their usual health. `tire` raises your exertion, but never past the end of the bar. `add_card` puts a negative card in your discard pile until the fight ends. `who` is `target` or `game.you`, and `n` is 1 if left out for `grant` and `spend`. `spend` returns how many there were to use up. `cure` ends every aura with an effect. Auras can also use `game:hurt(who, n)`, for damage that isn't a hit. To add another action, put it in `actions` in `sim/scripts_game.go`.

## Adventurers

```lua
adventurer {
  id = "marta", name = "Marta", tree = "brawler",
  belt = { "potion", "rope", "fireball" },
  passive = "Attacks do 1 more damage for every 4 full pips",
  recovery = 1,
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", recover = 4 },
}
```

- **An ability works like a card.** It has the same effects and `play` script, and its text is written from the numbers in the same way. It can't be aimed at an enemy yet.
- **`tree`** is the [tree](#talents-and-trees) that's open when they wake up.
- **`belt`** lists the row's tools they start with, which also decides how many belt slots they have.
- **`recovery`** is how much exertion they get back each turn, before counting unplayed cards.
- **`attack_bonus`** is optional. It gives the extra damage for each attack.
- The first adventurer in the file is the default.

## Enemies

```lua
enemy {
  id = "ogre", name = "Ogre", health = 46, fixed_start = true,
  plan = {
    { damage = 24, front = true, turns = 3, breaks = 30, winds_up = "raises its club" },
  },
}
```

**An enemy repeats its `plan` in order.** It starts from a random step, unless it has `fixed_start`. Each step has either `damage`, or `prepare` for something that does none, such as calling for help. It can also have the fields below, but `card` and `retreat` need damage.

| Field | What it does |
|---|---|
| `turns` | How long it takes to land, from 2 to 4. It lands the same turn if this is left out. A step with this needs `breaks` and `winds_up` too |
| `breaks` | How much damage from hits [breaks](combat-prototype.md#clocks) it. It has to be less than the enemy's health |
| `winds_up` | What it looks like while you wait, such as "raises its club" |
| `front` | It has to be in the [front two ranks](combat-prototype.md#ranks), and moves there first if it isn't |
| `card` | Puts a negative card in your discard pile if any damage gets through, such as `"daze"` |
| `retreat` | Slips behind everyone afterwards |
| `aura` | Gives you a [condition](#auras) if any damage gets through. With `prepare` instead of damage, every other enemy gets it |
| `stacks` | How many of that aura. 1 if left out |
| `act` | A [script](#moves-with-scripts) for anything else. Needs `text` |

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

- **It chooses as your turn starts,** after your bar recovers, so it judges exactly what you can see. The plan it shows then stays the same until it lands, or you break it.
- **It only chooses again once it has used the last one up.** Moving it away stops its clock, but doesn't cancel anything.
- **`me`** has `health`, `max_health`, `in_front`, and `last`, which is the name of its last step, or `nil` at first.
- The Stalker is an **[Example]**.

## Auras

[Auras](auras.md) are conditions, such as burning. **An effect says what happens. An aura says how much, and for how long.** They're in `effects.lua` and `auras.lua`, which are always read first, in that order.

```lua
effect { id = "burning",   name = "Burning",   text = "{n} damage a turn", on_turn = "damage" }
effect { id = "screaming", name = "Screaming", text = "screams for {n} threat", on_applied = "threat" }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }

aura { id = "immolated",   name = "Immolated",   lasts = 3,        effects = { burning = 2, screaming = 1 } }
aura { id = "off_balance", name = "Off balance", spent_by = "hit", effects = { exposed = 3 } }
```

**The number after each effect is its strength,** for each stack. It's `{n}` in the effect's text, and what its hooks use. An aura's text is written from its effects.

### Effects

| Field | What it does |
|---|---|
| `text` | What to tell the player. `{n}` becomes the strength |
| `adds` | Adds the strength to a number: `damage_taken` by every hit on them, or `damage_dealt` by theirs. On you, that's your attacks, not items. `max_health_lost` takes a percentage off your maximum health, but does nothing to enemies |
| `loses_turn` | Their [clock](combat-prototype.md#clocks) stops for a turn. Only for enemies |
| `marker` | It does nothing itself, because something else looks for it |
| Any [hook](#hooks) | Something happens at that moment |

Effects happen in the order they're written in the file.

### Auras

| Field | What it does |
|---|---|
| `effects` | Which ones, and how strong. `true` means 1 |
| `lasts` | How many of your turns. If it's left out, time doesn't end it |
| `spent_by` | What uses it up: a `"hit"` or a `"lost_turn"` takes one stack, and your next `"attack"` takes all of them |
| `held` | Ends when the enemy who gave it dies |
| `ends` | Makes it outlast the fight: until you `"rest"`, or for the rest of the `"run"`. It can't have `lasts`, `held`, or a removal hook |
| `max_stacks` | The most that count. 1 if left out |
| `card`, and `text` | Each stack puts this negative card in your deck as a fight starts. The aura has to outlast a fight |
| `cards` | A list of cards from the ground that each stack puts in your deck for one fight. It can't do anything else, and its text is written for you |
| Any [hook](#hooks), and `text` | For something only this aura does |

### Hooks

`before_applied`, `on_applied`, `on_turn`, `on_hurting`, `before_removed`, and `after_removed`. [Auras](auras.md#when-things-can-react) explains when each one happens.

**A hook can be a word or a script.** The words are `"damage"` and `"threat"`, and they use the effect's strength. To add another, put it in `deeds` in `sim/grants.go`.

```lua
effect {
  id = "explosive", name = "Explosion", text = "then {n} damage",
  before_removed = function(game, who, aura)
    if aura.why == "time" then game:hurt(who, aura.amount) end
  end,
}
```

- **`who`** is whoever has the aura.
- **`aura`** has `stacks`, `amount` (the strength for every stack), and `why` when it's being removed: `"time"`, `"spent"`, `"cured"`, `"death"`, or `"giver_died"`.
- **`before_applied` is a question,** so it can only look, and has to return `true` or `false`. It can't be a word.
- **Auras that keep setting each other off** stop the game, and say which one it was.

## The row

Each dungeon is [a deck of cards](combat-prototype.md#the-row). These are in `delve.lua`, with a comment above each group. There are no scripts in them: **what a card does to a fight is always an [aura](#auras)**, so a new one never needs new combat rules.

```lua
delve_card {
  id = "rats", name = "Rats", kind = "monster", grows = "round", becomes = "trinket",
  enemies = { { "rat", "rat" }, { "rat", "rat", "rat" }, ... },  -- 5 of these
  gains = { { aura = "gnawing" }, { aura = "underfoot" } },
  merged = { "Pack of Rats", "Swarm of Rats" },
  loves_treasure = "greedy",
}
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", aura = "led" }
delve_ground { id = "floor", name = "Loose Floor", kind = "bane", aura = "off_balance", fight = "on_loose_floor" }
delve_stop { id = "crypt", name = "Crypt", guard = "ogre", gold = { 40, 70, 100 }, items = { 2, 3, 3 }, banes = 20 }
```

| Kind | What it is |
|---|---|
| `delve_card` | Anything that can be in the row, or on top of something in it |
| `delve_pair` | What fighting two kinds of monster together does, and to which of them |
| `delve_ground` | What can be in the background of a place: a `bane` or a `boon` |
| `delve_stop` | Somewhere on [the map](combat-prototype.md#the-map) of a level |
| `delve` | A dungeon: its `keeper`, the `nasty` cards that threat adds, what you `pack`, the tools it `finds` for you in treasure, and its `levels`. A tool can't go in a deck, and nothing else can be found. What's on your belt is up to the [adventurer](#adventurers) |

**A list of three numbers is for a card at levels 1, 2, and 3.** These are the fields of a `delve_card` that reach into a fight:

| Field | What it does |
|---|---|
| `enemies` | Who you fight, with a list for each of the 5 [sizes of group](combat-prototype.md#what-monsters-can-do). A Keeper only has one list |
| `gains` | The aura that level 2 gives them, and then level 3. With `leader = true`, only the first of them gets it. Every monster needs both |
| `merged` | What two of them are called on top of each other, and then three |
| `beside_monsters` | The aura that monsters beside this card start with |
| `loves_treasure` | The aura this monster gets, once for each treasure beside it |
| `monsters_get`, `you_get` | The aura a tool gives to the monsters it's on, or to you |
| `aura` | One you get straight away. It has to outlast a fight |
| `noisy` | Monsters beside it count as a level higher |
| `stands_for` | The card this was in a fight, if you [left it standing](combat-prototype.md#remembering). Only a talent puts it in the row |
| `in_fight` | The item a tool is when you use it from [your belt](combat-prototype.md#quick-actions-and-your-belt) in a fight, or one for each level. Leave it out if the tool is only for the row |

**An event can have `keepsake`,** which is the chance of finding [one](talents.md#memories-and-keepsakes-direction) when you reach it, in percent.

**A `delve_ground`** can have these. Its lists of three numbers are for levels of the dungeon:

| Field | What it does |
|---|---|
| `hurts`, `threat`, `heals` | What happens if you leave the place empty |
| `aura` | The one you start your next fight with, if you leave it empty |
| `gold` | What you find if you leave it empty. It's added to any treasure there instead |
| `fight` | The aura you get if you put monsters there. It has to be one with `cards` |

**A `delve_stop`** can have any of these. Its lists of three numbers are for levels of the dungeon, and there has to be one stop with `down`:

| Field | What it does |
|---|---|
| `rest` | You can rest here, or press on |
| `down` | It's the way to the next level, and always the last stop |
| `gold`, `items` | What you find when you arrive |
| `threat` | What it costs to open. Without it, what's inside is yours when you arrive |
| `guard` | The card fixed in the last place, in the last row on the way |
| `quiet` | One less fixed card in each row on the way |
| `banes`, `boons` | How much more likely they are on the way, in percent |

## Two kinds of script

| Kind | Functions | Can |
|---|---|---|
| **Actions** | `play`, `act`, and every hook except `before_applied` | Read the fight, and change it |
| **Questions** | `attack_bonus`, `choose`, `before_applied` | Only read it |

Questions get asked at any time, even just to draw a card on the page, so they can't be allowed to change anything.

**Both can read** `game.round`, `game.health`, `game.max_health`, `game.block`, `game.exertion`, `game.strains`, and `game.winded`, and use `math.floor`. They can also count someone's aura with `game:stacks(who, aura)`, or look for an effect with `game:has(who, effect)`, where `who` is `target`, `game.you`, or `me`. **Look for the effect if you can,** so it works wherever it came from. **Nothing hidden from the player is ever added to this list,** such as the draw pile, so enemies can't cheat.

## Rules for scripts

- **They ask, and Go does it.** Everything a script does goes through `game`, so it makes events, and can be tested and replayed.
- **They remember nothing.** A script can read a number or some text from outside its function, but can't change it, and can't use a table from outside at all. Otherwise replays would drift, and working out what a card would do could change the real fight.
- **They can't reach anything else:** no files, clock, random numbers, or `pairs`, which has no promised order. If a card needs luck, `game` will offer it from the fight's seed.
- **They have to end.** A script that runs for more than 100,000 instructions is stopped, and named in the error. It counts instructions instead of time, so it's the same on every computer.
- **Mistakes stop the game from starting.** An unknown field, a missing name, or a talent that lists a card that doesn't exist is an error that says where to look, such as `talents.lua:10: card "punch": damge isn't something this can have`. A script that goes wrong while you play also stops the game, so **play each new script in a headless fight**.

## Left for later

- **Starting rations** are still in Go, in `items.go`. Moving them has to leave the game playing exactly the same: run every scenario before and after, recorded runs included.
- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as on how much memory a script can use.
