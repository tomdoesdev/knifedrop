# Symbols

*How to read them, and what they all mean. Part of [the look](../look.md).*

**All the cards, enemies, and numbers in these pictures are [Example]s,** copied from the prototype.

![How to read a card and an attack](pictures/anatomy.png)

## How to read them [Direction]

**Cards now use [short descriptions](../content.md#card-descriptions) with inline values.** The older diagrams below are useful for the compact symbols still used on enemy plans, coins and the board.

| Rule | What you see | What it says |
|---|---|---|
| **The number comes first** | `6` knife | 6 damage |
| **A symbol on its own happens now** | hourglass | Delay their attack |
| **A round coin stays on someone** | coin with a drop | They're bleeding |
| **An arrow is someone moving** | arrow away from a wall | Push them back |
| **A small card is about cards** | Draw 2 followed by a plain card | Draw two cards |
| **A star marks a bonus card** | Draw 1 followed by a purple starred card | Draw one bonus card |
| **▸ means "then"** | cracked shield ▸ bad card | If it gets past your block, you get a bad card |

**Who does it happen to?** Attacks always go to whoever you aim at, and so do coins with a red ring. Coins with a blue ring are for you. Shields, hearts, and breath are always yours.

**Nobody writes these by hand.** The game works them out from [what the card does in Lua](building.md#symbols-from-code-decided), so they have to work with cards we haven't thought of yet. If one takes more than three lines, it's probably too complicated.

## All of them [Direction]

![Every symbol](pictures/symbols.png)

**Coins say four things at once.** The symbol is what it is. The ring is red if it's bad for them, or blue if it's good. The badge is how strong it is, and the small diamonds are how many turns it has left. No diamonds means it stays until something uses it up. [Auras](../auras.md) has what they do.

## Cards [Direction]

**You can tell what's in your hand from its outline.**

| Outline | Type |
|---|---|
| Peaked top, red | Attack |
| Pointed bottom like a shield, blue | Defence |
| Cut corners, amber | Trick |
| Cut corners, teal | The Shaman's |
| Square, grey | Something [on the ground](../rules.md#cards-you-put-in-the-line) |
| Torn, on sickly paper | In your way |
| Gold edge | A [bonus card](../rules.md#bonus-cards) |

- **The cost is in an amber diamond,** the same shape as the pips it fills on your exertion bar. So a 3 fills three of them.
- **The dots along the bottom are where it's [super effective](../combat.md#super-effective-range-decided).** There are six, one for each [rank](../combat.md#fighting-in-a-line-direction), and the nearest is on the left. When you pick the card up, the same dots light up on the floor under the enemies. In your hand, a card only shows them when you point at it or pick it up. No dots means it's the same everywhere.
- **What comes after a target only happens there.** So a target ▸ a shield is block for hitting someone in range.
- **One solid bar instead of dots means everyone at once.**
- **The number changes when something changes it.** If you'd do 3 more to whoever you're pointing at, the card says so.

![Every card in a fight](pictures/cards.png)

## Enemies [Direction]

**A knife has to be up close, and an arrow doesn't.** So you know who you can get away from by pushing them.

- **The top line is what they'll do.** What you'd get for being hurt by it is on the same line, such as a bad card. A small line under it is how much damage breaks it, but only while you're thinking about an attack, or pointing at them.
- **Other plans have their own symbols:** a hand coming out of the ground brings someone new, two people and a needle mends the others, and two people and a drum makes them hit harder.
- **If they'll lose the turn,** a clock takes the place of the attack, and the attack waits underneath it.
- **If they're out of place,** an arrow says which way they'll move instead: up to the front, or back to the end of the line. The attack waits underneath it.

![Every enemy's plans](pictures/enemies.png)

## The board [Direction]

- **The card and its room are the same picture.** Put it down, and the room fills with it.
- **Flags are its level,** out of three.
- **The eye along the bottom** is the threat for [holding on to it](../threat.md#holding-cards-direction).
- **A skull with a number is danger.** It means the same on a monster, a fight, and a prize that pays for it.
- **A fist is you, and a mask is them,** for terrain that treats you differently.
- **What a floor asks for is a small picture of the floor.** One tile can go anywhere on it. Three tiles are the whole floor.

![What goes on the board](pictures/board-cards.png)

## Open questions

- **Which symbols do people get wrong?** The likeliest are Torment, Vulnerability, and "if someone's pushed onto it".
- **Are the hourglass and the clock too alike?** One delays an attack, and the other says something lands later.
- **Is a lone tile enough to say "anywhere"?** Three different kinds can also go in any order, but it looks like an order.
- **What do the challenges on terrain look like?** "Don't go too far" works, and is in [the Keeper's fight](screens.md#the-keeper-direction). "Win with a card you've held for 2 turns" is harder.
- **How do we show two kinds of monster helping each other?** They aren't in the mockups yet.
