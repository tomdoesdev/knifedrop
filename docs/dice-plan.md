# Dice instead of exertion [Idea]

A plan for a prototype. Nothing here is built. All numbers are [Example].

## Why

[Exertion](combat.md#exertion) feels like a hindrance. It mostly tells you when to stop. Dice should give you something to spend, and a different puzzle each turn.

## How a turn would work

1. **Roll.** Your turn starts with 4 dice. You see every number before you choose anything.
2. **Spend.** Put a die on a card to pay for it. Each die works once.
3. **End your turn.** Dice you didn't use are lost.

| Kind of card | How you pay | With 1, 5, 3 and 2 |
|---|---|---|
| **Instant** | One die that shows the card's number or higher. You can't add dice together. | A card that needs 6 can't be played. One that needs 3 takes the 3 or the 5. |
| **Charge** | Any dice, added up. Anything over the total is wasted. | A card that needs 6 takes the 5 and the 2, and wastes 1. |
| **Free** | Nothing. | Always playable. |

**A charge card keeps its charge.** It stays on that copy through the discard pile, the draw pile and your hand. Playing the card empties it.

**Overexerting borrows a die.** Once in your turn, you can take a die from your next turn and roll it now. Next turn you roll 1 fewer, and you can't borrow. The turn after that, you're back to normal.

| Turn | Dice | Can you borrow? |
|---|---|---|
| 1, and you borrow | 4 + 1 | Yes |
| 2 | 3 | No |
| 3 | 4 | Yes |

## Choices I've made, for you to check

| Question | This plan's answer | Why |
|---|---|---|
| When does a full charge card happen? | The die that fills it plays it, so you aim it then. | You can't save up several full cards and play them all free in one turn. |
| Does charge last after the fight? | No. | Overexertion ends with the fight too. Otherwise you'd charge everything on the last weak enemy. |
| What does a borrowed die show? | You roll it like any other. | It's a gamble, and you can't be sure it saves you. |
| What happens to Strain, locked exertion, and cards happening twice? | Dice fights don't have them. | Losing a die is the whole cost, so you can judge it at a glance. |
| Do cards you don't play still help? | No. | There's no bar to recover. Charging is the new way to prepare for later. |

Two things change in the [spirit of the game](../DESIGN.md#the-spirit-of-the-game):

- "You can always do more this turn" becomes "once, until you recover".
- Playing less no longer gives you more next turn. Watch whether quiet turns feel empty.

## What the odds say

With 4 dice, the average total is 14.

| You need at least one die showing… | 3 dice | 4 dice | 5 dice |
|---|---|---|---|
| 5 or more | 70% | 80% | 87% |
| 6 | 42% | 52% | 60% |

- An instant that needs 6 is out of reach about half the time. Keep those rare and exciting.
- About 1 turn in 16, no die shows more than 3. Charge cards make that turn useful, so each hand needs some. Try the game without a reroll or a minimum first.
- Current costs run from 0 to 5, and 38 of 56 are 1 or 2. Almost any die pays for those, so dice need their own costs.

## Keep both systems during the prototype

Give an adventurer `dice = 4` in [adventurers.lua](../assets/content/adventurers.lua). Without it, they use the exertion bar as they do now. This keeps Marta, Pip and every current scenario the same, and lets you compare the two on the same enemies. If dice lose, delete the new adventurer and the code behind that setting.

## Steps

### 1. Roll dice and pay for instants

- Add `dice` to [adventurers](../sim/adventurers.go), and the rolled dice to the state in [fight.go](../sim/fight.go). Roll in `startTurn`.
- Give dice their own random numbers from the fight's seed, so borrowing never changes which cards you draw.
- Add the chosen die to `PlayCard` in [command.go](../sim/command.go). Check and spend it in [playing.go](../sim/playing.go), where the bar is filled now. Cheaper cards need a lower number.
- Let a scenario set exact dice, such as `"dice":[1,5,3,2]`, in [setup.go](../headless/setup.go).
- Offer one move for each different number in [legal.go](../sim/legal.go), so two 3s aren't two choices.

**Done when** a scenario refuses a card that needs 6 with 1, 5, 3 and 2, and nothing is spent.

### 2. Charge cards

- Add `pay = "charge"` to cards in Lua. Without it, a card is an instant.
- Store the charge on the [card copy](../sim/cards.go). Add a `Charge` command for a die that doesn't fill the card. The die that fills it uses `PlayCard`.
- Clear the charge when a card is played, or [kept for the next fight](../sim/fight.go).
- Count copies with different charges separately in [piles](../sim/deck.go).

**Done when** a scenario charges a card, discards it, shuffles, draws it again and finishes paying.

### 3. Borrow a die

- Add a `Borrow` command, and remember which turn you can next use it.
- `Cheating` is already command 22 in recordings, so number the new commands from 23. Two tests count up to `CommandKinds` and need to skip 22.
- Show the roll as unknown in the [forecast](../sim/forecast.go). Show how many dice you'll have next turn, but never what they'll show.

**Done when** scenarios cover all 3 turns in the table above, and a test shows that a preview gives nothing away.

### 4. Play it in the terminal

- Show your dice, each card's number and its charge in [screen.go](../cmd/play/screen.go) and the shared [view](../player/view.go).
- Let people type which die to use. If they don't, use the lowest one that works.
- Add a debug dice adventurer, so the random play tests cover the new commands.

### 5. Make a small deck to judge

- Add one adventurer and a class with about 10 cards. Mix instants, charge cards and one instant that needs 6.
- Every class needs 3 fragments, or the content won't load.

**Stop here and play 5 fights.** Go on only if choosing dice is interesting without the graphics.

### 6. Put the dice on the screen

- Replace the [lamp](../cmd/game/lamp.go) with a tray of dice for this adventurer. Roll them as the turn starts, using the same [timeline](../cmd/game/timeline.go) as other events. The rules decide the numbers first, and the animation lands on them.
- Drag a die onto a card, or pick the card first and then a die. Light up the cards a die can pay for.
- Fill a charge card's cost as you add to it, such as 5 of 6.
- Make borrowing a die of its own, beside the tray. Show the empty space it leaves next turn.
- Support the keyboard, and skip the tumbling when motion is reduced.

### 7. Decide

If dice win, move the other classes over, remove the bar, and rewrite [Combat](combat.md). That's a much bigger job. 121 scenarios mention exertion.

## What the prototype leaves out

- **Effects about exertion.** Recovering does nothing without a bar. That affects a few found cards, the Shepherd's Crook, the Ragged Cloak and the enemy effect Tiring.
- **Dodging.** It uses exertion, but only debug content dodges at the moment.
- **Budgets and the auto-player.** They price exertion and look one move ahead, so they'll undervalue charging. Don't use them to balance dice.

## What to watch for

- Do players look at the dice first, or the cards? Either is fine. Ignoring one isn't.
- After a bad roll, do they still have something they want to do?
- Do they charge a card on purpose, or only with leftovers?
- Do they borrow to finish a fight, to survive, or never?
- Does choosing a die for each card slow the turn down?
