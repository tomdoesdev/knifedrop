# Add a card, enemy or chapter

All the game’s content is in the Lua files in [assets/core](../assets/core). We call it **Core**. What’s in it now is a sample to try the engine with: one chapter and one class. It may be replaced, so don’t balance it yet.

The [Lua reference](core-reference.md) lists every table, field, hook and operation. This guide covers how they fit together.

## Authoring with existing mechanics

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Authors combine existing operations in Lua. If something needs a new one, add a [general operation or hook in Go](#add-a-new-operation) that other content can use too.

A class or a whole chapter needs no Go. The [extension test](../engine/internal/run/extension_test.go) adds a class and a three-phase chapter in Lua, then plays to the boss.

1. Edit the files in your own editor. [Studio](#studio) can’t open them for now.
2. Start the game. The loader lists the mistakes it finds, and says where each one is, such as `classes/pugilist.lua: cards.jab`.
3. Play it.
4. Run `mise run check`.

Use lower-case field names. The order of definitions doesn’t matter.

### Where to put things

[core.lua](../assets/core/core.lua) is where Core starts. It holds the numbers for the whole game and lists every other file:

```lua
return {
    rules = { hand = 5 },
    belt = { "lantern", "hook" },
    files = {
        "shared/dice.lua",
        "classes/pugilist.lua"
    }
}
```

Each file returns the part of Core that it holds, and the game joins them into one pack:

```lua
return {
    cards = { jab = { name = "Jab", art = "jab", cost = "any", damage = 5 } }
}
```

Keep things that you’d change together in the same file.

| Folder | What’s in it |
|---|---|
| [shared](../assets/core/shared) | Dice and marks, scripts for effects, and what you can use on the stacks |
| [classes](../assets/core/classes) | One file for each class, with its ability, its cards and the places for its items |
| [equipment](../assets/core/equipment) | One file for each kind of item |
| [dungeons](../assets/core/dungeons) | One folder for each chapter. It has the rooms and rewards, the enemies and their teams, and a file for each boss. |

These are only habits. The loader doesn’t care which file something is in, or the order of the list.

- **List every new file.** The game doesn’t read a file that isn’t in `files`. `mise run check` tells you if you forgot one.
- **Leave a file out to try something.** Take its line out of the list. If anything else still uses a name from that file, the loader tells you. It can’t check the names inside a script, so look for those yourself.
- **Use a name from any file.** A card in one file can name a mark in another. A file can’t run another file or use its `local` values.
- **Use each name once.** If two files both have a card called `jab`, the game won’t load, and it names both files.
- **Keep `recipes` in one file.** Like `rules`, `belt` and `files`, it can’t be joined.

### Numbers for the whole game

```lua
rules = { hand = 5, maxhand = 8, maxdice = 8, reveal = 3, deals = 12, broken = 1 }
```

| Field | What it sets | From |
|---|---|---|
| `hand` | Cards you draw each turn | 1 to `maxhand` |
| `maxhand` | The most cards you can hold | 1 to 8 |
| `maxdice` | The most dice you can have in a fight | 4 to 10 |
| `reveal` | Cards you pick from when a card has `reveal` | 2 to 5 |
| `deals` | Deals to compare for each phase before the best one is used | 1 to 100 |
| `broken` | Extra turns an enemy loses with a broken or interrupted move | 0 to 9 |

Leave one out for the number shown above.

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
| `match:2` or `match:3` | Two or three dice that show the same number |
| `any and any` | Two dice. Join costs with `and`, for up to three dice in all. |
| `charge:8` | Any dice, one at a time, until they add up to 8 |

Set `mark` and `bonus` on a card to reward paying with a marked die without requiring it. [What a card can ask for](dice.md#what-a-card-can-ask-for).

### Cards

Set `damage`, `block` or both. A card with `class` belongs to that class. Leave it out for a neutral card. Name two other cards in `branches` to make it [upgradable](classes.md#upgrading-a-card).

```lua
jab = { name = "Jab", cost = "any", damage = 5, branches = { "one_two", "check_hook" } }
```

The copy becomes the card you choose, so write each version out in full. Nothing carries over from the base card. Both versions belong to the same class as the base card, and neither can have `branches` of its own.

| Field | What it does |
|---|---|
| `hits` | How many times its attack hits. [More on hits](#attacks-that-hit-more-than-once) |
| `to` | `"enemies"` makes its attack hit every enemy |
| `ranks` | The only ranks the card can reach |
| `bonusranks`, `rankbonus` | Extra damage in some ranks |
| `delay` | Put off the target’s move by this many turns |
| `interrupt` | Stop the target’s move, if the move allows it |
| `dispel` | End the target’s guard, if the guard allows it |
| `enchant` | Put this mark on another die you’ve rolled |
| `extradice` | Roll this many extra dice for the fight. The `roll` operation can also choose the die and how long it stays. |
| `stays` | The card stays in your hand when the turn ends. You still draw the usual number, up to `maxhand`. |
| `starts` | The card is in your first hand of each fight. If more cards start there than you’d usually draw, you get them all, up to `maxhand`. |
| `once` | After you play the card, it’s gone until the next fight |
| `reveal`, `thenblock` | Offer some of these cards and keep one, then gain block. [`rules`](#numbers-for-the-whole-game) says how many. |
| `effects` | Anything else, using [hooks](#effects-and-hooks) |

The game writes the card’s words from these fields. [Some effects need your own words](#hidden-auras).

**The loader refuses a field that would do nothing.** `mark` and `bonus` need each other, some damage to add to, and a cost that a die with that mark can pay. `rankbonus` and `bonusranks` need each other too, and `thenblock` needs `reveal`.

A card without damage never attacks, so it can’t use `hit` or `power`. Use `played`. Set `aim = true` if only its script needs a target. If you forget, the script finds an empty target. The loader only notices if the script then tries to do harm.

#### Attacks that hit more than once

```lua
flurry = { name = "Flurry", art = "jab", cost = "any", damage = 2, hits = 3 }
sweep = { name = "Sweep", art = "jab", cost = "any", damage = 4, to = "enemies" }
```

[Example] An enemy’s attack can use `hits` in the same way.

- **Each hit is a hit.** Block, guards, counts and effects such as `hit` and `struck` see every one. So do the bonuses from `mark` and `rankbonus`.
- **The hits stop when the target dies.** They don’t move on to someone else.
- **The hits of one attack break at most one move of each enemy.** An effect that answers the hit which broke it can still count towards the next move.
- **An aura with `ends = "hit"` or `ends = "attack"` covers the whole attack,** with all its hits on every enemy. One that a hit gives waits for the next attack. To cover only one hit, use `fades = "effect"`.

A card with `to = "enemies"` hits from the front to the back and doesn’t ask for a target. `ranks` limits who it reaches. It can’t use `delay`, `interrupt`, `dispel` or `aim`, because there’s no one target. Use effects with `to = "enemies"` instead. Its `hit` effects happen for each enemy.

### Effects and hooks

An effect says **what** happens. Whatever has it says **when** and **to whom**. Cards, dice, equipment, auras and enemies can all have effects.

```lua
effects = { { when = "turn", op = "block", amount = 2 } }
```

If several things do the same, name the effect once in `effects` and use it anywhere. Each one can set its own `amount`, `turns` or `die`.

```lua
effects = { bleed = { op = "lose", amount = 1 } },
```

| Field | What it does |
|---|---|
| `when` | The [moment](core-reference.md#hooks) it waits for |
| `op`, `amount` | The [operation](core-reference.md#operations) and its number |
| `effect` | A shared effect, in place of `op` |
| `turns` | How long an aura lasts, in place of its own time, or how long a die stays. Nothing else can use it. |
| `die` | The kind of die to `roll`. Without it, the die is like your first one. |
| `script` | A [function](#rules-for-scripts) that decides the operation, in place of `op` |
| `to` | [Who it reaches](core-reference.md#who-an-effect-reaches). Without it, harm goes to the target and help to whoever has the effect. |
| `rank` | One place in the enemy line, in place of `to`. It reaches whoever stands there at that moment, and does nothing if nobody does. |
| `only` | [A check](#only-if) that must be true |
| `every` | `3` means every third time the moment comes. [More on counting](#how-often) |
| `limit` | The most it can happen: once a `card`, a `turn` or a `fight` |
| `near` | Only on equipment. It gets stronger for [each item that touches it](#items-that-touch). |
| `text` | Your own words. They replace the whole line that the game would write. |

**Moments.** On an enemy, each moment is about that enemy. `hit` means its own attack landed, and `struck` means an attack hit it. A moment that isn’t between you and one enemy, such as the start of a turn, has no target, so harm needs a `to`. A script does too, because the loader can’t tell what it will do.

**The size of a hit.** On `power` and `incoming`, an effect changes the hit itself. It can add or take away a number or a percentage, or stop the hit. `power` is for the hits its owner makes, and `incoming` for the hits its owner takes.

**Block.** An enemy’s ordinary block lasts until you end your turn. Use `lasting` for block that stays until damage uses it up.

**Cards and dice.** `draw` and `roll` always happen to the player, whoever has the effect, so leave out `to`.

```lua
{ when = "played", op = "draw", amount = 2 },
{ when = "turn", op = "roll", die = "cinder", amount = 1, turns = 1 },
```

- **Drawing** stops when your hand is full, or when both piles are empty. The card you’re playing isn’t in a pile until it’s done, so it can’t draw itself.
- **A die** stays for the whole fight, or for as many of your turns as `turns` says. It can’t take you past `maxdice`. Every kind of die needs a name, because that’s how a card tells players what they’ll roll. If the die has effects, the card explains those too.
- **After you end your turn**, cards and dice wait for your next turn. They come on top of the usual ones.

**Losing health.** `lose` ignores block and guards, and isn’t a hit. Use it for a bleed or a poison. `damage` can be blocked.

**Taking health.** `drain` is like `lose`, and whoever is behind it recovers what was really lost. If it’s on an aura, that’s whoever gave the aura, so an enemy can leave a leech on you. Nobody can drain themselves, so an enemy uses `others` in place of `enemies`.

**Getting in the way.** `delay`, `interrupt` and `dispel` are operations as well as card fields. On a card, the two fields `interrupt` and `delay` are a choice: it interrupts the move, or delays it if that isn’t possible. Two effects on the same card both happen. They only work on enemies, and only on moves and guards that allow it. Items, dice, conditions and other enemies can use them too. `to = "enemies"` reaches them all.

#### How often

```lua
{ when = "played", every = 3, op = "draw", amount = 1 },
{ when = "hit", limit = "turn", op = "block", amount = 4 },
```

- **Every copy counts for itself.** So does each effect on it. Two copies of the same item, card or die never share a count or a limit.
- **Counts and limits last for the fight**, and a save keeps them. A turn runs from the start of your turn to the start of your next one, so enemies act within it.
- **A count only goes up when the check in `only` is true.** It goes on while a limit holds the effect back.
- **A limit is only used up when something happens.** It can still happen later if there was nobody to reach, nothing to heal, remove or draw, or a script did nothing. A change to a hit that something else stopped doesn’t use it up either.
- **`card` only works where a card can be the cause.** When you aren’t playing one, such as while enemies act, it can happen once until you next play a card.
- **On an aura**, `fight` means once for as long as that aura lasts. Getting more of it doesn’t start again, but a new one after it has ended does.
- Players see where it stands, such as “2 of 3” or “used this turn”. They don’t see it yet for an aura with its own `text`.

Some moments only come once, such as an enemy’s death. They can’t use either setting. The start and end of a turn come once a turn, so the only limit they can use is `fight`.

#### Only if

Use `only` when an effect depends on something else. It needs no script. If you set more than one of these, they must all be true.

| Field | What must be true |
|---|---|
| `aura` or `tag` | Someone [has an aura](#checking-for-an-aura) |
| `mark` | A die that paid for the card shows this mark. For `rolled`, it’s the die that landed. A die’s own effect only looks at that die, and a die that paid twice answers for each roll. |
| `ranks` | The enemy in this moment is at one of these ranks. On an enemy, it’s that enemy’s own rank. |

```lua
{ when = "played", op = "block", amount = 3, only = { mark = "ember" } },
{ when = "hit", op = "lose", amount = 2, only = { ranks = { 1, 2 } } },
```

The loader tells you if a check could never be true, such as a mark on a card that no marked die can pay for. A card that plays differently at different ranks asks the player for a target.

#### Items that touch

```lua
plate = { name = "Plate", kind = "armour", shape = { "##", "##" }, effects = {
    { when = "turn", op = "block", amount = 2, near = { kind = "charm", add = 2 } } } }
```

[Example] The plate gives 2 block, and 2 more for each charm that touches it. Leave out `kind` to count any item, and leave out `amount` to start from nothing.

Two items touch if they share an edge in the same grid. Corners don’t count, and each item counts once however long the edge is. Nothing touches an item in a slot or the backpack, so the item needs a grid that it fits in. An item only makes itself stronger. It can’t change its neighbours.

#### When a script fails

If a script fails on your play, the whole play is undone. Players only hear that something went wrong, and a [Studio](#studio) trial of a pack in one file tells you what. If it fails while enemies act or belongs to an enemy, that effect is left out, so that you can always end your turn. It’s also left out if the play has already drawn a card or rolled a die, because undoing the play would give that away.

### Auras

An aura is something a character has for a while. Players see it as a **condition**, such as bleeding. You and enemies can both have them. The operation `aura` gives one and `cleanse` removes it.

#### What each part decides

| Part | What it decides |
|---|---|
| The effect | What happens, the usual amount and the words for it |
| Whatever has the effect: an aura, card, item, die or enemy | When and how often it happens, who it reaches and any check. It can also set its own amount. |
| The aura | How long it lasts, its most stacks, what getting it again does, and whether it’s hidden, harmful or removable |
| Whatever gives the aura | Who gets it and how many stacks. It can also change how long it lasts. |

```lua
effects = { bleed = { op = "lose", amount = 1 } },
auras = {
    bleeding = { name = "Bleeding", turns = 6, harmful = true,
        effects = { { effect = "bleed", when = "turn", to = "self" } } },
    slow_bleed = { name = "Slow bleed", turns = 12, harmful = true,
        effects = { { effect = "bleed", when = "turn", every = 4, to = "self" } } },
}
```

[Example] Both auras share one bleed. The first hurts every turn, so six times in all. The second hurts every fourth turn, starting with the fourth, so three times.

`self` is whoever has the aura. For an aura on an enemy, that’s the enemy. `to = "player"` lets the same aura give you block.

#### How long it lasts

| Field | What it does |
|---|---|
| `turns` | How many turns it lasts. Without it, the aura lasts all fight, or until something below ends it. Whatever gives the aura can set its own `turns`. |
| `ends` | It also ends after the next attack on its owner (`hit`), its owner’s next attack (`attack`), or when the enemy that gave it dies (`giver`). Only an enemy can give one that uses `giver`. |
| `fades` | It loses one stack each turn (`turn`) or each time its effect happens (`effect`), or as many as the effect’s amount (`amount`), even if less was needed. For a change to a hit, that’s only what it changed. At 0, it ends. |
| `again` | Getting it again adds stacks and restarts its time. Or it can only restart the time (`restart`), add more time (`extend`), or add stacks that keep their own time (`apart`). |
| `most` | The most stacks someone can have. Without it, 999. |
| `harmful` | Players see it as bad. A `cleanse` that names no aura removes every harmful one. |
| `kept` | Nothing can remove it early. |
| `tags` | Groups that a [check](#checking-for-an-aura) can ask about |

**A three-turn bleed hurts three times, whoever gave it.** At the start of your turn, auras act before anything else. Then the ones you gave lose a turn. The ones an enemy gave lose a turn after the enemies act, but not in the turn you got them. No aura lasts longer than the fight.

**Getting an aura again never makes it shorter.** It doesn’t restart the count for `every` either. Otherwise, a slow bleed that you kept renewing would never hurt.

**Each stack does the amount again.** Three stacks of a bleed of 1 take 3 health. Set `flat = true` on an effect to turn that off. If the effect uses a script, the script sees the stacks and decides the final amount.

**An aura can react to itself.** `gained` is when someone gets it, and `grown` is when they get it again. There are also moments for [when it ends](core-reference.md#hooks).

**Set an `amount` on `cleanse`** to remove that many stacks. Without one, it removes them all.

#### Checking for an aura

[`only`](#only-if) can ask who has an aura.

```lua
effects = {
    { when = "power", op = "add", amount = 4, only = { on = "target", aura = "marked" },
        text = "4 more if already hit this turn" },
    { when = "hit", op = "aura", aura = "marked", amount = 1, to = "target" },
}
```

`on` is who to check: whoever has the effect (`self`, or leave it out), the `player`, the `target`, `any` enemy or `all` of them. Name an `aura`, or a `tag` to count every aura with that tag. Set `least` or `most` for a number of stacks, or `none = true` if they mustn’t have it.

#### Hidden auras

Set `hidden = true` to remember something for another rule.

```lua
marked = { hidden = true, turns = 1 }
```

- Players never see its name, a symbol, a message or a sound for it. The words for whatever gives it leave it out too.
- It needs no name and no effects. An aura that players can see needs a name, and either effects or its own `text`.
- Scripts and checks can always see it.
- The forecast always includes what it does.

Some effects need their own `text`, because the game can’t explain them without you. They’re an effect that uses a script, one that checks for a hidden aura or a tag, and one that gives a hidden aura with effects. The game won’t load without it. Put the words for a check beside that check, and not in the shared effect. This includes effects on equipment.

### Enemies and their moves

An enemy goes through its list of `moves` in order and then starts again. A move that’s only an attack, a guard or a summon has a short form:

```lua
bite = { name = "Bite", damage = 5, turns = 1 }
```

| Field | What it does |
|---|---|
| `damage`, `hits` | An attack, and how many times it hits |
| `summon` | The enemy that joins the fight. It acts from the next turn on. |
| `turns` | How many turns before it lands. 1 means the end of this turn. |
| `threshold` | How much damage breaks it. Leave it out if damage can’t. |
| `preventable` | An interrupt can stop it. |
| `steady` | Nothing can delay it. It can still be broken or interrupted. |
| `guard`, `protection`, `duration` | The rank it guards, the share of damage it takes away as a percentage, and for how many turns. |
| `removable` | A card that dispels can end the guard. |
| `releases` | Breaking this move ends a guard this enemy already has up. |

#### Moves with several parts

Anything else goes in `parts`. They happen in order.

```lua
war_cry = { name = "War cry", turns = 2, threshold = 20, preventable = true, parts = {
    { damage = 4, hits = 3 },
    { guard = 2, protection = 50, duration = 2, removable = true },
    { op = "aura", aura = "fury", to = "others" },
} }
```

[Example] A part is an attack, a guard, a summon or an effect. An effect here needs no `when`, because the move says when. It can’t use `every`, `limit`, `only` or `near` either.

- **The whole move shares** `name`, `turns`, `threshold`, `preventable`, `steady` and `releases`. Players stop all of it or none of it.
- **Nothing stops a move once it has begun,** except the enemy’s death or the end of the fight. A delay then lands on its next move.
- **A part with nothing to do is left out,** such as healing at full health. The next part still happens.
- **Use `damage = 4` to attack,** and not `op = "damage"`. Only an attack gets a number that counts everything.
- **Say who gets an aura.** Without `to`, the enemy gives it to itself. Use `to = "player"` for the player.
- **A move can have one guard,** because an enemy only holds one at a time.
- **Players see every part,** unless it’s a [hidden aura](#hidden-auras) without words. A part that uses a script needs `text`.

**Place matters.** Enemies act from front to back. An aura for the others helps the enemies behind in the same turn, and the ones in front only from the next turn. It doesn’t lose a turn in the turn it’s given. So if it lasts one turn, the ones in front use it once, and the ones behind use it twice.

#### What a guard needs

Only a guard uses `protection`, `duration` and `removable`. `preventable` and `removable` are [separate choices](enemy-plan.md#stopping-a-taunt-or-ending-a-guard). A team in `encounters` has 1 to 6 enemies, from the front to the back.

### Classes

A class needs a name, a title, health, a picture, a deck, an ability and exactly four dice. Its ability in `abilities` can `flip` or `rotate` a die. Set `cost` for the dice it works on, `charges`, and whether they `refresh` each `turn` or `fight`. List any starting equipment in `gear`, and [the places it goes](#places-for-equipment) in `containers`.

### Equipment and recipes

A piece in `gear` has a name, and effects, cards or both. The game writes its words from these, so they always match what it does.

List neutral cards in `cards` to add them to each fight while the item has a place. Name a card twice to add two. They’re never in your deck, so you can’t upgrade or forget them. Players see what each card does before they take the item.

```lua
knives = { name = "Throwing knives", cards = { "knife", "knife" } }
```

A recipe names two pieces and the result. Give each pair only one recipe.

### Places for equipment

An entry in `containers` is either a slot or a grid. A class lists the ones it has, and names a [window](dialogues.md#inventory-windows) to show them in.

```lua
containers = {
    weapon = { name = "Weapon", slot = true, accepts = { "weapon" } },
    pack = { name = "Pack", rows = { "####", ".##." } },
}
```

| Field | What it does |
|---|---|
| `slot` | Holds one item, whatever its shape |
| `rows` | Draws a grid. `#` is a cell and `.` is a gap. Each row has the same length, up to 8 by 8. |
| `accepts` | The kinds of item it takes. Leave it out to take any. |

Give each piece in `gear` a `kind`, and a `shape` drawn the same way. A piece without a shape takes one cell. All the cells of a shape must touch.

```lua
crook = { name = "Shepherd's crook", kind = "weapon", shape = { "##", "#.", "#." } }
```

A new item tries the containers in the order the class lists them. To change a class from slots to a grid, change its `containers` and its `inventory`. A class with neither has no places, and everything it owns works.

The loader checks that every item has somewhere it could go in every class with places. The game checks that the window shows all of them.

### Rooms and chapters

A room’s `kind` is `fight`, `chest`, `event`, `shop`, `smith`, `bargain`, `camp`, `mystery`, `portal` or `boss`. [What each one offers](dungeon.md#what-each-card-offers). Each kind uses [its own fields](core-reference.md#room-kinds), and the loader refuses any others. A fight and a boss take their name from the encounter.

- A **bargain** needs a `reward` and a `maxcost`, the maximum health it takes at [maximum threat](threat.md#at-maximum-threat).
- A **mystery** lists its `outcomes`. It can’t turn into a Camp, a portal or a boss.
- A reward can offer cards. List one to three different cards for every class, such as `cards = { pugilist = { "lunge", "jab" } }`. The player keeps one or none. The rest of the reward always arrives.
- A shop or a bargain can sell a card instead of equipment, coins or upgrades. List exactly one for every class, and nothing else in that reward.

A chapter has a name, a hall to fight in, a list of phases and the chapter it unlocks in `next`. Chapters form one line, with no branches or loops. `danger` lists the [steps of threat](threat.md#in-the-engine). Each step is a list of changes, so one step can change several enemies.

```lua
danger = {
    { { enemy = "archer", move = "volley" } },
    { { enemy = "archer", move = "volley" }, { enemy = "warrior", aura = "fury", stacks = 2 } },
},
```

A change names an enemy, and gives it a new first `move`, an `aura` to start with or both. A step can give each enemy one first move, and each aura once. Starting with an aura doesn’t count as getting it. If the aura is hidden, add `text` to say what changes. An enemy that’s summoned during the fight follows the same step.

A phase lists the `cards` to deal and the three `opening` kinds you see first. Each phase before the last has exactly one portal. The last has exactly one boss, and a Camp in its opening. Neither exit can be in the opening.

Exploration items go in `tools`, with an `action` of `peek` or `swap`. List up to six in `belt`, in the order to show them.

## Checking a whole level

**[Agreed starting design](../DESIGN.md#designing-the-whole-table-decided).** Before showing a [phase](dungeon.md#phases-within-a-chapter), generate several complete deals for the three piles together, try different choices through each and select the best valid one.

**What the engine does now.** The [dealer](../engine/internal/dungeon/compare.go) makes several complete deals from the seed. [`rules`](#numbers-for-the-whole-game) says how many.

1. **Reject** a deal that breaks one of the phase’s `limits`, such as `shop = 1`. It counts the opening the player will see, so a mystery that becomes a shop counts as a shop.
2. **Score** the rest. The first three choices earn points for variety. `variety` sets how much that matters.
3. **Try some paths** to the exit, such as staying on one stack, taking turns or saving shops. `spacing` rewards meeting a team again after a different one.
4. **Try a swap** on each stack. `swaps` sets how much variety after that matters.
5. **Deal the best one.** The order never changes after that, unless the player changes it.

If a rule can never be met, the loader says so before you play. If none of them is valid, the dealer goes on until one is, for up to 100 deals. If every deal fails, you see why the first one did.

**You can always reach the way out and a Camp.** That doesn’t depend on the score. You can clear or pass every card except the exit, and you can’t pass the exit. Camp is in the last opening, so no swap or shortcut gets round it.

**Still open.** The number of deals and how they’re scored. A few sampled paths can’t prove that a level will be fun. [Ask players](plan.md#which-opportunities-are-worth-saving) what made them change plans.

## Studio

**Studio can’t open Core for now.** It edits a pack that’s all in `core.lua`, and Core is in several files. We’ll update it once the engine and its Lua have settled. Until then, use your own editor. The rest of this section is about a pack in one file.

Run `mise run cards` to open Studio in a window, or `mise run cards-web` to use your browser. `mise run cards-app` builds an app for Finder. Build the app again after you change any Go code.

- **Forms** change the fields of something that already exists. They write each change at the end of the file, as a line you can read and tidy up later.
- **Edit Lua** changes the whole file. Use it for scripts and for anything new.
- **Validate** checks the draft with the game’s own loader.
- **Run trial** plays a fight and compares the deals for a phase. It never touches a save. It plays simply and gives up after 64 moves, so it can show you a problem but not that a fight is fair.
- **Save** writes the file. If the file has changed since you opened it, Studio stops and lets you copy your work first.

Trials also show a rough value for each card, from the numbers in [prices.lua](../cmd/studio/prices.lua). It leaves out how hard a card is to pay for, and says so when part of a card has no price. Treat it as a hint. You [play](plan.md) to decide whether a card is right.

## Add a new operation

1. Add a row to [the list of operations or hooks](../content/effects.go). The loader, the fight, the words, Studio and the [Lua reference](core-reference.md) all read that list. Everything that’s true of a moment is in its row, such as whether it has dice or comes once a turn.
2. Write what an operation does in [the fight](../engine/internal/fight/reaction.go).
3. Give it words. For something a character gets or loses, the `Verb` and `Noun` in its row are enough, such as “gain” and “block”. Otherwise, write them in [the words for effects](../engine/internal/words/effect.go). A test fails if an operation has none.
4. Give it a price if a trial should count it.

Keep it general. If a rule belongs to a single item, put it in Lua.

For a new kind of room, add a row to [the list of room kinds](../content/room.go). Give it a style in [the stacks](../cmd/game/stacks.go) and a room in the test pack. Tests fail until you do.

For a new kind of cost, change [the one place that reads them](../content/cost.go). For a new class ability, change [the one that turns dice](../content/ability.go). Then run `mise run reference` to write the Lua reference again.

## Rules for scripts

A script gets two things and returns one operation. The first is a number, such as the size of a hit before any effect changes it. The second is what the player can see, and every aura, even a hidden one.

```lua
scripts = { feast = function(amount, see)
    local bleeding = see.target.auras.bleeding
    return { op = "heal", amount = bleeding and bleeding.stacks or 0 }
end }
```

| Write | What you get |
|---|---|
| `see.self`, `see.player`, `see.target` | One character. If the moment has no target, that one is empty. |
| `see.enemies` | Every living enemy, from the front to the back |
| `.auras.bleeding` | On a character: its `stacks` and `turns` left, or nothing if they don’t have it |
| `.tags.poison` | On a character: how many stacks of anything with that tag, or nothing |
| `.health`, `.maxhealth`, `.block`, `.lasting` | On a character: the numbers now |
| `.enemy`, `.rank`, `.move`, `.turns`, `.damage`, `.hits`, `.threshold` | Only on an enemy: which one it is, its place, its next move, the turns until it lands (0 while it lands), the damage of one hit of its first attack before any effect changes it, how many hits that attack has, and the damage it still takes to break it |
| `see.stacks` | How many stacks the script’s own aura has |
| `see.card` | The card being played, with its `card`, `cost`, `damage`, `hits` and `block`. Nothing if the moment isn’t about a card. |
| `see.hand`, `see.deck` | Lists of cards like that one |
| `see.dice`, `see.paid` | Lists of dice, each with its `value` and `mark`: the ones you haven’t spent, and the ones that paid for the card or just landed |
| `see.items` | The equipment that works, each with its `item` and `kind` |
| `see.draw`, `see.discard`, `see.gone` | How many cards are in each pile |
| `see.turn`, `see.coins`, `see.threat` | The turn, your coins and how many times threat has gone up |

To do nothing, return an empty table, `{}`. A script that gives an aura can set its `turns` too, and one that rolls a die can set its `turns` and `die`.

**It can’t see secrets.** A script never learns which cards are in the draw pile or what order they’re in. If a play draws or rolls and a script then looks at your cards or dice, the forecast says that the result could change.

It sees copies, so it can’t change the fight. It can’t use a global, join strings or remember anything between calls. It stops after 50,000 instructions. The [reader](../internal/luafile/table.go) enforces this.

These limits keep a run repeatable and catch mistakes. They don’t prove that a stranger’s script is safe to run. Loading other people’s packs is only a possibility for later.
