# Playing the Shaman in the current build

The [Shaman starts with four dice](../DESIGN.md#starting-class-decided), some with spirit enchantments. What you roll decides which spirits can help this turn. Spend a Wolf to make an attack hit harder, or send it to [haunt an enemy](#hexes) and collect the benefit when it comes home.

## Spirit dice

Start as Pip with `mise run game -- -as pip` if you have no unfinished run. [Pip’s dice](../assets/content/adventurers.lua) and [class effects](../assets/content/classes/shaman/) below describe the game you can play now.

Each Spirit Die has a Bear, Wolf or Hawk on every side. Each spirit has a low side and a high side. Flipping a starting Spirit Die gives you a different spirit as well as a different number.

| Spirit | When you spend its die [Example] | What it’s for |
|---|---|---|
| Wolf | Each of the card’s hits does 3 more damage | Hunting one enemy down |
| Bear | You gain 3 block | Staying safe |
| Hawk | You draw 1 card | Helping the other two |

[Wolf](../assets/content/classes/shaman/spirits.lua) helps hits on the card you pay for with its die. [Wolf at the Door](../assets/content/classes/shaman/hexes.lua) requires Wolf to play at all.

[Design example] A card might accept a plain die or a Wolf showing the same number and deal extra damage only if you spend the Wolf. Here the [bonus belongs to the card](dice.md#payment-and-bonuses). The example leaves the amount and how effects combine open.

## Hexes

**A hex sends the spirit you paid with to haunt an enemy.** It works for a few turns, and then the spirit comes home and helps you.

- **It has a level, from 1 to 3.** It starts at 1. A higher level does more. After each turn, it loses a level. At 0, it’s over.
- **It never ends on its first turn.** So one that lands at level 1 softens 2 turns of attacks.
- **An enemy can have one of each original hex.** You can’t use a hex on an enemy that already has it, so 2 of the same card push you to spread them.
- **Its damage isn’t a hit,** so it won’t [break a move](combat.md#how-to-stop-a-hit). You still need your own attacks for that.
- **A spirit comes home when its hex wears off, its enemy dies, or you call it back.** The level it has then decides how much it helps, so calling one back early gives you more.
- **Hawk’s Shadow copies your Bear and Wolf hexes to its target.** A copy has no spirit to recall. You can still put the original on that enemy.

## When to spend a spirit

[Evoke The Spirits](../assets/content/cards/unknown_memories.lua) gives each die another Spirit for this fight. A temporary effect leaves your [dice pool](dice.md#your-dice-and-this-turns-roll) intact.

- **Send** a spirit when you can see trouble coming.
- **Use it here** when a bigger hit, some block or another card matters more now.
- **Channel** the hexes you want to keep. The rest wear off.
- **Recall** them when coming home is worth more than the turns they have left.
- **Charge** something big with what’s left over.

## Retired cards

Snap, Shelter, Swoop, Stand Together and Keen Eye spent spirits that used to wait beside you. They’re out of the game. The drawings remain in [cards.js](look/mockups/ink/cards.js).

## What we tried, and why it went

- **Spirits that help while they’re with you.** You got something for doing nothing, and it worked against sending them out.
- **Stronger starting hexes and stacking the same hex.** It was too easy to shut down one enemy. There was less reason to spread hexes.
- **Hexes that spent every spirit at once.** You put a whole set on one enemy, so nothing you did afterwards changed much.
- **Holding up to 3 of each spirit.** You had to track who was with you, who was away and who was resting. Dice show you all of that at a glance.
- **The die’s number picks the spirit.** You had to remember what each number meant. Now it’s drawn on the die.

Lightning, Rain and Totem predate spirit dice but are still [Shaman cards](../assets/content/classes/shaman/cards.lua). A separate storm class was a sketch. Earlier art notes suggested a drum and a call. The spirits and rituals are fictional.
