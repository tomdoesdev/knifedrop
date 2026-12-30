# Dice effects plan [Direction]

A plan for dice that do more than show a number. Every name and number is an [Example].

**All 8 steps are built.** Your dice are your own, and you can [build them during a run](../scenarios/dice-build-enchant.jsonl). Cards, abilities, equipment and enemies can enchant them for a while. You can see it all on the screen. Marta and Pip still start with plain dice, and [2 events](dungeon.md#events) let you change them. [How to write them](../assets/content/README.md#kinds-of-dice-and-enchantments) has every option, and you can [make your own in Studio](content.md#dice-and-enchantments).

**You build your dice during a run, as well as your deck [Direction].** You find enchantments, choose which die they go on, and end up with dice nobody else would have made. Your deck is what you can do. Your dice are how you pay for it, so each one changes what you want from the other.

**There are 2 parts, and they do different jobs [Direction]:**

| | What it is | [Example] |
|---|---|---|
| **A kind of die** | What the die is. It has 6 numbers and a look. It can come with enchantments that never leave it. | A Spirit Die always has the Spirit enchantment. |
| **An enchantment** | Something added to a die. One die can hold several. | Put Spirit on a plain die, and it works like a Spirit Die too. |

**Cards never ask what kind a die is. They only ask about its enchantments.** That's why a plain die with Spirit is as good as a Spirit Die. The Spirit Die still has its own look, and nothing can take its Spirit away.

## Enchantments

An enchantment goes on the whole die, or on 1 side [Idea]. **One on a side only works while that side is up.** Everything else about them is the same.

| An enchantment can… | [Example] |
|---|---|
| Help the card you spend the die on | **Jagged:** each hit does 2 more damage. |
| Do something when something happens to the die | **Guarded:** when you spend this die, gain 2 block. |
| Change the number on its side | **Weighted:** this side is a 6. |
| Only be there for cards to ask for | **Wolf:** pays for a card that costs a Wolf. |
| Put others on certain sides | **Spirit:** puts Wolf, Bear and Hawk on the sides. |

This is how they'd look in Lua:

```lua
enchantment { id = "jagged", name = "Jagged", text = "each hit does 2 more damage", before_attack = 2 }

enchantment { id = "guarded", name = "Guarded", text = "when you spend this die, gain 2 block", on_die_spent = { block(2) } }

enchantment { id = "weighted", name = "Weighted", goes_on = "side", shows = 6 }

enchantment { id = "cracked", name = "Cracked", bad = true, text = "when you spend this die, lose 1 health", on_die_spent = { hurt(1) } }
```

`goes_on` is `"die"`, `"side"` or `"either"`. It's the whole die if you leave it out. The code doesn't know about any particular kind or enchantment. You can edit them all in Studio.

### Where they come from, and how long they last [Direction]

| From | It lasts | [Example] |
|---|---|---|
| **Events**, between fights | For the rest of the run | An old carver cuts Wolf into a side you choose. |
| **Cards, abilities and items** | For some turns, or until the fight ends | A whetstone puts Jagged on a die for this fight. |
| **Enemies** | The same | A witch puts Cracked on your highest die for 2 turns. |

It's the same enchantment wherever it comes from. Only how long it lasts is different. So you can try one from a card, and then look for an event that lets you keep it.

### When things happen to a die

| Moment | When it is |
|---|---|
| `on_die_rolled` | You've just rolled it. |
| `on_die_spent` | You've put it on a card, whether that plays the card or charges it. |
| `on_die_turned` | Something turned it to another side, such as a flip. |
| `on_die_unused` | Your turn ended, and you still had it. |

Only the die it happens to reacts. For one on a side, that side has to be up. For `on_die_turned`, it's the side you turned it to.

While you use a card, its dice can also use every moment that [a fragment can](../assets/content/README.md#classes-fragments-and-stars), such as `on_kill`.

### What cards can do with them

| A card could… | Write |
|---|---|
| Cost a certain enchantment | `cost = "wolf"` or `cost = "wolf and 4+"` |
| Use the number you paid with | `before_attack = die_shows` |
| Do more if you paid with one | `if game:paid_with("jagged") then …` |
| Enchant dice for a while | `enchant("jagged", { dice = "all", turns = 1 })` |

Leave out `turns`, and it lasts until the fight ends. A card, an ability or an item can let you choose the die, and the side if it needs one. It can also pick by a rule: the ones you paid with, the lowest, the highest, or all of them. An enemy always picks by a rule, and its plan says which.

## Spirit dice, to test the idea

This checked the system. [The Shaman](shaman.md#spirit-dice-direction) has the real ones now, with other sides and a job for each spirit.

```lua
enchantment { id = "wolf", name = "Wolf", goes_on = "side" }
enchantment { id = "bear", name = "Bear", goes_on = "side" }
enchantment { id = "hawk", name = "Hawk", goes_on = "side" }
enchantment { id = "spirit", name = "Spirit", sides = { "wolf", "bear", "wolf", "bear", "hawk", "hawk" } }

die { id = "plain_die", name = "Die", numbers = { 1, 2, 3, 4, 5, 6 } }
die { id = "spirit_die", name = "Spirit Die", numbers = { 1, 2, 3, 4, 5, 6 }, enchantments = { "spirit" } }

adventurer { id = "pip", dice = { "spirit_die", "spirit_die", "spirit_die", "plain_die" }, … }
card { id = "hawks_shadow", name = "Hawk's Shadow", cost = "hawk", … }
```

- **You can turn a plain die into a spirit die** by putting Spirit on it. Hawk's Shadow takes either.
- **Pip's flip swaps spirits.** A 1 with a Wolf is opposite a 6 with a Hawk.
- **They mix with others.** Put Weighted on the 1, and that side is a 6 with a Wolf. No plain Spirit Die has that.
- **The spirits could do something themselves later.** Wolf might add damage, without changing any cards.

## The rules [Idea]

These are my suggestions, so change any you don't like.

| Question | This plan's answer | Why |
|---|---|---|
| How many can one die hold? | 3, counting those on its sides. It's one setting. The ones its kind comes with don't count. | You can build a favourite die, but still remember what it does. |
| Can one die have the same one twice? | Yes, and both work. The game doesn't let you add one that would do nothing. | Two Jagged add 4 damage. That's a build you can aim for. |
| What if 2 of them change the same side's number? | The last one you added wins. | You can always see what you'll get. |
| Do ones from cards, abilities, items and enemies count towards the limit? | No. They go on top of the others, and end by themselves. | A full die can still get a blessing or a curse. |
| What if you enchant a die you've already spent? | It stays on the die, so you have it when you next roll that die. | It's the same die, so nothing is lost. |
| What if a die goes into a charge card? | `on_die_spent` happens at once. The card remembers the rest, and gets it when you play it. | You did spend the die now, but a die should still help the card it pays for. |
| Which side counts then? | The one that was up when you put it in. | It's what you saw when you chose. |
| Which die do you borrow? | You choose. You roll it now, and you won't have it next turn. | It makes borrowing a real choice. |
| What are extra dice, from cards that say “roll 1 more die”? | Plain, and only for that turn. | A die that rolls more dice can't then go on for ever. |
| Which dice go if you roll fewer? | The ones with the fewest enchantments. | Losing your best die to bad luck feels unfair. |
| What if you keep a die? | It keeps its enchantments. A plain one takes its place in your next roll. | You get as many dice as now. |
| Can you match or raise a die to a number it doesn't have? | No. If 2 different sides show that number, you choose which. | It's a real object, and that number isn't on it. |
| Which die pays if you don't choose? | The lowest that fits. If 2 show the same number, the one with fewer enchantments. | It works as now, but doesn't waste a special die. |
| Can it change the cost of the card it's paying for? | No. | The cost decides which dice fit, so it can't depend on them. |

## What we can reuse

**A [memory fragment](classes.md#memory-fragments-decided) already works this way.** It's a hidden effect that you only have while you use its card. The code that switches it on is `imbuing` in [growth.go](../sim/growth.go). Enchantments can go through the same place, so nearly everything a fragment can do works on a die from the start.

**Two things are missing:**

- **A die that lasts.** Now, each turn makes new dice with no history, and spending one throws it away. You need dice that are yours, so an enchantment has something to live on.
- **Counting the same effect twice.** I tested it. Two different fragments' effects add up, but two of the same one only count once. Worn equipment already counts each copy, so enchantments can do that too.

## Steps

Each step works by itself, and ends with something you can check. Marta and Pip roll the same as now until step 7.

### 1. Give you dice of your own (built)

- Add `die` to the [content loader](../sim/content.go), with a plain one. An adventurer's `dice` can be a number of those, or a list of kinds.
- Keep a list of your dice on the [person](../sim/person.go), beside your cards. Each has a kind.
- Roll those dice each turn in [dice.go](../sim/dice.go), with the same numbers as now for the same seed.
- Remember which side is up, and not only its number. Now, a flip works out the opposite by adding, which only works for some sets of numbers.
- Let you choose which die to borrow.

**Done when** every current scenario still passes. New ones borrow a certain die, and flip a die with unusual numbers.

### 2. Put enchantments on a die (built)

- Add `enchantment`, read the way a fragment is. Each die has a list, and its kind can start it.
- While you use a card, switch on everything on the dice you spent on it. Count each copy. A charge card stores them with its charge.
- Add the 4 moments. Only the die in question reacts.
- Let scenarios name a die by what it shows and what's on it, such as `"dice":[5,"3:debug_jagged"]`. Two 3s are only the same choice if everything on them matches.
- Name them in the terminal, beside the number, such as `5 Jagged, Guarded`.

**Done when** debug enchantments cover a bonus while used, and each moment. Scenarios also cover 2 on one die, the same one twice, 2 dice on one card, and a charge card that remembers.

### 3. Put them on one side (built)

- Add `goes_on`, `shows` and `sides`. Before anything asks what's on a die, leave out those on sides that aren't up.
- Make match, raise and flip turn to a certain side.

**Done when** a flip switches one on and another off. A debug Spirit on a plain die also has to work the same as a debug Spirit Die.

### 4. Let cards ask for them (built)

- Let a cost name an enchantment. Check at load time that it exists, and that its ID isn't already a word for a cost, such as `odd`.
- Add `die_shows` and `game:paid_with(…)`.

**Done when** a side with a debug Wolf pays for a card that costs one, and the same die can't once another side is up.

### 5. Change dice during a fight (built)

- Add the `enchant` action for cards, abilities, items and enemies. It lasts for some turns, or until the fight ends.
- Let you choose a die for a card or an item, as you can for an ability. For a card, that's apart from the dice you pay with.

- An enemy enchants your dice after you’ve used them. So it waits, and picks from your next roll [Idea]. That turn is its first.

**Done when** scenarios cover one from a card, an ability, an item and an enemy. One also has to end while others stay.

### 6. Show them on the screen (built)

- **The kind is the die's body,** such as its bone or colour. **Each enchantment is a small symbol.** Don't rely on colour alone.
- Show what's on the whole die, and what's on the side that's up. Point at a die to see all 6 sides laid flat, with what's on each.
- **Update the card before you commit.** Hold a Jagged die over a Punch, and its damage goes up.
- Show which dice you'll roll next turn, and never what they'll show.

**Done when** you can tell what each die does now, and what it would add, without opening a menu.

### 7. Build your dice during a run (built)

- Set the limit of 3 for each die. It’s `holds` on the plain die, in [dice.lua](../assets/content/dice.lua).
- Your dice are already saved with the run. Show them all somewhere you can look between fights, as you can your deck.
- Add actions for [the board](../assets/content/README.md#the-board), so any event or stop can use them. You could choose 1 of several enchantments, put one on a die, or swap a die for another kind. You choose the die, and the side if it needs one.
- Add the same to the [test menu](tech.md#test-anything-without-playing-up-to-it).
- Write 4 to 6 enchantments that are as different as possible, with 1 curse. Add 1 or 2 kinds of die, such as one with only 1s and 6s.
- Write 1 or 2 [events](dungeon.md#events) that offer them [Direction]. One could offer a strong enchantment that comes with a curse on the opposite side.

**Done when** you can find an enchantment at an event, put it on a die, save the run, and carry on.

### 8. Edit them in Studio (built)

- There's a form for kinds, with 6 boxes for the numbers. There's one for enchantments, with the same effect editor that fragments use.
- A die beside it shows every side. You can try it on any card, next to a plain die.
- Studio can't change what events and adventurers give you yet. Those are still only in Lua.

**Done when** you can make a new die and a new enchantment without opening a Lua file.

**Then go back to the decks.** [The Shaman](shaman.md) came first.

## More than one fragment on a card [Direction]

The limit of 1 fragment on each card was a mistake, so cards should work like dice here. You could then put several fragments into one favourite card. Imbue slots would still limit how many you use in all.

This is a change of its own, after step 2, because both need the same effect to count twice. A card's fragment is now 1 value, so it has to become a list in the rules, saves, terminal, screen and Studio. [Open] Does a card need a limit too, or are slots enough?

## What to watch for

- **Two things to build at once.** Dice and a deck both need choices between fights. If a run feels slow, offer fewer cards or fewer enchantments, and not both every time.
- **Too much to read.** Four dice with 3 enchantments each is 12 things to remember, and more if they're on sides. Lower the limit if turns get slow.
- **Sides you never see.** One on a side comes up 1 roll in 6. It has to be stronger than one on the whole die, or nobody will pick it. Abilities that turn dice make it more reliable.
- **Bonuses to each hit.** Two Jagged on Flurry of Blows add 4 damage many times. Try it on the card that hits most before choosing the number.
- **One die that does everything.** If you always put everything on the same die, there's no choice left. The limit is there to stop that.

## Still open [Open]

- Where else do you find permanent enchantments, besides events: a merchant, an elite, or after a fight?
- Can a rare card or item make a permanent one? This plan says no, so events stay special.
- How many do you find in a run? You need enough to build with, but not so many that every die is full.
- Can you replace one, or is it there for the whole run?
- Do enchantments use your [imbue slots](classes.md#imbue-slots), or only the limit on each die?

None of these change what’s built.
