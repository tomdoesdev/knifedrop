# Combat

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how fights play out: rows, turns, enemies, exertion, and Fatigue.*

## Row-based fights [Decided]

Meeting an enemy starts a fight, and **you're locked in: there's no movement during combat**. The enemies stand in front of you, arranged in rows, as in Wizardry. You fight them with your cards. Moving around tiles mid-fight, as in Legend of Grimrock, was considered, but it made combat too complicated.

**Enemies stand on a grid of squares,** with three rows: front, middle, and back. Three squares across is a starting point. Most fights won't fill it.

**Any weapon can attack any enemy, but every enemy in the way makes it more tiring [Direction].** Each occupied square directly between you and your target adds 1 exertion to the attack. Empty squares add nothing.

```text
           left   middle  right
back       [A]     [B]     [C]
middle     [x]     [ ]     [ ]
front      [x]     [x]     [ ]
                   YOU
```

| Target | In the way | Extra cost |
|---|---|---|
| A | Two enemies | +2 |
| B | One enemy | +1 |
| C | Nobody | None |

- **With three rows, the most you can pay is 2 extra.**
- **Killing or moving an enemy opens a gap,** giving you a clear shot at whoever is behind it.
- **An attack that hits a whole row** uses the cost of the square you aim at.
- **Spears and bows are made for reach,** so they never pay extra.
- The full cost is shown when you pick a target, before you commit to the attack.

Pushing and pulling enemies between rows is where positioning comes in:

| Card type | What it does |
|---|---|
| Lasso | Drags an enemy to the front row, where nothing is in the way |
| Shove | Knocks an enemy back one row |

**[Idea]** If the square it's moving into is occupied, the two enemies swap places.

**Every enemy attack lists the rows it can be used from [Direction].** A swordsman can only attack from the front row, while an archer can attack from any row.

- An enemy in the wrong row has to **spend its action moving** before it can attack. Shoving a swordsman back cancels its next attack.

## Combat rounds [Decided]

**1. Start of your turn:** any block left from last turn disappears. You get [some breath](#exertion-direction) back and draw a new hand. Some negative cards lower the number you draw.

**2. Act,** in any order:

- **Play cards and take items from the satchel.** Do as much as you like, but your turn ends automatically if the exertion bar fills up.
- **Take one quick action:** use a belt item, an item card, or your active ability, Rummage, or drop something.

**3. End of your turn:** cards you didn't play go to your discard pile, except negative cards that say they stay in your hand.

**4. Every enemy acts:** they attack, change rows, or do something else. Then they show what they'll do next.

**Fights that drag on get loud [Direction].** A normal fight adds a little attention. After a few rounds, every extra round adds more, so you can't block forever. See [Attention](attention.md).

## Quick action [Decided]

Once per turn, without adding exertion, you can do **one** of these:

- **Use a belt item**, such as drinking a potion.
- **Use an item card [Direction]** from your hand, on its own or on your gear. See [Items](items.md).
- **Use your adventurer's active ability [Direction].** See [Adventurers](adventurers.md).
- **Rummage** to refresh the satchel.
- **Drop something [Direction]** you're carrying, including treasure. Its weight stops counting straight away. You get it back if you win, but lose it if you flee.

**The choice:** use what's in front of you, or rummage for something better next turn?

## Enemy intent [Decided]

**You can see what each enemy will do on its next turn,** so your decisions are based on something real. This is a big part of combat, because it tells you which item is worth the noise.

**[Idea]** An icon above each enemy shows its plan:

| Intent | What you see | How you might answer |
|---|---|---|
| Attack | How much damage is coming | Block, or kill it first |
| Heavy attack | A warning one turn early | Rummage now for something to deal with it |
| Change rows | Which row it's heading for | Shove or drag it to ruin the plan |
| Help another enemy | Who it's about to heal or protect | Switch targets |

**Some enemies hide their intent.** This should be rare and stand out, as a feature of that enemy. For example, a cloaked assassin might only show a question mark.

**[Idea]** Some cards or items could reveal a hidden intent, or cancel one. Dragging a back-row archer to the front could interrupt its shot.

## How a fight starts [Idea]

Where you are when the fight starts could shape it, so exploring carefully pays off:

- **Doorway or corridor:** fewer enemies can stand side by side, but they're lined up behind each other.
- **You surprise them:** you get a free turn first.
- **They surprise you:** they act first. Hints on the map give you a chance to see it coming.

## Fleeing [Idea]

You can't simply walk away. Fleeing could be a card, or cost something, such as leaving some of your loot behind. You always lose anything you dropped.

## Exertion [Direction]

One bar shows how hard you're pushing yourself. **There's no set number of cards you can play in a turn.** Every card adds exertion instead, so you can keep going until the bar is full.

- **Bigger actions tire you more.** Reaching past enemies costs exertion too.
- **You get your breath back by doing less.** You recover a little each turn, plus 1 for each card you leave unplayed. Items and negative cards don't count.
- **Your recovery is a stat.** It's the part you get back whatever you do. It depends on your adventurer, and **[Idea]** gear, auras, and shrines could change it.
- **Costs should vary,** so there's usually something that fits what you have left.
- **A nearly full bar is its own warning,** because it limits what you can do next turn. Enemies only hit harder once you overexert yourself.
- **You always see what you're borrowing.** The bar shows how full it would be next turn if you stopped now.
- **It resets after each fight.** Fatigue is the part that stays with you.
- **Carrying too much blocks part of the bar.** Blocked pips always count as full, and the bar can never drop below them. See Weight in [Items](items.md).

**The choice:** every card is worth something now, or a little breath next turn. Do you press on, or hold back and get ready for a big turn?

**Considered and left out**

- **A fixed amount back each turn.** Recovering happened to you, instead of being something you chose.
- **A bonus only if you play nothing tiring.** It was all or nothing, so one cheap block card wasted it. It would also have needed cards that cost nothing, and free block has no price.

### Overexertion [Direction]

Filling the bar makes you overexert yourself:

1. The card that fills it still has its full effect, then **your turn ends automatically**. You can't do anything else, including taking your quick action or dealing with a negative card.
2. You gain a stack of **Overexertion**. Each stack makes enemy hits stronger for the rest of the fight, and the extra damage is shown in their intent.
3. The enemies act.
4. You spend your next turn **catching your breath**. You draw no cards, and can only take your quick action. Your old block is gone.
5. The bar drops partway, but never below your blocked pips, **and anything you went over by is added back on**. The stack stays.

The bar doesn't empty completely, because overexerting again and again would then be a better way to play than pacing yourself. It should be good for one huge turn, not as a routine.

**Why you'd do it:** one huge turn can end a fight before the enemies act again, and before it gets loud. Overexerting isn't loud by itself, because it already has a price.

**The choice:** you can throw everything into one massive turn, but you'd better finish the fight with it. If anything is left standing, enemies act twice before you can play another card, and your block only covers the first time.

**[Idea] Show it on the screen.** The edges of the screen darken or turn red as you gain stacks, closing in a little more each time. You can feel how worn out you are without reading a number.

### From Overexertion to Fatigue [Direction]

When a fight ends, the game rolls once for each stack of Overexertion you have. Each roll has a chance of giving you a stack of Fatigue, up to two per fight as a starting point. The Overexertion stacks are then cleared.

**The odds stay hidden.** By the end of the fight, there's nothing you can do about your stacks, so knowing the exact chance wouldn't help you decide anything. The real choice comes earlier, when you decide to overexert yourself. A vague hint, such as "you're badly winded", keeps some mystery while still warning you.

The rolls use the dungeon's seed, like all other randomness.

### Fatigue [Direction]

Fatigue stays with you after the fight until you recover from it. Each stack does two things:

- **It lowers your maximum health.**
- **You start every fight already tired,** with part of your exertion bar full. With a little Fatigue, your opening turn is smaller. With a lot, you may have to spend it getting your breath back, as if they'd surprised you.

**The choice:** rest now and be noticed, or go into the next fight tired?

**Why both:** losing maximum health only matters once you're nearly dead, so on its own there was no reason to rest.

- Each stack takes away 10% of your normal maximum health. It always uses the original number, so with 100 health, each stack takes away 10.
- You can't heal past the lowered maximum.
- Clearing a stack gives you back the room to heal, not the health itself.
- The lost part of the health bar is greyed out, so you can see it at a glance.

| You finish a fight with | Fatigue gained | Afterwards |
|---|---|---|
| 100 of 100 health | 2 stacks | 80 of 80 |
| 60 of 100 health | 2 stacks | 60 of 80 |

**At 10 stacks, you die.** Because a fight can give you two stacks, a clear warning that you could die of exhaustion appears from 8 stacks. Overexerting yourself after that is your own gamble.

Fatigue has no other effects. Damage is what a fight costs you now, and Fatigue is what it costs you in the next one.

### Why it matters outside the fight

Exertion ties every fight to how deep you can go:

1. Overexert yourself, and you can finish the fight sooner, taking less damage and making less noise.
2. But you risk coming out of it with Fatigue.
3. Clearing Fatigue means resting, which uses rations and gets you noticed, unless you're at a shrine.

**You're borrowing from later in the run, and Fatigue is the debt.** A good player borrows when a shrine or boss is close, and paces themselves when it isn't.

**The risk:** a player who's already struggling has to push harder, and then can't afford to rest. Shrines and the director are there to stop that downward spiral.

### Items that help you recover [Direction]

Some items lower your exertion, or hold it down for a while. This gives you a strong reason to use the satchel, rummage, and plan your belt. There are examples in [Items](items.md).

**Any card that lowers exertion goes to the graveyard when you play it.** Exertion is the main limit on your turn, and your deck is small, so a reusable one could let you play cards forever.

**[Idea]** Some adventurers could also have their own way to recover.

## Starting numbers

**[Example]** These are placeholders for the first prototype. Change them freely, as long as the idea behind them survives.

| What you do | Exertion (placeholder) |
|---|---|
| Very light card | 1 |
| Light card, such as Block | 2 |
| Heavy card | 3 |
| Big card, such as Cleave | 4 |
| Attack past other enemies, unless the weapon is made for reach | 1 extra for each one in the way |
| Use an item card | None. It takes your quick action |

- **The bar holds 10.** Marta recovers 1 each turn and Pip recovers 2, plus 1 for each card left unplayed. With five cards, playing two and holding three is about steady.
- **Holding back is a turn's work too.** Playing only a Brace gives you a little block, and about 4 of the bar back.
- **Costs should be spread from 1 to 4,** so there's usually something that fits what's left of the bar. Holding any card gives back the same, so a cheap card has to be worth playing.
- **After catching your breath,** the bar drops to 5, or to your blocked pips if there are more than 5, plus anything you went over by.

**Example:** you're at 9 and play Cleave for 4, reaching 13. After catching your breath, the bar is at 8 instead of 5.

## Open questions [Open]

1. **Is ending a fight sooner enough of a reward for pushing yourself?** *Not by itself: in the prototype, a bot that never did it won just as often. **[Idea]** The card that fills the bar happens twice, and if it kills an enemy, you don't have to catch your breath. With both, overexerting pays at the right moment, but not as a habit. Gear that gets stronger as the bar fills could come on top.*
2. **How likely is each stack of Overexertion to become Fatigue?** *Suggestion: start at one in two.*
3. **Can enemies affect your exertion?** For example, by making your next card more tiring.
4. **What are the other combat numbers?** How much health do you have, how much do hits and blocks do, and how much extra damage does each stack of Overexertion add?
5. **How wide is the enemy grid, and how many enemies are in a normal fight?** *Suggestion: three squares across, with two to five enemies.*
6. **Can you flee, and what does it cost?** Is it a card, something that adds a lot of exertion, or a chance of failing?
7. **Which enemies join a fight?** Only the one you meet, or every enemy nearby? *The prototype has everyone in the pack you touch, plus anyone your attention has drawn. Suggestion: add anyone else nearby who's noticed you.*

## More ideas [Idea]

- **Attack speed on a timeline:** heavy attacks take longer, so fast enemies act more often. This could be added later.
