# Content in Lua

*Part of the [Knifedrop design](../DESIGN.md). Cards, talents, items, abilities, and enemies are files that are quick to read and change, and not Go code. This is how to write them. [What you can use in Lua](../assets/content/README.md) is a short list of every function, to look up while you write.*

**Goal:** adding or changing a card, talent, item, ability, or enemy means editing a Lua file, and never the rules. All of the prototype's content works this way.

## The approach

**Data first, scripts second.** Most things are a list of what happens, such as `{ damage(4), draw(1) }`, with no code in them. Only something unusual gets a Lua function.

| | Written as | Example |
|---|---|---|
| Ordinary cards and items | A list of [deeds](#deeds) | 6 damage. 7 block. Heal 12 |
| Unusual cards and items | A function instead of the list | Damage equal to your exertion |
| Passives | Text, and a function the game asks for a number | Attacks do more damage the more tired you are |
| [Talents](#talents-and-trees) | The cards they give you, and effects, which are lists of deeds for a [moment](#moments) in a fight | 3 Lightning. Breaking an attack lowers your exertion |
| [Cards on the board](#the-board) | Facts, and hooks. Most are lists of deeds, and a few are functions | Terrain grows when you win a fight it touches |
| Enemies | A list of moves, which can each have lists of deeds too, with a function to choose between them if they need to think | Hit, hit, then daze |

- **One place for each number.** Use [description placeholders](#card-descriptions) to insert values from the card's effects. These values also drive [its symbols](look/building.md#symbols-from-code-decided).
- **Go still owns the rules:** turns, exertion, ranks, threat, and what can be played. It also names the few things the rules depend on, such as Strain, Exhaustion, and Well Rested.
- **The Lua files ship next to the program,** and are read when it starts. [Shipping the game](tech.md#shipping-the-game-decided) has the details.

## What it looks like

All but the last of these are in `assets/content/`. [Where everything goes](#where-everything-goes) says which file each kind of thing belongs in.

```lua
-- A list of what it does. The text comes from the same list.
card { id = "roundhouse", name = "Roundhouse", cost = 4, on_use = { sweep(7) } }
card { id = "headbutt",   name = "Headbutt",   cost = 1, on_use = { damage(3), delay(), block(3) } }

-- What puts them in your deck.
talent { id = "gathering_storm", name = "Gathering storm", cards = { "lightning" }, effects = { gathering = 3 } }

-- Equipment has an exertion cost, and auras for as long as you wear it.
item { id = "burning_gauntlet", name = "Burning Gauntlet", cost = 2, auras = { fierce = 1, kindled = 1 } }

-- Something unusual, so it needs a script and its own text.
card {
  id = "vent", name = "Vent", cost = 1, targeted = true,
  text = "damage equal to your exertion",
  on_use = function(game, target) game:damage(target, game.exertion) end,
}
```

## Where everything goes

**Each file has one group of related things, with everything it needs.** A talent is next to its effects, and next to the cards it's about. So changing one thing usually means opening one file.

| Folder in `assets/content/` | What's in it |
|---|---|
| `talents/bare_hands.lua` | What everyone starts with |
| `talents/brawler/`, `talents/shaman/` | A folder for each tree. `tree.lua` lists its keystones and minors, and the other files have the talents, with their cards and effects |
| `talents/brawler/striker/` | The Striker. `striker.lua` is the keystone, and `footwork.lua`, `boxing.lua`, and `monk.lua` are what they're good at |
| `cards/` | Cards that no talent gives you: ones that get in your way, Strain and resting, and what's in an unknown memory |
| `items/` | A file for each piece of equipment, and the card it gives you, if it has one |
| `conditions/` | [The shared words](auras.md#the-shared-words), such as Burning and Fierce |
| `monsters/`, `keepers/` | A file for each kind of monster, and each Keeper: the card on the board, and everyone in it. `monsters/abilities.lua` has what they gain with levels |
| `board/` | The rest of the board: terrain, traps, prizes, treasure, events, stops, and what floors ask for |
| `adventurers.lua`, `dungeons.lua` | Who you play as, and where. The first in each file is the default |

- **Every `.lua` file is read when the game starts,** however deep it is. A new file or folder doesn't have to be listed anywhere.
- **The files can be in any order.** Anything can name something from another file. Only the [order effects happen in](#the-order-effects-happen-in) can depend on it, and an effect can say so.
- **A `local` only exists in its own file.** That's why the dungeons share one.

### Adding an ability

**To give the Striker a new card,** write it in the file it suits, such as `talents/brawler/striker/boxing.lua`:

```lua
card {
  id = "body_blow", name = "Body Blow", cost = 2,
  description = "Deal {damage}.\nStun target.",
  on_use = { damage(3), apply("stunned") },
}
```

Then something has to put it in your deck. Add `"body_blow"` to `cards` or `swaps` on the keystone in `striker.lua`, or to `cards` on a major.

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

If you forget the last step for a card or a talent, the game won't start, and says why. It plays without a picture, but `mise run check` asks for one. [Building the look](look/building.md#cards-are-made-in-lua-decided) has the details.

### Fields

| Field | For | What it does |
|---|---|---|
| `id`, `name` | Everything | The `id` is what files and recordings use |
| `cost` | Cards and equipment | Exertion. Only negative cards can leave it out |
| `on_play` | Cards | What comes of playing it, apart from what it does, such as `{ threat(1) }` for a loud card, or `{ use_up() }` for one that's gone once you've played it. It happens once, even if the card happens twice. A list, or a [script](#moments) |
| `range` | Cards | The first and last rank it's [super effective](rules.md#super-effective-range) in, such as `{ 1, 2 }`. It needs `in_range`, and something to aim at |
| `in_range` | Cards | What else it does to someone in its `range`: a list of [deeds](#deeds). They happen last. Its text is written for you |
| `clear` | Cards | Makes it a negative card, which can't be played, and says what it costs to get rid of: `{ attacks = 1 }` for that many attacks, or `{ cards = 1 }` for that many others you could play. Needs `text`. A card with no `clear`, `cost`, or `on_use`, such as Strain, is negative too, and nothing in a fight clears it |
| `on_fight_end` | Cards | What it does if it's still in your deck when you win, such as `{ keep() }`, so it stays there for the next fight. A list, or a [script](#moments) |
| `ground` | Cards | What kind of card it is: one that comes from [a trap](rules.md#cards-from-a-trap). Only an aura's `before_fight` can put it in your deck |
| `on_caught` | Ground cards | Makes it a bad one: what it does if you're still holding it when your turn ends. Only `hurt`, `threat`, and `gain`. It can't do anything else |
| `on_strike` | Your cards | Makes it a [strike](rules.md#cards-you-put-in-the-line), which lands on a rank next turn, and does this to whoever's there. It can't do anything else |
| `on_turn` | Your cards | Makes it stand in an empty rank, and do this to the ranks either side each turn. It can't do anything else |
| `on_spring` | Ground cards | Lets you set it in an empty rank: what it does to whoever you move there. Only for a card you can aim |
| `choose` | Cards | Lets you choose one of two things: `{ find = 2, heal = 8 }`. `find` is cards from your draw pile. Its text is written for you |
| `suits` | Your cards | Lets it turn up in [an unknown memory](#cards-in-an-unknown-memory) |
| `on_clear` | Negative cards | What else happens once you've cleared it, such as `{ break_chains() }`. A list, or a [script](#moments) |
| `on_wait` | Cards | What it does if you're still holding it when your turn ends, such as `{ discard() }` or `{ vanish() }`. A list, or a [script](#moments) |
| `before_breath` | Negative cards | A [question](#questions): while you hold it, how many of the cards you leave unplayed still get you some breath? `size` is how many there are. Say what it does with `signs` |
| `auras` | Items | What you have for as long as you wear it, written like [an enemy's](#enemies), such as `{ fierce = 1 }`. Its text is written from them. They can't have `lasts` or `ends` |
| `charges` | Items | Quick actions per copy per combat. Leave it out if there's no quick action. With it, `on_use` is the quick action, and `add_to_hand` is how to give you a card |
| `on_use` | Both | What it does: a list of [deeds](#deeds), in order, or a [script](#what-a-script-can-do) |
| `targeted` | Scripts | Makes you choose an enemy. With a list, anything done to an enemy already does |
| `critical` | Cards with a range | Optional caption below the six position dots. Its values come from `in_range` |
| `description` | Cards and abilities | Optional short prose with [placeholders](#card-descriptions). Leave it out to keep the generated wording |
| `text` | Both | Only where the table says so. The rest is written for you |
| `signs` | Scripts | The same without words. See [Signs](#signs) |

**The fields are facts about the card, and the lists are what it does.** The game has to know a fact before you play it, such as what it costs.

**A card you aim at an enemy is an attack, unless it's from the ground, or it only moves you,** as Pocket Sand and Sidestep do. So oil helps it, and it can clear a Fumble. A strike isn't one, because it's aimed at a rank. Nothing has to say so: it's worked out from the list.

### Card descriptions

Use `description` for the short text on a combat card or ability. [Writing for players](writing.md) has the rules for the words. A placeholder inserts a quantity with its unit or icon. For example, `Deal {damage}.` shows “Deal 4” followed by a sword in the game. Text-only views read “Deal 4 damage.” Skip the unit after a placeholder. The game uses the sword, shield, heart, pip and card icons for common quantities. A starred card means a bonus draw. Text-only views include written units and plural forms.

```lua
card {
  id = "jab", name = "Jab", cost = 2,
  description = "Deal {damage}.", critical = "Draw {bonus}.",
  on_use = { damage(4) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
}
```

| Placeholder | Source |
|---|---|
| `{damage}` | Direct damage or sweep, including the hit count. On a strike or totem, its scheduled damage |
| `{trap_damage}`, `{hurt}` | Damage when a trap springs, or damage taken from a card you hold |
| `{block}`, `{heal}`, `{recover}` | Block, health or exertion from the matching effect |
| `{draw}`, `{bonus}`, `{find}` | Cards drawn, drawn as bonuses, or chosen from the draw pile |
| `{range}`, `{push}` | Ranks such as “ranks 1 and 2”, or how many ranks a push moves them |
| `{vulnerability}`, or any other aura | How much of it the card gives. Write its name first, as in `Apply Vulnerability {vulnerability}.` |
| `{dodge_cost}` | The maximum exertion per dodge from a Weaving aura |
| `{timing}` | When a strike lands, including Thunderhead |
| `{discount}`, `{threat}` | The discount on a drawn attack or the threat gained |

Use `\n` to start a line. The first matching effect supplies a value. The loader rejects unknown, unmatched or unavailable placeholders. Use `critical` to show the positional bonus below the divider. Filled dots match the positions in `range`. The tooltip and terminal give the positions in words. For a single sentence without a divider, use `{range}` in `description` instead. Keep `text` on negative cards and scripts that require it. A script with no declared quantities can use plain prose.

The deck shows base figures. A purple highlight marks bonus draws, extra effects in range and values increased by buffs. A three-hit attack at 2 damage per blow reads `3×2`. With an extra 3 on the first hit only it reads `5+2×2`. Aim at an enemy to see its modifiers. The label below the card shows the immediate loss including repeated attacks and reactions, limited by remaining health. Delayed damage is separate.

### Deeds

**A deed is one thing that can happen.** They're the same everywhere in a fight: in what a card does, in what a [talent or an aura](#moments) does, and in an [enemy's move](#what-comes-with-a-move). Cards on the board have [their own](#what-a-card-on-the-board-can-do).

```lua
card { id = "flurry_of_blows", name = "Flurry of Blows", cost = 2, description = "Deal {damage}.", on_use = { damage(1, 3) } }
card { id = "sidestep", name = "Sidestep", cost = 1, on_use = { step_past() } }
effect { id = "cover_up", name = "Cover up", text = "overexerting gives you {n} block", on_overexert = { block(n) } }
```

| Deed | To | What it does |
|---|---|---|
| `damage(4)`, `damage(1, 3)` | An enemy | Damage, or the same damage several times, as [separate blows](rules.md#several-blows) |
| `sweep(7)`, `sweep(5, "fire")` | An enemy | Damage to it and the ranks either side |
| `push()`, `drag()` | An enemy | Pushes it back, or brings it to the front |
| `delay()` | An enemy | [Delays](rules.md#clocks) what it's doing by a turn |
| `apply("burning", 2)`, `apply("fierce", 2, 3)`, `apply("vulnerability", 3, "hit")` | An enemy | Gives it an [aura](#auras). The second number is how much, and the third says [how long it's for](#how-long-it-lasts). A card gives it to everyone it hits. Blinding for 1 turn has to be [timed](rules.md#pocket-sand-and-sidestep), so it can only go on someone who's about to attack |
| `step_past()` | An enemy | You get to it, by swapping it with whoever's at the front. Unlike `drag`, it isn't an attack, and you can't aim it at rank 1 |
| `apply_all("vulnerability", 2, 2)` | Every enemy in the line | Gives them all an aura, without aiming |
| `end_turn()` | You | Your turn ends, once everything else the card or item does has happened. Only for something you use |
| `gain("fierce", 2)` | You | Gives you an aura, in the same way as `apply` |
| `cure("burning")` | You | Ends every aura with that effect. On an aura, it's for whoever has it |
| `threat(1)` | You | Makes some noise. On an aura, it's whoever has it who does |
| `block(4)`, `heal(12)`, `draw(1)` | You | How much |
| `draw_bonus(1)` | You | The same as `draw`, but they're [bonus cards](rules.md#bonus-cards) for as long as you hold them |
| `set_up(1)` | You | Draws one bonus card. If it's an attack, that's how much less it costs for as long as you hold it |
| `recover(4)`, `tire(1)` | You | Lowers or raises your exertion |
| `pull_one()`, `push_one()` | One enemy | Move one rank forward or back |
| `burn_front("burning", 2, 2)` | Ranks 1–3 | Apply Burning 2 for two turns |
| `wide_swing(6)` | Ranks 1–2 | Deal a direct blow to each occupied rank |

These are for effects and auras. `on_caught` can use the first two as well, and enemies can use `mend`:

| Deed | To | What it does |
|---|---|---|
| `hurt(2)`, `hurt(2, "fire")` | Whoever has it | Damage that isn't a hit |
| `mend(2)` | Whoever has it | Heals them, up to their usual health |
| `leech(4)` | Whoever has it | Heals them for as much as the hit did, up to this. Only for `on_blow` and `on_hurting` |
| `counter(4)` | The enemy it's about | You hit them, without a card |
| `damage_behind(5)` | The enemy it's about | Damage to everyone behind them |
| `damage_beside(50)` | The enemy it's about | That percentage of the hit, to whoever was on either side of them |
| `damage_next(size)` | The enemy it's about | Damage to whoever's next behind them, even if they've just died |
| `spill(8)` | The enemy it's about | The same, but only for as much as your blow had left over, up to this. Only for `on_kill` |
| `start_chains()`, `restart_chain()` | You | Counts as playing the first card of every [chain](#chains), or of the one that earned you the card you've just played |
| `stop()` | | [Stops](#stopping-something) what was about to happen |
| `get_up()` | Whoever has it | They get back up as your next turn starts, with half their health, unless you've beaten everyone else who can. Only for `on_death` |
| `at_everyone()` | Everyone in the line | The attack you're playing happens to each of them, with all of its bonuses. Only for `before_again` |
| `others_act()` | | Everything else you've put in the line acts too. Only for `on_act` |
| `carry_over()` | The enemy it's about | The damage you've done to their attack counts towards breaking their next one. Only for `on_landing` |
| `keep_line()` | You | What's in the line is there when your next fight starts. Only for `on_fight_end` |
| `leave_standing()` | You | What's still standing in the line goes on the board. Only for `on_fight_end` |
| `shuffle_in("spike", 2)` | You | Puts cards in your deck before the fight. They have to be negative, or from a trap. Only for `before_fight` |
| `break_chains()` | You | Breaks any [chain](#chains) you've started |
| `discard()` | You | Puts the card that's doing this in your discard pile. Only for a card's `on_wait` |
| `vanish()` | You | Takes the card that's doing this out of the fight, so it isn't in any pile. Only for `on_wait` |
| `use_up()` | Whoever has it | Uses up one stack of the aura that's doing this. In a card's `on_play`, the card goes to the graveyard, and it can only ever be given to you in a fight, by equipment or an aura |
| `keep()` | You | Leaves the card that's doing this in your deck for the next fight. Only for a card's `on_fight_end` |

And these are mostly for enemies. An aura can have any of them except `summon`:

| Deed | To | What it does |
|---|---|---|
| `add_card("daze")` | You | Puts a negative card in your discard pile |
| `add_to_hand("pocket_sand")`, `add_to_hand("flamethrower", 2)` | You | Puts a new [bonus card](rules.md#bonus-cards) in your hand, or several, until the fight ends. It has to be a card that's used up when you play it, or one you could have in your deck |
| `apply_others("fierce", 2, "death")` | Every enemy but this one | Gives them an [aura](#auras), in the same way as `apply` |
| `retreat()` | This enemy | Slips behind everyone |
| `summon("skeleton")` | | Someone new joins, if there's room. They wait until the next turn, so you see their plan first. It's only for an enemy's move |

- **`damage`, `sweep`, and `hurt` can end with a [type of damage](auras.md#types-of-damage):** `"fire"`, `"poison"`, or `"true"`. It's physical if you leave it out.
- **They happen in the order you write them,** and follow whoever they're aimed at. So something that comes after `push()` still happens to the enemy you pushed.
- **Generated text follows the order of the deeds.** For a custom description, keep that order when it matters.
- **An aura is only named in a card's text.** What it means goes in a note under it, which is written from the aura, so the card stays short. `sim/notes.go` writes them, and has the few other things that get one. A test stops any card taking more than 90 letters.
- **To add one,** put it in `deeds` in `sim/deeds.go`, with how a card says it, and how an enemy's plan does. Anywhere that has no way to say it can't use it. Then add it to [the list](../assets/content/README.md), or a test fails.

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
  swaps = { punch = "jab", brace = "pocket_sand" },     -- every Punch becomes a Jab
  loses = { "hunker" },                                 -- and every Hunker is gone
  cards = { "flurry_of_blows", "flurry_of_blows" },
  effects = { relentless = 2 },
  majors = { "combination", "monk" },
  paths = {
    combination = { "keep_going", "never_still" },
    monk = { "toe_to_toe", "wither" },
    -- and so on, for every major that isn't the last
  },
}

talent { id = "combination", name = "Boxer", swaps = { flurry_of_blows = "jab" }, effects = { combination = true } }
talent { id = "toe_to_toe", name = "Toe to toe", replace_with = "dazing_headbutt", effects = { toe_to_toe = true } }
```

| Field | For | What it does |
|---|---|---|
| `keystones`, `minors` | Trees | The talents in it. `minors` can be left out |
| `cards` | Talents | What it adds to your deck for the rest of the run |
| `effects` | Talents | What it does in every fight, written like an [aura's](#auras). A keystone's only count if it's your first one |
| `swaps` | Keystones and majors | A first keystone converts starting cards. A major converts matching cards from its keystone, preserving their numbers |
| `loses` | Keystones and majors | Removes all the named cards from the same source as `swaps` |
| `replace_with` | Majors | Trade one eligible permanent card the player selects for this card. Use alone or with effects. Cannot be combined with `cards`, `loses` or `swaps` |
| `majors` | Keystones | The first majors it offers |
| `paths` | Keystones | What each major leads to. There have to be enough to fill all your room for majors |

- **Where a talent is listed is what makes it a keystone, a major, or a minor.** Nothing in the talent itself says so. Several keystones in a tree can lead to the same major.
- **A talent needs a deck change or an effect.** Its text is written from these.
- **With `effects`, it becomes an aura with the same `id`,** which you have in every fight. So the rules never look for a talent, only for its effect.
- **Most new talents are only Lua.** If one reacts to something, its effect is a list of deeds for that [moment](#moments). If it adds to a number the rules already have, its effect [`adds`](#effects) to it.
- **An effect that changes a rule answers a [question](#questions), or [stops something](#stopping-something).** Being able to break quick attacks is a question: how much damage does it take? If nothing fits, add a question or a moment that any content could use, and not a `marker`.
- **`bare_hands` is the talent everyone starts with.** It's the only one that isn't in a tree.
- **Loading fails** if a talent is in two places, or isn't in a tree, or if nothing gives you a card, or lets you [earn](#chains) it. It also fails if a path stops too early, comes back to a major it's already been through, or has something that nothing leads to.

### Chains

[Chains](combat.md#chains-direction) explains how they work.

```lua
chain { id = "one_two", name = "One-two", cards = { "jab", "jab" }, consecutive = true, earns = "uppercut" }
```

- **`cards` are played in that order,** and there have to be at least two. Each one's text says what the chain is.
- **`consecutive = true`** resets progress when a different card is played. Equipment activations and abilities leave it alone.
- **`earns` is written like any other card of yours.** Only a chain can give it to you, so it's gone when your turn ends.
- **Loading fails** if no talent gives you one of the `cards`, or if one gives you what it earns.

### What a script can do

`game:damage(target, n)`, `game:sweep(target, n)`, `game:push(target)`, `game:drag(target)`, `game:delay(target)`, `game:apply(who, aura, n)`, `game:spend(who, aura, n)`, `game:cure(who, effect)`, `game:gain_block(n)`, `game:heal(n)`, `game:recover(n)`, `game:tire(n)`, `game:draw(n)`, `game:mend(who, n)` and `game:add_card(id)`. Most have the same name as their [deed](#deeds), but `block` is `gain_block`, because `game.block` is how much you have. `mend` heals anyone, up to their usual health. `tire` raises your exertion, but never past the end of the bar. `add_card` puts a negative card in your discard pile until the fight ends. `who` is `target` or `game.you`, and `n` is 1 if left out for `apply` and `spend`. `spend` returns how many there were to use up. `cure` ends every aura with an effect. Auras can also use `game:hurt(who, n)`, for damage that isn't a hit. To add another action, put it in `actions` in `sim/scripts_game.go`. **A script can't use the deeds themselves,** because those only say what to do, and `game` does it.

## Adventurers

```lua
adventurer {
  id = "marta", name = "Marta", tree = "brawler",
  slots = 0,
  recovery = 1,
  effects = { marta = 1 },
  ability = { name = "Deep breath", description = "Recover {recover}.", on_use = { recover(4) } },
}
```

- **An ability works like a card.** It has an `on_use` and accepts the same [description placeholders](#card-descriptions). It can't be aimed at an enemy yet.
- **`tree`** is the [tree](#talents-and-trees) that's open when they wake up.
- **`slots`** is how many [equipment slots](items.md#slots-decided) they start with, from 0. Everyone has to say. `mostSlots` in `sim/loadout.go` is the place to add a limit.
- **`recovery`** is how much exertion they get back each turn, before counting unplayed cards.
- **`effects`** is their passive, written like a [talent's](#talents-and-trees). It becomes an aura with the same `id` as them, and its text is written for you. If their passive is something else, such as more `slots`, say it with `passive` instead.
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

**An enemy repeats its `plan` in order.** It starts from a random step, unless it has `fixed_start`. `auras` lists any [auras](#auras) it always has, such as `{ "taunting" }` or `{ leech = 4 }`. `on_death` is a list of what comes of beating it, using the same deeds as `on_land`, and the player is told. Each step has either `damage`, or `prepare` for something that does none, such as calling for help. It can also have the fields below.

| Field | What it does |
|---|---|
| `turns` | How long it takes to land, from 2 to 4. It lands the same turn if this is left out. A step with this needs `breaks` and `winds_up` too |
| `breaks` | How much damage from hits [breaks](rules.md#clocks) it. It has to be less than the enemy's health |
| `winds_up` | What it looks like while you wait, such as "raises its club" |
| `type` | What [type of damage](auras.md#types-of-damage) it does, if it isn't physical |
| `front` | It has to be in the [front two ranks](rules.md#ranks), and moves there first if it isn't |
| `back` | The same, for the [back two ranks](rules.md#ranks). A step can't need both |
| `on_hurting` | [What else happens](#what-comes-with-a-move) if any damage gets past your block. Needs `damage` |
| `on_land` | What else happens either way |
| `text` | Only for a script. The rest of the plan is written for you |

### What comes with a move

```lua
{ damage = 5, front = true, on_hurting = { add_card("daze") } },
{ damage = 7, front = true, on_hurting = { gain("bleeding", 1) }, on_land = { retreat() } },
{ damage = 7, front = true, on_hurting = { mend(size) } },      -- heals for what gets through
{ prepare = "beats a drum", on_land = { apply_others("fierce", 2, "death") } },
{ prepare = "digs up a grave", on_land = { summon("skeleton_warrior") } },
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

[Auras](auras.md) are conditions, such as burning. **An effect says what happens. An aura says which ones go together, and how it stacks. Whatever gives it says how much, and for how long.** Use one of [the shared words](auras.md#the-shared-words) before you write a new aura. They're in `conditions/`.

```lua
effect { id = "burning", name = "Burning", text = "{n} fire damage a turn", on_turn = { hurt(n, "fire") } }
effect { id = "exposed", name = "Exposed", text = "+{n} damage from hits", adds = "damage_taken" }

aura { id = "burning",       name = "Burning",       max_stacks = 99, lasts = 3, more = "starts_again", effects = { burning = 1 } }
aura { id = "vulnerability", name = "Vulnerability", max_stacks = 99, effects = { exposed = 1 } }
```

**The number after each effect is its strength,** for each stack. It's `{n}` in the effect's text, and `n` in what it does. An aura's text is written from its effects. On someone who has it, that shows the total for all their stacks, but only if everything it does is an effect with `adds`. Otherwise, it's for one stack.

### Signs

**The symbols on a card are [worked out from what it does](look/building.md#symbols-from-code-decided).** You only type them for something that can't be worked out: a script, a `marker`, or a prize that pays for danger.

```lua
signs = { "danger > find", "5 danger > +1 find" }
```

- **Each piece of text is one line.** Words are meanings, and `>` is the ▸ between a reason and what comes of it.
- **A number goes before what it counts.** `n` is the effect's strength.
- **`sim/signs.go` lists every meaning,** and loading fails if you use one that isn't there. `mise run play` then `signs` prints them for everything you can see.

### Effects

| Field | What it does |
|---|---|
| `text` | What to tell the player. `{n}` becomes the strength |
| `bad` | It's bad for whoever has it. Auras can say this too |
| `signs` | The same without words, for a `marker`. See [Signs](#signs) |
| `adds` | Adds the strength to one of [the rules' numbers](#numbers) |
| Any [question](#questions) | How much to add, when that depends on something |
| `only` | `"you"` or `"them"`, if it means nothing to the other side. So one aura can do something different to each, as Slow does |
| `marker` | It does nothing itself, because something else looks for it |
| Any [moment](#moments) | What happens then |
| Any [moment that can be stopped](#stopping-something) | What it stops, and what comes with that |
| `once_a_turn` | Whatever it does at its moments, it only does the first time each turn, counting all of them together. Each piece of equipment you're wearing gets its own go |
| `only_if` | A [question](#moments) that's asked at each of its moments. If the answer's `false`, nothing happens, and it doesn't use up `once_a_turn` |
| `keeps_up`, `how_much` | Another aura they have for as long as they have this one, and a [question](#questions) for how much. See below |
| `after` | The effects it has to come after, such as `{ "openings" }`. See below |

#### Keeping up another aura

```lua
effect {
  id = "frenzy", name = "Frenzy",
  text = "Fierce {n} for every 4 Bleeding on your enemies", signs = { "4 hurt > +n damage" },
  keeps_up = "fierce",
  how_much = function(game, me, aura) return aura.amount * math.floor(game:enemy_stacks("bleeding") / 4) end,
}
```

- **`how_much` is asked again whenever anyone's auras change,** so it's always right. If the answer's 0, they don't have it.
- **It can only keep up an aura that doesn't end by itself,** and that doesn't keep up another.

#### The order effects happen in

**When several effects react to the same moment, the order they're written in decides,** whichever you had first. The files go in order of their paths. **If it matters, say so with `after`,** and don't rely on what a file is called. An effect that could kill someone goes after the ones that only help you, so Knockout has `after = { "second_wind", "openings" }`.

#### Numbers

| Number | What it is |
|---|---|
| `damage_taken` | By every hit on them |
| `damage_dealt` | By their hits. On you, that's your attacks, not items |
| `extra_turns`, `fewer_turns` | More or fewer turns for an enemy's slow attacks, as they start, without the usual delay penalty. They always take at least 1 |
| `damage_stopped` | Less damage from every hit and each turn, down to 1. Not from true damage |
| `damage_returned` | Damage to whoever lands an attack on them |
| `breath_lost`, `breath_gained` | How much less or more exertion you recover each turn, down to zero recovery |
| `extra_pips` | How much longer your exertion bar is |
| `hand_size` | How many more cards you can hold as a turn starts |
| `max_health_lost` | A percentage off your maximum health |

Only `damage_taken`, `damage_dealt`, `extra_turns`, `fewer_turns`, `damage_stopped`, and `damage_returned` do anything for an enemy.

**These are only for plain amounts.** If it depends on anything, such as how hurt you are, don't add a number here. Answer a [question](#questions) instead.

### Auras

| Field | What it does |
|---|---|
| `effects` | Which ones, and how strong. `true` means 1 |
| `lasts` | How many of your turns, unless whatever gives it [says otherwise](#how-long-it-lasts). If neither does, time doesn't end it |
| `ends` | What else ends it, unless whatever gives it says otherwise. It takes the same words |
| `more` | What [getting more of it](auras.md#getting-more-of-the-same) does: `"starts_again"`, or `"lasts_longer"`. Otherwise, it builds up, and each part ends in its own time |
| `max_stacks` | The most that count. 1 if left out |
| Any [moment](#moments), and `text` | For something only this aura does. If that's only `before_fight`, its text can be written for you |

#### How long it lasts

`apply`, `gain`, `apply_all`, and `apply_others` can say how long it's for, after how much:

| Written as | It ends |
|---|---|
| `apply("fierce", 2)` | However the aura says, or with the fight |
| `apply("fierce", 2, 3)` | After 3 of your turns |
| `"hit"` | With the next hit they take, however much of it there is |
| `"attack"` | With your next attack |
| `"death"` | When the enemy who gave it dies |
| `"rest"`, `"level"`, `"run"` | When you rest, go down a level, or finish the run. Only on you, and these outlast the fight |

An aura that outlasts a fight can't have `lasts`, or do anything when it goes.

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
| `on_death` | It's died | |

And these are for you, so they're what most talents use. The ones marked * aren't about any enemy, so nothing that needs one can be in the list.

| Moment | When | `size` |
|---|---|---|
| `before_fight` * | Your deck's about to be shuffled. It happens once for every stack, and only `shuffle_in` can be in the list | |
| `on_fight_start` * | Before you draw your first hand | |
| `on_blow` | Once per damaging direct blow. Reactions cannot trigger it recursively | Damage dealt by this blow |
| `on_attack` | You've attacked someone. If it happens twice, so does this | |
| `on_break` | You've broken someone's attack | How much it would have hurt you |
| `on_blind` | You've just Blinded someone, before they miss | |
| `on_dodge` | Someone's attack has missed you | |
| `on_hurt` | An attack got past your block | How much got through |
| `on_unhurt` * | Everyone's had a turn, and no attack hurt you | |
| `on_kill` | Someone's died, whatever killed them | How much of your blow was left over |
| `on_hit` | You've hit one enemy, with a card, a strike, or a counter. Not with a sweep | How hard, before anything of theirs changes it |
| `on_push` | You've pushed someone back, and they're where they've ended up, before any trap there | |
| `on_collide` | You've pushed one enemy into another, once for each of them | |
| `on_chain` * | You've finished a [chain](#chains) | |
| `on_finisher` * | You've played what a chain earned you | |
| `on_clear` * | You've cleared a card that gets in your way | |
| `on_overexert` * | You've overexerted | |
| `on_wait` * | Your turn's over | How many cards of yours you left unplayed |
| `on_strike` | One of your strikes has landed | |
| `on_act` * | Something you've put in the line has acted | |
| `on_landing` | An enemy's about to do what it's been busy with | |
| `on_blind_early` | You've Blinded someone for this turn, but they're still winding up. You can only aim at them if something of yours reacts to this | |
| `on_fight_end` * | You've won | |

- **Instead of a number, a deed can use `n`,** which is how strong the effect is for every stack, or **`size`,** which is how big the moment was. They can be multiplied, such as `n * size` or `n * 2`. If that comes to nothing, it doesn't happen.
- **None of it is you attacking,** so your bonuses don't count. Only `counter` is.
- **Cards drawn while it isn't your turn** wait until it is.
- **To add a moment,** put it in `moments` in `sim/moments.go`, and call `happens` where it does.

**`only_if` narrows a moment down.** This is all of a Hookblade:

```lua
effect {
  id = "snagging", name = "Snagging", text = "your first hit each turn on someone you moved does {n} more", signs = { "drag > +n damage" },
  only_if = function(game, me, hit) return hit.moved end,
  before_blow = function(game, me, hit) return hit.amount end, once_a_turn = true,
}
```

**A moment can be a script instead of a list,** for anything a list can't say:

```lua
effect {
  id = "burning", name = "Burning", text = "{n} damage a turn", on_turn = { hurt(n, "fire") },
  before_applied = function(game, who, aura) return aura.from == nil or not game:has(aura.from, "wet") end,
}
```

- **`who`** is whoever has the aura. If that's an enemy, it has the same fields as [`me`](#enemies-that-think).
- **`aura`** has `stacks`, `amount` (the strength for every stack), `size`, `from` (the enemy who gave it, or `nil`), and `why` when it's being removed: `"time"`, `"spent"`, `"cured"`, `"death"`, `"giver_died"`, or `"taken_off"`, when it came from equipment.
- **It also says about the enemy:** `in_front`, if they're in the front two ranks, `moved`, if they've been moved this turn, and `behind`, which is the rank right behind them, as a target for `game:damage`. `behind` is `nil` if there isn't one.
- **`before_applied` and `only_if` are [questions](#questions) too.** They have to return `true` or `false`.
- **Auras that keep setting each other off** stop the game, and say which one it was.

### Stopping something

**Some auras stop something before it happens. The list says `stop()`, and whatever comes with it.** This is all of Aegis:

```lua
effect {
  id = "aegis", name = "Aegis", text = "the next attack to hit does nothing", signs = { "no hurt" },
  before_hurt = { stop(), use_up() },
}
```

| Moment | What's about to happen |
|---|---|
| `before_hurting` | An enemy's attack is about to hit you. If it's stopped, it misses |
| `before_hurt` | An attack is about to hit them, or you |
| `before_act` | An enemy's [clock](rules.md#clocks) is about to move. Only for enemies |
| `before_step` | They're about to move by themselves. For you, that's dodging, or a Sidestep |
| `before_moved` | You're about to push or drag them |
| `before_reeling` | You've broken their attack, so they'd lose a turn |
| `before_lock` | Overexerting is about to lock some of your pips |
| `before_again` | You've overexerted, and an attack you aim is about to happen the second time |
| `before_waiting` | One of your strikes is about to wait for next turn. If it's stopped, it lands now |
| `before_trampled` | An enemy's about to step into a rank where you've put something. Only `stop()` does anything here |

- **It has to be a list with `stop()` in it,** and not a script. That's how the rules can tell you what will be stopped, without anything happening. `only_if` and `once_a_turn` still work.
- **Only the first aura that stops it does anything,** so two of them don't both get used up.
- **To add one,** put it in `stoppable` in `sim/stopping.go`, and ask `stopped` where it's about to happen, or `wouldStop` to look ahead.

### Questions

**A question is a script that says how much, and changes nothing.** Use one for any number that depends on something. It returns a whole number, 0 or more, and `amount` is how strong the effect is for every stack.

| Question | Asked about | What it can know |
|---|---|---|
| `before_attack` | An attack of theirs: how much more does each blow do? It's for you or an enemy | `health` and `max_health` of whoever's attacking, and `rounds`, which is how many turns the fight will have lasted when it lands. For you, `held` is how many turns you've held the card. For an enemy, `slow` is whether it takes more than a turn, and `windup` is how many turns that is |
| `before_blow` | Someone you're about to hit: how much more do they take? | The same as a [moment](#moments) |
| `before_strike` | One of your strikes: how much more does it do? | |
| `before_break` | A blow of yours: how much more does it count for, towards [breaking](rules.md#clocks) an attack? Not if someone's shielding them | `size`, the damage it did |
| `before_cost` | A card of yours: how much less does it cost? | `is_attack`, and `game.attacks`, which is how many you've played this turn |
| `before_hit_behind` | A hit on someone behind an enemy that has this: how much does it stop? Only the best one counts. It's also asked about a hit of 100, to show who's protected and by how much | `size`, the damage |
| `before_heal` | Some healing for whoever has it: how much of it don't they get? | `size`, the healing |
| `before_dodge` | Dodging: how much damage does each exertion get you out of? 0 means you can't dodge | |
| `before_dodge_cost` | Dodging one attack: what's the most it can cost? There's no limit if nothing answers | |
| `before_dodge_room` | A turn of dodging: what's the most you can spend? There's no limit if nothing answers | `game.attacks` |
| `before_repeat` | An attack of yours: does it happen again? Anything but 0 means it does, once | |
| `before_unbreakable` | An attack that can't be broken: how much damage breaks it anyway? 0 means it still can't be | `size`, the damage it would do to you |
| `before_absorb` | One of your strikes: how much exertion do you get back for taking it in yourself? 0 means you can't | |
| `before_shift` | Something you've put in the line: how many ranks can your quick action move it? 0 means you can't | |
| `before_stuck` | A card that gets in your way: how much damage does it do if you play it as an attack? 0 means you can't play it | |

```lua
effect {
  id = "drawn_out", name = "Drawn out", text = "quick attacks gain +{n} per turn the fight has lasted", signs = { "each_turn > +n damage" },
  only_if = function(game, me, attack) return not attack.slow end,
  before_attack = function(game, me, attack) return attack.amount * attack.rounds end,
}
```

- **They're asked all the time,** to show you what a card would do. So only `before_blow` can be `once_a_turn`.
- **To add one,** put it in `asked` in `sim/moments.go`, and call `asks` where the number's needed.

## The board

Everything in [the dungeon](dungeon.md) is in `monsters/`, `keepers/`, `board/`, and `dungeons.lua`. **What a card does to a fight is always an [aura](#auras)**, so a new one never needs new combat rules.

**Never add a switch to say how something behaves,** here or in a fight. Everything here is a hook: `on_` and the moment it happens. Most are lists of [deeds](#what-a-card-on-the-board-can-do), and the card's text is written from them. One that has to work something out is a function, and needs its own `text`.

```lua
delve_card {
  id = "thin_air", name = "Thin air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("slow", { 1, 2, 3 }), apply("slow") },
  challenge = {
    text = "don't overexert",
    kept = function(fight) return fight.overexerted == 0 end,
    on_kept = { gain("full_of_breath") },
    on_broken = { strain(1) },
  },
}
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", gives = { apply("fierce", 2) } }
delve_stop {
  id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { items { 2, 3, 3 } },
  on_unmet = { apply("fierce", { 2, 3, 3 }), apply("mending", 2), apply("harrying") },
}
delve_ask { id = "full", name = "Leave no empty places", met = function(floor) return floor.empty == 0 end }
```

| In the file | What it is |
|---|---|
| `delve_card` | Anything that can be on the board, or on top of something on it. Its `kind` is `monster`, `keeper`, `terrain`, `prize`, `treasure` or `event` |
| `delve_pair` | What fighting two kinds of monster together does, and to which of them |
| `delve_rule` | [What every fight on the board starts with](#what-every-fight-starts-with), however you got there |
| `delve_stop` | Somewhere on [the map](rules.md#the-map) of a level |
| `delve_ask` | [Something a floor can ask for](#what-a-floor-asks-for) |
| `delve` | [A dungeon](#dungeons) |

**Three numbers are for levels 1, 2, and 3,** as in `hurt { 4, 6, 8 }`. They're the card's own levels, or the dungeon's for a stop. One number, as in `heal(4)`, is the same at every level.

### When a card on the board does something

| Hook | When it happens | Which cards |
|---|---|---|
| `on_reach` | You reach it | Any that you don't fight |
| `on_past` | You've got past it | Any |
| `on_held` | A round ends, and it's still in your hand. Only `grow()` can go in it | Any |
| `on_descend` | You go down a level with it in your hand. Only `grow()` | Any |
| `on_won` | You've won a fight it touches. Only `grow()` | Terrain |
| `on_given` | A round ends, and you've given it a card. It happens to that card, so it's only `grow()`. Having it is what lets you give it one | Events |
| `gamble` | You choose to try it when you get there. `likes` is what turns its marks good, and then either `on_well` or `on_badly` happens. The odds are in [the rules](rules.md#events) | Events |
| `on_fight` | A fight starts that it touches. It has `gain` for you, and `apply` for everyone else | Terrain |
| `on_claim` | The round ends, and you've won a fight it touches. It's a function, told `row` and how much `danger` there was | Prizes |
| `challenge` | You walk across it. `kept` is a function, asked about each `fight` you've had in it, and then either `on_kept` or `on_broken` happens | Terrain |
| `beside` | For as long as it's on the board. It has a list for each kind of neighbour it does something to | Any |
| `for_each_beside` | The same, but it's what the card gets. It counts once for every neighbour of that kind | Monsters |
| `gains` | They reach a level. It has a list for level 2, and one for level 3, and every monster needs both | Monsters |
| `appears` | It might be drawn, or put on the board. It's a function, told the threat level, that says whether you could meet it yet | Monsters |

**A neighbour can be a kind, a tag, or the ID of one card.** What a gamble `likes` can also be `"empty"`, for an empty place. So `for_each_beside = { hound = { apply("fierce", 2) } }` only counts Hounds.

### What a card on the board can do

These are [deeds](#deeds) too, but they happen on the board, so they aren't the same list. Some have the same name as one for a fight, because they mean the same to you.

| Deed | Where | What it does |
|---|---|---|
| `hurt(4)`, `strain(1)`, `threat(6)` | Whenever something happens to you | Takes health, puts Strain in your deck, or raises threat |
| `heal(4)`, `clear_strain(2)` | The same | The opposite of the first two |
| `gain("patient")` | The same, and `on_fight` | Gives you an aura, and how many stacks. Outside a fight, it has to be one that [outlasts a fight](#auras) |
| `catch_breath()` | The same | Counts as a [gap](board.md#gaps-direction) |
| `items(1)` | The same, and at a stop | You find some |
| `experience(2)` | The same | You learn that much |
| `offer_memory(3)` | The same | You choose one of that many cards, as an [unknown memory](#cards-in-an-unknown-memory) would offer |
| `follow("ghoul")` | The same | An enemy follows you, and is in your next fight |
| `grow()` | `on_held`, `on_descend`, `on_won`, `on_given` | The card goes up a level |
| `apply("burning")` | `beside`, `for_each_beside`, `gains`, `on_fight`, `on_unmet` | Gives monsters an aura, and how many stacks |
| `apply_one("calling")` | `gains` | Gives it to only the first of them |
| `make_camp()`, `go_down()` | A stop's `on_arrive` | You can rest or prepare your equipment here, or it's the way to the next level |

- **A list that can't use a deed says so when the game starts.**
- **To add one,** put it in `rowDeeds` in `sim/delve_deeds.go`, with how a card says it in each list that can have it.

### Facts about a card on the board

| Field | What it is |
|---|---|
| `enemies` | The [bands](rules.md#what-monsters-can-do) you could meet, with a list for each. A monster's lists each have five in them, and a group is the first three, four, or five, so put whoever makes the fight interesting in the first three. A Keeper's have three, and he's first |
| `merged` | What two of them are called on top of each other, and then three |
| `becomes` | What it leaves behind |
| `items`, `collars` | What treasure is worth when the round ends |
| `tags` | Anything other cards might look for, such as `undead` |
| `stands_for` | The card this was in a fight, if you [left it standing](rules.md#remembering). Only a talent puts it on the board |

### Stops on the map

| Field | What it does |
|---|---|
| `on_arrive` | What happens when you get there |
| `on_open` | The same, but only if you choose to open it. It can cost `threat` too |
| `guard` | The card fixed in the last place on the board before it |
| `on_met` | What you get for each floor on the way that has what it asks for. It's one deed for each floor, from the top |
| `on_unmet` | What everyone on the last floor starts with, for each floor that doesn't. It's the same kind of list, but only `apply` can go in it |

There has to be one stop that goes down, one where you can rest, and at least three in all. A stop can have `on_met` or `on_unmet`, but not both. **A `keeper` card can have `on_unmet` too,** for his own board.

### What a floor asks for

**A `delve_ask` has a `name`, which is what it tells you to do, and `met`.** That's a function, told about the `floor`, that says whether it has what it asks for. It's asked again every time you move a card.

| On the `floor` | What it is |
|---|---|
| `empty` | How many places have nothing in them |
| `kinds` | How many different kinds of card there are. A Keeper counts as a monster |
| `fights` | How many separate fights there are |
| `alone` | How many of those are only one card of monsters. Merged cards count as more than one |
| `floor:count("terrain")` | How many cards match a kind, a tag, or an ID, with every merged one counted |
| `floor:starts_with("monster")` | Whether the first place has one |

- **Only ask about the layout,** and never about a fight. A [challenge](#when-a-card-on-the-board-does-something) is for that.
- **You don't have to say when it's fair to ask.** The rules look for a board that would meet it, with the hand you have. Something that hardly ever fits just won't come up much.
- **To add a new fact,** put it in `floorFields` or `floorQuestions` in `sim/scripts_row.go`.

### What every fight starts with

**A `delve_rule` says which auras a fight on the board starts with, however you got there.** `board/arriving.lua` has it. Each field is a list:

| Field | When | Deeds |
|---|---|---|
| `on_tired` | There was no gap since your last fight | `gain` |
| `on_rested` | You left a gap just before it | `gain` |
| `on_deeper` | Once for every level you've gone down, for everyone you fight | `apply` |
| `on_collar` | Once for every Keeper's Collar you've found, for the Keeper | `apply` |

The text about gaps and collars is written from these. If there's more than one `delve_rule`, they all count. The game won't start without all four.

### Dungeons

A `delve` lists its `keeper`, the equipment IDs in `finds`, and a board `deck` for each level. Each `items` reward rolls independently from `finds`.

**It has three hooks, and all of them are functions:**

| Hook | When it happens | What it's told |
|---|---|---|
| `on_round` | Each round starts, or the Keeper comes | `row` |
| `on_win` | You've won a fight | `row`, and the `fight` |
| `on_notice` | You reach a level of threat, and again for each of them when you go down | `row` |

| What it's told | What's in it |
|---|---|
| `row` | It can read `level`, `round`, `threat`, `threat_level`, and `guards`, which is how many monsters are fixed on the board. It can do `row:bring("rats", "ogre")`, which puts one of those in a random empty place, on a floor with the fewest of the dungeon's cards, and `row:shuffle_in("hound", 1)`. It can also do `row:gain_experience(n)`, `row:add_threat(n)`, `row:heal(n)`, `row:find_items(n)`, and `row:offer_memories(choices, picks)` |
| `fight` | `danger`, `rounds`, `overexerted` (how many times), `felled_in_a_turn` (the most health of anyone you beat in one turn, from full), and `last_card_held` (how many turns you'd held the card that won it) |

- **Nothing hidden from the player is ever in either of these,** because the preview runs the same hooks.
- **To add something,** put it in `rowFields`, `rowActions`, or `victoryFields` in `sim/scripts_row.go`.

### Cards in an unknown memory

**Give any card of yours a `suits` hook, and it can turn up in an [unknown memory](board.md#unknown-memories-decided).** The ones that aren't anybody's are in `cards/unknown_memories.lua`. It says how likely you are to be offered it, where 2 is usual, and 0 is never.

```lua
card {
  id = "trip", name = "Trip", cost = 2, on_use = { damage(2), apply("stunned") },
  suits = function(you) if you:knows("heavy_hands") then return 5 end return 2 end,
}
```

`you` has `cards` and `attacks` (how many are in your deck), `strains`, `health`, and `max_health`. It can also ask `you:count("jab")` for how many of a card you have, and `you:knows("striker")` for a talent.

## Two kinds of script in a fight

*[The board's hooks](#dungeons) have their own lists of what they can see and do.*

| Kind | Functions | Can |
|---|---|---|
| **Actions** | `on_use`, and every [moment](#moments) that isn't a question | Read the fight, and change it |
| **Questions** | `choose`, `before_applied`, `only_if`, and [the ones about numbers](#questions) | Only read it |

Questions get asked at any time, even just to draw a card, so they can't be allowed to change anything.

**Both can read** `game.round`, `game.health`, `game.max_health`, `game.block`, `game.exertion`, `game.locked` (pips you can't use), `game.strains`, and `game.winded`, and use `math.floor` and `math.max`. They can also count someone's aura with `game:stacks(who, aura)`, or every enemy's together with `game:enemy_stacks(aura)`, ask how many turns it has left with `game:turns_left(who, aura)`, which is 0 if time doesn't end it, or look for an effect with `game:has(who, effect)`, where `who` is `target`, `game.you`, or `me`. **Look for the effect if you can,** so it works wherever it came from. **Nothing hidden from the player is ever added to this list,** such as the draw pile, so enemies can't cheat.

## Rules for scripts

- **They ask, and Go does it.** Everything a script does goes through `game`, so it makes events, and can be tested and replayed.
- **They remember nothing.** A script can read a number or some text from outside its function, but can't change it, and can't use a table from outside at all. Otherwise replays would drift, and working out what a card would do could change the real fight.
- **They can't reach anything else:** no files, clock, random numbers, or `pairs`, which has no promised order. If a card needs luck, `game` will offer it from the fight's seed.
- **They have to end.** A script that runs for more than 100,000 instructions is stopped, and named in the error. It counts instructions instead of time, so it's the same on every computer.
- **Mistakes stop the game from starting.** An unknown field or deed, a missing name, or a talent that lists a card that doesn't exist is an error that says where to look, such as `talents/bare_hands.lua:10: there's nothing called "damge"`. A script that goes wrong while you play also stops the game, so **play each new script in a headless fight**.

## Left for later

- **Some numbers are still in Go:** how much experience brings back a memory, how much threat resting or preparing equipment adds, and what each threat level changes.
- **[Idea]** Reload the files while the game is running, so you can change a card and see it straight away.
- **[Idea]** Players' own content. It would need stronger limits, such as on how much memory a script can use.
