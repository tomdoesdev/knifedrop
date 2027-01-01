# Plan for stage 7

**Written on 1 January 2027. Nothing is built yet.** These are the detailed rules for [enemies that move and change](engine-plan.md#7-enemies-that-move-and-change). Trials in separate copies tested most of them, but not all of them together.

## What’s settled

- A push goes step by step. An instant swap is a separate effect, and isn’t a push.
- Each trap or totem says if you can target it. An enemy’s totem might be targetable, and your own might not.

Everything else here is a proposal. Two questions are [still open](#still-open).

## Changing plans

The names and numbers in the Lua are only examples.

```lua
wolf = { name="Wolf", art="warrior", hp=30, moves={"bite"},
    plans = { { only={health=30}, moves={"frenzy"}, stays=true } } }
```

- **The move you can see comes first.** An enemy checks its plans only when it chooses its next move. That’s when it joins, and after a move lands, is broken or is interrupted.
- **The last plan that fits wins.** If none fits, it uses its own `moves`. A different plan starts at its first move, and so does going back to an old one.
- **`stays`** means that it never goes back to an earlier plan.
- **After a break or an interrupt, everything that answers it happens first.** Then the enemy chooses. Nothing else can stop it in between.
- **`health = 30`** means at most 30% of full health. Any effect can use this check. Someone who has died or left never passes.
- **Something else can change a plan.** An effect gives an aura, and the plan checks for it.
- **Threat’s first move still comes first.**
- **A delay given while a move lands goes to the next move**, unless that one can’t be delayed.

## Changing places

```lua
effects = { { when="hit", op="push", amount=2 } }
```

- **`push` goes to the back and `pull` to the front**, one place at a time. Each step changes places with whatever is next, or takes an empty rank.
- **`swap` names a `rank`.** The two change places at once. Nobody in between moves, and traps between them don’t go off. If one of the two is a trap, it does.
- **The line never grows.** Nobody goes past either end. If nothing moves, a `limit` isn’t used.
- **One enemy or object at a time**: `target`, `self` or a `rank`.
- **Everything about an enemy goes with it**, such as its health, auras, move and guard. A guard that’s still coming protects whatever stands at its rank when it lands.
- **`fixed`** means that nothing moves it or goes past it.
- **`crossed` is a new moment**, once for each one passed. `passed` is whoever it changed places with.
- **Each step counts** towards the limit of 256 answers, so a loop can’t freeze the game.
- **Only those in the line when you end your turn act.** Each acts once, in the order they stand when enemies start.
- **An attack follows the enemy it chose.** Every rank on a card counts from where enemies stood when you played it.

## Traps and totems

```lua
spikes = { name="Spikes", art="warrior", hp=1, object=true, effects={
    { when="crossed", op="damage", amount=6, to="passed" },
    { when="crossed", op="lose", amount=1, to="self" } } },
war_totem = { name="War totem", art="warrior", hp=10, object=true, targetable=true }
```

- **An object is an entry in `enemies`.** It has health and a place. Moves are optional, and without them it shows no countdown.
- **With `targetable`, you can aim at it**, and your attacks on every enemy hit it. Without it, neither can, and nor can your other effects. A push can still shift it, and its own effects can still use it up.
- **Nobody owns one.** Its effects say who they reach. If both sides need the same trap but only one can be hit, write two entries.
- **The enemies’ own effects leave objects out** when they reach `enemies` or `others`. So do checks on everyone, and the moment an enemy dies. `beside` is new, and means whatever is right next to it.
- **You win when only objects are left.** Every team needs a real enemy.
- **Either side can place one.** `summon` becomes an effect. Only real enemies can bring more enemies, so that a room can still warn you about everyone who could come.
- **It can name a place.** An empty rank is taken, and past the end means the back. Without a place, it takes the first empty rank or the back.
- **If all 6 places are full, nothing arrives.** The forecast says so, and a `limit` isn’t used.

## What changes in fights today

- An interrupt sets off effects that wait for a broken move.
- Ranks on a card count from when you play it, for attacks on every enemy too.
- An enemy that arrives as your turn ends waits for the next round.
- The defeat screen names a living enemy.
- Runs in progress end once, in step 1. Unlocked chapters stay.

## Steps

Each one ends with something to try.

1. **Changing plans**, and the changes to today’s fights.
2. **Changing places** with push, pull and swap.
3. **Traps and totems** that are there when a fight starts.
4. **Placing them** during a fight.

## Still open

| Question | Suggestion |
|---|---|
| Should a sign warn you that the next move comes from a new plan? | No. You can already see the condition, and [later decisions stay hidden](../DESIGN.md#combat-forecasts-decided). |
| If help arrives where someone stands, do they step back to make room? | Yes. You then can’t block help by filling its place, unless the line is full or something there is fixed. |
