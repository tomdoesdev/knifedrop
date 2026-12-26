# The look

*How the real game looks, and how it tells you things. Part of the [design index](../DESIGN.md).*

**The mockups are pictures of what the [real game](plan.md#building-the-real-game) could be.** [Building the look](look/building.md#whats-missing) says what it doesn't have yet.

- **[Every screen](look/screens.md)** has a picture of each one, and why it's laid out that way.
- **[Symbols](look/symbols.md)** has how to read them, and what they all mean.
- **[Building the look](look/building.md)** has how cards get their faces from Lua, how people move, and what's still missing.
- **To play it,** run `mise run game`.
- **To see the mockups full size,** open `docs/look/mockups/index.html` in a browser.

![A fight](look/pictures/fight.png)

## What it's for [Direction]

**You should be able to play a whole fight without reading a sentence.** The rules are deep enough. Finding out what's happening shouldn't be the hard part.

1. **Show it, don't say it.** A picture first, then a symbol and a number. Words are the last choice.
2. **Put it where it happens.** What an enemy will do is over their head. What you'd lose is on your health bar. There's no panel to look things up in.
3. **The same thing always looks the same.** A symbol means one thing on a card, over a head, on the board, and in a talent.
4. **Say it once.** If two things on the screen would tell you the same number, only the most useful one stays. What makes a number up can wait until you point at it.
5. **Words are always one touch away.** Hold on anything, and it tells you in plain English. Nobody has to memorise a symbol.
6. **What matters now is the biggest.** What's coming later is there, but quieter.

This is how the game keeps its promise that [you can always see what's coming](../DESIGN.md#the-spirit-of-the-game).

## The big idea: knives that drop [Direction]

**An enemy's attack hangs over their head, and drops one line each turn.** How high it is says how long you've got. When it reaches the red line, it lands as you end your turn.

- **It shows more than the next turn.** Most games like this only show you what's about to happen. Ours has attacks that take [several turns](combat.md#timers-direction), so you need to see all of them at once, and in order.
- **Left to right is where they are, and up and down is when.** You can read the whole fight as one picture.
- **What lands now is big, red, and solid.** What's further off is smaller and dark.
- **Each line adds up over your own head.** So you can see that this turn is easy, and the one after isn't. This turn's number is [only what would get through to you](rules.md#clocks), and it's 0 if nothing would.
- **Breaking one snaps it.** The bar under it fills as you hurt them, and the number is how much is left to do.
- **Delaying one pulls it back up a line.** You see what you bought, and that the number went up.

It also gives the game's name something to do.

**The choice:** which of these can I stop, and which can I let fall?

## How it's drawn [Direction]

**Like a print cut out of paper.** Flat shapes, rough edges, a few strong colours, and one warm lamp.

| | |
|---|---|
| **The dungeon** | Deep violet, and always darker than the people in it |
| **The light** | One warm lamp, always on your side. Everything else is cold |
| **The people** | Big shapes you could tell apart as shadows. A brute is tall and carries a hammer, and a mage is a cloak and a staff |
| **The cards** | Pale paper with black edges. They're the brightest things on the screen, because they're what you touch |
| **The edges** | Slightly uneven, as if they were cut by hand |

**Why this style:**

- **It's readable when it's small.** Flat shapes still work on a laptop or a handheld.
- **One person could draw it.** There's no shading or fine detail to keep consistent.
- **It moves cheaply.** Paper people can lean, hop, and fall over without being drawn again for each frame.

## Colours [Direction]

**A colour is a kind of thing, everywhere in the game.**

| Colour | What it means | On dark | On a card |
|---|---|---|---|
| Red | Damage, and what hurts | `#ff5a45` | `#cf2f22` |
| Purple | Bonuses and increased values | `#c5a0ff` | `#6322bf` on `#e3d4ff` |
| Blue | Protection | `#58aefc` | `#1c62b3` |
| Green | Health | `#6fd673` | `#26803a` |
| Amber | Breath, and what you can press | `#ffb02e` | `#b86200` |
| Violet | Threat, and cards that get in your way | `#d96bf5` | `#8a27ad` |
| Pale blue-green | Time | `#86e0e6` | `#12707f` |
| Bone | Anything else | `#f4e8cf` | `#2a2140` |

**Colour is never the only clue.** Every symbol has its own shape, each type of card has its own outline, and good and bad coins still differ by symbol. We looked at the fight in grey, and you can still read it.

## Letters [Direction]

**Two kinds.** Heavy and blocky for numbers and names of places, like a wooden printing block. Narrow and plain for card names and anything you hold to read.

**The game uses DejaVu for now,** because it can be shipped with a game. The mockups use fonts that come with a Mac, which can't. So the letters are the biggest difference between the two. *Suggestion: Alfa Slab One and Barlow Condensed, which look closer. Check both licences first, then swap the files in `assets/look/fonts/`.*

## How much to say [Direction]

**Cards explain themselves in words.** Small symbols mark common quantities such as damage, block, healing, exertion and card draws. Put the symbol after the number and omit the repeated unit. A star on a card marks a bonus draw. Explain it on hover. Keep the action, its target and any condition in words. Text-only views spell out each unit.

- **In hand** the values include current bonuses. Purple numbers and symbols on a lavender backing mark an increase, a bonus draw or an extra effect in range. Ordinary draws use dark ink. Exertion numbers and pips stay amber, including discounts and recovery. Aiming updates the blows against that enemy and shows the actual HP loss.
- **Critical effects** appear below six dots matching the floor positions. Purple dots trigger the extra effect. A ring marks the current target. The lower text lights up in range and dims outside it.
- **On the board** each card summarizes the encounter or effect. Point at it for the full rules, including conditions and rewards.
- **Abilities and talents** use names and short descriptions. Tooltips explain the costs and any effects the player needs to know about.
- **The symbol guide** remains available for enemy plans, status coins and other compact indicators.

## How it moves [Idea]

**People are paper puppets on a skeleton,** which [Building the look](look/building.md#people-are-puppets-direction) explains. All of these are in the game, and none of them have been tried on anyone yet:

- **Ending your turn:** the red line flashes, everything on it lands from left to right, then every other knife drops a line with a clack.
- **Breaking an attack:** the knife snaps, the pieces fall, and the enemy sags. It should be the best feeling in the game.
- **Going too far:** the last pip bursts, the card hits twice, and three pips slam shut.
- **Threat going up:** the eye at the top opens a little more, and looks at you.
- **Setting off across the board:** the view moves in to the first room, and you walk. It's the same picture, only closer.

## Open questions

- **Do people understand it?** Show someone who's never played `fight.png`, and ask what's about to happen to them. *Suggestion: do this next, now that they can play it too.*
- **Is the knife for damage too close to a knife you can throw?** The item uses the same symbol. *Suggestion: give the item a shape of its own.*
- **What happens on a small screen?** Coins and the numbers under an attack are the first things to get too small.
- **What if a line is full?** Six enemies with attacks on the same line fit. Six with extras under each might not.
- **How does it work with a controller?** Holding to read needs a button of its own.
