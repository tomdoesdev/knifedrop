# The Shaman

> **Not now.** We’re finishing the engine first. The Shaman may not be in the game at all, so don’t build or balance it.

The Shaman’s dice carry spirits. What you roll decides which spirits can help this turn. This page keeps what we learned from the first version. The Shaman isn’t in the game now. The [tests’ pack](../testdata/core/core.lua) keeps a small one for trying out marked dice. Everything here is an [Example] or an [Idea] for the real one.

## Spirit dice

A Shaman [starts with four dice](../DESIGN.md#starting-class-decided), some with spirit marks. Each face can carry a Bear, a Wolf or a Hawk. If opposite faces carry different spirits, flipping a die gives you a different spirit as well as a different number.

| Spirit | When you spend its die | What it’s for |
|---|---|---|
| Wolf | The card hits harder | Hunting one enemy down |
| Bear | You gain block | Staying safe |
| Hawk | You draw a card | Helping the other two |

A card might accept a plain die or a Wolf showing the same number and deal extra damage only if you spend the Wolf. Here the [bonus belongs to the card](dice.md#payment-and-bonuses).

## Hexes

**A hex sends the spirit you paid with to haunt an enemy.** It works for a few turns, and then the spirit comes home and helps you. The question is when to spend a spirit.

- **Send** it when you can see trouble coming.
- **Use it here** when a bigger hit, some block or another card matters more now.
- **Recall** it when coming home is worth more than the turns it has left.

These were the rules in the first version.

- **It has a level that drops each turn.** At 0, it’s over.
- **An enemy can have one of each hex.** Two of the same card push you to spread them.
- **Its damage isn’t a hit,** so it won’t [break a move](combat.md#how-to-stop-a-hit). You still need your own attacks for that.
- **The level it has when it comes home decides how much it helps,** so calling one back early gives you more.

The engine can now put [conditions on enemies](combat.md#conditions) that fade each turn. A spirit still has nowhere to be while it’s away.

## What we tried, and why it went

- **Spirits that help while they’re with you.** You got something for doing nothing, and it worked against sending them out.
- **Stronger starting hexes and stacking the same hex.** It was too easy to shut down one enemy. There was less reason to spread hexes.
- **Hexes that spent every spirit at once.** You put a whole set on one enemy, so nothing you did afterwards changed much.
- **Holding up to 3 of each spirit.** You had to track who was with you, who was away and who was resting. Dice show you all of that at a glance.
- **The die’s number picks the spirit.** You had to remember what each number meant. Now it’s drawn on the die.

The spirits and rituals are fictional.
