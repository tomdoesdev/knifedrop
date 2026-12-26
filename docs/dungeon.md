# The dungeon

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers everything around [the board](board.md): levels, the map, your hand, finding items, growing, and resting. [Threat and the Keepers](threat.md) covers the pressure you're under while you do it, and [Exact rules](rules.md#the-board) has the numbers.*

## How a level works [Direction]

Choose a destination on [the map](#the-map-direction). Build a line through [the board](board.md) to get there. The monsters you keep for later [grow](#growing-direction) and cost [threat](threat.md#holding-cards-direction).

### Equipment rewards [Decided]

Each piece of loot offers a card for your combat deck. You can inspect it and pass. A full board hand never costs you a reward. Prepare [equipment](items.md) while choosing the route, before you set off.

### Seeing it from the side [Direction]

**You plan with cards, then watch what you made.** Planning looks like a card game, and walking looks like *Darkest Dungeon*.

1. **Plan.** You pick a line. They stay cards, so you can read them and see what changes what.
2. **Set off.** You go straight to the first fight, seen from the side. You can't change the order now.
3. **Fight.** When you win, you walk off to the next one by yourself. Everything you pass on the way still happens, and rises up over your head as you go: a rest heals you, and a challenge is judged.
4. **Remember.** If a fight brought back a memory you can spend, you stop once, just before the next fight. You see who's waiting, and choose whether to spend it or fight on.

Stop only for a choice, such as [taking loot](../sim/stair_test.go).

**Why:** you used to walk through every room, one at a time. Most had nothing to choose, so it was only waiting between fights. And with a memory saved up, every one of them asked if you wanted to spend it.

**Swapping views shows that your choices are made.** While you see cards, you can change your mind. Once you see rooms, you live with it.

### How long a run takes [Direction]

**A level should be about as long as an act in *Slay the Spire*:** 15 to 20 minutes, fights included. With two levels, a run takes 30 to 40 minutes.

**Fewer, bigger fights.** A level has room for about five or six proper fights.

[Time a full run](plan.md#1-make-a-run-the-right-length) on the current board.

### The map [Direction]

**Let the player see the whole level and plan a route.** Every way across should take the same number of boards. Longer paths made a run drag. Each stop needs a different reason to go there, or one route will always win.

[Paths and guards](../sim/delve_map.go) · [stop effects](../assets/content/board/stops.lua) · [camp](../scenarios/map-reaching-a-camp.jsonl) · [last stairs](../scenarios/map-the-last-stairs.jsonl)

**[Idea]** The destination could change which cards turn up along the way.

## Growing [Direction]

[TestStairCarry](../sim/stair_test.go) follows one Ogre through a journey and into the next deal. Holding it leaves you a way to force a door later. Can you afford the stronger fight?

## Resting [Direction]

Compare [resting at a camp](../scenarios/camp-resting-instead.jsonl) with spending a pick on a Quiet Corner in [the stair](../scenarios/stair-fork.jsonl).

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
