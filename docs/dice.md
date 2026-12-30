# Dice [Decided]

You pay for cards with dice, and you build your dice during a run as well as your deck. Your deck is what you can do. Your dice are how you pay for it, so each one changes what you want from the other. Every number here is an [Example].

[How a turn uses them](combat.md#dice) · [Costs, kinds and enchantments in Lua](../assets/content/README.md#dice) · [Make one in Studio](content.md#studio)

**Why not exertion?** It felt like a hindrance, because it mostly told you when to stop. Dice give you something to spend, and a different puzzle each turn.

## What’s left

1. **Give each deck its own costs.** [The Shaman’s starting deck](shaman.md#pips-deck-example) has them. The Pugilist’s comes next, and then the cards you find later. Those take any die for now.
2. **Redesign [5 Shaman cards](shaman.md#cards-to-redesign-open)** for spirit dice.
3. **Check the cards that make others cheaper.** They do nothing for a card that takes any die.
4. **Teach the auto-player, the budgets and the deck scores about dice.** They still count exertion, so don’t use them to balance.
5. **Remove exertion,** and with it overexerting and Strain. Many scenarios still use it.
6. **Remove the [prototype](../prototypes/dice/content/dice.lua)** (`mise run dice`), once its cards have nothing left to teach us.

## The rules behind them

**A die has a kind and can hold enchantments [Direction].** A kind has 6 numbers, a look, and enchantments that never leave it. Cards never ask what kind a die is. They only ask about its enchantments, so a plain die with Spirit is as good as a Spirit Die.

These are [Idea], so change any you don’t like.

| Question | Answer | Why |
|---|---|---|
| When does a full charge card happen? | When you play it. A full card costs no dice, and loses its charge when the fight ends. | You choose the moment. |
| Can you fill one socket now and the other next turn? | No. | Only charge cards remember dice. |
| What does a cheaper card mean? | “Number or higher”, the start of a range and a charge total go down by 1. Odd and even stay the same. | There’s no “1 less” than odd. |
| How many enchantments can one die hold? | 3, counting those on its sides. The ones its kind comes with don’t count. | You can build a favourite, and still remember what it does. |
| Do ones from cards, abilities, items and enemies count? | No. They go on top, and end by themselves. | A full die can still get a blessing or a curse. |
| Can one die have the same one twice? | Yes, and both work. | That’s a build you can aim for. |
| What if 2 change the same side’s number? | The last one you added wins. | You can always see what you’ll get. |
| What are extra dice, from “roll 1 more”? | Plain, and only for that turn. | A die that rolls more dice can’t go on for ever. |
| Which dice go if you roll fewer? | The ones with the fewest enchantments. | Losing your best die to bad luck feels unfair. |
| Can you match or raise a die to a number it doesn’t have? | No. | It’s a real object, and that number isn’t on it. |
| Which die pays if you don’t choose? | The lowest that fits, then the one with fewer enchantments. | It doesn’t waste a special die. |

## What a cost is worth

This is how often your roll can fill a card’s sockets, if you use nothing else first.

| Sockets | 3 dice | 4 dice | 5 dice |
|---|---|---|---|
| Odd, even, or 4 to 6 | 88% | 94% | 97% |
| 5 or more | 70% | 80% | 87% |
| 6 | 42% | 52% | 60% |
| Odd and even | 75% | 88% | 94% |
| Odd and odd, or even and even | 50% | 69% | 81% |
| 5 or more, twice | 26% | 41% | 54% |
| 6, twice | 7% | 13% | 20% |

One use of an ability, with 4 dice, changes that to:

| Sockets | No ability | Pugilist | Shaman | Berserker |
|---|---|---|---|---|
| 6 | 52% | 52% | 80% | 99% |
| Odd and odd, or even and even | 69% | 94% | 94% | 93% |
| 5 or more, twice | 41% | 80% | 75% | 80% |
| 6, twice | 13% | 52% | 32% | 49% |

- The average total of 4 dice is 14. Use that to set a charge.
- A double uses 2 of your 4 dice, so it should do at least as much as 2 ordinary cards. The harder the pair, the more it should do.
- An instant that needs 6 is out of reach about half the time. Keep those rare and exciting.
- About 1 turn in 16, no die shows more than 3. Mix hard sockets, easy ones and charge in each deck, so that every roll is good for something.
- The Pugilist’s ability does nothing for a card with 1 socket. Give that class plenty of doubles.
- An enchantment on one side comes up 1 roll in 6. It has to be stronger than one on the whole die.

## What to watch for

- After a bad roll, do players still have something they want to do?
- Do they save up several full charge cards, and play them all at once? If that’s always best, full cards need a limit.
- Do they save their ability’s charges, or spend them all on turn 1?
- Do they put every enchantment on the same die?
- Is it too much to read? Lower the limit of 3 if turns get slow.

## Still open [Open]

- Where else do you find permanent enchantments, besides [events](dungeon.md#events)? How many in a run?
- Can you replace one, or is it there for the whole run?
- Do enchantments use your [imbue slots](classes.md#imbue-slots), or only the limit on each die?
