# The board

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This is part 1 of [the core game](core.md#1-the-board-what-do-i-face-and-when): building your own fights, and walking them. [The dungeon](dungeon.md) covers what's around the board, and [Exact rules](rules.md#the-board) has the numbers.*

## Hollow Stair experiment

The map chooses a destination. **The board is the trip there.** You stand below the deal and the exit is above it. Pick any bottom card. Its position opens specific cards in the next row. Each pick slides to the centre, leaving a single vertical line. The exit completes this journey. Only a Stairs stop changes dungeon level.

### Try the fork

From the repository root, run `mise run game -- -replay scenarios/stair-start.jsonl` or `mise run play -- -from scenarios/stair-start.jsonl`. For a normal run, omit the replay arguments.

1. Pick **Ghouls** in the second bottom slot. Ghouls, Rats and Chest open.
2. Pick **Chest**. You can now take Skeletons or Rats. The Unknown Memory between them is locked.
3. Select **Quiet Corner** in hand, then the Skeletons. The Quiet Corner takes the Skeletons' place and opens the same doors. You now have two distinct Skeletons in hand. Undo.
4. Select the **Skeletons** in hand, then the locked Memory. The Skeletons fight immediately before the Memory. Undo again.
5. Pick **Skeletons**, **Quiet Corner**, then **Unknown Memory**. Commit to play the Ghoul fight, collect its loot and the Chest, fight Skeletons, rest and discover the Memory.

| Action | Game | Terminal |
|---|---|---|
| Inspect a choice | Hover or move with left and right arrows | `scout select 2`, `scout force skeletons 13` |
| Pick | Click or press Enter on a focused card | `select 2`, then `select 9` |
| Replace | Click a hand card or cycle with Tab, then pick an open slot | `swap quiet_corner 12` |
| Force | Select a held monster, then pick a marked locked slot | `force skeletons 13` |
| Undo | Click Undo, press Z or Backspace | `undo` |
| Start | Click Start or press Enter after the last pick | `commit` |
| Continue | The game walks automatically until a choice | `walk` |

Slots count from one, left to right, starting with the bottom row. Use the physical copy number when cards share a name, for example `force skeletons#27 13`. The forecast assumes victory. Combat still determines injuries, Strain and noise. See the [current rules](rules.md#a-round-on-the-board) and [scenario format](tech.md).

## Walking the stair

[Committing](../sim/stair_walk.go) locks the line and charges [threat](threat.md#holding-cards-direction). Adjacent monsters pair from the front. A prize or event can separate fights. Spending a monster to force a door adds a foe, even if the door leads to a prize.

Try [mixed and matching pairs](../scenarios/stair-mixed-pairs.jsonl). [Encounter assembly](../sim/stair_fight.go) sets team sizes and danger. [Journey tests](../sim/stair_test.go) check leading prizes, payment across a save, guards, growth and Keeper interruptions.

See the [open playtest questions](hollow-stair-plan.md).

<details>
<summary>Retired placement board and ideas for later</summary>

These headings preserve design references for old fixtures. Only the linked stair is playable in the two clients.

## Rooms [Direction]

[Room goals](../sim/delve_rooms_test.go) gave each floor a different incentive. The risk was that meeting all three would decide the route for you.

## Monsters [Direction]

[Adjacent fights](../scenarios/delve-monsters-fight-together.jsonl) and [merged groups](../scenarios/delve-merging-rats.jsonl) let players build a single, larger encounter.

### The dungeon's own monsters [Direction]

[Required monsters](../scenarios/board-forced-monsters.jsonl) gave the dungeon a say in the fights.

## Terrain [Direction]

[Shared terrain](../scenarios/board-shared-terrain.jsonl) could change multiple fights. [Winning](../scenarios/board-terrain-grows.jsonl) made it stronger.

### Traps [Decided]

[Trap cards](rules.md#cards-from-a-trap) made movement dangerous for either side.

### Challenges [Direction]

[Every fight counted](../scenarios/challenge-every-fight-counts.jsonl). A challenge could reward a way of fighting that suited your build.

## Danger [Decided]

[Danger after merging](../scenarios/board-merged-danger.jsonl) priced the risk of grouping monsters.

## Prizes [Direction]

[Adjacent rewards](../scenarios/board-two-prizes.jsonl) made a risky arrangement more valuable.

### Unknown memories [Decided]

[Choosing a card](../scenarios/unknown-memory-choosing.jsonl) offers a way to change plans. Passing keeps the deck small.

## Gaps [Direction]

[Leaving space](../scenarios/delve-a-gap-breaks-the-chain.jsonl) broke up adjacent fights. On the stair, only an explicit rest gives a rest benefit.

## Events [Direction]

[The prisoner](../scenarios/event-prisoner.jsonl) and [the coffin](../scenarios/event-coffin-odds.jsonl) offered a decision beyond combat.

**[Idea]** Others we could add. These are only **[Example]**s:

| Event | What it offers | Does it count as a gap? |
|---|---|---|
| Somewhere to camp | A proper rest | Yes |
| A [shrine](character.md#blessings-direction) | Blesses the loot beside it | No |
| The [murky pond](character.md#changing-your-mind-direction) | Forget talents, and choose again | No |
| A cursed idol | A prize, and a curse that comes with it | No |
| Something asleep | You take what it's guarding, but it wakes, and joins your next fight | No |

- **This is where the variety can come from.** Monsters, terrain, and prizes need to work together, so there should only be a few. An event mostly stands alone, so there can be lots.
- **It says what it does before you walk,** curses included. A [curio](#curios-direction) is the exception: it only says what it *might* do.
- **One that lets you rest does something lasting too,** such as healing you or clearing a bad card. Otherwise, it's only a gap that costs a card.

**The choice:** do I rest, or take what's on offer and walk into the next fight tired?

### Curios [Direction]

**A curio is an event that could go well or badly, and your layout tilts the odds.** You come across a shrine, a coffin, or a strange idol. Do you touch it? They're like the curios in *Darkest Dungeon*, and they do the job that [obstacles](#what-we-took-out) used to.

**Why:** an obstacle was a bill. You paid it, or you had the right tool. A curio is a gamble you can improve, so where you put it matters, and so does what you do before you reach it.

1. **It has four marks, and one starts good.** The rest are bad.
2. **Each neighbour it likes turns another mark good,** above and below included. What it likes is written on the card.
3. **When you reach it, you choose:** use it, or walk past. Walking past is free, because it's already used up a place.
4. **If you use it, one mark is picked,** and that decides whether it goes well or badly.

**[Example]** Only the Sealed Coffin is built.

| Curio | What it likes beside it | If it goes well | If it goes badly |
|---|---|---|---|
| **Sealed Coffin** | An empty place, so there's room to open it carefully | Items | Someone climbs out, and joins your next fight |
| **Shrine** | A fight you've already won | You're blessed for the rest of the board | You're cursed for the rest of the board |
| **Strange idol** | A prize | Those prizes count 3 more danger | The dungeon adds another monster next round |
| **Glowing mushrooms** | Terrain | It counts as a gap | You start the next fight with Vulnerability until the next hit |

- **You know the odds, and never the result.** Both outcomes are there to see before you walk. So it's a risk you chose, and not a nasty surprise.
- **Each one likes something different,** so they pull against the rest of your plan.
- **A sure thing is possible, but it costs a lot.** It takes three neighbours it likes, so most of the board has to be about it.
- **Both outcomes last beyond the curio.** They change a fight, a prize, or the next round. One that only takes some health is an obstacle again.
- **Whoever you let loose follows you until your next fight,** even if that's on another board. You can't get out of it by having nobody left to meet.

**[Idea]** Two more things we could do with them:

- **One could take the place of one of [the dungeon's monsters](#the-dungeons-own-monsters-direction),** so the board stays as full as it is now.
- **The right item could turn marks good.** **[Example]** Holy water suits a Shrine, and a crowbar suits a Sealed Coffin. It does the job of a neighbour, so it frees up a place. You should see what it would do before you use it up.

**The choice:** do I build around this, risk it as it is, or leave it alone?

## Not built yet

These all fit on the board as it is. [The plan](plan.md) says which come first.

### Terrain that changes waiting [Idea]

**The best terrain changes what waiting costs, for one fight.** You can always put something off, and [it always costs more later](core.md#the-one-rule). This takes one of the things you put off, and turns it up for both sides.

**[Example]**

| What waits | Terrain | What it changes | What it makes you ask |
|---|---|---|---|
| Power | Heavy silence, *which is built* | What you hold and what they wind up get stronger | Hold my best card for another turn, or stop them now? |
| Pain | Numbing cold | Damage lands two turns late, on everyone | I've already killed them, but can I survive what they do before they drop? |
| Tiredness | Held breath | Nothing you spend tires you yet, then it all counts at once. Their slow attacks leave them reeling after they land | Can I finish this before the bill comes? |
| Noise | Listening dark | Noise adds no threat until the fight ends, then counts double. Loud attacks hit harder, on both sides | How loud do I dare to be? |

- **They should combine without any special rules.** Heavy silence and Thin air already do: a slow attack that takes longer also winds up for longer.
- **You always see what's on its way.** If something lands later, it's shown with the hits that are coming. Terrain we can't show that simply isn't worth having.
- **Blood in the air is the weakest one we have.** It mostly adds damage, and nothing in it waits. *Suggestion: swap it for Numbing cold.*
- **Numbing cold still hurts you after you've won,** or finishing quickly means you never pay. As it grows, the damage lands harder, and not later.

**Narrow passage is another idea [Example]:** only the front enemy can hit you, you can only hit them, and nobody can be moved.

### Sides [Idea]

**Some terrain only works through some of its sides,** and each working side is marked on the edge of the card. One side could do something different from another.

**Why:** it gives terrain a shape as well as an effect. You're not only asking what goes beside what, but which way round.

**[Example] Cave-in.** It works above and below, and does nothing to its left or right:

| Side | What it does to that fight |
|---|---|
| **Above** | The floor is giving way. A mark shows where, and a turn later, whoever's standing there is knocked prone |
| **Below** | The roof is coming down. A mark shows where, and a turn later, whoever's standing there is hurt |

- **You always see the mark a turn before,** so you can push someone onto it. It can be under you, too.
- **You can't turn a card round.** Otherwise it fits anywhere, and its sides stop mattering.
- **Only terrain has sides.** Prizes pay through all four, and monsters fight whoever's beside them.

**The choice:** which fight do I point this at?

### What the Keeper brings [Idea]

**The Keeper already brings [the monsters you're still holding](threat.md#the-keeper-decided). He could bring your terrain too.** So everything you put off builds the last fight of the run.

- **You could leave him your worst cards,** and face them all at once.
- **You could save him the terrain that suits you best.** Holding it adds threat every round, so he might come before you're ready.

**The choice:** what do I want to be holding when he comes?

### Echoes [Idea]

**A prize that asks how you fight, and not only who.** An echo is a memory of who you were. Fight the way that person would have, and it comes back to you. **[Example]** "You never backed down" asks you to win without letting an attack land.

- **It can be easy, if it suits who you've become.** That's a reward for your build, and it's still a dare for everyone else.
- **It still needs a dangerous fight,** like any other prize.
- **It could offer cards from your own trees.** An unknown memory is someone else's, and an echo is yours.

**[Challenges](#challenges-direction) do some of this now,** and several dares at once would be a lot to follow. *Suggestion: only add echoes if you miss them.*

## What could go wrong

- **[Rooms](#rooms-direction) could decide the board for you.** If you always do what all three floors ask, there's no choice left. If you never look at them, what they give isn't worth it.
- **It could be too much to read.** Several pieces of terrain in one fight could be a puzzle. *Suggestion: at most two in any fight, if it comes to that.*
- **Greed could always be right.** If you never leave a gap, arriving tired doesn't cost enough.
- **Safe could always be right.** If you never build a hard fight, prizes don't pay enough.
- **Being worn out.** Play your whole hand, and that's three or four fights a round. See [how long a run takes](dungeon.md#how-long-a-run-takes-direction).
- **What prizes pay is hard to get right.** What a layout could pay on paper isn't what you'll manage in a run.

## What we took out

**So we don't build them again by accident:**

- **Boons and banes** behind empty places. Traps are terrain now, and an empty place is always a gap.
- **Obstacles,** such as a Chasm or a Flooded Room. They only took health or added threat. [Curios](#curios-direction) do their job now, as a gamble instead of a bill.
- **Cards the dungeon fixed at random,** which you couldn't move. [Its monsters](#the-dungeons-own-monsters-direction) replaced them.
- **Conductive cards,** which joined up the cards either side of them. The board does that with a second floor.
- **Prizes that paid memories.** They were hard to get, and didn't feel like much of a reward. [Experience](talents.md#experience-decided) does it now.

## Open questions [Open]

1. **What does the middle of the board want?** If it's always the same kind of card, the board has one right answer. *Suggestion: play it. If so, [sides](#sides-idea) come sooner.*
2. **[Threat makes every monster worse](threat.md#threat-makes-monsters-worse-direction), so prizes pay more too. Is that right?** *Suggestion: yes. Being noticed is a gamble, and not only a punishment.*
3. **Is Thin air in two fights a fair dare?** You have to keep to it in both. *Suggestion: yes. It's grown by then, so the reward and the price are both bigger.*
4. **Can you get rid of a card from an unknown memory?** *Suggestion: not at first. Turning it down is enough of a choice.*
5. **Can you move what's already part of the place?** *Suggestion: no. That's what makes one board different from the next.*
6. **Should stacking terrain, or leaving it idle, change?** Terrain that touches no fight still goes back in the deck for free. *Suggestion: play [rooms](#rooms-direction) first. They may give it enough to do.*
7. **Do we need both Cave-in and traps?** *Suggestion: yes. A trap waits for you to push someone, and a Cave-in happens whether you're ready or not.*

</details>
