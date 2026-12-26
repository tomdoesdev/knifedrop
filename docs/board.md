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
| Commit | Click Commit or press Enter after the last pick | `commit` |
| Continue | The game walks automatically until a choice | `walk` |

Slots count from one, left to right, starting with the bottom row. Use the physical copy number when cards share a name, for example `force skeletons#27 13`. The forecast assumes victory. Combat still determines injuries, Strain and noise. See the [current rules](rules.md#a-round-on-the-board) and [scenario format](tech.md).

<details>
<summary>Historical placement design for comparison and headless fixtures</summary>

## Three floors of three [Decided]

**You plan on a board of three by three.** Then you walk it in single file: across the top floor, down the stairs, and across the next.

- **You always walk from left to right.** The stairs bring you out at the left of the next floor, like starting a new line on a page.
- **You meet the cards one at a time,** even the ones you [walk straight past](dungeon.md#seeing-it-from-the-side-direction), so the order matters as well as who's beside whom.
- **Terrain and prizes touch what's above and below them too.** So one card can reach up to four others, on up to three floors.
- **Everything else only touches what's beside it on the same floor.** Otherwise, one tall stack would pull everyone into the same fight.
- **Stairs aren't a gap.** Go from a fight at the end of one floor to a fight at the start of the next, and there was no rest between them.

**Why:** in a single line, a card only has two neighbours, so there's rarely more than one good place for anything. On the board, the middle has four neighbours, the edges have three, and the corners have two.

**The choice:** which card gets the middle?

**Considered and left out**

- **One line of seven.** With two prizes and one piece of terrain, it often felt as if nothing fitted.
- **Turning round and walking back** along the next floor. It joins up more naturally, but the walk and the board would face opposite ways on every other floor.

## Rooms [Direction]

**Every board is a room, and what you came for is on its last floor.** Each floor asks for something about how you set it out, and what comes of that depends on where you're going.

**[Example]** Leave no empty places. Have some terrain. Start with a fight.

| Room | What meeting a floor's request does |
|---|---|
| **A boss's,** on the way to a crypt, or the Keeper's own | It stops helping everyone on the last floor. For each one you miss, they all start the fight with something extra |
| **A treasure room,** on the way to a vault, a camp, or the stairs | It adds one more reward, once you've walked the board |

**Why:** when nothing asks for a particular layout, most of them are about as good as each other, so placing cards feels random. This gives you three things to aim for on every board, and they pull against prizes, gaps, and terrain.

- **You see what they ask for, and what comes of it, before you place anything.** It's settled when you set off.
- **They only ask about the layout,** and never about how you fight. [Challenges](#challenges-direction) do that.
- **Missing one adds no threat.** You go without a reward, or the boss keeps his help. That's the whole price.
- **A boss gets three different kinds of help,** and not one bigger number. So which to take away depends on how you fight. **[Example]** They hit harder, they heal, or their hits tire you.
- **Each Keeper gets help of his own,** which makes more of [how he already fights](threat.md#choosing-your-keeper-direction). So the same request can matter a lot against one, and hardly at all against another. Guards all share the same three.
- **That help isn't [danger](#danger-decided).** If it were, you'd be paid for leaving it.
- **It's always fair.** You're dealt your hand first. Then the floors only ask for things you could do, and at least two of them at once.
- **You choose the room on [the map](dungeon.md#the-map-direction),** so you know which kind is coming.

**The choice:** which of these is worth bending my plan for?

## Three questions [Direction]

**Most cards answer one of these:**

| Question | Kind of card | What it does |
|---|---|---|
| **Who?** | [Monsters](#monsters-direction) | They're who you fight |
| **Where?** | [Terrain](#terrain-direction) | Changes a rule for everyone in the fights it touches |
| **Why?** | [Prizes](#prizes-direction) | Pays more, the more dangerous the fights it touches are |

**A few of each make a lot of different fights,** because any terrain can go with any monster. So we need fewer cards, and each one matters more.

**Everything else is an [event](#events-direction),** which is something to stop for on the way.

## Monsters [Direction]

**Monsters side by side fight together,** as one combat. Put a card or an empty place between them, and you face them separately.

- **Some work well together.** **[Example]** Rats drag the bones back, so Skeletons beside them keep healing.
- **Stack the same kind, and they merge into one bigger group.** Different monsters go side by side, and the same kind goes on top. Three small groups of Rats are dull one at a time, but a swarm is something you chose to make.
- **One card is a whole band. [Decided]** There are always at least three of them, and they aren't all the same. You might get two warriors and an archer, or a warrior, a brute, and a mage. Which band it is gets picked when you first see the card, and you always know who's in it. So the same card is a different fight each time.
- **A band needs a reason to pick your targets.** Some hold the front, and someone at the back is worth getting to.
- **Their level says what they can do. The size of the group says how many there are.** The two never do each other's job. Level 1 is plain, and each level after adds an ability. It never only adds health or damage, so a harder fight is a different fight.
- **What they leave behind lies where they stood,** until the round ends. So it can sit beside something you haven't reached yet. **[Example]** Rats hit harder next to treasure.

**The choice:** do I take them all at once, or give up a place to split them?

**The risk:** level and size multiply. An ability that's interesting on one monster could be too much on five, so abilities should start out gentle.

### The dungeon's own monsters [Direction]

**The dungeon puts some monsters on the board before you start. You can move them, but you can't leave them out.** So it always has a say in your fights, and you decide what to do about it.

**They stay on their own floor.** There's one on each floor before any floor gets a second, and you can only slide them along it.

**Why:** if everything on the board is your own choice, you can hold back whatever's awkward. Something you have to face gives you a problem to build around, and moving it keeps the building yours. When they could go anywhere, you could always tuck them out of the way, so where they started didn't matter.

- **You see them before you place anything,** and they count like any other card. You can merge them with your own, or put one beside a prize and get paid for it.
- **There are more of them on deeper levels.**
- **A guard or the Keeper counts as one of them.** Those are the only ones you can't move, because they're standing in your way.

**[Idea] Something could already be part of the place,** such as terrain or an event, and you plan around where it is. It should be rare, and it should be a real card that changes its neighbours. **[Example]** The whole top floor is in Heavy silence.

**The choice:** where does the one I didn't want do the least harm, or the most good?

## Terrain [Direction]

**Terrain changes a rule for both sides, so it's never simply good or bad.** What matters is who it helps more, and that depends on who you've become. The same card can start a run as a problem, and end it as the one you were hoping for.

**[Example]**

| Terrain | What it changes | Who might want it |
|---|---|---|
| Heavy silence | Whatever waits gets stronger: cards you've held, and attacks still winding up. Quick attacks get stronger the longer the fight lasts | Someone patient, with one big blow |
| Thin air | You get less exertion back, and slow attacks take a turn longer to land | Someone who breaks attacks, or ends fights quickly |
| Blood in the air | The more hurt someone is, the harder they hit, and that includes you | Someone who finishes an enemy in one burst |
| A trap, such as a Tripwire | There's a trap in the fight. You can push people into it, but it can catch you too | Someone who moves enemies around |

- **It uses the rules that make our fights different:** [timers](combat.md#timers-direction), [where everyone stands](combat.md#fighting-in-a-line-direction), and [exertion](combat.md#exertion-direction). Terrain that only adds damage isn't finished.
- **It has to matter against one enemy, as well as a crowd.** Otherwise, you could put it beside someone it does nothing to, and get the [danger](#danger-decided) for free.
- **It counts for every fight it touches.** One card between two fights changes both.
- **You can't throw it away.** Place it where it touches no fight, and it does nothing, but it goes back in the deck and you'll draw it again.
- **It grows while you hold it, on both sides,** and holding it adds as much [threat](threat.md#holding-cards-direction) as holding a monster.
- **It reaches the fight as an [aura](auras.md#how-the-board-changes-a-fight-direction).** Combat never needs to know where it came from.

**The choice:** which fight do I want this in, and who does it help more?

### Winning makes it stronger [Decided]

**When you win a fight, every piece of terrain touching it grows a level.** So the next fight it touches is harder, and worth more [danger](#danger-decided).

- **It grows once the fight's danger has been counted,** so only later fights feel it.
- **It makes the order matter.** Do you take the hard fight first, while the terrain is weak, or last, when it pays the most?
- **It's the game's [one rule](core.md#the-one-rule) again.** Whatever you leave until last costs more.

**The choice:** which fight do I want to be last?

### Traps [Decided]

**Traps are terrain you place.** They put cards in your deck for each fight they touch. The bad ones catch you if you're still holding them when your turn ends. The good ones are for you to use, and are worth more if you [set one in the line](combat.md#traps-in-the-line-direction) and push someone into it.

- **It's about where, and not how hard.** The other terrain changes numbers and timing. This makes you look at the line and ask who could end up standing where.
- **What it's worth depends on who you are.** Someone who can't move anyone mostly gets the bad cards.

**The choice:** can I use this better than it uses me?

### Challenges [Direction]

**Terrain dares you to fight a certain way. When you walk across it, you find out how you did.** Keep to it and you get something for the rest of the level. Break it and you pay.

**[Example]** Thin air says "don't overexert". Keep to it, and you have one more pip of exertion until you go down a level. Break it, and there's a Strain in your deck.

- **It goes by the fights you've already had in it,** and you have to have kept to it in all of them. If you haven't fought in it yet, nothing happens. So one you cross after a fight is a dare, and one you cross before it isn't.
- **It suits what the terrain does.** Thin air makes you tire, so it asks you to pace yourself.
- **You see the dare, the reward, and the price before you walk,** and how you're doing during the fight.
- **The reward should change how you play for a while,** and not only be a bigger number.

**Why:** walking across terrain used to be only a change of scenery. This gives it a moment of its own, and a reason to care about it during the fight.

**The choice:** do I put this where I'll be judged on it, or where it's only in the way?

**Traps don't have one yet.** *Suggestion: they already change what you do in a fight, so leave them without.*

## Danger [Decided]

**Add up the levels.** You should be able to do it in your head:

| In the fight | Danger |
|---|---|
| Each monster card | Its level |
| Each extra monster card in the same fight | 1 |
| Each piece of terrain touching it | Its level |
| You [arrive tired](#gaps-direction) | 1 |

**It's what everything pays by:** [prizes](#prizes-direction), and [experience](talents.md#experience-decided).

- **Letting something grow can pay off.** A monster you held back is harder to beat, and worth more.
- **So can putting monsters together.** Facing them all at once is harder than one after another. Merged cards count the same as if they were side by side.

## Prizes [Direction]

**A prize pays for the danger of the fights it touches.** On its own, it's worth nothing. Between two big fights in awkward terrain, it's worth a lot.

- **You see what it would pay before you walk,** and it changes as you move cards around. That's how you know what a harder layout is worth.
- **Any danger at all pays something.** When it paid nothing below a set amount, that was hard to reach.
- **It should give you more to choose from,** and not only more power. Otherwise, whoever is already winning pulls further ahead.
- **What you place is what you're playing for,** so each kind pulls you towards a different layout.

| Prize | What it gives you | What more danger does |
|---|---|---|
| **Chest** | Items. *It's meant to be [gear](character.md#gear-direction), once there is any* | More of them |
| **[Unknown memory](#unknown-memories-decided)** | A new card for your deck | More to choose from, then a second pick |

**The choice:** how hard am I willing to make this, for what it would pay?

### Unknown memories [Decided]

**You find a memory that isn't quite yours. Choose one of a few cards, and it's in your deck for the rest of the run.**

**Why:** talents are your plan. This is where [planning turns into adapting](../DESIGN.md#the-spirit-of-the-game).

- **The cards belonged to someone else,** so they don't have to suit your keystone. A strange one could be what sends your build somewhere new.
- **It's luck that leans your way.** You're more likely to be offered cards that work with what you have, and at least one always suits you.
- **You can turn them all down.** A smaller deck is worth something too.
- **It doesn't replace [talents](talents.md),** which still give you most of your cards.

**The choice:** does this make me better at what I do, or give me something new to try?

## Gaps [Direction]

**Go from one fight to the next without a gap, and you start the second one with some exertion already spent. Leave an empty place just before a fight, and you start it with an extra card.** Your first fight on the board is neither, unless there's a gap before it.

- **It's always the same amount,** so you can plan around it. If your exertion carried over instead, you'd drag out the end of a fight to rest.
- **It makes left to right matter.** Neighbours mostly work the same in both directions. Now it matters which fight comes first.
- **A gap still costs something.** It's another card in your hand, adding threat.
- **Only the one just before a fight counts,** so leaving several in a row isn't worth more.
- **A card between two fights isn't a gap,** unless it lets you rest, such as a Quiet Corner. Most [events](#events-direction) don't.
- **The board shows it where you're looking.** An empty place before a fight says what it will give you.
- **Some builds want to be tired.** Anyone who gets more dangerous as they tire might never leave a gap.

**It's an exception to neighbours being the only rule,** so it has to earn its place. It does fit [the one rule](core.md#the-one-rule): you put off resting, and pay for it in the next fight.

**The choice:** push straight on, or stop?

## Events [Direction]

**An event is something to stop for between fights, and each one offers something different.** Only some of them let you rest. So when you've room for one, you're often choosing between a rest and getting something.

**Three are built.** [The rules](rules.md#events) have the details.

- **The Quiet Corner** is a rest.
- **The Sealed Coffin** is a [gamble](#curios-direction). It wants empty places around it, while some floors ask you to leave none.
- **Another Prisoner** takes a card off your hands, and brings it back next round, a level higher. So you can put off a bad fight and make it worse, or use them to grow something good.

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
