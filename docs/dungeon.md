# The dungeon

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers everything around [the board](board.md): levels, the map, your hand, finding items, growing, and resting. [Threat and the Keepers](threat.md) covers the pressure you're under while you do it, and [Exact rules](rules.md#the-board) has the numbers.*

**The dungeon is a deck, and you choose the order you face it in.** Draw a hand of trouble, lay it out on the board, and walk it. Anything you leave behind comes back stronger.

## How a level works [Direction]

**A dungeon has a few long levels, each with [its own map](#the-map-direction).** Two is a starting point.

**You draw from one deck: things that take up a place.** That's monsters, terrain, prizes, and events. Items you use on other cards [aren't in it](#items-are-found-not-drawn-direction).

**Each level takes several rounds.** In a round:

1. The dungeon puts [its own monsters](board.md#the-dungeons-own-monsters-direction) on the board.
2. You draw a hand.
3. You place as many of your cards as you like.
4. You walk the board, one card at a time.
5. You get what's lying there: [loot](board.md#monsters-direction) and [prizes](board.md#prizes-direction).
6. Cards you didn't place stay in your hand. Each adds [threat](threat.md#holding-cards-direction), and some [grow](#growing-direction).

**The choice:** do I play this now, or hold on to it and let it grow?

### Items are found, not drawn [Direction]

**You only get an item by finding it,** in a chest, a vault, or what a monster leaves behind. Then you carry it until you use it.

**Why:** when items came from a deck, you were always dealt something to use, so finding one wasn't exciting. Now everything you draw is something to face, and an item is a reward for facing it.

**You can only hold a couple,** as well as what's on your belt. Anything you find and have no room for gets left behind. Your hand should mostly be things to face.

**The choice:** what do I use up now, to make room for what's ahead?

[Items](items.md) covers what you do with them.

### Seeing it from the side [Direction]

**You plan with cards, then watch what you made.** Planning looks like a card game, and walking looks like *Darkest Dungeon*.

1. **Plan.** You set out your cards. They stay cards, so you can read them and see what changes what.
2. **Set off.** Each floor turns into a corridor of rooms, seen from the side. You can't change the order now.
3. **Watch.** You walk through without pressing anything, and things happen to you on the way.
4. **Fight.** When you meet monsters, the walk stops and you play the fight in the same view. Then you walk on.

**Swapping views shows that your choices are made.** While you see cards, you can change your mind. Once you see rooms, you live with it. The one exception is [your belt](items.md#your-belt-direction), which you can use while you walk.

### How long a run takes [Direction]

**A level should be about as long as an act in *Slay the Spire*:** 15 to 20 minutes, fights included. With two levels, a run takes 30 to 40 minutes.

**Fewer, bigger fights.** A level has room for about five or six proper fights.

**We're still well over that.** Crossing a level takes four boards, with about three fights on each. The run we recorded had 28 fights, and it was 44 when paths could be longer. [The plan](plan.md#1-make-a-run-the-right-length) has more ways to bring it down.

### The map [Direction]

**Each level has its own map of places, with paths between them,** like an act in *Slay the Spire*. You choose which way to go, and see the whole level from the start. The stairs are the last place on it, and on the last level that's where the Keeper is.

**Boards are how you travel.** Every path is one board. When you've walked it, you arrive, do whatever that place is for, and choose your next path.

**[Example]**

| Place | When you arrive | On the way |
|---|---|---|
| Camp | [Rest](#resting-direction), for some threat | |
| Vault | Lots of treasure, but opening it raises threat | |
| Crypt | The same treasure for free | Someone's guarding it, at the end of the board |
| Stairs | Go down a level | |

**The choice:** which places do I need most before the stairs, and which paths go through them?

- **Cards you're holding come with you,** from one path to the next.
- **Every way across is the same length,** so you always know how many boards are left before the stairs. If the deck runs out first, the dungeon shuffles in more of its own cards.

**What could go wrong**

- **You could walk past everything,** and leave your monsters in your hand. Threat has to be what stops you.
- **One way could always be best.** Each path needs something the others don't have. *Only the crypt changes the boards on the way to it now, and they're all the same length, so only where they lead sets them apart.* **[Idea]** Where you're heading could change what the dungeon puts on the board, or which cards turn up.

**Considered and left out**

- **Paths of one to three boards.** They made a run far too long, and a board matters more when there are fewer of them.
- **Pressing on from a camp,** to make your next path shorter. There's nothing left to shorten.

## Growing [Direction]

**Cards you hold back can level up, good or bad.** Each one says when, so you always know what waiting will do.

**[Example]**

| Levels up | Cards | Why |
|---|---|---|
| Every round | Skeletons, and terrain | They remember how they used to fight, and the silence gets deeper |
| Each time you go down a level | A Potion, or a Camping Kit | The deeper you carry it, the more it's worth |
| Never | Rope, prizes, and an Ogre | It's just a rope |

**There's no limit on how long you can hold something.** [Threat](threat.md#holding-cards-direction) is the price.

## Resting [Direction]

**These are the only ways to clear [Strain](combat.md#strain-direction),** because you can't in a fight:

- **Stop at a camp** on [the map](#the-map-direction). Each rest clears one Strain, and adds [threat](threat.md). You can eat while you rest.
- **Use something on the board.** A Camping Kit clears some when you reach it, but it takes a place, and you have to draw it. A Waterskin clears one, and is used up.

**The choice:** recover now and bring the Keeper closer, or go on hurt?

### Rations [Open]

**Eating while you rest puts Well Rested cards in your deck.** Each is free to play and works once. You choose whether it finds you two cards, or heals you a little.

**They don't have a home any more.** You start with a few, never find another, and can only eat at a camp. They're left over from when you packed for a trip. *Suggestion: resting gives you a Well Rested card by itself, and rations go.* See [the plan](plan.md#what-doesnt-have-a-job-any-more).

## Open questions [Open]

1. **How does a deeper level feel different?** There are more monsters, and they hit harder. *Suggestion: give each level terrain and events of its own.*
2. **How many levels should a run have?** *Suggestion: two, until [a run is the right length](#how-long-a-run-takes-direction).*
3. **Do we need the map, or only [two ways on](core.md#1-the-board-what-do-i-face-and-when)?** *Suggestion: keep the map while it's cheap, and see whether you plan a route or only pick the next stop.*
4. **Do we need camping kits as well as camps?** *Suggestion: yes. A kit is the only thing on the board that rests you, so it's the first [event](board.md#events-idea).*
5. **Does Praying still make sense?** It used to bring shrines and keep traps away, and now it's only a chance of a [keepsake](talents.md#memories-and-keepsakes-direction). *Suggestion: replace it when there are more events.*
