# Content in Lua

*Part of the [Knifedrop design](../DESIGN.md). Cards, talents, items, abilities, and enemies are files that are quick to read and change, and not Go code. This is how to write them.*

**Goal:** adding or changing a card, talent, item, ability, or enemy means editing a Lua file, and never the rules. All of the prototype's content works this way.

## The approach

**Data first, scripts second.** Most things are a list of what happens, such as `{ damage(4), draw(1) }`, with no code in them. Only something unusual gets a Lua function.

| | Written as | Example |
|---|---|---|
| Ordinary cards and items | A list of [deeds](#deeds) | 6 damage. 7 block. Heal 12 |
| Unusual cards and items | A function instead of the list | Damage equal to your exertion |
| Passives | Text, and a function the game asks for a number | Attacks do more damage the more tired you are |
| [Talents](#talents-and-trees) | The cards they give you, and effects, which are lists of deeds for a [moment](#moments) in a fight | 3 Lightning. Breaking an attack lowers your exertion |
| [Cards in the row](#the-row) | Facts, and lists of deeds for when you reach it, for its neighbours, and so on. Never a script | Lose 4 health. Monsters beside it start burning |
| Enemies | A list of moves, which can each have lists of deeds too, with a function to choose between them if they need to think | Hit, hit, then daze |

- **One place for each number.** A card's text is written from what it does, so the two can't disagree.
- **Go still owns the rules:** turns, exertion, ranks, threat, and what can be played. It also names the few things the rules depend on, such as Strain, Exhaustion, and Well Rested.
- **The Lua files ship next to the program,** and are read when it starts. [Shipping the game](tech.md#shipping-the-game-decided) has the details.

## What it looks like

All but the last of these are in `assets/content/`. Every `.lua` file there is read when the game starts, so how you split them up is only for tidiness.

```lua
-- A list of what it does. The text comes from the same list.
card { id = "roundhouse", name = "Roundhouse", cost = 4, on_use = { sweep(7) } }
card { id = "headbutt",   name = "Headbutt",   cost = 1, on_use = { damage(3), delay(), block(3) } }

-- What puts them in your deck.
talent { id = "gathering_storm", name = "Gathering storm", cards = { "lightning" }, effects = { gathering = 3 } }

-- An item. What it does in the row is a delve_card, in delve.lua.
item { id = "rope", name = "Rope", on_use = { drag() } }

-- Something unusual, so it needs a script and its own text.
card {
  id = "vent", name = "Vent", cost = 1, targeted = true,
  text = "damage equal to your exertion",
  on_use = function(game, target) game:damage(target, game.exertion) end,
}
```

### Fields

| Field | For | What it does |
|---|---|---|
| `id`, `name` | Everything | The `id` is what files and recordings use |
| `cost` | Cards | Exertion. Only negative cards can leave it out |
| `loud` | Cards | Adds 1 threat when played |
| `reach` | Cards | How many enemies deep you can [aim it](combat-prototype.md#ranks), or `"any"`. It's 2 if you leave it out. Only for a card you aim at an enemy, and not a strike or something that stands |
| `clear` | Cards | Makes it a negative card, which can't be played, and says what it costs to get rid of: `{ attacks = 1 }` for that many attacks, or `{ cards = 1 }` for that many others you could play. Needs `text` |
| `stuck` | Cards | Makes it a negative card that nothing clears in a fight, such as Strain. Use it in place of `clear`. Needs `text` |
| `lasts` | Cards | Stays in your deck from fight to fight. If you can play it, that uses it up for good |
| `ground` | Cards | It comes from [the ground you're fighting on](combat-prototype.md#cards-from-the-ground), so it's gone once you've used it. Only an aura's `cards` can put it in your deck |
| `on_caught` | Ground cards | Makes it a bad one: what it does if you're still holding it when your turn ends. Only `hurt`, `threat`, and `gain`. It can't do anything else |
| `on_strike` | Your cards | Makes it a [strike](combat-prototype.md#cards-you-put-in-the-line), which lands on a rank next turn, and does this to whoever's there. It can't do anything else |
| `on_turn` | Your cards | Makes it stand in an empty rank, and do this to the ranks either side each turn. It can't do anything else |
| `on_spring` | Ground cards | Lets you set it in an empty rank: what it does to whoever you move there. Only for a card you can aim |
| `choose` | Cards | Lets you choose one of two things: `{ find = 2, heal = 8 }`. `find` is cards from your draw pile. Its text is written for you |
| `on_clear` | Negative cards | What else happens once you've cleared it, such as `{ break_chains() }`. A list, or a [script](#moments) |
| `no_breath` | Negative cards | While you hold it, leaving cards unplayed recovers nothing |
| `charges` | Items | How many uses it has, if it's more than one |
| `baggage` | Items | Can't be used in a fight, such as a ration. Needs `text`, unless it has `rested` |
| `rested` | Baggage | How many Well Rested cards you get for eating it |
| `on_use` | Both | What it does: a list of [deeds](#deeds), in order, or a [script](#what-a-script-can-do) |
| `targeted` | Scripts | Makes you choose an enemy. With a list, anything done to an enemy already does |
| `text` | Both | Only where the table says so. The rest is written for you |

**The fields are facts about the card, and the lists are what it does.** The game has to know a fact before you play it, such as what it costs.

**A card you aim at an enemy is an attack, unless it's from the ground, or it only moves you,** as Slip and Sidestep do. So oil helps it, and it can clear a Fumble. A strike isn't one, because it's aimed at a rank. Nothing has to say so: it's worked out from the list.

### Deeds

**A deed is one thing that can happen.** They're the same everywhere in a fight: in what a card does, in what a [talent or an aura](#moments) does, and in an [enemy's move](#what-comes-with-a-move). Cards in the row have [their own](#what-a-card-in-the-row-can-do).

```lua
card { id = "jab",      name = "Jab",      cost = 2, on_use = { damage(4), draw_bonus(1) } }
card { id = "sidestep", name = "Sidestep", cost = 1, reach = 3, on_use = { step_past() } }
effect { id = "cover_up", name = "Cover up", text = "overexerting gives you {n} block", on_overexert = { block(n) } }
```

| Deed | To | What it does |
|---|---|---|
| `damage(4)`, `damage(1, 3)` | An enemy | Damage, or the same damage several times, as [separate blows](combat-prototype.md#several-blows) |
| `sweep(7)` | An enemy | Damage to it and the ranks either side |
| `push()`, `drag()` | An enemy | Pushes it back, or brings it to the front |
| `delay()` | An enemy | [Delays](combat-prototype.md#clocks) what it's doing by a turn |
| `apply("burning")`, `apply("burning", 2)` | An enemy | Gives it an [aura](#auras), and how many stacks. A card gives it to everyone it hits. One with the `misses` effect is for [slipping an attack](combat-prototype.md#slipping-an-attack), so it can only go on someone you could slip |
| `step_past()` | An enemy | You get to it, by swapping it with whoever's at the front. Unlike `drag`, it isn't an attack, and you can't aim it at rank 1 |
| `apply_all("drenched")` | Every enemy in the line | Gives them all an aura, without aiming |
| `end_turn()` | You | Your turn ends, once everything else the card or item does has happened. Only for something you use |
| `gain("sharpened")` | You | Gives you an aura |
| `block(4)`, `heal(12)`, `draw(1)` | You | How much |
| `draw_bonus(1)` | You | The same as `draw`, but they're [bonus cards](combat-prototype.md#bonus-cards) for as long as you hold them |
| `set_up(1)` | You | Draws one bonus card. If it's an attack, that's how much less it costs for as long as you hold it |
| `recover(4)`, `tire(1)` | You | Lowers or raises your exertion |
| `free_belt()` | You | Until your turn ends, your belt doesn't need your quick action |

These are for effects and auras. `on_caught` can use the first two as well, and enemies can use `mend`:

| Deed | To | What it does |
|---|---|---|
| `hurt(2)` | Whoever has it | Damage that isn't a hit |
| `threat(1)` | Whoever has it | They make some noise |
| `mend(2)` | Whoever has it | Heals them, up to their usual health |
| `cure("burning")` | Whoever has it | Ends every aura with that effect |
| `counter(4)` | The enemy it's about | You hit them, without a card |
| `damage_behind(5)` | The enemy it's about | Damage to everyone behind them |
| `damage_next(size)` | The enemy it's about | Damage to whoever's next behind them, even if they've just died |
| `start_chains()`, `restart_chain()` | You | Counts as playing the first card of every [chain](#chains), or of the one that earned you the card you've just played |
| `break_chains()` | You | Breaks any [chain](#chains) you've started |
| `use_up()` | Whoever has it | Uses up one stack of the aura that's doing this |

And these are mostly for enemies. An aura can have any of them except `summon`:

| Deed | To | What it does |
|---|---|---|
| `add_card("daze")` | You | Puts a negative card in your discard pile |
| `add_to_hand("slip")` | You | Puts a new [bonus card](combat-prototype.md#bonus-cards) in your hand, until the fight ends. It has to be one you could have in your deck |
| `apply_others("inspired")` | Every enemy but this one | Gives them an [aura](#auras), and how many stacks |
| `retreat()` | This enemy | Slips behind everyone |
| `summon("skeleton")` | | Someone new joins, if there's room. They wait until the next turn, so you see their plan first. It's only for an enemy's move |

- **They happen in the order you write them,** and follow whoever they're aimed at. So something that comes after `push()` still happens to the enemy you pushed.
- **A card's text says them in the same order,** so the two can't disagree.
- **To add one,** put it in `deeds` in `sim/deeds.go`, with how a card says it, and how an enemy's plan does. Anywhere that has no way to say it can't use it.

### Talents and trees

[Talents](talents.md) explains how they work.

```lua
tree {
  id = "brawler", name = "Brawler", text = "The more tired you are, the more dangerous you get",
  keystones = { "striker", "heavy_hands", "grappler" },   -- choose one of these first
  minors = { "warmed_up", "grudge" },                   -- anyone in the tree can have these
}

talent {
  id = "striker", name = "Striker",
  swaps = { punch = "jab", brace = "slip" },            -- every Punch becomes a Jab
  loses = { "hunker" },                                 -- and every Hunker is gone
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
| `loses` | Keystones | Which of your starting cards you lose. Only for your first one |
| `majors` | Keystones | The first majors it offers |
| `paths` | Keystones | What each major leads to. There have to be enough to fill all your room for majors |

- **Where a talent is listed is what makes it a keystone, a major, or a minor.** Nothing in the talent itself says so. Several keystones in a tree can lead to the same major.
- **A talent needs `cards`, `effects`, or `swaps`,** and its text is written from them.
- **With `effects`, it becomes an aura with the same `id`,** which you have in every fight. So the rules never look for a talent, only for its effect.
- **Most new talents are only Lua.** If one reacts to something, its effect is a list of deeds for that [moment](#moments). If it adds to a number the rules already have, its effect [`adds`](#effects) to it.
- **An effect that changes a rule is a `marker`,** and needs some Go. `talent_rules.go` in `sim/` lists them all. Being able to break quick attacks is one: nothing happens, but a rule is different.
- **`bare_hands` is the talent everyone starts with.** It's the only one that isn't in a tree.
- **Loading fails** if a talent is in two places, or isn't in a tree, or if nothing gives you a card, or lets you [earn](#chains) it. It also fails if a path stops too early, comes back to a major it's already been through, or has something that nothing leads to.

### Chains

[Chains](combat.md#chains-direction) explains how they work.

```lua
chain { id = "one_two", name = "One-two", cards = { "jab", "flurry_of_blows" }, earns = "uppercut" }
```

- **`cards` are played in that order,** and there have to be at least two. Each one's text says what the chain is.
- **`earns` is written like any other card of yours.** Only a chain can give it to you, so it's gone when your turn ends.
- **Loading fails** if no talent gives you one of the `cards`, or if one gives you what it earns.

### What a script can do

`game:damage(target, n)`, `game:sweep(target, n)`, `game:push(target)`, `game:drag(target)`, `game:delay(target)`, `game:apply(who, aura, n)`, `game:spend(who, aura, n)`, `game:cure(who, effect)`, `game:gain_block(n)`, `game:heal(n)`, `game:recover(n)`, `game:tire(n)`, `game:draw(n)`, `game:mend(who, n)`, `game:add_card(id)`, and `game:free_belt()`. Most have the same name as their [deed](#deeds), but `block` is `gain_block`, because `game.block` is how much you have. `mend` heals anyone, up to their usual health. `tire` raises your exertion, but never past the end of the bar. `add_card` puts a negative card in your discard pile until the fight ends. `who` is `target` or `game.you`, and `n` is 1 if left out for `apply` and `spend`. `spend` returns how many there were to use up. `cure` ends every aura with an effect. Auras can also use `game:hurt(who, n)`, for damage that isn't a hit. To add another action, put it in `actions` in `sim/scripts_game.go`. **A script can't use the deeds themselves,** because those only say what to do, and `game` does it.

## Adventurers

```lua
adventurer {
  id = "marta", name = "Marta", tree = "brawler",
  belt = { "potion", "rope", "fireball" },
  passive = "Attacks do 1 more damage for every 4 full pips",
  recovery = 1,
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", on_use = { recover(4) } },
}
```

- **An ability works like a card.** It has an `on_use`, and its text is written from that in the same way. It can't be aimed at an enemy yet.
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

**An enemy repeats its `plan` in order.** It starts from a random step, unless it has `fixed_start`. Each step has either `damage`, or `prepare` for something that does none, such as calling for help. It can also have the fields below.

| Field | What it does |
|---|---|
| `turns` | How long it takes to land, from 2 to 4. It lands the same turn if this is left out. A step with this needs `breaks` and `winds_up` too |
| `breaks` | How much damage from hits [breaks](combat-prototype.md#clocks) it. It has to be less than the enemy's health |
| `winds_up` | What it looks like while you wait, such as "raises its club" |
| `front` | It has to be in the [front two ranks](combat-prototype.md#ranks), and moves there first if it isn't |
| `on_hurting` | [What else happens](#what-comes-with-a-move) if any damage gets past your block. Needs `damage` |
| `on_land` | What else happens either way |
| `text` | Only for a script. The rest of the plan is written for you |

### What comes with a move

```lua
{ damage = 5, front = true, on_hurting = { add_card("daze") } },
{ damage = 7, front = true, on_hurting = { gain("bleeding") }, on_land = { retreat() } },
{ damage = 7, front = true, on_hurting = { mend(size) } },      -- heals for what gets through
{ prepare = "beats a drum", on_land = { apply_others("inspired") } },
{ prepare = "digs up a grave", on_land = { summon("skeleton") } },
```

- **Both are lists of [deeds](#deeds).** `on_hurting` can use `add_card`, `gain`, and `mend`. `on_land` can use `add_card`, `apply_others`, `mend`, `retreat`, and `summon`.
- **`size` is how much damage got past your block,** and only `mend` can use it. A plan has to say how much of anything else there'll be.
- **Its plan is written from the same lists,** so you always know what's coming.
- **`on_hurting` comes first,** then anything its auras do about hurting you, and then `on_land`. If something has already killed the enemy, `on_land` doesn't happen.
- **Either can be a script,** as `function(game, me, move)`, where `move.size` is the damage that got through. Then it needs `text`. Damage from an attack still belongs in `damage`, so the plan always has the right number. `game:summon(id)` returns `false` if there's no room.
- The enemies here are all **[Example]**s.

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
    if game.locked > 0 then return "pounce" end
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
effect { id = "burning",   name = "Burning",   text = "{n} damage a turn", on_turn = { hurt(n) } }
effect { id = "screaming", name = "Screaming", text = "screams for {n} threat", on_applied = { threat(n) } }
effect { id = "exposed",   name = "Exposed",   text = "+{n} damage from hits", adds = "damage_taken" }

aura { id = "immolated",   name = "Immolated",   lasts = 3,        effects = { burning = 2, screaming = 1 } }
aura { id = "off_balance", name = "Off balance", spent_by = "hit", effects = { exposed = 3 } }
```

**The number after each effect is its strength,** for each stack. It's `{n}` in the effect's text, and `n` in what it does. An aura's text is written from its effects. On someone who has it, that shows the total for all their stacks, but only if everything it does is an effect with `adds`. Otherwise, it's for one stack.

### Effects

| Field | What it does |
|---|---|
| `text` | What to tell the player. `{n}` becomes the strength |
| `adds` | Adds the strength to one of [the rules' numbers](#numbers) |
| `loses_turn` | Their [clock](combat-prototype.md#clocks) stops for a turn. Only for enemies |
| `marker` | It does nothing itself, because something else looks for it |
| Any [moment](#moments) | What happens then |
| `once_a_turn` | Whatever it does at its moments, it only does the first time each turn, counting all of them together |

Effects happen in the order they're written in the file, whichever you had first. So a talent that could kill someone goes after the ones that only help you.

#### Numbers

| Number | What it is |
|---|---|
| `damage_taken` | By every hit on them |
| `damage_dealt` | By their hits. On you, that's your attacks, not items |
| `bloodied_damage` | Extra attack damage for each full quarter of the attacker's health lost |
| `windup_damage` | Extra damage for each turn an enemy spends winding up a slow attack before it lands |
| `drawn_out_damage` | Extra damage on an enemy's quick attacks for each turn the fight has lasted before they land. The first turn adds nothing |
| `extra_turns` | Extra turns for an enemy's slow attacks from a starting aura, without the usual delay penalty |
| `held_damage` | Extra damage for each turn an attack card has stayed in your hand |
| `breath_lost` | How much less exertion you recover each turn, down to zero recovery |
| `max_health_lost` | A percentage off your maximum health |
| `tired_damage` | What your attacks gain for every 2 full pips |
| `break_damage` | What each of your blows adds towards [breaking](combat-prototype.md#clocks) an attack |
| `attack_discount` | What an attack costs less, for every one you've already played this turn |
| `strike_damage` | What your strikes gain |
| `spread` | The percentage of what you do to one enemy that reaches the ones beside it |

Only the first six do anything for an enemy.

### Auras

| Field | What it does |
|---|---|
| `effects` | Which ones, and how strong. `true` means 1 |
| `lasts` | How many of your turns. If it's left out, time doesn't end it |
| `spent_by` | What uses it up: a `"hit"` or a `"lost_turn"` takes one stack, and your next `"attack"` takes all of them |
| `held` | Ends when the enemy who gave it dies |
| `ends` | Makes it outlast the fight: until you `"rest"`, or for the rest of the `"run"`. It can't have `lasts` or `held`, or do anything when it goes |
| `max_stacks` | The most that count. 1 if left out |
| `card`, and `text` | Each stack puts this negative card in your deck as a fight starts. The aura has to outlast a fight |
| `cards` | A list of cards from the ground that each stack puts in your deck for one fight. It can't do anything else, and its text is written for you |
| Any [moment](#moments), and `text` | For something only this aura does |

### Moments

**A moment is something that happens in a fight. The list is what an effect does about it.** These are for whoever has the aura:

| Moment | When |
|---|---|
| `before_applied` | Someone's about to get it, and it can say no. It's always a script |
| `on_applied`, `on_turn`, `before_removed`, `on_time_up`, `after_removed`, `on_giver_died` | [Auras](auras.md#when-things-can-react) explains these |

These are for an enemy that has it:

| Moment | When | `size` |
|---|---|---|
| `on_hurting` | It's just got an attack past your block | How much got through |
| `on_miss` | Its attack has just missed you | |

And these are for you, so they're what most talents use. The ones marked * aren't about any enemy, so nothing that needs one can be in the list.

| Moment | When | `size` |
|---|---|---|
| `on_fight_start` * | Before you draw your first hand | |
| `on_attack` | You've attacked someone. If it happens twice, so does this | |
| `on_break` | You've broken someone's attack | How much it would have hurt you |
| `on_slip` | You've just slipped someone's attack, before it lands | |
| `on_dodge` | Someone's attack has missed you | |
| `on_hurt` | An attack got past your block | How much got through |
| `on_unhurt` * | Everyone's had a turn, and no attack hurt you | |
| `on_kill` | Someone's died, whatever killed them | How much of your blow was left over |
| `on_collide` | You've pushed one enemy into another, once for each of them | |
| `on_chain` * | You've finished a [chain](#chains) | |
| `on_finisher` * | You've played what a chain earned you | |
| `on_clear` * | You've cleared a card that gets in your way | |
| `on_overexert` * | You've overexerted | |
| `on_wait` * | Your turn's over | How many cards of yours you left unplayed |
| `on_strike` | One of your strikes has landed | |

- **Instead of a number, a deed can use `n`,** which is how strong the effect is for every stack, or **`size`,** which is how big the moment was. They can be multiplied, such as `n * size` or `n * 2`. If that comes to nothing, it doesn't happen.
- **None of it is you attacking,** so your bonuses don't count. Only `counter` is.
- **Cards drawn while it isn't your turn** wait until it is.
- **To add a moment,** put it in `moments` in `sim/moments.go`, and call `happens` where it does.

**A moment can be a script instead of a list,** for anything a list can't say:

```lua
effect {
  id = "burning", name = "Burning", text = "{n} damage a turn", on_turn = { hurt(n) },
  before_applied = function(game, who) return not game:has(who, "wet") end,
}
```

- **`who`** is whoever has the aura. If that's an enemy, it has the same fields as [`me`](#enemies-that-think).
- **`aura`** has `stacks`, `amount` (the strength for every stack), `size`, and `why` when it's being removed: `"time"`, `"spent"`, `"cured"`, `"death"`, or `"giver_died"`.
- **`before_applied` is a question,** so it can only look, and has to return `true` or `false`.
- **Auras that keep setting each other off** stop the game, and say which one it was.

## The row

Each dungeon is [a deck of cards](combat-prototype.md#the-row). These are in `delve.lua`, with a comment above each group. There are no scripts in them: a card has facts about it, and lists of what it does. **What a card does to a fight is always an [aura](#auras)**, so a new one never needs new combat rules.

```lua
delve_card {
  id = "firetrap", name = "Fire Trap", kind = "obstacle", tags = { "fire" }, nasty = true,
  on_reach = { hurt { 7, 10, 13 } },
  on_past = { lower_threat { 10, 15, 20 } },
  beside = { monster = { apply("burning") }, treasure = { worth_less(50) } },
}
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", aura = "led" }
delve_ground { id = "floor", name = "Loose Floor", kind = "bane", on_tread = { gain("off_balance") }, on_fight = { gain("on_loose_floor") } }
delve_stop { id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { gold { 40, 70, 100 }, items { 2, 3, 3 } }, banes = 20 }
```

| Kind | What it is |
|---|---|
| `delve_card` | Anything that can be in the row, or on top of something in it |
| `delve_pair` | What fighting two kinds of monster together does, and to which of them |
| `delve_ground` | What can be in the background of a place: a `bane` or a `boon` |
| `delve_stop` | Somewhere on [the map](combat-prototype.md#the-map) of a level |
| `delve` | A dungeon: its `keeper`, the `nasty` cards that threat adds, what you `pack`, the tools it `finds` for you in treasure, and its `levels`. A tool can't go in a deck, and nothing else can be found. What's on your belt is up to the [adventurer](#adventurers) |

For [The Trial](combat-prototype.md#the-row), `build_fights = true` turns on arriving tired, danger, `terrain` and `prize` cards, and turns off background boons and banes. Omit `pack` to deal only from the level deck. Omit both `fixed` and `fixtures` to leave out random fixed cards.

For a board such as [The Descent](combat-prototype.md#the-descent), set how many `floors` it has, and how many places `wide` each one is. Without them, it's one row of seven. `terrain_grows = true` makes terrain grow when you win a fight it touches. In a level, `added` is how many monsters the dungeon adds each round, and `adds` is which ones it picks from.

**Three numbers are for levels 1, 2, and 3,** as in `hurt { 7, 10, 13 }`. They're the card's own levels, or the dungeon's for a ground or a stop. One number, as in `heal(4)`, is the same at every level.

### When a card in the row does something

| List | When it happens | Which cards |
|---|---|---|
| `on_reach` | You reach it, and don't skip it | Any that you don't fight |
| `on_past` | You've got past it, even if you skipped it. For a tool, that's past the card it's on | Any |
| `beside` | For as long as it's in the row. It has a list for each kind of neighbour it does something to | Any but a tool |
| `for_each_beside` | The same, but it's what the card gets. It counts once for every neighbour of that kind | Any but a tool |
| `gains` | They reach a level. It has a list for level 2, and one for level 3, and every monster needs both | Monsters |
| `while_on` | For as long as it's on a card | Tools |
| `on_fight` | A tool affects the monsters it's on. Terrain affects each fight beside it, with `gain` for you and `apply` for every enemy | Tools and terrain |

- **A neighbour can be a kind, a tag, or the ID of one card,** the same as what a tool can go `on`. So `for_each_beside = { bones = { gold(15) } }` only counts Piles of Bones. A Keeper counts as a `monster`.
- **A fire that water has put out** doesn't hurt you, does nothing to its neighbours, and doesn't count as a `fire`.

### What a card in the row can do

These are [deeds](#deeds) too, but they happen in the row, so they aren't the same list. Some have the same name as one for a fight, because they mean the same to you.

| Deed | Where | What it does |
|---|---|---|
| `hurt(4)`, `strain(1)` | `on_reach`, `on_past` | Takes health, or puts Strain in your deck |
| `heal(4)`, `clear_strain(2)` | `on_reach`, `on_past`. `heal` can be in `for_each_beside` too | The opposite |
| `threat(6)`, `lower_threat(10)` | `on_reach`, `on_past` | Raises or lowers threat. `threat` does nothing if the card was opened quietly |
| `gain("hexed")` | `on_reach`, `on_past`, `on_fight` | Gives you an aura, and how many stacks. Outside a fight, one that can't [outlast a fight](#auras) waits for your next one this round |
| `favour(15)`, `keepsake(40)` | `on_reach`, `on_past` | Makes boons likelier for the rest of the level, or is the chance of finding [a keepsake](talents.md#memories-and-keepsakes-direction). Both are in percent |
| `gold(15)`, `items(1)` | `on_reach`, `on_past`. For treasure, `gold` can be in `for_each_beside` | You find some |
| `apply("burning")` | `beside`, `for_each_beside`, `gains`, `on_fight` | Gives monsters an aura, and how many stacks |
| `apply_one("calling")` | `gains` | Gives it to only the first of them |
| `disturb()` | `beside` | Makes monsters a level higher. It only counts once, however many things disturb them, and not if the card was opened quietly |
| `level(1)` | `beside`, `while_on` | Makes treasure beside it that many levels higher, or the card a tool is on |
| `worth(100)`, `worth_less(50)` | `beside` | Makes treasure worth more or less, in percent. More adds up, but only the worst of the others counts |
| `skip()` | `while_on` | Gets you past an obstacle without reaching it |
| `hush()` | `while_on` | Opens something quietly |

- **A list that can't use a deed says so when the game starts.** Treasure can't be disturbed, and a monster can't be worth more.
- **To add one,** put it in `rowDeeds` in `sim/delve_deeds.go`, with how a card says it in each list that can have it. Anywhere that has no way to say it can't use it.

### Facts about a card in the row

The rest of a card's fields are what you, or the rules, need to know before you reach it. These are the ones that aren't obvious:

| Field | What it is |
|---|---|
| `enemies` | Who you fight, with a list for each of the 5 [sizes of group](combat-prototype.md#what-monsters-can-do). A Keeper only has one list |
| `merged` | What two of them are called on top of each other, and then three |
| `becomes`, `releases` | What it leaves behind, or the monsters that climb out if you don't skip it |
| `conducts` | The cards on each side of it count as beside each other |
| `gold`, `items`, `collars` | What treasure is worth when the round ends |
| `pays` | For a prize, the danger that earns 1, 2, and 3 memories |
| `on`, `many` | What a tool can go on, and whether you can put several of them on the same card |
| `stands_for` | The card this was in a fight, if you [left it standing](combat-prototype.md#remembering). Only a talent puts it in the row |
| `in_fight` | The item a tool is when you use it from [your belt](combat-prototype.md#quick-actions-and-your-belt) in a fight, or one for each level. Leave it out if the tool is only for the row |

### Grounds and stops

**A `delve_ground`** can have these:

| Field | What it does |
|---|---|
| `on_tread` | What happens if you leave the place empty. It can have anything that `on_reach` can |
| `on_fight` | What you `gain` if you put monsters there. It has to be an aura with `cards` |
| `gold` | What you find if you leave it empty. It's added to any treasure there instead |

**A `delve_stop`** can have any of these, and there has to be one stop with `down`:

| Field | What it does |
|---|---|
| `rest` | You can rest here, or press on |
| `down` | It's the way to the next level, and always the last stop |
| `on_arrive` | The `gold` and `items` you find when you arrive |
| `on_open` | The same, but only if you choose to open it. It can cost `threat` too |
| `guard` | The card fixed in the last place, in the last row on the way |
| `quiet` | One less fixed card in each row on the way |
| `banes`, `boons` | How much more likely they are on the way, in percent |

## Two kinds of script

| Kind | Functions | Can |
|---|---|---|
| **Actions** | `on_use`, and every [moment](#moments) except `before_applied` | Read the fight, and change it |
| **Questions** | `attack_bonus`, `choose`, `before_applied` | Only read it |

Questions get asked at any time, even just to draw a card on the page, so they can't be allowed to change anything.

**Both can read** `game.round`, `game.health`, `game.max_health`, `game.block`, `game.exertion`, `game.locked` (pips you can't use), `game.strains`, and `game.winded`, and use `math.floor`. They can also count someone's aura with `game:stacks(who, aura)`, or look for an effect with `game:has(who, effect)`, where `who` is `target`, `game.you`, or `me`. **Look for the effect if you can,** so it works wherever it came from. **Nothing hidden from the player is ever added to this list,** such as the draw pile, so enemies can't cheat.

## Rules for scripts

- **They ask, and Go does it.** Everything a script does goes through `game`, so it makes events, and can be tested and replayed.
- **They remember nothing.** A script can read a number or some text from outside its function, but can't change it, and can't use a table from outside at all. Otherwise replays would drift, and working out what a card would do could change the real fight.
- **They can't reach anything else:** no files, clock, random numbers, or `pairs`, which has no promised order. If a card needs luck, `game` will offer it from the fight's seed.
- **They have to end.** A script that runs for more than 100,000 instructions is stopped, and named in the error. It counts instructions instead of time, so it's the same on every computer.
- **Mistakes stop the game from starting.** An unknown field or deed, a missing name, or a talent that lists a card that doesn't exist is an error that says where to look, such as `talents.lua:10: there's nothing called "damge"`. A script that goes wrong while you play also stops the game, so **play each new script in a headless fight**.

## Left for later

- **Starting rations** are still in Go, in `items.go`. Moving them has to leave the game playing exactly the same: run every scenario before and after, recorded runs included.
- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as on how much memory a script can use.
