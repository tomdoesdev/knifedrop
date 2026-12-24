# The core game [Direction]

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This is the smaller game we want to build properly. It keeps the spirit of what the prototype taught us, and leaves out most of its parts.*

**The dungeon deals you trouble, you choose the order you face it, and whatever you put off comes back worse.**

**You wake at the bottom of it with nothing, not knowing who you were.** Fight your way up, remember, and get past the Keeper to escape.

## The one rule

**You can always put something off, and it always costs more later.** Everything in the game is a version of this:

| You put off | So later |
|---|---|
| A monster, by keeping it in your hand | It's stronger, and the Keeper is closer |
| An attack, by delaying it | It hits harder |
| Getting tired, by pushing on | A bad card is in your deck |

You always see the price before you pay it. If an idea has nothing to do with this rule, it probably belongs in another game.

## The four parts

### 1. The row: when do I face it?

**You're dealt monsters, hazards, and treasure, and lay them out in a row. Then you walk it from left to right.**

- **Neighbours change each other.** This is the only rule for how cards combine. It covers monsters teaming up, a trap under a fight, a fire that burns the loot, and a shrine that helps whoever's beside it.
- **What you beat leaves its loot where it stood,** so its neighbours matter after the fight too.
- **What you hold back grows,** and adds threat.
- **At the end of a row, you choose one of two ways on.** Each one says what it brings.
- **[Idea] You build your own fights,** out of who, where, and why. [The row](row.md) has the details, including one more rule: without a gap between two fights, you [arrive tired](row.md#arriving-tired-idea). It could also have [more than one floor](row.md#more-than-one-floor-idea), so cards have neighbours above and below.

**The choice:** what goes next to what, and what can wait?

### 2. The fight: what do I deal with now?

**Every enemy has an attack counting down, and you see when each one lands.** You can block it, break it, delay it, or kill them first.

- **Exertion is your main limit.** Cards tire you, and leaving them unplayed gets your breath back.
- **You keep what you don't play,** so you can save a card for a hit you see coming. But you can only hold so many.
- **Push too far and you get one huge turn,** and a bad card. It stays in your deck after the fight, until you hold back long enough to clear it.
- **Where enemies stand matters.** You can move them, and most can only hit you from the front.
- **The row decides who you fight, and what they start with.** Nothing else about it reaches the fight.

**The choice:** which attack can't wait, and what is stopping it worth?

### 3. Your character: what do I answer with?

**You start with nothing, and everything you become happens during the run.** [Your character](character.md) and [Talents](talents.md) have the rules.

- **Talents are the plan you control.** Exploring brings back who you were, and you choose what to remember. You start by choosing what kind of fighter you were, and that decides what you're offered next. You can open other trees with keepsakes you find. They give you most of your cards. There's no luck in it.
- **Gear is the luck.** It drops as loot, and makes your build stronger or tempts you towards another.
- **Shrines bless gear, and the murky pond makes you forget talents,** so you can choose again. Both are cards in the row.
- **The dungeon deals the problems, and you carry the answers.** You have room for a couple of items in your hand, and a few on your belt. Each works in the row or in a fight, and is gone once it's used. You never draw them, so you're never holding an answer with no problem.

**The choice:** stick to the plan, or follow what I've found?

### 4. The Keeper: when does it all come due?

**Threat is everything you've put off, in one number.** It goes up when you hold cards back, or when you're greedy, and it never goes down.

- **When it's full, the Keeper comes,** and brings whatever you're still holding.
- **If it never fills, he's waiting at the way out.** You choose how ready you'll be, not whether you'll meet him.
- **Beat him and you escape,** which wins the run.

**The choice:** is this treasure worth meeting him sooner?

## Keeping it small

**Everything new has to be a card in the row, a talent, a piece of gear, an item, or an enemy.** If an idea needs a sixth kind of thing, leave it out.

- **A place to rest is a card in the row.** So is a trap, a shrine, a chest, and the murky pond.
- **Most cards should use the rules that make this game different:** timers, where enemies stand, exertion, and neighbours. Plain damage and plain block are there to hold those together, and shouldn't be most of a deck.
- **Nothing is only a tax.** If all a card does is take some health, it isn't finished.

## What it leaves out

| In the prototype | Here |
|---|---|
| The delve deck, stacking items, and the belt | A few items you carry |
| Strain, Exhaustion, Worn Out, and Well Rested | One kind of bad card |
| Traps and boons waiting behind a place | Cards in the row, which change their neighbours |
| Sacrifices, collars, and lowering threat | Nothing. Threat only goes up |
| The map | Two ways on at the end of a row |
| Packing, and starting with a full belt | Nothing. You wake up with empty hands |

**For later, once a single run is fun:** anything that carries over between runs, fighting the last person who didn't get out, relics, and affixes.

## What to test first

Each of these could sink it, so they come before any content:

1. **Is the row interesting with only neighbours?** Items used to do some of that work. You should often move a card and be glad you did. [The row](row.md#what-to-test-first) has ideas for this one.
2. **Does each talent change how you play?** Try it with [two small trees](talents.md#the-first-two-trees-example) and no gear. Mixing them should feel different from either one alone. [The prototype](combat-prototype.md#remembering) is ready for this one.
3. **Does gear ever change your plan?** This comes after talents, because there has to be a plan to change.
4. **Does putting things off tempt you?** It has to be right some of the time, or it's only a punishment.

## Open questions [Open]

1. **How many places are in a row, and does the dungeon fill any of them?** *Suggestion: fewer than seven, with one already filled. With only neighbours to think about, a short row should be easier to read.*
2. **Can you leave a place empty?** *Suggestion: yes. It keeps neighbours apart, and costs you a card you have to hold.*
3. **What stops you holding everything back until your build is ready?** *Suggestion: threat should, and you only get stronger by fighting. If it doesn't, cards need to grow faster.*
4. **How often do you find gear, or remember something?** *Suggestion: often enough to change how you fight several times in a run. In the prototype's first version, your deck hardly changed.*
5. **What happens if you never clear your bad cards?** *Suggestion: nothing extra. A deck full of them should be punishment enough.*
6. **What is greed, now that you're here to escape?** *Suggestion: wanting better gear. Opening a chest or using a shrine could add threat, where a treasure hunter would have been after gold.*
7. **Is one of the two ways on always better?** *Suggestion: make them different kinds of trouble, not more and less of it.*
8. **Is there still more than one Keeper, and do you choose him?** We'd [decided](threat.md#the-keeper-decided) there were several, and that you pick which one to go after. *Suggestion: keep several, but you find out whose dungeon you're in when you wake up.*
