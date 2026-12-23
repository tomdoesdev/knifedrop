# Combat

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how fights play out: ranks, turns, enemies, exertion, Strain, and Exhaustion.*

## Fighting in a line [Direction]

Meeting a monster in [the row](dungeon.md) starts a fight, and **you're locked in until it's over**. You see it from the side, with you on the left. Enemies stand in a line of **ranks**, and what matters is who can **reach** whom.

- **Most enemies have to be near the front to hit you.** An archer can attack from anywhere.
- **You can attack anyone, but every enemy in the way makes it more tiring.** The full cost is shown before you commit.
- **Killing or moving an enemy opens a gap,** which can give you a clear shot at whoever's behind it.
- **An enemy that's too far back has to spend its action moving.** Knock a swordsman back, and you cancel its next attack.
- **Some weapons are made for reach,** such as spears and bows, so they never pay extra.

Pushing and pulling enemies along the line is where positioning comes in:

| Card type **[Example]** | What it does |
|---|---|
| Lasso | Drags an enemy to the front, where nothing is in the way |
| Shove | Knocks an enemy back. If someone's already there, they swap |

[The prototype](combat-prototype.md#ranks) has the exact rules.

### How a fight starts [Direction]

**What you planned in the row decides who you fight, and what everyone starts with.** It only ever does that by giving out [auras](auras.md#how-the-row-changes-a-fight-direction).

## Combat rounds [Decided]

**1. Start of your turn:** any block left from last turn disappears. You get [some breath](#exertion-direction) back and draw a new hand. Some negative cards lower the number you draw.

**2. Act,** in any order:

- **Play cards.** Play as many as you like, but your turn ends automatically if the exertion bar fills up.
- **Take one quick action:** use a belt item, or your active ability.

**3. End of your turn:** cards you didn't play go to your discard pile, except negative cards that say they stay in your hand.

**4. Every enemy acts:** they attack, move, or do something else. Then they show what they'll do next.

**A fight doesn't add threat by itself,** but some of what you use in one does. See [Threat from fights](threat.md#threat-from-fights-decided).

## Quick action [Decided]

Once per turn, without adding exertion, you can do **one** of these:

- **Use a belt item**, such as drinking a potion, or putting oil on your sword. See [Your belt](items.md#your-belt-direction).
- **Use your adventurer's active ability [Direction].** See [Adventurers](adventurers.md).

**The choice:** you only get one, so which matters most this turn?

## Enemy intent [Decided]

**You can see what each enemy will do on its next turn,** so your decisions are based on something real. This is a big part of combat, because it tells you what's worth using now.

**[Idea]** An icon above each enemy shows its plan:

| Intent | What you see | How you might answer |
|---|---|---|
| Attack | How much damage is coming | Block, or kill it first |
| Heavy attack | A warning one turn early | Get ready to block it, or push them out of range |
| Move | Where it's heading | Shove or drag it to ruin the plan |
| Help another enemy | Who it's about to heal or protect | Switch targets |

**Some enemies hide their intent.** This should be rare and stand out, as a feature of that enemy. For example, a cloaked assassin might only show a question mark.

**[Idea]** Some cards or items could reveal a hidden intent, or cancel one. Dragging an archer to the front could interrupt its shot.

## Fleeing [Idea]

You can't simply walk away. Fleeing could be a card, or cost something, such as leaving some of your loot behind.

## Exertion [Direction]

One bar shows how hard you're pushing yourself. **There's no set number of cards you can play in a turn.** Every card adds exertion instead, so you can keep going until the bar is full.

- **Bigger actions tire you more.** Reaching past enemies costs exertion too.
- **You get your breath back by doing less.** You recover a little each turn, plus 1 for each card you leave unplayed. Negative cards don't count.
- **Your recovery is a stat.** It's the part you get back whatever you do. It depends on your adventurer, and **[Idea]** gear and auras could change it.
- **Costs should vary,** so there's usually something that fits what you have left.
- **A nearly full bar is its own warning,** because it limits what you can do next turn.
- **You always see what you're borrowing.** The bar shows how full it would be next turn if you stopped now.
- **It resets after each fight.** [Strain](#strain-direction) is the part that stays with you.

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
5. After catching your breath, the bar drops partway, **and anything you went over by is added back on**.

The bar doesn't empty completely, because overexerting again and again would then be a better way to play than pacing yourself. It should be good for one huge turn, not as a routine.

**Why you'd do it:** the last card counts double, and one huge turn can end a fight before the enemies act again. Overexerting doesn't add threat, because it already has a price.

**The choice:** you can throw everything into one massive turn, but you'd better kill something with it. If you don't, enemies act twice before you can play another card, and your block only covers the first time.

### Strain [Direction]

Overexerting puts a **Strain** in your deck. It's a [negative card](gear-and-deck.md#negative-cards-direction), and the price of what you just did.

- **It goes on top of your draw pile,** so it's in the next hand you draw. In your discard pile, most fights would be over before you saw it.
- **It takes up space** until you clear it.
- **You can clear it during the fight.** End your turn with it in your hand and at least 2 of your cards unplayed. That clears one Strain, however long you hold back.
- **Any you still have when you win stay in your deck,** and they're there in the next fight, until you [rest](dungeon.md#resting-direction). Each rest clears one.
- **Finish a fight with 5, and they become [Exhaustion](#exhaustion-direction).** So you never have more than 4 to rest off.

**The choice:** spend a turn holding back now, rest later and add threat, or fight on with it in the way?

- **There's no luck in it.** You always know what a push will cost you, and you have a chance to do something about it.
- **Winning with an overexerting card always leaves you with one,** because there's no turn left to clear it. That's the price of ending the fight early.
- **You can't clear it while you hold a Worn Out,** because you can't catch your breath. The more exhausted you are, the harder it is to avoid getting more tired.

**Considered and left out**

- **A hidden roll after the fight** for whether overexerting cost you anything. You couldn't act on it, and four pushes in a row could cost nothing.
- **Enemies hitting harder** after you overexert. With Strain as well, it was too much.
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

**[Idea] Traits.** Each stack could also give you a flaw you can see, such as blurred vision that hides the plans of anyone at the back, or shaking hands that make every card cost a little more. The card comes first, to see if it's enough by itself.

### Why it matters outside the fight

Exertion ties every fight to how deep you can go:

1. Overexert yourself, and you can finish the fight sooner, and take less damage.
2. But it leaves you with Strain, which gets in the way of every fight until you clear it.
3. Clearing it means holding back in a fight, or [resting](dungeon.md#resting-direction), which costs you a card or some threat.
4. Leave it too long, and it becomes Exhaustion, which you can't clear at all.

**You're borrowing from later in the run, and Strain is the debt.** A good player borrows when there's a chance to rest coming up, and paces themselves when there isn't.

**The risk:** a player who's already struggling has to push harder, and then can't afford to rest. Swapping Strain for Exhaustion helps stop that downward spiral.

### Items that help you recover [Direction]

Some items lower your exertion, or hold it down for a while. This makes them well worth bringing. There are examples in [Items](items.md#items-that-help-you-recover-example).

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
| Use a belt item | None. It takes your quick action |

- **The bar holds 10.** Marta recovers 1 each turn and Pip recovers 2, plus 1 for each card left unplayed. With five cards, playing two and holding three is about steady.
- **Holding back is a turn's work too.** Playing only a Brace gives you a little block, and about 4 of the bar back.
- **Costs should be spread from 1 to 4,** so there's usually something that fits what's left of the bar. Holding any card gives back the same, so a cheap card has to be worth playing.
- **After catching your breath,** the bar drops to 5, plus anything you went over by.

**Example:** you're at 9 and play Cleave for 4, reaching 13. After catching your breath, the bar is at 8 instead of 5.

## Open questions [Open]

1. **Does overexerting happen too often?** It's meant for one huge turn, not as a routine. *Watch how often real players do it.*
2. **Will people drag out a fight to clear their Strain?** *Enemies keep hitting you while you wait, which should put them off. Watch for it with real players.*
3. **How much Strain should turn into Exhaustion?** *The prototype uses 5. A lower number makes Exhaustion a normal part of a run, and a higher one makes it a punishment for carelessness.*
4. **How much threat should a rest add?** *The prototype uses 3. Too low and Exhaustion would hardly ever happen, and too high and resting would bring the Keeper too often.*
5. **Can enemies affect your exertion?** For example, by making your next card more tiring.
6. **What are the other combat numbers?** How much health do you have, and how much do hits and blocks do?
7. **How many ranks are there, and how many enemies can hit you at once?** *The prototype has six, and only the front two can hit you up close. So a big group is a long fight more than a deadly one.*
8. **Can you flee, and what does it cost?** Is it a card, something that adds a lot of exertion, or a chance of failing?
9. **Should cards say which ranks they reach,** like Darkest Dungeon, or should reaching further only cost more, as it does now? *Suggestion: keep the cost. It uses exertion, which is already the heart of combat.*

## More ideas [Idea]

- **Attack speed on a timeline:** heavy attacks take longer, so fast enemies act more often. This could be added later.
