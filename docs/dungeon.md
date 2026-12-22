# The dungeon

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers exploring: floors, bosses, moving around, obstacles, resting, and shrines.*

## Floors and bosses [Direction]

- **A dungeon is a series of floors,** each with tougher enemies and better loot than the last.
- **A boss guards the way down every few floors.** Every third floor is a starting point.
- **Each boss is a checkpoint.** Beating one hides you from the dungeon again and opens an exit.
- **Exits stay open for the rest of the run,** including the entrance. You can always go back to one, if nothing is in your way.
- **Every run is a new dungeon.** Once you escape or die, that layout is gone.
- **Boss fights don't add attention by themselves.** They test your deck, not how you got there. Instead, a boss gets stronger every round, so you can't block forever.
- **Floors need variety,** with different enemies, events, and places. New layouts alone will still feel repetitive.

**The choice at every boss:** leave now with everything you have, or risk it all for the next one?

### Shortcuts [Direction]

Once you've beaten a boss, later runs can start just past it. For each floor you skip, you pick a piece of gear, so you still get to build a deck.

This keeps early floors from getting stale, and helps you get back to a fallen adventurer deep in the dungeon.

**The choice:** start deeper with less, or take the long way and arrive with more?

## Movement [Direction]

The dungeon is a **2D map made of tiles**, seen from above, like **Caves of Qud**. You walk one tile at a time, in eight directions. Moving is quiet, and doesn't use cards.

- **You only see what's in line with you and lit.** You carry a small light. Doors, walls, and corners hide what's behind them, and a burning brazier shows you a room from far away.
- **You remember what you've seen,** but not who's there now.
- **The world moves when you do.** Everyone else gets a turn for each of yours.
- **Floors have loops,** so there's more than one way round anything that's chasing you.

**The choice:** which way to go, when you can only see part of it?

**Considered and left out:** a first-person view and an open world. They would add atmosphere, but take a lot of work, and the cards and combat don't need them. Moving from room to room on a small map was simpler, but there was nothing to sneak past, run from, or find.

### Who's out there [Direction]

Enemies stand on the map in packs. **Touch one, and you fight everyone it's with,** using cards.

- **Some are asleep.** Reach them before they wake, and you get a [free turn](combat.md#how-a-fight-starts-idea).
- **Some wander.** Once they've noticed you, they come after you, and lose you if you stay out of sight for long enough.
- **Attention makes everyone notice you from further away,** even in their sleep. That's a price you can see.
- **You always know what they're up to.** Anyone in sight shows if they're asleep, wandering, or hunting you, and how close you can get.

**The choice:** creep up on them, go round, or lead them somewhere better?

## Obstacles [Direction]

Locked doors, chasms, and similar events call for the right item. **They look for what it lets you do, not the item itself,** using [auras](auras.md#outside-fights).

**[Idea]** Give each obstacle a clean answer and a costly one, so a missing item is never a dead end. Pick a lock quietly, or bash the door down and be heard. At a chasm, use the rope, or jump and risk a fall.

*The [prototype](combat-prototype.md#the-test-dungeon) has locked doors you can open or bash down, and fake walls.*

## Resting [Direction]

There's one kind of rest. You can do it almost anywhere between fights, as long as nothing is about to attack you.

- **It raises your attention,** unless you're at a shrine. A fire is easy to spot.
- **Each ration you eat does one thing:** heal you, or clear one stack of Fatigue. You can eat several.
- **You can rearrange your belt and swap your gear.**

**The choice:** recover now and be noticed, or push on hurt and hope there's a shrine nearby?

Resting is what makes your belt choices matter. If you could repack at any time for free, you'd simply set up the perfect belt before every fight.

## Rations [Direction]

- You eat rations when you rest. They're the main way to heal and the only way to clear Fatigue, unless you find something special.
- Rations have weight, so they compete directly with treasure.

## Shrines [Direction]

Shrines are safe places found throughout the dungeon.

- **Each one lowers your attention, once.**
- **Resting at a shrine is quiet.** You still need rations.
- **[Idea]** Some could offer a choice, such as hiding you, healing you, or a blessing for the rest of the run.

## The director [Direction]

A hidden system that watches how you're doing and adjusts the dungeon to keep it interesting, inspired by the AI Director in Left 4 Dead. It should keep you on edge, but always leave you a way to carry on, even when it feels like you might not make it.

It works alongside attention. Attention is the pressure you can see and cause yourself. The director works behind the scenes, deciding what you come across.

**It never changes your attention.** That should only ever come from what you do.

**[Idea]** What it could watch, and what it could change:

| It notices | It might |
|---|---|
| You're badly hurt or worn out | Place a healing item, or an easier route, somewhere ahead |
| You're low on rations | Make food a little more likely to turn up |
| You're doing well and carrying plenty | Send tougher enemies, or tempt you deeper with better treasure |

**Keep it unpredictable.** Help should be likely, never guaranteed. Otherwise, players will wear themselves out on purpose to get free help.

**It has to be repeatable.** Its choices depend only on the state of the game and the dungeon's seed, so replays and automated tests still work. See [Tech](tech.md).

## Open questions [Open]

1. **How many floors are there?** Is there a last floor, or does the dungeon keep going? *Suggestion: keep going, with the Keeper as the real goal instead of a bottom floor.*
2. **How much does a ration heal, and how many can you eat in one rest?**
3. **How much should the director help you?** Does it only change what's ahead, or can it affect a fight already under way? Should players be told it exists?
