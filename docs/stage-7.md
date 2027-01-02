# Plan for stage 7

**Written on 1 January 2027, and checked against the engine on 2 January. Steps 1 and 2 are built.** These are the detailed rules for [enemies that move and change](engine-plan.md#7-enemies-that-move-and-change). Trials in separate copies tested most of the first version, but not all of it together.

## What’s settled

Agreed on 1 and 2 January 2027:

- **A push goes step by step.** An instant swap is a separate effect, and isn’t a push.
- **Each trap or totem says if you can target it.** An enemy’s totem might be targetable, and your own might not.
- **If you stop an enemy’s move, it chooses its next one when your card is over.** It looks at the result of the whole card. So one card stops at most one move of each enemy.
- **You can see when an enemy changes its plan, but not to what.** Its details say “At 30% health or less, it changes its plan”. The new moves stay hidden until it chooses one. There’s no extra sign above it.
- **You and enemies can both place traps and totems**, with the same effect.
- **Whoever stands where something arrives steps back.** An author can make a totem that nothing moves. That one holds its place, so it can stop help.
- **You choose where your trap or totem goes**, from rank 1 to just behind the last enemy. A card can name a fixed place instead.
- **If you push an enemy into a trap and that breaks its move, you broke it.** So does a pull or a swap. If the enemy walks into the trap by itself, nobody gets the credit.

Everything else here is a proposal. No question is waiting for an answer.

## Changing plans

The names and numbers in the Lua are only examples.

```lua
wolf = { name="Wolf", hp=30, moves={"bite"},
    plans = { { only={health=30}, moves={"frenzy"}, stays=true } } }
```

- **An enemy checks its plans only when it chooses a move.** That’s when everyone is in place at the start, after its own move is over, and after its move was stopped. Nothing else changes the move you can see.
- **The last plan that fits wins.** If none fits, it uses its own `moves`. If it’s already in that plan, it goes on to the next move. Otherwise it starts at the first.
- **`stays`** means that it never goes back to an earlier plan. Later plans can still win.
- **`health = 30`** means at most 30% of full health. Any effect can use this check. Someone who has died or left never passes.
- **A plan can check health, ranks, auras and tags.** It can’t check a die or a target. A script can’t choose a plan, but it can give an aura that the plan checks.
- **If a plan checks a hidden aura**, the author writes the line that players read.
- **Threat’s first move still comes first**, and isn’t part of any plan.

### Stopping a move

- **A break and an interrupt work the same way.** Both set off `broken`, whose words become “After you stop a move”.
- **“When the card is over” covers more than cards.** The same goes for an enemy’s move, and for everything that happens together at the start or end of a turn. If a card waits for you to pick another, enemies choose before the wait.
- **A delay while an enemy has no move waits for the next one.** It’s lost if that move can’t be delayed.
- **The forecast says that a move stops**, and never what comes next.

## Changing places

```lua
effects = { { when="hit", op="push", amount=2 } }
```

- **`push` goes to the back and `pull` to the front**, one place at a time. Each step changes places with whatever is next, or takes an empty rank. The line keeps its gaps.
- **`swap` names a `place`.** The two change places at once. Nobody in between moves, and traps between them don’t go off. If one of the two is a trap, it does.
- **Nobody goes past either end.** If nothing moves, a `limit` isn’t used. You can still play the card, and the forecast says that the enemy stays.
- **One at a time**: `target`, `self` or a `rank`.
- **Everything about an enemy goes with it**, such as its health, auras, move and guard. A push never weakens the attack you see.
- **A guard that’s still coming protects whatever stands at its rank when it lands.** It does nothing at its own rank, an empty one or one with an object you can’t aim at. Its sign says so first.
- **`fixed`** means that nothing moves it or pushes past it. A swap can still jump over it.
- **`crossed` is a new moment**, once for each one passed. `passed` is whoever it changed places with. That one answers first, and then the one that moved. An empty rank crosses nobody.
- **A push stops early** if whoever is moving dies, the fight ends or something fixed is in the way.
- **Who acts is fixed when you end your turn.** Each acts once, in the order they stand when enemies start.

**Which rank counts?**

| What | When it looks |
|---|---|
| Who your card can hit, its bonus and your own rank checks | When you played the card, so a card can’t push first to earn its own bonus |
| An effect sent to a `rank` | At that moment |
| An enemy’s own checks and plans | At that moment |

## Traps and totems

```lua
spikes = { name="Spikes", hp=1, object=true, effects={
    { when="crossed", op="damage", amount=6, to="passed" },
    { when="crossed", op="lose", amount=1, to="self" } } },
war_totem = { name="War totem", hp=10, object=true, targetable=true }
```

- **An object is an entry in `enemies`.** It has health and a place. Moves are optional. Without them it never acts, shows no countdown and can’t be delayed or interrupted.
- **With `targetable`, you can aim at it**, and your attacks on every enemy hit it. Without it, neither can, and nor can your other effects. It still moves when an enemy is pushed past it or swapped with it, and its own effects can use it up.
- **Nobody owns one.** Its effects say who they reach. If both sides need the same trap but only one can be hit, write two entries.
- **The enemies’ own effects leave objects out** when they reach `enemies` or `others`. So do checks on everyone. `beside` is new, and means whatever is right in front and right behind, even an object.
- **When an object goes, its own `died` answers.** `fallen` is only for enemies. An aura that should end with a totem ends with its giver, as now.
- **You win when only objects are left.** Every team and every scene needs a living enemy. The fight ends as the last enemy dies, even if it would have left something behind.
- **Scripts** find enemies in `see.enemies` and objects in `see.objects`.

## Placing them

```lua
effects = { { when="played", op="summon", who="spikes", place="chosen" } }
```

- **`summon` becomes an effect.** It takes the place of `summon` on moves, for helpers and objects alike.
- **Only an enemy can bring an enemy.** Your cards and every object can only bring objects. A script can’t summon, because a room couldn’t tell who might come.
- **Without a place, it takes the first empty rank or the back.** Past the end means the back.
- **To make room, everyone from that place to the nearest gap behind moves back one.** Without a gap or a free rank behind, the ones in front step forward into the nearest gap there. This isn’t a push, so no trap goes off.
- **If all 6 places are full, or something fixed blocks both ways, nothing arrives.** The sign and the forecast say so, and a `limit` isn’t used.
- **You’re only offered places that work.** With none, you can’t play the card.
- **A card asks for an enemy or for a place, never both.** It can hit an enemy and leave something where that enemy stands.
- **What arrives before you end your turn can act that turn.** What arrives later waits for the next round.

## What you see

- **Plans:** the line about when an enemy changes, in its details.
- **Forecasts:** your health after the play, and again [after the enemies’ turn](engine-gaps.md#2-combat-forecasts-can-hide-the-size-of-the-next-hit). Also the rank where everyone ends up, who arrives and whose help can’t come.
- **Signs:** a summon says which place the help will take.
- **Objects:** they need pictures of their own, because every figure we have is a person. One you can’t aim at has no health bar, but you can point at it to read what it does and how much of it is left.
- **Rooms:** the warning goes on naming only what threat changes. It looks at every way a team can bring someone, not only at moves.
- **Defeat:** the screen shows whoever did it. If nobody did, it shows a living enemy.

## Steps

Each one ends with something to try. **Tidy first** reshapes the code without changing what it does. Each step that changes the rules ends runs in progress. Unlocked chapters stay.

### 1. Changing plans

*Built on 2 January 2027.* See [plans](content.md#plans), [when an enemy chooses](content.md#when-an-enemy-chooses) and [checking health](content.md#checking-health).

- [Everything that happens together](../engine/internal/fight/plan.go) is one `action`. Enemies without a move choose when it’s over, and only there or as they join.
- Breaking and interrupting share [one path](../engine/internal/fight/formation.go), `stop`.
- `Preparing` is the one answer to “does it have a move that something can stop?”. Step 3 needs the same answer for objects.

*Check* two conditions passed by one card, `stays`, a card with several hits, an interrupt whose answer wins the fight, a delay without a move, a save while you pick a card, a wounded enemy at the start and the warning number over an enemy.

### 2. Changing places

*Built on 2 January 2027.* See [moving an enemy](content.md#moving-an-enemy) and [an example by text](../testdata/kdh/shoving.jsonl).

- [One file](../engine/internal/fight/line.go) has the whole line: who stands where, who stood there when you played the card, and every change of places.
- Ending the turn is one piece of code, for real and for the warning.
- [The forecast](../engine/internal/run/forecast.go) matches enemies by who they are, and says where each one goes now and by your next turn.
- The window has [one answer](../cmd/game/formation.go) to where a rank is. Each [figure](../cmd/game/actor.go) walks there, and the next step waits for it.
- **Not built:** your health after the play, separate from your health after the enemies’ turn. [It’s still a gap](engine-gaps.md#2-combat-forecasts-can-hide-the-size-of-the-next-hit).

*Check* a push during the enemies’ turn, a guard whose enemy moves, a push that hits then pushes, a gap, both ends, something fixed in the middle and an endless loop.

### 3. Traps and totems from the start of a fight

**Tidy first.** Who counts as an enemy is decided in six places. Make it one. In the window, separate what you can point at from what you can aim at.

**Then** add objects, `targetable`, `beside` and the credit for a push.

*Check* a win with only objects left, an attack on everyone, a totem that dies, an object without moves, and a trap that breaks a move with and without your push.

### 4. Placing them during a fight

**Tidy first**

- Put everything that changes the line in one piece of code: arriving, making room, pushing and swapping.
- Give a play one idea of what it’s aimed at, either an enemy or a place. [The rules](../engine/internal/fight/choices.go), [the window](../cmd/game/payment.go) and [play by text](../internal/play/move.go) all know only an enemy now.

**Then** make `summon` an effect, and let you choose a place with the mouse, the keyboard and by text. Change Core and the tests over.

*Check* a full line, a gap in front, a fixed totem that stops help, a taken place, a card that can’t be played, help that arrives as your turn ends and a save at every point.

**After each step,** look for old names, read the whole change once for anything written twice, and remove what nothing uses. Don’t start the next step until `mise run check` passes.
