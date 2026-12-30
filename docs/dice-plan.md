# Dice instead of exertion [Decided]

**Dice won, so they're how you fight now.** Marta, Pip and every card use them. [Combat](combat.md#dice) has the rules. This is why we chose them, and what's left. All numbers are [Example].

| To try | Run |
|---|---|
| The game, as Marta or Pip | `mise run game` |
| The prototype's deck, which has a mix of costs | `mise run dice-game` |
| One prototype [fight](../prototypes/dice/fight.jsonl) | `mise run dice-fight` |
| The prototype in the terminal. Type `help` for the commands | `mise run dice` |

Drag a die onto a card, or click the die and then the card. If you play a card without choosing dice, it uses the lowest ones that work. Press **R** to borrow a die, **A** for your ability, and **Tab** to pick up a die with the keyboard.

## What's left

1. **Give each deck its own costs.** Every card takes any die for now. Start with the Pugilist, and then the Shaman. Then the cards anyone can find.
2. **Check the cards that make others cheaper.** They do nothing while every card takes any die.
3. **Teach the auto-player and the budgets about dice.** They still count exertion, so don't use them to balance.
4. **Remove exertion,** and with it overexerting and Strain. About 130 scenarios mention it.
5. **Remove the prototype,** once its cards have nothing left to teach us.
6. **Try [enchanted dice](#enchanted-dice-idea).**

The prototype's cards and abilities are in [prototypes/dice](../prototypes/dice/content/dice.lua), and don't ship with the game.

## Why

[Exertion](combat.md#exertion) feels like a hindrance. It mostly tells you when to stop. Dice should give you something to spend, and a different puzzle each turn.

## How a turn would work

1. **Roll.** Your turn starts with 4 dice. You see every number before you choose anything.
2. **Spend.** Put a die on a card to pay for it. Each die works once.
3. **End your turn.** Dice you didn't use are lost.

| Kind of card | How you pay | With 1, 5, 3 and 2 |
|---|---|---|
| **Instant** | Fill each of its [sockets](#sockets) with one die. You can't add dice together. | A card that needs 6 can't be played. One that needs 3 or more takes the 3 or the 5. |
| **Charge** | Any dice, added up. Anything over the total is wasted. | A card that needs 6 takes the 5 and the 2, and wastes 1. Then you can play it. |
| **Free** | Nothing. | Always playable. |

**A charge card keeps its charge.** It stays on that copy through the discard pile, the draw pile and your hand. You can only play it [once it's full](../scenarios/dice-charge-waits-until-you-play-it.jsonl), and that empties it. So a card that needs 12 can take a few turns to fill, and then waits until you want it.

### Sockets

A socket is a place on an instant card for one die. It says which numbers it takes. SpellRogue has a similar system, and is worth playing for reference.

| Socket | Takes | With 1, 5, 3 and 2 |
|---|---|---|
| **Number or higher** | That number, or anything above it | 3 or more takes the 3 or the 5. |
| **Range** | Any number from the first to the last, including both | 4 to 6 takes the 5. |
| **Odd** | 1, 3 or 5 | Takes the 1, the 3 or the 5. |
| **Even** | 2, 4 or 6 | Takes the 2. |

**A card can have 2 sockets.** They can be the same or different, such as odd and odd, even and even, or odd and even. Any 2 types can go together.

- With 1, 5, 3 and 2, you can fill odd and even with the 1 and the 2. You can't fill even and even.
- A double uses 2 of your 4 dice, so it should do at least as much as 2 ordinary cards. The harder the pair is to roll, the more it should do.
- A range can also stop at a low number. A card that takes 1 to 3 gives you a use for bad dice.

**Overexerting borrows a die.** Once in your turn, you can take a die from your next turn and roll it now. Next turn you roll 1 fewer, and you can't borrow. The turn after that, you're back to normal.

| Turn | Dice | Can you borrow? |
|---|---|---|
| 1, and you borrow | 4 + 1 | Yes |
| 2 | 3 | No |
| 3 | 4 | Yes |

## Each class bends the dice its own way

Your class gives you an ability that changes your dice. You choose when to use it, and you always see the result before you commit. It has replaced the ones Marta and Pip had.

- **Use it as often as you like in a turn,** until you run out of charges. It isn't an action, so it doesn't take the place of anything.
- **You get a few charges for each fight** [Example: 4]. They don't come back until the next one.
- **It only works on dice you haven't spent.**

| Class | Ability [Example] | Why it fits | What it's good for |
|---|---|---|---|
| Pugilist | **Double Up.** Make one die match another. | You follow one hit with the same again. | Doubles, and repeating your best number |
| Shaman | **Other Side.** Flip a die over, so 1 becomes 6, and 2 becomes 5. | You work with a world on the other side of this one. | Bad rolls. It also always swaps odd and even. |
| Berserker | **Blood for It.** Raise a die by as much as you like, and lose 1 health for each number. | You hit harder as things get worse. | Making sure of the card you need, for a price |
| Trapper | **Lie in Wait.** Keep a die, with its number, for next turn. | You wait for the right moment. | Setting up a big turn |

**Each one does something different: copy, flip, raise or keep.** So each class wants different cards. With 1, 5, 3 and 2:

- The Pugilist turns the 3 into a 5, and fills 5 or more, twice.
- The Shaman flips the 1 into a 6.
- The Berserker loses 1 health to turn the 5 into a 6.
- The Trapper keeps the 5, and rolls 4 more dice next turn.

None of them roll again. A second roll is more luck, and these should feel like skill.

### Enchanted dice [Idea]

You could also change the dice themselves, as you do cards. An enchantment stays on one die for the rest of the run.

| Enchantment [Example] | What it does |
|---|---|
| **Weighted** | Its 1 is another 6. |
| **Even** or **Odd** | It only has even numbers, or only odd ones. |
| **Jagged** | Spend it on an attack, and the attack does 2 more damage. |
| **Guarded** | Spend it on anything, and gain 2 block. |
| **Hollow** | It always rolls 1 or 6. |

- **Some change what you roll, and some change what spending it does.** The second kind gives you a reason to use that die on a certain card.
- **You see which die is which,** so each one needs its own look.
- **Once your dice differ, you choose which one to borrow.** You won't have it next turn.

[Open] Where do you get an enchantment: from a camp, a merchant, an elite, or in place of a card after a fight? [Fragments](classes.md#memory-fragments-decided) already make 1 card special. Do enchanted dice add a new choice, or the same one twice?

## Choices I've made, for you to check

| Question | This plan's answer | Why |
|---|---|---|
| When does a full charge card happen? | When you play it. Filling it doesn't play it, and a full card costs no dice. | You choose the moment, and can save it for a turn when you need it. Playtesting asked for this. |
| Does charge last after the fight? | No. | Overexertion ends with the fight too. Otherwise you'd charge everything on the last weak enemy. |
| Can you fill one socket now and the other next turn? | No. You fill both at once. | Only charge cards remember dice. That's what makes them different. |
| Can a double include charge? | Not at first. | Two charges on one card are the same as one bigger charge. Try charge with a socket later. |
| What does a cheaper card mean? | "Number or higher" and the start of a range go down by 1, and so does a charge total. Odd and even stay the same. | There's no "1 less" than odd. |
| What does a borrowed die show? | You roll it like any other. | It's a gamble, and you can't be sure it saves you. |
| Can you still use a die you've kept? | Not this turn. | Otherwise keeping a die would cost you nothing. |
| Does it matter which die goes in which socket? | No. | You only choose the dice. |
| Who does the dice ability belong to? | Your class, not your adventurer. | You asked for a theme for each class. An adventurer still has their passive, their equipment slots and how many dice they roll. |
| Do you get another class's ability with its fragments? | No. | Your own class should always feel different. |
| What happens to Strain, locked exertion, and cards happening twice? | Dice fights don't have them. | Losing a die is the whole cost, so you can judge it at a glance. |
| Do cards you don't play still help? | No. | There's no bar to recover. Charging is the new way to prepare for later. |

Two things change in the [spirit of the game](../DESIGN.md#the-spirit-of-the-game):

- "You can always do more this turn" becomes "once, until you recover".
- Playing less no longer gives you more next turn. Watch whether quiet turns feel empty.

## What the odds say

With 4 dice, the average total is 14.

This is how often your roll can fill a card's sockets, if you use nothing else first.

| Sockets | 3 dice | 4 dice | 5 dice |
|---|---|---|---|
| Odd, even, or 4 to 6 | 88% | 94% | 97% |
| 5 or more | 70% | 80% | 87% |
| 6 | 42% | 52% | 60% |
| Odd and even | 75% | 88% | 94% |
| Odd and odd, or even and even | 50% | 69% | 81% |
| 5 or more, twice | 26% | 41% | 54% |
| 6, twice | 7% | 13% | 20% |

- Odd and even together is much easier than a matching pair. So a matching pair should do more.
- Borrowing helps doubles most. A fifth die takes a matching pair from 69% to 81%.
- Odd and even give low dice a job, because a 1 is as good as a 5.
- An instant that needs 6 is out of reach about half the time. Keep those rare and exciting.
- About 1 turn in 16, no die shows more than 3. Charge cards, odd, even and low ranges make that turn useful, so each hand needs some. Try the game without a reroll or a minimum first.
### What one use of an ability does

This is with 4 dice. The Berserker can pay up to 3 health here. The Trapper isn't listed, because keeping a die helps next turn.

| Sockets | No ability | Pugilist | Shaman | Berserker |
|---|---|---|---|---|
| 6 | 52% | 52% | 80% | 99% |
| Odd and odd, or even and even | 69% | 94% | 94% | 93% |
| 5 or more, twice | 41% | 80% | 75% | 80% |
| 6, twice | 13% | 52% | 32% | 49% |

- The Pugilist's ability does nothing for a card with 1 socket. Give that class plenty of doubles.
- The Berserker can nearly always get what they need, so the health has to hurt. Start at 1 for each number, and see if players stop to think.
- With 4 charges, hard cards are easy early in a fight, and get harder as you run out.

### What cards should cost

Most cards used to cost 1 or 2 exertion. Almost any die pays for that, so don't copy the old numbers across. Mix hard sockets, easy ones and charge in each deck, so that every roll is good for something.

## What to watch for

- Do players look at the dice first, or the cards? Either is fine. Ignoring one isn't.
- After a bad roll, do they still have something they want to do?
- Do they charge a card on purpose, or only with leftovers?
- Do they save up several full cards, and then play them all in one turn? If that's always best, full cards need a limit.
- Do they borrow to finish a fight, to survive, or never?
- Does choosing dice for each card slow the turn down?
- Can they tell what a socket takes at a glance? Do odd and even feel different from a range?
- Do they give up a good single card to fill a double?
- Do they save their ability's charges, or spend them all on turn 1? Do they forget they have it?
- Does the ability change which cards they pick after a fight?
