# Combat

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how fights play out: rows, turns, enemies, exertion, Strain, and Exhaustion.*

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

- **Play cards.** Play as many as you like, but your turn ends automatically if the exertion bar fills up.
- **Take one quick action:** use a belt item, an item card, or your active ability, Rummage, or drop something.

**3. End of your turn:** cards you didn't play go to your discard pile, except negative cards that say they stay in your hand.

**4. Every enemy acts:** they attack, change rows, or do something else. Then they show what they'll do next.

**Fights that drag on get loud [Direction].** A normal fight adds a little attention. After a few rounds, every extra round adds more, so you can't block forever. See [Attention](attention.md).

## Quick action [Decided]

Once per turn, without adding exertion, you can do **one** of these:

- **Use a belt item**, such as drinking a potion.
- **Use an item card [Direction]** from your hand, on its own or on your gear. See [Items](items.md).
- **Use your adventurer's active ability [Direction].** See [Adventurers](adventurers.md).
- **[Rummage](items.md#rummage-decided)** in your pack for something to have in your hand next turn.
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
- **You surprise them:** you get a free turn first. The prototype does this when you [catch someone asleep](dungeon.md#whos-out-there-direction).
- **They surprise you:** they act first. Hints on the map give you a chance to see it coming.

## Fleeing [Idea]

You can't simply walk away. Fleeing could be a card, or cost something, such as leaving some of your loot behind. You always lose anything you dropped.

## Exertion [Direction]

One bar shows how hard you're pushing yourself. **There's no set number of cards you can play in a turn.** Every card adds exertion instead, so you can keep going until the bar is full.

- **Bigger actions tire you more.** Reaching past enemies costs exertion too.
- **You get your breath back by doing less.** You recover a little each turn, plus 1 for each card you leave unplayed. Items and negative cards don't count.
- **Your recovery is a stat.** It's the part you get back whatever you do. It depends on your adventurer, and **[Idea]** gear, auras, and shrines could change it.
- **Costs should vary,** so there's usually something that fits what you have left.
- **A nearly full bar is its own warning,** because it limits what you can do next turn.
- **You always see what you're borrowing.** The bar shows how full it would be next turn if you stopped now.
- **It resets after each fight.** [Strain](#strain-direction) is the part that stays with you.
- **Carrying too much blocks part of the bar.** Blocked pips always count as full, and the bar can never drop below them. See Weight in [Items](items.md).

**The choice:** every card is worth something now, or a little breath next turn. Do you press on, or hold back and get ready for a big turn?

**Considered and left out**

- **A fixed amount back each turn.** Recovering happened to you, instead of being something you chose.
- **A bonus only if you play nothing tiring.** It was all or nothing, so one cheap block card wasted it. It would also have needed cards that cost nothing, and free block has no price.

### Overexertion [Direction]

Filling the bar makes you overexert yourself:

1. The card that fills it **happens twice**, then **your turn ends automatically**. You can't do anything else, including taking your quick action or dealing with a negative card.
2. A [Strain](#strain-direction) goes on top of your draw pile.
3. The enemies act.
4. **If that card killed an enemy, you keep your breath,** and your next turn is a normal one. Otherwise, you spend it **catching your breath**. You draw no cards, and can only take your quick action. Your old block is gone.
5. After catching your breath, the bar drops partway, but never below your blocked pips, **and anything you went over by is added back on**.

The bar doesn't empty completely, because overexerting again and again would then be a better way to play than pacing yourself. It should be good for one huge turn, not as a routine.

**Why you'd do it:** the last card counts double, and one huge turn can end a fight before the enemies act again, and before it gets loud. Overexerting isn't loud by itself, because it already has a price.

**The choice:** you can throw everything into one massive turn, but you'd better kill something with it. If you don't, enemies act twice before you can play another card, and your block only covers the first time.

### Strain [Direction]

Overexerting puts a **Strain** in your deck. It's a [negative card](gear-and-deck.md#negative-cards-direction), and the price of what you just did.

- **It goes on top of your draw pile,** so it's in the next hand you draw. In your discard pile, most fights would be over before you saw it.
- **It takes up space** until you clear it.
- **You can clear it during the fight.** End your turn with it in your hand and at least 2 of your cards unplayed. That clears one Strain, however long you hold back.
- **Any you still have when you win stay in your deck,** and they're there in the next fight, until you [rest](dungeon.md#resting-direction). Each rest clears one.
- **Finish a fight with 5, and they become [Exhaustion](#exhaustion-direction).** So you never have more than 4 to rest off.

**The choice:** spend a turn holding back now, rest later and be noticed, or fight on with it in the way?

- **There's no luck in it.** You always know what a push will cost you, and you have a chance to do something about it.
- **Winning with an overexerting card always leaves you with one,** because there's no turn left to clear it. That's the price of ending the fight early.
- **You can't clear it while you hold a Worn Out,** because you can't catch your breath. The more exhausted you are, the harder it is to avoid getting more tired.

**Considered and left out**

- **A hidden roll after the fight** for whether overexerting cost you anything. You couldn't act on it, and four pushes in a row could cost nothing.
- **Enemies hitting harder** after you overexert. With Strain as well, it was too much: a bot's wins over ten fights fell from 81% to 61%.
- **No Strain if the card kills something.** Being tired almost stopped mattering, because that's when people push.
- **Fatigue,** a separate count that Strain turned into after a fight, and that filled part of your bar at the start of the next one. It was one more thing to keep track of, and the card does the job by itself.

### Exhaustion [Direction]

Exhaustion is what happens when you let [Strain](#strain-direction) build up. **Finish a fight with 5 Strain, and all of it goes, and you gain a stack of Exhaustion instead.** Nothing removes Exhaustion until the run ends.

Each stack does two things:

- **It lowers your maximum health,** by a fifth of what you started with. The lost part of the health bar is greyed out.
- **It puts a Worn Out card in your deck,** in every fight. While you hold one, leaving cards unplayed doesn't get any breath back. You still recover the little you always do. You can [clear it](gear-and-deck.md#negative-cards-direction) for that fight by giving up two other cards.

**The fifth stack kills you,** because there's no health left.

- **Starting again from no Strain is what stops a downward spiral.** You're weaker for good, but you aren't tired as well.
- **The card is what stops that being a free rest.** Losing only maximum health wouldn't matter until you were nearly dead, so you could ignore Strain and let it roll over.
- **It tempts you to push harder at the worst time.** If holding back gets you nothing this turn, you may as well play everything.
- **You can feel it.** The edges of the screen close in and your character looks worse with each stack. You're warned when winning the fight now would give you another, and when that would kill you.

| You finish a fight with | Strain | Afterwards |
|---|---|---|
| 100 of 100 health | 4 | 100 of 100 health, and 4 Strain still in your deck |
| 100 of 100 health | 5 | 80 of 80 health, no Strain, 1 Exhaustion |
| 60 of 100 health | 6 | 60 of 80 health, no Strain, 1 Exhaustion |

**[Idea] Traits.** Each stack could also give you a flaw you can see, such as blurred vision that hides the back row's plans, or shaking hands that find fewer items when you rummage. The card comes first, to see if it's enough by itself.

### Why it matters outside the fight

Exertion ties every fight to how deep you can go:

1. Overexert yourself, and you can finish the fight sooner, taking less damage and making less noise.
2. But it leaves you with Strain, which gets in the way of every fight until you clear it.
3. Clearing it means holding back in a fight, or resting, which gets you noticed unless you're at a shrine.
4. Leave it too long, and it becomes Exhaustion, which you can't clear at all.

**You're borrowing from later in the run, and Strain is the debt.** A good player borrows when a shrine or boss is close, and paces themselves when it isn't.

**The risk:** a player who's already struggling has to push harder, and then can't afford to rest. Swapping Strain for Exhaustion helps stop that downward spiral, and so do shrines and the director.

### Items that help you recover [Direction]

Some items lower your exertion, or hold it down for a while. This gives you a strong reason to rummage, and to plan your belt. There are examples in [Items](items.md).

**Any card that lowers exertion goes to the graveyard when you play it, unless it costs health.** Exertion is the main limit on your turn, and your deck is small, so a free, reusable one could let you play cards forever. Paying health is a limit of its own.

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

1. **Does overexerting happen too often?** It's meant for one huge turn, not as a routine. *In the prototype, a bot that never does it wins no runs, and one that does it at every chance wins 1%. Playing normally wins 45%, but overexerts about twice a fight. Watch how often real players do it.*
2. **Will people drag out a fight to clear their Strain?** *A bot hardly did, because enemies keep hitting you while you wait. Watch for it with real players.*
3. **How much Strain should turn into Exhaustion?** *The prototype uses 5. A lower number makes Exhaustion a normal part of a run, and a higher one makes it a punishment for carelessness.*
4. **How much attention should a rest cost?** *The prototype uses 3. At 1, Exhaustion hardly ever happens. At 5, resting off every Strain brings the Keeper in more than half of runs. That's from an older test, with ten easier fights.*
5. **Can enemies affect your exertion?** For example, by making your next card more tiring.
6. **What are the other combat numbers?** How much health do you have, and how much do hits and blocks do?
7. **How wide is the enemy grid, and how many enemies are in a normal fight?** *Suggestion: three squares across, with two to five enemies.*
8. **Can you flee, and what does it cost?** Is it a card, something that adds a lot of exertion, or a chance of failing?
9. **Which enemies join a fight?** Only the one you meet, or every enemy nearby? *The prototype has everyone in the pack you touch, plus anyone your attention has drawn. Suggestion: add anyone else nearby who's noticed you.*

## More ideas [Idea]

- **Attack speed on a timeline:** heavy attacks take longer, so fast enemies act more often. This could be added later.
