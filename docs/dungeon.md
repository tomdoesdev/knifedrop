# The dungeon

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers everything around [the board](board.md): levels, the map, your hand, finding items, growing, and resting. [Threat and the Keepers](threat.md) covers the pressure you're under while you do it, and [Exact rules](rules.md#the-board) has the numbers.*

**The dungeon is a deck, and you choose the order you face it in.** Draw a hand of trouble, lay it out on the board, and walk it. Anything you leave behind comes back stronger.

## How a level works [Direction]

**A dungeon has a few long levels, each with [its own map](#the-map-direction).** Two is a starting point.

**You draw from one deck: things that take up a place.** That's monsters, terrain, prizes, and events. Equipment is offered separately.

**Each level takes several rounds.** In a round:

1. The dungeon puts [its own monsters](board.md#the-dungeons-own-monsters-direction) on the board.
2. You draw a hand.
3. You place as many of your cards as you like.
4. You walk the board, [from one fight to the next](#seeing-it-from-the-side-direction).
5. You get what's lying there: [loot](board.md#monsters-direction) and [prizes](board.md#prizes-direction).
6. Cards you didn't place stay in your hand. Each adds [threat](threat.md#holding-cards-direction), and some [grow](#growing-direction).

**The choice:** do I play this now, or hold on to it and let it grow?

### Equipment rewards [Decided]

Each piece of loot offers a card for your combat deck. You can inspect it and pass. A full board hand never costs you a reward. Prepare [equipment](items.md) while placing cards, before you set off.

### Seeing it from the side [Direction]

**You plan with cards, then watch what you made.** Planning looks like a card game, and walking looks like *Darkest Dungeon*.

1. **Plan.** You set out your cards. They stay cards, so you can read them and see what changes what.
2. **Set off.** You go straight to the first fight, seen from the side. You can't change the order now.
3. **Fight.** When you win, you walk off to the next one by yourself. Everything you pass on the way still happens, and rises up over your head as you go: a rest heals you, and a challenge is judged.
4. **Remember.** If a fight brought back a memory you can spend, you stop once, just before the next fight. You see who's waiting, and choose whether to spend it or fight on.

**You never stop in a room with nothing to do in it.** The only other thing you stop for is something to open, such as a [Sealed Coffin](board.md#curios-direction).

**Why:** you used to walk through every room, one at a time. Most had nothing to choose, so it was only waiting between fights. And with a memory saved up, every one of them asked if you wanted to spend it.

**Swapping views shows that your choices are made.** While you see cards, you can change your mind. Once you see rooms, you live with it.

### How long a run takes [Direction]

**A level should be about as long as an act in *Slay the Spire*:** 15 to 20 minutes, fights included. With two levels, a run takes 30 to 40 minutes.

**Fewer, bigger fights.** A level has room for about five or six proper fights.

**We're still well over that.** Crossing a level takes four boards, with about three fights on each. Runs we've recorded had 24 and 28 fights, and it was 44 when paths could be longer. [The plan](plan.md#1-make-a-run-the-right-length) has more ways to bring it down.

### The map [Direction]

**Each level has its own map of places, with paths between them,** like an act in *Slay the Spire*. You choose which way to go, and see the whole level from the start. The stairs are the last place on it, and on the last level that's where the Keeper is.

**Boards are how you travel.** Every path is one board. When you've walked it, you arrive, do whatever that place is for, and choose your next path.

**[Example]**

| Place | When you arrive | On the way |
|---|---|---|
| Camp | [Rest](#resting-direction), or [prepare your equipment](#preparing-equipment-decided), for some threat | A treasure room that helps you recover |
| Vault | Lots of treasure, but opening it raises threat | A treasure room that teaches you something |
| Crypt | The same treasure for free | A boss's room. Someone's guarding it, at the end of the board |
| Stairs | Go down a level | A treasure room that heals you for the next level |

**[Rooms](board.md#rooms-direction) explains what's different about each.**

**The choice:** which places do I need most before the stairs, and which paths go through them?

- **Cards you're holding come with you,** from one path to the next.
- **Every way across is the same length,** so you always know how many boards are left before the stairs. If the deck runs out first, the dungeon shuffles in more of its own cards.

**What could go wrong**

- **You could walk past everything,** and leave your monsters in your hand. Threat has to be what stops you.
- **One way could always be best.** Each path needs something the others don't have. *[Rooms](board.md#rooms-direction) give each one its own rewards or trouble.* **[Idea]** Where you're heading could also change which cards turn up.

**Considered and left out**

- **Paths of one to three boards.** They made a run far too long, and a board matters more when there are fewer of them.
- **Pressing on from a camp,** to make your next path shorter. There's nothing left to shorten.

## Growing [Direction]

**Cards you hold back can level up, good or bad.** Each one says when, so you always know what waiting will do.

**[Example]**

| Levels up | Cards | Why |
|---|---|---|
| Every round | Skeletons, and terrain | They remember how they used to fight, and the silence gets deeper |
| Each time you go down a level | A Quiet Corner | The deeper you carry it, the more it's worth |
| When you give it to [Another Prisoner](rules.md#events) | Anything | They bring it back worse, or better |
| Never on its own | Prizes and an Ogre | Their value depends on the fights nearby |

**There's no limit on how long you can hold something.** [Threat](threat.md#holding-cards-direction) is the price.

## Resting [Direction]

**These are the only ways to clear [Strain](combat.md#strain-direction),** because you can't in a fight:

- **Stop at a camp** on [the map](#the-map-direction). Each rest clears one Strain, and adds [threat](threat.md). The first time you rest at each camp, you also get a [Well Rested](#well-rested-direction) card.
- **Use something on the board.** A Quiet Corner clears some when you reach it, but it takes a place, and you have to draw it.

**The choice:** recover now and bring the Keeper closer, or go on hurt?

### Well Rested [Direction]

**It's a good card that goes in your deck, and works once.** It's free to play, and you choose whether it finds you some cards or heals you a little.

**Why:** a camp is worth stopping at even when you have no Strain. You only get one at each camp, or you'd stay and collect them.

### Preparing equipment [Decided]

**Instead of resting, you can prepare your equipment, and get another [equipment slot](items.md#slots-decided) for the rest of the run.** You only get to do one of them at each camp. If you've rested, you can keep resting, but it's too late to prepare.

**The choice:** shake off your Strain now, or be stronger in every fight from here on?

**[Example]** Preparing adds as much threat as one rest.

## Open questions [Open]

1. **How does a deeper level feel different?** There are more monsters, and they hit harder. *Suggestion: give each level terrain and events of its own.*
2. **How many levels should a run have?** *Suggestion: two, until [a run is the right length](#how-long-a-run-takes-direction).*
3. **Do we need the map, or only [two ways on](core.md#1-the-board-what-do-i-face-and-when)?** *Suggestion: keep the map while it's cheap, and see whether you plan a route or only pick the next stop.*
4. **Should preparing your equipment add threat?** *Suggestion: yes, as much as a rest. If it were free, resting would be the only choice with a price.*
5. **Do we need the Quiet Corner as well as camps?** *Suggestion: yes. It's the only [event](board.md#events-direction) that rests you.*
