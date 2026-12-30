# What you can use in Lua

Everything a card, item, fragment, enemy, or board card can do, to look up while you write one. [Content in Lua](../../docs/content.md) links to the readers for each field.

Run `mise run cards` and choose [**Edit Lua**](../../docs/content.md#edit-lua-in-studio) on a saved definition or **Lua files** in the top bar. Choose **Validate** to check and review an edit before saving.

- [Which kind do I need?](#which-kind-do-i-need)
- [Things that happen in a fight](#things-that-happen-in-a-fight): damage, block, moving enemies, cards
- [Keywords](#keywords): Retain, Expend, and the rest
- [Classes, fragments, and stars](#classes-fragments-and-stars): what one copy of a card can gain
- [Conditions](#conditions): stun, burn, blind, and the rest
- [When things happen](#when-things-happen): `on_turn`, `on_kill`, and the rest
- [Scripts](#scripts): `game:damage(target, 4)`, and what you can ask
- [The board](#the-board)
- [Three Stacks and exploration items](#three-stacks-and-exploration-items)

## Which kind do I need?

| You want | Write | Example |
|---|---|---|
| Something simple | A list | `on_use = { damage(3), apply("stunned") }` |
| An amount based on the fight | A calculated action | `on_use = { damage(1, { value = "exertion" }) }` |
| A fixed unknown memory weight | A whole number | `suits = 2` |
| A choice that needs custom logic | A script | See the [Shaman’s hexes](classes/shaman/hexes.lua) |

**Lists and scripts don't share functions.** `damage(4)` only works in a list, and `game:damage(target, 4)` only works in a script.

```lua
card {
  id = "body_blow", name = "Body Blow", cost = "3+",
  description = "Deal {damage}.\nStun target.",
  on_use = { damage(3), apply("stunned") },
}
```

A list happens in order. Something has to give you the card too: [Adding an ability](../../docs/content.md#adding-an-ability) says what.

For unknown memories, leave out `suits` to keep a card out of the pool. A weight of zero declares a source but gives the card no chance of appearing. Use a nonnegative whole number for a fixed weight. Use a function such as `suits = function(you) return 2 + you.strains end` when the answer depends on the person.

For a scripted `on_use`, set `role` to `"offensive"`, `"defensive"`, `"both"` or `"neutral"`. This keeps the role stable when you change signs. Older scripts without a role still use the damage sign for the attack frame. Lists infer the role from their actions unless you set it yourself.

Negative cards can give just a `description` alongside their clearing rules. The game reads it aloud with the words for any icons. Add `text` if a short summary should differ. See [Daze and Fumble](cards/in_your_way.lua).

## Things that happen in a fight

These go in lists. [Deeds](../../docs/content.md#deeds) has the details.

### On cards, items, and abilities

Effects can use these too, except `end_turn`. An adventurer’s `ability` and an item’s active action both take an `on_use` list. Add `charges = 2` inside the ability to allow two uses per fight. The default is one. If a step needs a target, the player must aim. For example, `ability r2` targets rank 2 in the terminal.

**Hurt an enemy**

| Write | What it does |
|---|---|
| `damage(4)` | 4 damage to your target |
| `damage(1, 3)` | 1 damage, 3 times |
| `damage(4, "fire")` | A type of damage: `"physical"`, `"fire"`, `"poison"`, or `"true"`. `sweep` and `hurt` can have one too |
| `sweep(7)` | 7 damage to your target, and the ranks either side |
| `damage_ranks(1, 2, 6)` | 6 damage to everyone in ranks 1 to 2. No target needed |
| `damage_all(3)` | 3 damage to every enemy in the line. No target needed |

**Move or slow down an enemy**

| Write | What it does |
|---|---|
| `push()`, `push(3)`, `pull(2)` | Push back or pull forward 1 to 5 ranks. A push defaults to 2. Stop at the end of the line. |
| `swap(1)`, `swap(1, 3)` | Swap the target with rank 1, or exchange the occupants of ranks 1 and 3 without aiming. Both ranks must have an enemy. |
| `push_one()`, `pull_one()` | Back or forward 1 rank |
| `drag()` | To the front |
| `step_past()` | Swaps it with whoever's at the front. You must be able to move and choose a target behind rank 1 |
| `delay()` | What it's doing takes a turn longer |
| `delay({turns=2, move="attack", target="ranks", first=1, last=3})` | Delay attacks in ranks 1 to 3 by two turns. Choose `"preparation"` for preparations or omit `move` for both. |

If either enemy is Immobilized, neither moves. Add `"allow_immobilized"` as the last argument to a numbered push or pull, a swap or `step_past` to make an exception for that action. For example, `swap(1, 3, "allow_immobilized")` still respects Stability. Only pushes trigger collisions.

**Give a condition.** [Conditions](#conditions) has the names, and how to say how long.

| Write | Who gets it |
|---|---|
| `apply("stunned")` | Your target |
| `apply_all("vulnerability", 2, 2)` | Every enemy in the line |
| `apply_ranks(1, 3, "burning", 2, 2)` | Everyone in ranks 1 to 3 |
| `gain("fierce", 2)` | You |
| `cure("burning")` | Ends every aura with that *effect* on you. In an effect, it's for whoever has it |

**Help yourself**

| Write | What it does |
|---|---|
| `block(5)` | 5 block |
| `heal(12)` | 12 health |
| `recover(4)` | Lowers your exertion by 4 |
| `tire(1)` | Raises your exertion by 1 |
| `roll(1)` | Rolls 1 more die now. If your turn is over, you roll it next turn |
| `roll_fewer(1)` | You roll 1 fewer die next turn. You always roll at least 1 |
| `draw(1)` | Draws a card |
| `draw_bonus(1)` | Draws a bonus card |
| `draw_bonus(2, {discount=1, filter="attack", this_turn=true})` | Draw two bonus cards. Attacks drawn this way cost one less this turn. Omit the filter for all cards or the time limit to keep the discount while held. |
| `set_up(1)` | Draws a bonus card. If it's an attack, it costs 1 less |
| `add_to_hand("punch", 2)` | Puts 2 new Punches in your hand. It's 1 if you leave out the number |
| `threat(1)` | Makes some noise |
| `end_turn()` | Your turn ends, once everything else has happened |

**Change a die**

Only an ability can use these, for someone who [rolls dice](#dice).

| Write | What it does |
|---|---|
| `match_die()` | You choose 2 dice. The first one becomes the same as the second |
| `flip_die()` | You flip a die over, so a 1 becomes a 6 |
| `enchant("sharpened", { turns = 2 })` | You put an [enchantment](#kinds-of-dice-and-enchantments) on a die you choose, for this turn and the next |
| `raise_die(1)` | You raise a die by as much as you like, and lose 1 health for each number |
| `keep_die()` | You keep a die, with its number, for next turn |

### Set targets and calculate amounts

An optional last table changes one action. Use `target` with `damage`, `apply` or `delay`.

| Action target | Who it affects |
|---|---|
| `target="selected"` | The same enemy, even after it moves |
| `target="original"` | Whoever now occupies the rank you chose |
| `target="aimed"` | For `apply` on a card, item or ability. The original target and, with a sweep, its original neighbours. The group stays the same through movement and skipped hits |
| `target="area"`, `target="neighbours"` | The target and adjacent ranks, or just the adjacent ranks |
| `target="next"`, `target="behind"` | The next occupied rank behind the target, or all enemies behind it |
| `target="hit"` | Each surviving enemy hit earlier in the sequence, once |
| `target="moved"` | Each surviving enemy that what you're using has moved, once. A swap moves 2 |
| `target="all"`, `target="ranks"` | Every enemy, or the inclusive range from `first` to `last` |

The game takes the original aim before any steps run, including sweeps in `in_range`. A plain `apply` keeps this shared aim. The amount is calculated once. A one-turn Blind retains its special timing against the chosen enemy. Use `hit` to count only enemies actually hit so far. Here only the selected enemy gets Bleeding, then every enemy hit gets Poison.

```lua
on_use = {
  sweep(2, 2, "fire"),
  apply("bleeding", 1, {target="selected"}),
  apply("poison", 1, {target="hit"}),
}
```

For a calculated amount, the ordinary number is the multiplier. The game multiplies the chosen `value`, divides by `divide`, rounds down unless `round_up` is true, applies `add`, then limits the result to `minimum` and `cap`. A failed check skips only that step.

```lua
on_use = {
  apply("bleeding", 1, {target="selected", value="stacks:target:bleeding", divide=2, round_up=true}),
  block(2, {check={value="stacks:target:bleeding", op=">=", number=5}}),
}
```

With three stacks, the first step adds two. The second sees five and grants two block. Use `stacks:you:protection` for your stacks, `stacks:all:bleeding` for the enemy total, or a rank number in place of the subject. `health:2` and `lost:2` read the current occupant’s health and health lost this round. An empty rank gives zero.

To change the amount of a single hit, add `instead` to a condition. This deals 3 damage normally or 8 against a Burning target.

```lua
damage(3, {check={value="has:target:burning", op="=", number=1}, instead=8})
```

The `has` check returns 1 for yes or 0 for no. Choose `you`, `target`, `any` or `all`. The last two check enemies in the line. Neither matches an empty line. Use the same values in a rule’s conditions.

Use the same `check` inside an effect’s `rule`. A failed rule check leaves `once_a_turn` available. A failed step skips just that step, unless `instead` supplies the amount to use on success. Checks see the changes made by earlier steps.

```lua
effect {
  id = "low_guard", name = "Low Guard", text = "gain 3 block after playing a card at low health",
  once_a_turn = true,
  rule = {
    when = "on_play", action = "block", value = "one", times = 3, divide = 1, cap = 3,
    check = { value = "health", op = "<", number = 8 },
  },
}
```

Compare with `=`, `!=`, `<`, `<=`, `>` or `>=` and a whole number from 0 to 1,000,000. For several checks on a rule, use `conditions = { { value = "health", op = "<", number = 8 }, { value = "block", op = "=", number = 0 } }`. All must pass unless you add `any = true`. Choose either `conditions` or `check`. Old action options such as `{ check = "health", op = "<", threshold = 8 }` still work.

Actions, live placeholders and rules share the same calculation. Multiply and divide by 1 to 1,000, add from −10,000 to 10,000 and clamp to a minimum of at least zero and a cap of 1 to 10,000. Rules require `times`, `divide` and `cap`. Live words default to 1, 1 and 10,000. Actions take the multiplier in the call. A delayed rule remembers its result when the check passes.

### Only in effects

Put these in an `effect`, at one of [its moments](#when-things-happen).

| Write | What it does |
|---|---|
| `hurt(2)` | Damage to whoever has the effect. It isn't a hit |
| `mend(2)` | Heals whoever has it |
| `leech(4)` | Heals them for what their hit did, up to 4. For `on_blow` and `on_hurting` |
| `counter(4)` | You hit the enemy it's about, without a card |
| `damage_behind(5)` | Damage to everyone behind that enemy |
| `damage_beside(50)` | 50% of the hit, to whoever's either side |
| `damage_next(5)` | Damage to the next one behind |
| `spill(8)` | What was left over from a killing blow hits the next one behind, up to 8. For `on_kill` |
| `use_up()` | Uses up one stack of this |
| `stop()` | Stops what was about to happen. Only for [a moment that can be stopped](#stop-something) |
| `get_up()` | They get back up next turn. For `on_death` |
| `shuffle_in("fumble")` | Adds a negative card to your deck. For `before_fight` |
| `start_chains()`, `restart_chain()`, `break_chains()` | Starts every chain, starts one again, or breaks them all |
| `at_everyone()` | Your attack hits the whole line. For `before_again` |
| `others_act()` | Everything else you've put in the line acts. For `on_act` |
| `carry_over()` | Your damage counts towards breaking their next attack. For `on_landing` |
| `keep_line()`, `leave_standing()` | What you've put in the line is there next fight, or goes on the board. For `on_fight_end` |

### Only in a card's other lists

| Write | Where | What it does |
|---|---|---|
| `keep()` | `on_fight_end` | The card stays in your deck for the next fight |
| `break_chains()` | `on_clear` | Breaks any chain you've started |
| Anything done to your target | `on_strike`, `on_turn` | What a strike or totem does to its target |
| Anything from the lists above | `in_range` | What else happens to someone in the card's `range` |

To limit where a card can be aimed at all, add `only_ranks = { 1, 2 }`, and say `{only_ranks}` in its description.

If a card only works on some enemies, add `can_target = function(game, target) … end`, and return `true` or `false`. You can’t aim the card at an enemy that it returns `false` for. Say who it works on in the description.

### On an enemy's move

An attack's own damage goes in `damage = 5`. These are for what comes with it.

| Write | `on_hurting` | `on_land`, `on_death` | What it does |
|---|---|---|---|
| `add_card("daze")` | Yes | Yes | Puts a bad card in your discard pile |
| `mend(2)` | Yes | Yes | Heals it |
| `gain("bleeding", 1)` | Yes | | Gives **you** a condition |
| `apply_others("fierce", 2, "death")` | | Yes | Gives every other enemy a condition |
| `guard("guard")` | | Yes | Guards one other enemy, by giving it an aura that has `ends = "guard"`. It picks whoever has the most `worth`, then the least health. An enemy is `worth` 1 if it doesn't say, and nobody guards one that's `worth = 0`. It skips anyone with a guard already |
| `retreat()` | | Yes | It slips to the back |
| `summon("skeleton")` | | Yes | Someone new joins, if there's room |

## Keywords

Put these in a card's `keywords`, such as `keywords = { "innate", "expend" }`. The game puts them on the card for you.

| Name | What it does |
|---|---|
| `"unplayable"` | You can't play it. Without an `on_use`, it needs `text`, and an `on_wait` for what it does if you still have it when your turn ends |
| `"innate"` | It's always in your first hand of a fight |
| `"retain"` | You keep it when your turn ends |
| `"ethereal"` | If you still have it when your turn ends, it's gone until the fight ends |
| `"expend"` | Once you play it, it's gone until the fight ends |
| `"purge"` | Once you play it, it's gone for the rest of the run |
| `"movement"` | You must be able to move to use this card, ability or equipment action. This does not stop you equipping the item. |

Abilities and equipment actions also accept `keywords = { "movement" }`. A swap made with `step_past()` already requires movement. Later actions still affect the selected enemy after swapping.

Set `role` on a card, ability, equipment action or aura to `"offensive"`, `"defensive"`, `"both"` or `"neutral"`. Omit it for automatic action classification or a neutral aura. Swapping alone is neutral. A swap with direct damage counts as an attack. A card marked both matches both filters and resolves once.

Use `is_attack` or `is_defensive` in rules for a card, ability use or equipment activation. For an aura role, use `offensive:target` or `defensive:you`. Both accept `you`, `target`, `any` and `all` just like a named aura check.

An effect can change your cards' keywords. Name a shape such as `"attack"`, a card's `id`, a list of either, or `"all"`, which leaves out bad cards:

```lua
give_keywords = { retain = "attack" }
take_keywords = { expend = "all" }
```

An unplayable card can borrow another card’s immediate action while an effect is active. For example, `play_as = { punch = "junk" }` lets you spend the cost of Punch to play a negative card as Punch. It keeps its identity and its own clearing and discard rules. Choose a card with an `on_use` action.

## Classes, fragments, and stars

**A class** is whose cards and fragments you're offered. One with a `deck` can start a run. One without can only be your second. `always` is true in every fight, and it's written like an aura:

```lua
class {
  id = "pugilist", name = "Pugilist", text = "Your body is your weapon", deck = { "punch", "punch", "guard" },
  always = { effects = { hardened = 2 }, text = "an attack card gives you Protection {n} until your next turn" },
}
```

A card joins a class's rewards with `class = "pugilist"`.

### Dice

You pay for cards with dice. An adventurer with `dice = 4` rolls 4 each turn. [The dice plan](../../docs/dice-plan.md) says why. Their ability comes from their class, and they can use it as often as they like in a turn until its `charges` run out:

```lua
adventurer { id = "ace", name = "Ace", class = "gambler", dice = 4, slots = 0, passive = "Rolls 4 dice each turn" }
ability { id = "same_again", name = "Same Again", charges = 4, description = "Make one die match another.", on_use = { match_die() } }
class { id = "gambler", name = "Gambler", text = "You make your own luck", ability = "same_again", deck = { "jab" } }
```

A card's `cost` is text, and says which dice it takes:

| Write | What it takes |
|---|---|
| `cost = "1-6"` | Any die. Cards have this until they get a cost of their own |
| `cost = "3+"` | A die that shows 3 or higher |
| `cost = "1-3"` | A die that shows 1, 2 or 3 |
| `cost = "6"` | A die that shows 6 |
| `cost = "odd"`, `cost = "even"` | An odd die, or an even one |
| `cost = "odd and 4+"` | 2 dice at once, one for each. You can have up to 3 |
| `cost = "charge 12"` | Any dice that add up to 12. The card keeps what you've added until the fight ends. Once it's full, you can play it without any dice |
| `cost = "free"` | Nothing |

A star replaces the whole cost, so `stars = { { cost = "free" } }` works on any card. `before_cost` makes a card take a lower die or less charge, but odd stays odd.

To give someone more dice, use `roll(1)` for this turn, or an effect with `adds = "more_dice"` for every turn. An effect can also count the dice you've used, such as `before_attack = 2 * dice_used`.

#### Kinds of dice, and enchantments

You have dice of your own for the whole run. Each is a kind of die, and can have enchantments on it. [The dice effects plan](../../docs/dice-effects-plan.md) says why. You can write:

```lua
enchantment { id = "sharpened", name = "Sharpened", text = "each hit does 2 more damage", signs = { "+2 damage" }, before_attack = 2 }
enchantment { id = "braced", name = "Braced", text = "when you spend this die, gain 2 block", on_die_spent = { block(2) } }
enchantment { id = "loaded", name = "Loaded", goes_on = "side", shows = 6 }
enchantment { id = "owl", name = "Owl", goes_on = "either" }
enchantment { id = "omen", name = "Omen", sides = { "owl", false, false, false, false, "owl" } }
die { id = "omen_die", name = "Omen Die", numbers = { 1, 2, 3, 4, 5, 6 }, enchantments = { "omen" }, holds = 2 }
adventurer { id = "seer", name = "Seer", class = "gambler", dice = { "omen_die", "plain_die", "plain_die" }, slots = 0, passive = "Reads the dice" }
```

- **A die** has 6 `numbers`, from 1 to 6. The first side is opposite the last, the second is opposite the fifth, and the third is opposite the fourth. Nothing can take its own `enchantments` away.
- **`holds`** is how many you can add to it during a run. It's the same as `plain_die` if you leave it out, so [change it there](dice.lua) for every die.
- **An adventurer's `dice`** is a list of kinds, or a number of `plain_die`.
- **An enchantment is written like a fragment.** It works while you use a card with that die, and it can use the 4 `on_die_…` [moments](#when-things-happen) too. Each copy counts by itself. It can't change what a card costs.
- **`goes_on`** is `"die"`, `"side"` or `"either"`. It's the whole die if you leave it out. One on a side only works while that side is up.
- **`shows`** changes the number on its side. If 2 do, the last one added wins.
- **`sides`** puts others on certain sides. Write `false` for a side with nothing.
- **`symbol`** is the sign that marks it on the screen, such as `"damage"`. If you leave it out, it uses the picture in `assets/look/coins` with its ID, or the first letter of its name.
- **It needs an ID of its own,** which no aura or fragment has.

**`enchant` puts one on your dice for part of a fight.** The dice you have for the run never change. Its settings are all optional:

| Setting | What it says |
|---|---|
| `dice` | `"choose"` is a die you choose, and only works on something you use. The others are `"paid"`, `"lowest"`, `"highest"` and `"all"`. It's `"choose"` if you leave it out |
| `turns` | How many turns it lasts, with this one. Leave it out for the rest of the fight |
| `side` | `true` puts it on one side. That's the side that's up, or any side if you choose the die. An enchantment that only goes on a side doesn't need this |

You can't choose a die that you're paying with. If you have no others, the rest of the card still happens. An enemy, or an effect at the start of your turn, happens before you roll. So it waits, and then picks from what you rolled. That turn is its first.

```lua
item { id = "oilstone", name = "Oilstone", charges = 1, auras = { fierce = 1 }, on_use = { enchant("sharpened", { dice = "all", turns = 1 }) } }
```

An enemy's move can say `on_land = { enchant("cursed", { dice = "highest", turns = 2 }) }`.

Cards can ask for an enchantment, but never for a kind of die:

| Write | What it does |
|---|---|
| `cost = "owl"` | Takes a die with Owl |
| `cost = "owl 4+"` | Takes 1 die that has Owl, and shows 4 or higher |
| `cost = "owl and 4+"` | Takes 2 dice, one for each |
| `before_attack = die_shows` | Uses what the card's dice show, added up. It counts the ones you charged it with |
| `if game:paid_with("owl") then` | Does more if you paid with Owl |

**`cost = 2` is a cost in exertion.** That's the old way, and only content for testing uses it now.

**A memory fragment** changes one copy of a card, for the rest of the run. It's written like an aura, but it only works while you use that card. So it can use any moment or question that comes up then:

```lua
fragment {
  id = "ember", class = "shaman", name = "Ember", fits = "attack",
  text = "each hit applies Burning 2", on_blow = { apply("burning", 2, 2) },
}
```

| Field | What it says |
|---|---|
| `fits` | Which cards it can go on: a shape such as `"attack"`, a card's `id`, or a list of either. Leave it out for any card |
| `keywords` | Keywords it gives the card, such as `{ "retain" }` |

**Stars** make one copy of a card better. A card starts with 1. `stars` has what changes with the second, and then the third. Each only says what's different from the star before. `false` takes something away:

```lua
card {
  id = "flurry", name = "Flurry", cost = "odd", description = "Deal {damage}.", on_use = { damage(2, 2) },
  stars = {
    { on_use = { damage(2, 3) } },
    { description = "Deal {damage}. Each hit gives you Fierce 1.",
      while_used = { text = "each hit gives you Fierce 1 this turn", on_blow = { gain("fierce", 1, 1) } } },
  },
}
```

`while_used` works on any card. It's written like an aura, and it lasts until the card is done. A card without `stars` can't be improved. Equipment gets its stars from spare copies instead, so you can always improve it. Without `stars`, or with only one, the rest change nothing.

## Tags on effects and auras

In Studio, open **Effects** or **Auras**. Type a name in **Tags** and press Enter, or choose an existing tag. Save the definition. **All tags** in Browse filters either list alongside the name, workspace and owner filters. Tag IDs are local to their kind. An effect and an aura can share a tag without sharing membership.

In Lua, add `tags = { "frost", "ward" }` to an `effect` or `aura`. Use up to 24 distinct IDs, each starting with a lowercase letter and containing at most 40 lowercase letters, digits or underscores. Studio converts spaces and hyphens to underscores. Duplicates count once. A tag with no remaining members matches nothing.

For example, give a hidden aura the tag `primed`. Give a separate effect the tag `frost` and grant it at strength 2 per stack from another aura. In **Given**, add **Has aura tag**, choose **You**, `primed` and **Yes**. In **When**, choose the attack damage calculation. In **Then**, add damage to each blow based on **Tagged effect strength**, **You**, `frost`. Three active stacks add 6 per blow while the marker lasts. Choose **No** to test absence.

| Rule or action fact | Meaning |
|---|---|
| `has_aura_tag:you:primed` | 1 if any active aura has the tag, otherwise 0 |
| `has_effect_tag:target:frost` | 1 if the target has a matching effect from an active aura |
| `aura_tag_stacks:you:ward` | Sum of matching aura stacks after each aura’s cap and reapplication policy |
| `effect_tag_strength:all:frost` | Total matching effect strength across the enemy line, including strength per stack |

Presence supports `you`, `target`, `any` and `all`. Every enemy must independently match for `all`, and neither enemy group matches an empty line. Counts support `you`, `target`, `all` and numbered ranks. Use `target` only where the trigger has one. Each applicable named effect contributes independently through each granting aura. Paused or expired grants, private owner passives and unnamed inline hooks contribute nothing. Hidden authored auras count in rules, but Studio keeps tag IDs out of generated player wording. Use the description field to explain visible results. Tags do not add card keywords or combat roles.

## Build an effect in the card editor

Open **Effects**. The **Debug only** workspace saves experiments in **scenarios/content**. Choose a template, add conditions and select a result. **Try** runs the draft on test cards, a test ability or a test jacket. Expand **Why?** to see the calculation. Review the Lua and changed files before saving. **Game content** edits the shipped library and can invalidate a saved fight. The editor shows unsupported Lua as read-only.

Choose **Action list** for multiple triggers or for a sequence of actions. Use **Damage each turn**, **Stat while active** or **Through block** for a status. Set the holder and choose the triggers that start and end its effects. Use **Repeat an attack** to repeat the whole attack once when the result is positive. This does not add a third attack when you overexert.

Choose **New status** under **Attach** to create a reusable buff. Set its stack limit, duration and what happens when you gain it again. After saving, choose that status as the result of another effect.

A card carries its effects in `while_used` and equipment in `while_worn`. Both take an effects table with a strength for each effect. A card's effect lasts for its play. Each worn piece owns its activation. A class or adventurer can react to every activation. An effect can also belong to an aura or a fragment.

The editor writes a simple action list when possible. Otherwise it writes a rule table. For example, the following fields add up to two damage per blow for consecutive plays of the same named card.

```lua
rule = { when = "before_attack", action = "damage", value = "same",
         times = 1, divide = 1, cap = 2 }
```

Streaks count earlier plays this turn. Repeats and extra hits do not add plays. A turn includes the enemy response until the next turn starts. Spending six exertion then recovering two counts as six spent and leaves four on an initially empty bar. A delayed effect remembers the amount when it triggers. Choose **Next playable turn** to wait through a winded turn. Removing the source aura cancels its pending rewards. A card can leave a reward after its play ends.

## Conditions

When one effect gives a status its name and behavior, put its aura settings on the effect. Both IDs here are `fierce`. Each stack gives strength 1.

```lua
effect {
  id = "fierce", name = "Fierce", text = "hits do {n} more damage",
  adds = "damage_dealt", aura = { max_stacks = 99 },
}
```

Use `aura = {}` for defaults. The nested table accepts `max_stacks`, `lasts`, `ends`, `more`, `hidden`, `bad`, `role` and `tags`. Tags on the effect and aura are independent. You can still grant the aura with `gain("fierce", 2)` or reuse the effect in another aura’s `effects`. Keep a separate aura for a different name, another strength, several effects like Poison, or the aura’s own hooks. Remove the old matching aura when converting a pair.

For a maintained aura whose amount is the effect strength, use `keeps_up = "protection", how_much = n`. A callback that just gives block on recall can use `on_called_back = { block(n) }`. Keep scripts when the amount depends on custom decisions.

**Stunning and burning aren't functions.** They're conditions, and you give one by name:

```lua
apply("burning", 2)           -- Burning 2, for as long as Burning usually lasts
apply("fierce", 2, 3)         -- Fierce 2, for 3 turns
apply("vulnerability", 3, "hit")  -- until the next hit they take
```

| How long | It ends |
|---|---|
| A number | After that many of your turns |
| `"hit"` | With the next hit they take |
| `"attack"` | With your next attack |
| `"death"` | When the enemy who gave it dies. Other enemies don't have it while that one's off balance or Stunned |
| `"guard"` | When the enemy who gave it dies, or is off balance or Stunned. It doesn't come back |
| `"rest"`, `"level"`, `"run"` | When you rest, go down a level, or finish the run. Only on you |

**Bad ones.** They're in `conditions/harm.lua` and `conditions/control.lua`.

| Name | What it does | Usually lasts |
|---|---|---|
| `"immobilized"` | Prevents movement, dodging and actions that require movement. Reapply to extend the duration. Stability prevents it. | 1 turn |
| `"stunned"` | It loses a turn for each stack. Only for enemies | Until it's used up |
| `"blinded"` | The next attack misses, once for each stack. `apply("blinded", 1, 1)` is only for someone about to attack | Until it's used up |
| `"vulnerability"` | Hits do N more damage to them | The fight |
| `"bleeding"` | Half of it becomes damage each turn, rounded up. That's N damage in total | Until it's used up |
| `"burning"` | N fire damage a turn | 3 turns |
| `"poison"` | N poison damage a turn, and healing does half as much | 1 turn |
| `"torment"` | N true damage a turn, which nothing reduces | 2 turns |

**Good ones.** They're in `conditions/boons.lua`.

| Name | What it does | Usually lasts |
|---|---|---|
| `"fierce"` | Hits do N more damage | The fight |
| `"protection"` | Hits on them do N less, but at least 1 | The fight |
| `"aegis"` | The next attack does nothing, once for each stack | Until it's used up |
| `"mending"` | Heals N a turn | The fight |
| `"alacrity"` | You roll N more dice each turn. An enemy's slow attacks take N fewer turns | The fight |
| `"stability"` | Can't be pushed, dragged, or Stunned | The fight |
| `"leech"` | Hits that get through heal up to N | The fight |
| `"thorns"` | Whoever lands an attack on them takes N | The fight |

Any other aura works by its `id` too, such as `gain("untouched")`. [Auras](../../docs/content.md#auras) says how to write a new one.

## When things happen

Put a list or a script at one of these, in an `effect` or an `aura`. **In the list, `n` is how strong the effect is, and `size` is how big the moment was.** You can multiply them, such as `n * 2`.

```lua
effect { id = "second_wind", name = "Second wind", text = "when you defeat an enemy, roll more dice ({n})", on_kill = { roll(n) } }
```

| For | Moments |
|---|---|
| Whoever has it | `on_applied`, `on_raised`, `on_turn`, `on_time_up`, `on_giver_died`, `on_called_back`, `before_removed`, `after_removed` |
| You, around the fight | `before_fight`, `on_fight_start`, `on_fight_end` |
| You, attacking | `on_attack`, `on_blow`, `on_hit`, `on_kill`, `on_break`, `on_push`, `on_moved`, `on_collide`, `on_strike` |
| You, being attacked | `on_hurt`, `on_unhurt`, `on_guarded`, `on_dodge`, `on_blind`, `on_blind_early`, `on_landing` |
| You, on your turn | `on_play`, `on_chain`, `on_finisher`, `on_clear`, `on_overexert`, `on_wait`, `on_act` |
| You, for each of your dice | `on_die_rolled`, `on_die_spent` (to play a card or charge it), `on_die_turned`, `on_die_unused` (your turn ended). An enchantment only hears about its own die |
| You, after using an ability or an item | `on_ability`, `on_item` |
| You, after an enemy resolves a move | `on_enemy_move` |
| You, after actual health loss, including conditions | `on_health_loss` (you), `on_enemy_loss` (an enemy) |
| An enemy | `on_hurting`, `on_miss`, `on_swing` (its attack is over, whatever happened), `on_death` |

`on_applied` happens when someone first gets an aura. `on_raised` happens when they already have it and get more stacks. Its strength only counts the new stacks, and `size` is how many there are now. So `on_raised = { hurt(n) }` tops up what `on_applied = { hurt(n) }` did, and doesn’t do it all again.

`size` only works in `on_raised`, `on_blow`, `on_hit`, `on_kill`, `on_break`, `on_hurt`, `on_hurting`, `on_swing`, `on_guarded`, `on_wait`, `on_enemy_move`, `on_health_loss`, `on_enemy_loss`, and the 4 `on_die_…` ones, where it’s what the die shows. [Moments](../../docs/content.md#moments) says what it is for each.

`consumes_own_stacks = true` restricts a script like Bleeding to its own single-effect aura at strength one. Other attachments would spend the wrong stacks.
`once_a_turn = true` makes it happen only the first time each turn. `only_if` is a script that says whether it happens at all.

`lights_up` is a script that says whether a card stands out in your hand. Use it in an effect that a card has in `while_used`, when the card asks for something you might not have. It’s asked before you play the card, so it can’t look at a target. It never changes what the card does.

### Stop something

A list with `stop()` in it, such as `before_hurt = { stop(), use_up() }`: `before_hurt`, `before_hurting`, `before_act`, `before_step`, `before_moved`, `before_guard`, `before_reeling`, `before_lock`, `before_again`, `before_waiting`, `before_fade`, `before_trampled`. [Stopping something](../../docs/content.md#stopping-something) explains the list requirement.

`before_guard` stops an enemy from guarding or taunting. It loses any guard it’s holding, but it keeps its turn. `before_act` stops its whole turn, so that ends a guard too.

### Change a number

**If it's always the same amount, use `adds`,** such as `adds = "damage_dealt"`: `damage_dealt`, `damage_lost`, `damage_taken`, `damage_stopped`, `damage_returned`, `extra_turns`, `fewer_turns`, `more_dice`, `fewer_dice`, `breath_gained`, `breath_lost`, `max_health_lost`, `max_health_gained`. The last two are percentages. Only an enemy can gain health this way.

**Answer a question** with a nonnegative whole number or a formula. Use `n` for strength times stacks, `size` for the event amount, `attacks` for attacks already played this turn and `exertion` for the current bar. A division rounds down where you write it. Use a positive whole number for its divisor.

```lua
before_attack = n * (dice_used / 2)  -- n for each full pair
before_hit = n * size / 100         -- prevent n percent of incoming damage
before_repeat = 1                   -- repeat the attack once
```

`size` is available for `before_hit`, `before_hit_behind`, `before_heal`, `before_break`, `before_unbreakable` and `before_breath`. A card’s `before_breath` has no effect strength. For unusual calculations, a Lua function can still return a whole number.

| About | Questions |
|---|---|
| Damage | `before_attack`, `before_scale` (a percentage), `before_blow`, `before_strike`, `before_break`, `before_unbreakable`, `before_hit_behind`, `before_hit` (on an enemy that has it) |
| Cards | `before_cost`, `before_repeat`, `before_breath` (only on a bad card) |
| Dodging | `before_dodge`, `before_dodge_cost`, `before_dodge_room` |
| The rest | `before_heal`, `before_absorb`, `before_shift` |

`before_cost` says how much less a card costs. A number below 0 makes it cost more.

`before_hit_behind` is only asked of an enemy that can act. One that's off balance or Stunned can't protect anyone.

`before_applied` is one too, but it returns `true` or `false`: can they be given this? [Questions](../../sim/moments.go) explains them all.

## Scripts

| Where | Arguments |
|---|---|
| `on_use` | `function(game, target)`. It needs its own `text`, and `targeted = true` to have a `target` |
| A moment, or a question | `function(game, me, aura)`. `me` is whoever has it |
| An enemy's `on_hurting`, `on_land` | `function(game, me, move)` |
| An enemy's `choose` | `function(game, me)`. It returns the name of a step |

### What `game` can do

`who` is `target`, `game.you`, or `me`. A question can't use any of these, because it only looks.

| Write | What it does |
|---|---|
| `game:damage(target, n)`, `game:sweep(target, n)` | Damage. A type can come last, such as `"fire"` |
| `game:push(target)`, `game:drag(target)`, `game:delay(target)` | The same as in a list |
| `game:apply(who, "burning", n)`, `game:apply(who, "weaken", n, 2)` | Gives a condition. The last number is how many turns it lasts. Without one, it lasts as long as that condition usually does |
| `game:spend_all(who, "wolf")` | Removes every grant, even above the stack cap. Returns the usable stack count. |
| `game:spend(who, "bleeding", n)` | Uses up stacks, and returns how many there were |
| `game:call_back(who, "gripped")` | Ends an aura early, runs its `on_called_back`, and returns how many stacks there were |
| `game:go_off(who, "bitten")` | Makes it do what it does each turn, now. If it loses a stack each turn, it loses one now too. Returns how many stacks there were |
| `game:as_if_called_back(who, "gripped")` | Runs its `on_called_back` without ending it, and returns how many stacks there are |
| `game:cure(who, "burning")` | Ends every aura with that effect |
| `game:mend(who, n)` | Heals anyone |
| `game:hurt(who, n)` | Damage that isn't a hit. Only in an effect or an aura |
| `game:gain_block(n)` | Block. It isn't called `block`, because `game.block` is how much you have |
| `game:heal(n)`, `game:roll(n)`, `game:roll_fewer(n)`, `game:recover(n)`, `game:tire(n)`, `game:draw(n)` | The same as in a list |
| `game:add_card("daze")` | Puts a bad card in your discard pile |
| `game:summon("skeleton")` | Someone new joins. It returns `false` if there's no room. Only for an enemy's move |

### What `game` can tell you

Every script can use these.

| Write | What it is |
|---|---|
| `game.health`, `game.max_health`, `game.block` | Yours |
| `game.exertion`, `game.locked`, `game.strains` | Your exertion, the pips that are locked until the fight ends, and how many Strains you have |
| `game.dice_used` | How many dice you've put on cards this turn. It doesn't count the card you're using now |
| `game.die_shows` | What the dice on the card you're using add up to, with any you charged it with |
| `game.borrowed` | Whether you borrowed a die this turn or last turn |
| `game.overexerted`, `game.winded` | Whether you overexerted last turn, and whether you're losing this turn because of it |
| `game.round`, `game.attacks` | Which turn it is, and how many attacks you've played this turn |
| `game.you` | You, for anything that needs a `who` |
| `game:stacks(who, "burning")` | How much of an aura they have |
| `game:enemy_stacks("bleeding")` | How much every enemy has together |
| `game:turns_left(who, "burning")` | How many turns until it ends. 0 if time doesn't end it |
| `game:paid_with("sharpened")` | Whether any die on the card you're using has that enchantment working |
| `game:has(who, "unshaken")` | Whether they have an *effect* |
| `game:aura_tagged(id, tag)` | Does this aura definition carry the tag? |
| `game:effect_tagged(id, tag)` | Does this effect definition carry the tag? |
| `game:has_aura_tag(who, tag)` | Does the holder have a tagged aura? |
| `game:has_effect_tag(who, tag)` | Does the holder have a matching effect from an active aura? |
| `game:aura_tag_stacks(who, tag)` | Total active stacks of tagged auras |
| `game:effect_tag_strength(who, tag)` | Total strength of tagged effects |
| `game:can_guard(me)`, `game:is_guarding(me)` | For an enemy that chooses: whether there's anyone it would guard, and whether it's guarding someone now |
| `math.max(a, b)`, `math.floor(n)`, `math.ceil(n)` | The only ones from `math` |

### What `me` and `aura` can tell you

| Write | What it is |
|---|---|
| `me.health`, `me.max_health`, `me.in_front`, `me.last` | Only when `me` is an enemy. `last` is the name of its last step |
| `aura.aimed_card` | On death, the card aimed at the dying enemy, or an empty string. So something can happen only if a certain card defeated them |
| `aura.amount`, `aura.stacks`, `aura.size` | The strength for every stack, how many stacks, and how big the moment was |
| `aura.target`, `aura.behind` | The enemy it’s about, and the rank behind them. Use either as a target. Each can be `nil`, such as when they’ve just died, so check first |
| `aura.in_front`, `aura.moved` | Whether the enemy is in the front two ranks, and whether they moved this turn |
| `aura.from`, `aura.why` | Who's giving it, for `before_applied`, and why it's ending, when it's being removed |
| `aura.health`, `aura.max_health`, `aura.slow` | About an attack, for `before_attack` |
| `aura.is_attack` | Whether the card is an attack, for `before_cost`. That can also use `aura.target`, so a card can cost more or less depending on who you aim it at |
| `aura.item` | Which item you used, for `on_item` |

You can call it anything. The files often use `hit`, `attack`, or `card`.

## The board

### Three Stacks and exploration items

Start with [dungeons.lua](dungeons.lua). Each dungeon grants exploration items and defines three piles in display order. Use the same [item](items/lantern.lua) declaration as combat equipment with an `exploration` effect. The item stays in the exploration loadout and uses no combat slot.

For example, this adds a two-charge lamp and a room that gives memories. Put the item in `items/wick.lua`, the room in `board/events.lua` and the local table above a dungeon in `dungeons.lua`. Set that dungeon’s `stacks = expedition`.

```lua
item {
  id = "wick", name = "Tallow Wick", exploration = "peek", charges = 2,
  art = "lantern", text = "Look below a card.",
}
delve_card {
  id = "letter", name = "Lost Letter", kind = "event", art = "chest",
  on_reach = { memories(5) },
}
local expedition = {
  goal = 6, padding = "fight", camp = "camp",
  tools = { "wick", "hook" },
  threat = { fight = 4, elite = 6, service = 2 },
  piles = {
    { name = "Cells", art = "gaol",
      orders = { { "merchant", "*", "fight" }, { "merchant", "fight", "*" } },
      pool = { { id = "letter", weight = 2 }, { id = "quiet_corner" },
               { id = "chest", from_level = 2, from_tier = 1 } } },
    { name = "Crypt", art = "chapel", orders = { { "fight", "fight", "event", "elite" } },
      meets = { "skeletons", "skeletons", "ghouls" } },
    { name = "Treasury", art = "vault", orders = { { "letter", "fight", "vault" } } },
  },
}
```

- **Order.** The seed picks one list per pile, top first. Reserve at least one pile that always starts with an ordinary monster. The dealer pads each pile with the hidden ordinary `padding` card until it contains at least `goal` fights. Services never refill.
- **Pool.** Each `"*"` draws a room from that pile without replacement. Weight defaults to 1. In Cells, the letter is twice as likely as Quiet Corner. List an entry twice for two copies. Conditions use the level and threat tier at deal time. Tier 1 starts at 20 threat. Leave enough unconditional entries for every draw.
- **Encounters.** New stack-only delves can use `levels = { { meets = { "rats", "ghouls" }, led_by = { "champion" } } }`. A pile’s optional `meets` overrides the level after the opening `early` fights. Repeat names to add weight. Hidden elites draw from `led_by`. The monster’s `appears` script filters both pools at first sight, so leave at least one valid choice per tier. `on_notice` can add Hounds for future ordinary encounters. A peek fixes the team or the outcome of `one_of`.
- **Tools.** List up to two distinct item IDs or omit `tools` entirely. Positive `charges` reset on each level. The `"peek"` effect remembers the second card. The `"swap"` effect trades the first two without triggering either. The ID and picture can change independently.
- **Pictures.** Set `name` for the label and an optional lowercase `art` key for the picture. Store PNGs in `assets/look/stacks/` for cards and stops, `gear/` underneath for tools and `piles/` for pile icons. Missing art uses the game’s default drawing. Do not put paths or extensions in Lua.
- **Stops.** Set `merchant = true` on a [shop](board/stops.lua) to retain its wares after leaving. The first purchase or trade adds the service cost once. For a vault, the offer’s own `threat` deed supplies its whole cost. Browsing, passing and Camp are free. Reserve the level’s `camp` stop for the end of the level, including when choosing outcomes for `one_of`. The old `on_arrive` threat applies only to stair scenarios.
- **Prizes and rests.** A prize fixes the previous victory’s danger when first seen, or 1 before any win. See [prizes.lua](board/prizes.lua) for matching `tiers` text and signs at danger 1, 2 and 3. The hook can check `row.stacks`. For events, `on_stack` overrides `on_reach` when a grid-based effect needs different rules, as in [Quiet Corner](board/events.lua).

### Board hooks

Legacy scenarios can still supply `deck` and a `grids` plan on every level. A `delve_pair` gives exactly one grant, for example `gives = { apply("fierce", 2) }`. Pairs apply only to the stair and always read the first level. Lists of levels and offers use consecutive positions starting at 1. Keep named fields inside each record.

Board cards have their own list, even where a name is the same. **A list of three is for levels 1, 2, and 3,** such as `hurt { 4, 6, 8 }`. [The board](../../docs/content.md#the-board) has the hooks, such as `on_reach`.

| Write | What it does |
|---|---|
| `hurt(4)`, `heal(4)` | Takes or gives you health |
| `threat(6)` | Raises threat |
| `memories(2)`, `items(1)`, `offer_memory(3)` | Memories, items, or one of 3 cards to choose |
| `catch_breath()` | Rest before your next fight |
| `gain("patient")` | Gives you an aura |
| `apply("burning")`, `apply_one("calling")` | Gives monsters an aura, or only the first of them |
| `grow()` | The card goes up a level |

**These are mostly for [stops](board/stops.lua),** in `on_arrive` or in what they offer you.

| Write | What it does |
|---|---|
| `rest()` | Ends anything that lasts until you rest |
| `heal_part(40)`, `heal_lost(15)` | Heals a percentage of your maximum health, or of what you've lost on this stair |
| `equipment_slot(1)`, `imbue_slot(1)` | Gives you slots for equipment, or for memory fragments |
| `offer_fragments(3)` | Memory fragments to choose from, from the classes of the elite you've just beaten |
| `add_star()`, `forget_card()` | Changes one of your cards. You choose which |
| `copy_fragment()` | Copies one of your memory fragments. You choose which |
| `enchant("sharpened")` | Puts an enchantment on one of your dice for the rest of the run. You choose which |
| `swap_die("omen_die")` | Turns one of your dice into another kind. It keeps the enchantments you added |

On the board, `enchant` has 2 settings. `{ side = true }` puts it on a side you choose. `{ opposite = true }` puts it on the side opposite that one. So an offer can have a price on the same die:

```lua
does = { enchant("loaded"), enchant("cursed", { opposite = true }) }
```

These only work in `offers`. You can't take one if the die has no room for everything in it, or if part of it would change nothing.

**Its scripts are told different things:**

| Told | What it has |
|---|---|
| `row`, in a dungeon's hooks and `on_claim` | `row.level`, `row.round`, `row.threat`, `row.threat_level`, `row:shuffle_in("hound", 1)`, `row:gain_memories(n)`, `row:add_threat(n)`, `row:heal(n)`, `row:find_items(n)`, `row:offer_memories(choices, picks)`, `row:offer_cards(choices, memories)` for cards from your class, or some memories if you turn them down |
| `fight`, in `on_win` | `fight.danger` |
| `offer`, in an offer's `price` | `offer.stars` on the card you chose, `offer.bought` this run, `offer.level` |
| `you`, in a card's `suits` | `you.cards`, `you.attacks`, `you.strains`, `you.health`, `you.max_health`, `you:count("jab")`, `you:is("pugilist")` |

## If the game won't start

The error says which file and line, such as `there's nothing called "damge"`. A name that isn't listed here doesn't exist, and a function in the wrong kind of list says where it belongs. `mise run check` finds the same mistakes without playing.
