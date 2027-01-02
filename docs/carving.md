# Carving dice

**Written on 2 January 2027. [All five steps](#steps) are built.** During a run you carve marks and enchants into the faces of your dice, and bind a die to one greater effect. They stay for the rest of the run. Some enchants let you hold a die for your next turn. It works in the window and [by text](tech.md#play-by-text). Nothing in [Core](../assets/core/core.lua) uses it yet, because that waits until we design the game.

## What’s settled

Agreed on 2 January 2027:

| Word | What it is | How many |
|---|---|---|
| **Carve** | What you do: put a mark or an enchant on a face | |
| **Mark** | A sign that cards ask for, such as Ember | One on each face |
| **Enchant** | A bigger effect that belongs to one face, such as Grow | One on each face |
| **Binding** | One effect for the whole die, whichever face is up | One on each die |

- **A face can have a mark and an enchant together.**
- **You carve at once.** You choose the die and the face when you get the mark or enchant.
- **You can carve a face again.** A new mark replaces the old mark, and a new enchant the old enchant.
- **Grow** raises the number on its face for each turn you hold the die.
- **Holding** means that you choose to keep a die, with the same face up, and don’t roll it next turn.
- **What a face gained goes away when you spend the die.**
- **Only a face with an enchant that allows it can be held.**
- **Growing past 6 splits the die.** It stays a 6, and the rest becomes a new die for this turn only.
- **You can replace what a die came with**, such as the Ember on a Cinder die.
- **You can turn down** a mark, enchant or binding you’ve paid for. You don’t get your coins back.
- **We build this before [stage 7](stage-7.md).**

This changes two earlier plans. A reward can change one face, and not only swap a whole die. Holding a die comes forward from [stage 8](engine-plan.md#8-abilities-and-dice).

These were [decided before](../DESIGN.md#dice-pools-decided), and the design keeps to them. You own exactly four dice. Between fights, a reward can change one. An unspent die is lost at the end of the turn, unless an effect lets you keep it.

The rest of this page works out the details. Anything that isn’t in the list above is a proposal.

## What we have now

| Part | How it works |
|---|---|
| Marks | One on each face. A reward can give one, and cards can ask for it. A card can [cover](dice.md#marks-enchants-and-bindings) it for one roll. |
| Enchants | A [kind of die](content.md#dice) can start with one on each face, and a reward can give one. It works when you spend the die, or while you hold it. |
| Bindings | A [kind of die](content.md#dice) can start with one, and a reward can give one. |
| Holding a die | A tab under the die, or `{"hold":…}` by text. Both say what it will show next turn. |
| Seeing your dice | The dice button beside your deck or **F**, at any time. By text, `{"look":"dice"}`. |

## In Lua

Every name and number here is an [Example].

```lua
marks    = { ember = { name = "Ember" } },
enchants = {
    jagged = { name = "Jagged", effects = { { when = "power", op = "add", amount = 2 } } },
    grow   = { name = "Grow", holds = true, effects = { { when = "held", op = "grow", amount = 1, die = "chip" } } },
},
bindings = {
    lucky = { name = "Lucky", effects = { { when = "rolled", op = "block", amount = 1 } } },
},
dice = {
    chip = { name = "Chip", faces = { 1, 2, 3, 4, 5, 6 } },
    bone = { name = "Bone die", faces = { 1, 2, 3, 4, 5, 6 },
        marks = { "ember", "", "", "", "", "" }, binding = "lucky" },
},
rewards = { iron = { name = "A hot iron", enchant = "grow" } },
```

- **A mark is only a sign.** What it does is up to the cards that ask for it, as now.
- **An enchant or a binding has effects**, written as they are everywhere else.
- **A kind of die can start with any of the three.** `marks` and `enchants` have six places, one for each face. `mark` is still a short way to put the same one on every face.
- **A reward gives one of the three**: `mark`, `enchant` or `binding`.

## Finding one

1. **The room says what you’d get**, and what it does. You can look at your dice before you take it or pay for it.
2. **You take the reward.** Anything else in it arrives first, such as coins or a card.
3. **You choose where it goes.** For a mark or an enchant, choose a die and a face. For a binding, choose a die. You see it before and after, with what you’d replace. Nothing else happens until you choose, and the next card on the stack stays covered.
4. **You can turn it down**, even after paying. So you’re never forced to replace something.

Any room with a reward can give one. A shop or a bargain can sell one. You can also replace what the die came with. Putting the same thing where it already is changes nothing, so the game doesn’t offer it. If that’s true everywhere, the room warns you before you take the reward. You can still take it for the rest of what it gives.

## In a fight

### Marks

- **A card can cover a die with a mark**, as now. It hides the mark underneath until you spend the die or roll it again, even if you flip or hold the die. Carving is only for changes that last.
- **Flipping a die** gives you the enchant of the new face, and its mark too, unless a card has covered it.
- **Extra dice** have what their kind comes with, and never what you carved.

### Enchants

- **An enchant works when you spend the die with that face up.** A die that has only landed hasn’t paid for anything, so its enchant does nothing yet.
- **It can use** `power`, `played`, `hit`, `broken`, `fallen` and `held`.
- **Only `held` works without spending the die.** If a `held` effect breaks a move, the same enchant’s `broken` effect doesn’t answer. Nothing else counts the die as paid either.
- **A charge card remembers** the face of each die you put in. Its enchant works when you play the card.
- **Not at first:** `rolled`, `every` and `limit`. The loader refuses them.

### Bindings

Bindings work from Lua now. They use the same moments, counts and limits as [other effects](content.md#effects-and-hooks).

### Holding a die

- **The face that’s up has to allow it**, with an enchant that has `holds = true`. Other dice are lost as now.
- **Choose again each turn**, before you end it. You can change your mind, and hold as many dice as allow it.
- **Turning a die to another face cancels the hold.** You can choose again if the new face allows it.
- **A held die isn’t rolled.** Your other dice roll as usual, so you don’t get more dice.
- **The game doesn’t spend a die you’ve chosen to hold**, unless you pick it yourself or nothing else can pay. Without this, it would often go first, because the game pays with low numbers.
- **You can’t hold a die you’ve borrowed**, or borrow one you’ve chosen to hold. An extra die that’s about to leave can’t be held either.

### Growing

- **`held` happens at the start of your turn.** It comes after your auras and after everything that answers the new dice, but before equipment and enemies answer the start of the turn. If you held several dice, they go in the order you see them.
- **Only `held` can use `grow`.** It adds to the number on that die, and the new number is the real one. Costs, charges, flips and the forecast all use it.
- **Past 6, the die splits.** It stays a 6, and a new die shows the difference. A 5 that grows by 3 becomes a 6 and a 2. A 6 that you go on holding makes another new die each turn.
- **The new die is there for this turn only**, and you can’t hold it. It has nothing that you carved or bound. `die` says which kind it is, and that kind needs a face for every number from 1 to 6, with no marks, enchants or binding.
- **It wasn’t rolled**, so nothing that waits for a roll answers it.
- **If you have no room for another die**, the difference is lost. The [limit](content.md#numbers-for-the-whole-game) is 8 for now.
- **The growth goes away** when you spend the die, turn it, roll it again or finish the fight. If you borrow a die that has grown, the roll you already have keeps its number. Only the new roll starts without it.

**Where would you carve Grow?** Holding has to beat rolling again, which gives 3.5 on average. At 1 a turn, a low face has the most room but takes a while to catch up. A 6 is safe to keep and makes a small die every turn, so it may turn out to be the best place every time. Play it before settling how fast it grows.

[Example] You carve Grow into the 2 on one die. You roll that 2 and hold it for two turns, so it shows 3 and then 4. You spend the 4 on an attack that needs a high die. The next time you roll that face, it’s a 2 again.

**Order.** When you play a card, its own effects come first. Then each die that paid, with its binding before its enchant. Then come equipment and auras, as now.

**Watch two things.** A bonus to each hit grows with every hit, so Jagged is strong on a card with many. And four dice with everything filled hold 52 things to remember, so show the face that’s up first and the rest when you point at it.

## What you see

| Where | What it shows |
|---|---|
| A die in a fight | Its number, its mark and its enchant, in two different places. The binding changes how the whole die looks. |
| A die you’re holding | A clear sign that it stays, and what it will show next turn |
| Pointing at a die | The binding, and all six faces with what’s on each |
| Between fights | Your four dice, beside your deck |
| By text | `6 Ember` still names a roll by its number and mark. If two differ in another way, `kdh` asks. |

## How to build it

**Change the shape of the code first, and then add to it.** Each new part replaces what does its job now. Don’t keep an old name or a second way beside it.

**What steps 1 and 2 built:**

- [A die owns its marks, enchants and binding](../engine/internal/model/model.go). Making one copies them from its kind, so carving just overwrites. Its numbers still come from the kind.
- [One key](../engine/internal/fight/state/tally.go) names each effect everywhere, including its saved counts. It has the face too, so two things on one die never share a count.
- [One function](../engine/internal/fight/hooks.go) decides what a die brings, in order, and whether it has to have paid.
- [One function](../engine/internal/fight/state/state.go) says which dice roll next turn, and one turns a die over.
- A binding took the place of a die’s own effects, and a card that changes a mark now covers it.

**What step 3 built:**

- [Carving and binding share one piece of code](../engine/internal/run/carve.go). They differ only in which part of the die they overwrite.
- [Taking a reward](../engine/internal/run/journey.go) has two halves, and clears the room in one place. While you choose, the room stays on top of its stack, and its reward says what you’re placing. So a save needs no list of choices that are waiting.
- [One function](../engine/internal/run/carve.go) lists where it can go. The choices and the warning both use it.
- [One sentence](../engine/internal/words/carve.go) says what a choice changes, before and after. The window uses the same one.

**What step 4 built:**

- [The roll itself](../engine/internal/fight/state/state.go) knows if you hold it and how much it has grown. Turning the die clears both, in the move and in its preview. Spending it ends the hold, but a charge card keeps the number you paid.
- [Two questions](../engine/internal/fight/state/state.go) decide who’s left out. One lists the dice that come back next turn, and the other the dice you can borrow. The moves, the saved-run checks and the number of dice you see all ask them.
- [The start of a turn](../engine/internal/fight/combat.go) puts the held dice in the tray before the hidden roll. So a forecast knows them and nothing else.
- [Holding and letting go](../engine/internal/fight/dice.go) are two moves, so sending one twice never undoes it.
- [One forecast](../engine/player/view.go) has the dice you’ll already have next turn, with what they’ll show. The window draws those.
- [One phrase](../engine/internal/words/die.go) says everything about a roll, such as `6 Ember with Grow (+2, held)`.

**What step 5 built:**

- [One way to draw a die with its six faces](../cmd/game/dice_sheet.go). Carving, binding, borrowing and looking at your dice all use it, and a [layout](dialogues.md#dice) says what you can choose. It took the place of the old borrow window.
- [Marking and then carving](../cmd/game/carve.go) are two clicks, because nothing undoes a carving. Each face is a target that stands for one exact move.
- [The view’s own rule](../engine/player/view.go) for what a carving changes gives both the picture and the sentence, so they can’t disagree.
- [A tab under each die you can hold](../cmd/game/hold.go). It says what the die will show next turn, which comes from the forecast.
- [One file](../assets/look/badges.lua) has the pictures and colours of marks and enchants.

## Steps

Each one ends with something to try. Tests use their own Lua. Studio can wait.

1. **Tidy first.** *Built on 2 January 2027.* Dice have their own type, bindings and the new words. Nothing changed in play.
2. **Enchants, from Lua.** *Built on 2 January 2027.* First, make tests and `kdh` [report skipped effects](tech.md#effects-that-break), so that a broken enchant doesn’t look like one that does nothing. *Check* a face with a mark and an enchant, a flip, a charge card, a borrowed die that pays twice, the forecast for borrowing an enchanted die, and equipment that breaks a move as a die lands.
3. **Finding and carving, by text.** *Built on 2 January 2027.* Add the rewards, the choice and the moves, and let a scene start with carved dice. *Check* a chest, a shop, a bargain, replacing, turning down and a save while you choose. Only the die you chose changes, even if you own two the same. Change the first die, because extra dice copy its kind, and check that they don’t get what you carved. Also check every mistake, such as a face that doesn’t exist or carving during a fight.
4. **Holding and growing, by text.** *Built on 2 January 2027.* *Check* holding twice, changing your mind, growing to 6, splitting with and without room, paying without choosing dice, flipping, borrowing, a covered mark, a save while you hold, a `held` effect that breaks a move, and the forecast for the next turn.
5. **On the screen.** *Built on 2 January 2027.* Start from the borrow window, which already draws all six faces. Show the warning for a reward that has nowhere to go, show what a held die will be next turn, and remove the test that keeps all of this out of Core. *Check* carving, binding and holding with the mouse and with the keyboard.

**After each step,** search for the old names, read the whole change once for anything written twice, and remove what nothing uses. Don’t start the next step until `mise run check` passes.

These steps have changed what a save holds, which ends a run in progress. Unlocked chapters stay.

## Not in this plan

- **Choosing one of several rewards**, or a strong one with a curse on the opposite face. That fits [rooms with choices](engine-plan.md#10-rooms-with-choices).
- **Enchants from cards or enemies** that last some turns or a whole fight. The first version had them. They’re in [ideas for later](later.md#rules-and-systems), as auras on one die.
- **An ability that adds to a die.** [Stage 8](engine-plan.md#8-abilities-and-dice) could split a 6 in the same way.
- **Swapping a whole die.** That stays in [stage 11](engine-plan.md#11-more-to-find-and-own).
- **Real marks, enchants and bindings**, their prices and how often you find one. Those wait until we design the game.
