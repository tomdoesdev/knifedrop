# The dungeon

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers exploring: the row, what's in it, how cards change each other, and resting. [Threat and the Keepers](threat.md) covers the pressure you're under while you do it.*

**The dungeon is a deck, and you choose the order you face it in.** Draw a hand of trouble and treasure, lay it out as a row, and walk it. Anything you leave behind comes back stronger. It's inspired by *Chronicle: RuneScape Legends*, but you're up against the dungeon instead of another player.

**You can always see what's ahead [Decided].** Before you walk, the row shows every card, every [boon and bane](#boons-and-banes-direction), what they'll do to each other, and who you'll fight. What you don't know is what you'll draw next, or how well a fight will go.

[The prototype](combat-prototype.md#the-row) has a version you can play. [The row](row.md) has ideas for what could replace some of this, so that you build your own fights.

## How a level works [Direction]

**A dungeon has a few long levels, each with [its own map](#the-map-direction).** Two is a starting point.

**You draw from one deck: things that take up a place.** Monsters, obstacles, chests, and events. The dungeon decides most of it, and your [delve deck](items.md#preparing-your-delve-deck-direction) adds a few. Items you use on other cards [aren't in it](#items-are-found-not-drawn-direction).

**Each level takes several rounds.** In a round:

1. The dungeon fills some of the seven places on the board with [its own cards](#fixed-cards-direction).
2. Draw until you're holding five cards that aren't items, or seven in all. Those numbers are a starting point.
3. Put your cards in the empty places, in the order you want to face them. You don't have to use them all.
4. You walk along the row, one card at a time.
5. You gather up the [loot](#loot-lands-in-the-row-direction) lying in the row.
6. You remember [something](talents.md#memories-and-keepsakes-direction) for getting this far.
7. Any cards you didn't place stay in your hand. Some kinds [level up](#levelling-up-direction) while they wait.
8. [Threat](threat.md#threat-and-exertion-direction) goes up for every card you're still holding.

**The choice:** do I play this now, or hold off and let it grow?

### Items are found, not drawn [Direction]

**You only get an item by finding it,** such as in a chest, a vault, or [the loot](#loot-lands-in-the-row-direction) from a fight. Then you carry it until you use it.

**Why:** when items came from a deck, you were always dealt something to use, so finding one wasn't exciting. Now everything you draw is something to face, and an item is a reward for facing it.

**You can only hold a couple,** as well as what's on your belt. That includes the ones you [pack](items.md#preparing-your-delve-deck-direction), such as a camping kit, which wait in the deck until you have room. Anything you find and have no room for gets left behind, so a big haul is worth making room for. **Why:** your hand should mostly be things to face. Without a limit, one good round could fill it with more than you could ever use, and you'd pay threat for all of it.

**The choice:** what do I use up now, to make room for what's ahead?

**The risk:** you might reach something you can't get past, with nothing to use on it. *Suggestion: never put anything in the row that you can't pass without one.*

### Seeing it from the side [Idea]

**You plan with cards, then watch what you made.** Planning looks like a card game, and walking looks like Darkest Dungeon.

1. **Plan.** You set out your cards in order. They stay cards, so you can read them and see what changes what.
2. **Set off.** Your cards turn into a corridor of rooms, seen from the side. You can't change the order now.
3. **Watch.** You walk through without pressing anything, and things happen to you on the way. [Example] Past a Hidden Alcove, into some Skeletons, through an empty room, then more Skeletons.
4. **Fight.** When you meet monsters, the walk stops and you play the fight in the same view, like Slay the Spire. Then you walk on.

**Swapping views shows that your choices are made.** While you see cards, you can change your mind. Once you see rooms, you live with it.

**[Open] Should anything break into the walk,** apart from fights and choosing cards? In the prototype, you can use [your belt](items.md#your-belt-direction) while you walk, which stops you in the next room. *Suggestion: keep it. It's the one way to change your mind, and it's used up.*

### How long a run takes [Direction]

**A level is about as long as an act in *Slay the Spire*:** 15 to 20 minutes, fights included. With two levels, a run takes 30 to 40 minutes, and a third would make it about an hour.

**Why:** a map needs room. In a short level, you'd choose a path once or twice and be done, so there'd be no route to plan.

**A level shouldn't end by its deck running out,** because so many cards add more to it. When it did, one playtest reached round 7 on level 1, with 12 fights. That's far too many when each one is a proper combat.

**[The map](#the-map-direction) sets how long a level takes.** You can count the rounds on every path before you pick one.

**Fewer, bigger fights.** A level has room for about five or six proper fights, so [monsters fight in groups](#monster-groups-direction).

### The map [Direction]

**Each level has its own map of places, with paths between them,** like an act in *Slay the Spire*. You choose which way to go, and see the whole level from the start. Going down gives you a new map.

**The rows are how you travel.** Each dash on a path is one round, so a path with three dashes is three rows to set out and walk. When you've walked them all, you arrive, do whatever that place is for, and choose your next path. The stairs are the last place on the map, and on the last level that's where the Keeper is.

**The choice:** do I take the short, dangerous way, or the long one with more to find?

**Why:** you always know how far it is to the way down, and it's something you plan for. The rows also lead somewhere now, instead of repeating until the level lets you go.

**[Example]** Some places, and what they do to the path that leads there:

| Place | When you arrive | On the way |
|---|---|---|
| Camp | [Rest](#resting-direction), or press on and make your next path a round shorter | Quiet |
| Vault | Lots of treasure, but opening it raises threat | More [boons](#boons-and-banes-direction) |
| Crypt | A very hard fight, with a reward to match | More traps |
| Stairs | Go down a level | |

- **[Idea] Where you're heading shapes the rows on the way,** as in the table. So you're choosing what kind of rounds you'll have, and not only how many.
- **Cards you're holding come with you,** from one path to the next. A long path is more chances to play them, and more rounds of [paying for them](threat.md#holding-cards-direction).
- **[Idea] Threat changes the map.** See [Threat on the map](threat.md#threat-on-the-map-idea).

**What could go wrong**

- **You could walk past everything.** If all you have to do is walk, you could leave every monster in your hand. Threat has to be what stops you, because holding them raises it. It's a real job for threat, but only if it bites.
- **It could make runs too long.** A level has [15 to 20 minutes](#how-long-a-run-takes-direction), and every dash is a whole row to set out and walk. If every path had three or four dashes, a few paths would already be too many.
- **One way could always be best.** Each path needs something the others don't have.

**Considered and left out**

- **Key fragments.** Three of them made a key, which was the way down. You got one for everything you beat, whatever you did, so there was nothing to plan. You hardly noticed them until a key turned up in your hand.

*The prototype has a first version. [Its rules](combat-prototype.md#the-map) say how it's drawn, and what each stop does. Threat doesn't change it yet.*

### Fixed cards [Direction]

**Some places on the board are already taken, and you can't avoid them.** You don't get to choose everything that happens to you. There might be Skeletons waiting halfway along, whatever you drew.

**You see them before you place your own cards,** so you can plan around them.

**[Idea]** You could be allowed to [move them, but not leave them out](row.md#what-the-dungeon-adds-idea).

**[Example]** A round where the dungeon has taken two places:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| | | **Chasm** | | | **Skeletons** | |

Your camping kit could go just after the Skeletons, and you could [stack your Rope](items.md#stacking-items-on-cards-direction) on the Chasm.

**The first place is always yours.** Nothing can come before the first card, so a fixed card there could never be planned for.

**[Idea]** Making them matter more:

- **They leave less room for your cards.** With two places taken, you can only play five of your seven, so you always have to hold something back.
- **There are more of them the further you go,** across each map as well as on deeper levels. With so few levels, going down can't be the only thing that makes it harder.

### Obstacles [Direction]

**[Idea]** [Curios](row.md#curios-idea) could take over from these: a gamble you can tilt, and not only a price to pay.

**Every obstacle has two sides: a challenge and a reward.** When they were all challenge, holding them forever was simply the right thing to do.

**Clearing obstacles is how you answer the Keeper.** He fills the deck with nasty cards as threat rises. Each obstacle you clear lets you add a good card of your own, so you're both pulling the deck your way. The higher the obstacle's level, the better the card.

- **You can say no.** [Idea] Taking a card raises threat, and better cards raise it by more. When they were free, saying no was never the right answer. Every extra card makes the level longer, too.
- **Some obstacles [become something else](#making-the-order-matter-direction) once you're past them.** Cross the Chasm, and its place on the board becomes a Chest. The Chest then does what a Chest always does, so its noise can wake whatever's beside it.
- **You can pack your own.** Put obstacles in your delve deck, and you're choosing to face more danger for a stronger deck.

**[Example]**

| Obstacle | Challenge | Reward |
|---|---|---|
| Chasm | Lose health | Becomes a Chest, and pick a card for the way ahead |
| Iron Door | Bashing it raises threat | Becomes an Open Vault, which improves treasure beside it, and pick a card |
| Flooded Room | Gain a Strain | Pick from the treasure under the water |
| Scorched Hall | Lose health | Its fire weakens monsters beside it, and pick a card |

**Both sides grow while you hold it,** so it needs a carrot and a stick.

- **The carrot:** a bigger reward.
- **The stick [Idea]:** hold it for too long, and it blocks your way. At its highest level, it becomes a [fixed card](#fixed-cards-direction). It lands in the row by itself, and you can't move it. You wanted to choose when to face it, and now you can't.

**The choice:** do I face it now, or let it grow and risk losing control of it?

**[Idea]** Getting more out of them:

- **Each obstacle offers different cards,** so which one you want depends on what you need right now.
- **Dealing with a nasty card lowers threat.** It still hurts, but a deck full of them isn't a lost cause.
- **The right tool skips the challenge and keeps the reward,** which makes Rope worth packing. Without it, you can still get past by paying the price, so a missing item is never a dead end.

### Monster groups [Direction]

**Monsters next to each other in the row fight together,** as one combat. Put a card or an [empty place](#making-the-order-matter-direction) between them, and you face them separately, unless the card is [conductive](#conductive-cards-direction).

**Some monsters work well together.** That makes the fight harder, but the rewards are better.

**[Example]**

| Together | What makes it harder | What you get |
|---|---|---|
| Rats and Skeletons | The rats drag the bones back, so one of the Skeletons gets up again | Better loot from both |
| Ogre and Rats | The Ogre throws rats at whoever's at the back | Better loot from both |
| Keeper's Hound and anything | It leads the pack, so everyone hits harder | A better collar |

**The choice:** do I take them all at once for the reward, or give up a place to split them?

**[Idea]** Getting this right:

- **You see it before you walk.** The row shows which monsters are grouped, and what they'll do together.
- **The dungeon can start a group for you.** A fixed monster joins whatever monster you put beside it.
- **The reward has to be worth it.** If splitting them up is always safer, you'd get lots of small fights again.
- **It stops weak monsters being free.** Their strength adds up, so a few together are still a threat when you have plenty of power.

### Levels and groups [Direction]

**A monster's level says what it can do. The size of its group says how many there are.** The two never do each other's job.

- **Level 1 is plain.** Even a big group of them is easy to read, and fairly easy to beat.
- **Each level adds an ability,** such as healing or getting back up. It never only adds health or damage, so a harder fight is a different fight.
- **Groups come in different sizes.** You see how many there are before you place them.
- **Threat raises both.** [Threat makes monsters worse](threat.md#threat-makes-monsters-worse-direction) says when.

**[Example]** Skeletons on their own are only Skeletons. At level 2, they knit themselves back together. At level 3, one that falls gets back up, unless you beat them all in the same turn. [The prototype](combat-prototype.md#what-monsters-can-do) has abilities for every monster.

**The risk:** the two multiply. An ability that's interesting on one monster could be too much on five, so abilities should start out gentle.

### Merging monsters [Direction]

**Stack monsters of the same kind on top of each other, and they become one bigger group.** That only changes how many there are. What they can do still comes from their [level](#levels-and-groups-direction).

**Different monsters go side by side, and the same kind goes on top.** [Side by side](#monster-groups-direction), they combine what they're each good at. Merged, there are more of what they already are.

- **It turns a bad hand into a plan.** Three small groups of Rats are dull one at a time, but a swarm is something you chose to make.
- **It frees up places, and empties your hand.** That's worth a lot, because it saves you the threat of holding them.
- **You can add to the dungeon's own monsters,** so a fixed Rat could be the start of a swarm.

**The choice:** do I fight them one by one, or all at once on my own terms?

**[Idea]** Getting this right:

- **The loot merges too,** into something you can't get any other way. **[Example]** A swarm leaves a nest.

**The risk:** only so many fit in a fight, so a very big group could be a cheap way to get rid of three monsters at once.

**[Open]** What happens when merged monsters have different levels? *Suggestion: it takes the highest.*

### Loot lands in the row [Direction]

**When you beat a monster, its card turns into its loot, right where it stood.** When the round ends, you gather up everything that's lying in the row. Loot belongs to the dungeon, so you can't bring it with you, only win it.

- **It's the same rule as for obstacles:** once you've dealt with a card, it [becomes something else](#making-the-order-matter-direction).
- **Where a monster stood matters even after it's beaten,** because other cards can work on its loot.
- **It doesn't make the deck longer.**
- **You could lose it.** If threat fills partway along the row, the Keeper arrives before you've gathered anything.

**[Example]**

| Monster | What it leaves | What's special about it |
|---|---|---|
| Rats | Stolen Trinket | Gold, and another find in the Keeper's chest |
| Skeletons | Pile of Bones | Worth more beside other piles |
| Ogre | Ogre's Hoard | Lots of gold, and some power |
| Keeper's Hound | Keeper's Collar | Weakens the Keeper's attacks |

**[Example]** A Treasure Map doubles the loot on either side of it. Put it between two monsters, and both pay out twice. It's also [conductive](#conductive-cards-direction), so the two monsters still fight together.

**[Idea]** Loot suits whoever dropped it, so you might hunt a particular monster for what it carries. The higher the monster's level, the better its loot.

**Gold and treasure go straight to your pile,** and [items go into your hand](items.md#finding-items-direction). **[Open]** What about gear, such as a shield? In the prototype, treasure is only gold and items.

## Making the order matter [Direction]

**Cards work together, in three ways:**

- **Neighbours:** a card can change the cards beside it, on both sides.
- **Becoming:** a card you've dealt with turns into something else, and stays in the row until the round ends.
- **Stacking:** [an item goes on top of a card](items.md#stacking-items-on-cards-direction) and changes it.

**An empty place breaks a chain,** so where you leave gaps matters too. A gap isn't free: every place you leave empty is another card in your hand, [adding threat](threat.md#holding-cards-direction).

**A few cards that each work with several others are better than lots that work alone.** Before this, most cards did one thing by themselves, so the order hardly mattered and nothing felt clever.

**[Example]** How a few simple cards can meet:

| Card | What it does to its neighbours |
|---|---|
| Fire | Weakens monsters, but halves treasure |
| Water | Puts out fires |
| Chest | Its noise makes monsters stronger |
| Treasure Map | Doubles treasure |
| Shrine | Gives you power in a fight |

- **Fire is good and bad at once.** It helps you win the fight, then burns what the monster leaves. Water saves the loot, but you lose the help.
- **Rats feed on treasure.** They're stronger beside it, so the best place for your loot might be the worst place for them.

**[Idea]** Getting this right:

- **The best cards help one neighbour and hurt another,** so there's never one right place for them.
- **You can see why.** The row says what each card is doing to its neighbours, not only the total.

**[Example]** You draw a Chest, a Chasm, and some Skeletons, and you have a Rope to stack.

- **Where does the Chest go?** Its noise wakes more Skeletons if they're beside it, and the Chasm turns into a second noisy Chest once you've crossed it.
- **You only have one Rope.** Stack it on the Chasm to cross safely, or on the Skeletons to surprise them?
- **Leave the Skeletons behind:** this round is easy, but they'll be back, and there'll be more of them.

### Boons and banes [Direction]

**Any place in the row could have something waiting in the background:** a bane, such as a trap, or a boon, such as a shrine. Many have nothing.

**The dungeon rolls for each place on a table,** like a loot table, at the start of every round.

**You can see them before you place your cards,** so you can plan around them.

**What they do depends on what you put there [Idea]:**

- **Monsters on a trap:** [the trap becomes part of the fight](#fighting-on-a-trap-direction).
- **Monsters or treasure on a boon:** [it makes what's there better](#building-on-a-boon-direction).
- **Nothing:** you walk straight into it.
- **Anything else:** it's covered, and does nothing.

**[Example]**

| In the background | Kind | If you leave the place empty |
|---|---|---|
| Loose floor | Bane | You have less power in your next fight |
| Tripwire | Bane | Threat goes up |
| Shrine | Boon | You're healed |
| Hidden alcove | Boon | You find some gold |

- **Banes make a gap cost something.** You might still want one to [break a chain](#making-the-order-matter-direction), but it matters which place you leave.
- **Boons make a place worth more.** Do you leave it empty, or put something there that gains from it?
- **Traps make it matter where you fight.** The best place for some monsters might be the worst ground to fight them on.
- **They make left to right matter.** A trap that weakens you for your next fight is harmless after your last one.

**The choice:** which places do I fill, and what am I willing to walk into?

**You can nudge the table.** Some event cards change the odds instead of doing something straight away. **[Example]** Pray to the Goddess, and you'll see more shrines and fewer traps.

**[Idea]** What could nudge it:

| What | Which way |
|---|---|
| Threat | Every level makes banes more likely, so you can see the dungeon turning on you |
| Prayer, and events like it | Boons become more likely, for the rest of the level. You might also find [a keepsake](talents.md#memories-and-keepsakes-direction) |
| The Keeper you chose | Different banes, such as fire in the Furnace's dungeon |

- **Prayer is how you answer threat without lowering it.** The Keeper pulls the table one way, and you pull it back.
- **It pays off later,** so it's best played early, when you'd most like to be doing something else.
- **You can always see the odds.** Otherwise, you'd never know if praying had worked.

**The choice:** do I use a place on praying now, or on something that helps straight away?

**[Idea]** Getting this right:

- **Nothing should be the most common result.** Items you stack don't fill a place, so some hands can't cover everything.
- **An item could disarm a trap,** such as lockpicks stacked on the empty place.

**The risk:** a gap already costs you threat, because you hold another card. If traps are harsh too, you'd fill every place without thinking, and gaps would be gone.

**[Open]** Is there still a Shrine card? *Suggestion: no, or there'd be two kinds of shrine. Fires and floods stay as cards, because they're obstacles you have to face.*

### Fighting on a trap [Direction]

**Put monsters on a trap, and it's shuffled into your deck for that fight.** It cuts both ways, so you get bad cards and good ones:

- **The bad ones are the trap catching you.** Spend exertion to play one, and you've stepped around it. If it's still in your hand when your turn ends, it hurts you. Either way, it then goes to the graveyard.
- **The good ones are you using the trap on them.** Play one on an enemy to hurt them, or [set it in the line](combat.md#traps-in-the-line-direction) and push someone into it.

**[Example]** A spike trap adds a few Spikes, which hurt you if you don't deal with them, and a Spike Pit for you to use.

**The choice:** do I fight here, and can I use this trap better than it uses me?

**Why:** a trap that only takes some health or adds some threat is a small tax, and you've forgotten it by the next place. This way, where you put the monsters changes how the fight plays.

- **What a trap is worth depends on your deck.** With a few ways to push and drag, you might go looking for one. Without any, you'd put a chest on it instead.
- **Each bad card only catches you once,** so a trap has a limit, however long the fight lasts.
- **It asks for exertion at a bad time.** Stepping around it is easy on a [quiet turn](combat.md#timers-direction), and hard when something big is about to land.
- **You can see what it would add before you walk,** as with everything else in the row.

**[Idea] The bad and good cards come in a set mix,** so you always know the price of the ground.

**The risk:** if the good cards are worth more than the bad ones cost, every trap is a gift. If they're worth much less, you'd never fight on one, and it's only a place you can't use.

*[The prototype](combat-prototype.md#traps-and-boons) has this, with three kinds of trap.*

### Building on a boon [Direction]

**A boon adds to whatever you put on it,** so it's worth planning around. A few coins for leaving a place empty isn't.

**[Example]** A Hidden Alcove adds its gold to the [loot](#loot-lands-in-the-row-direction) of whatever you beat there, or to the treasure in a chest you put there.

**The choice:** which card gains the most from this place, and is that where you want it?

- **It works with everything that already changes treasure.** The gold becomes part of the loot, so a Treasure Map beside it doubles that too, and fire halves it.
- **You have to earn it.** You only get the gold by beating what's there, or opening the chest.
- **It can pull against the rest of your plan.** The alcove might be next to a fire, or right beside the monsters you wanted to face alone.

**The risk:** unlike a trap, a boon has no bad side. It only makes you think if the best place for your loot is an awkward place for something else.

*[The prototype](combat-prototype.md#traps-and-boons) has this.*

### Conductive cards [Direction]

**A conductive card lets a chain pass straight through it.** The cards on either side of it count as neighbours of each other, and it still does its own job too.

**[Example]** Put a conductive Treasure Map between Rats and Skeletons. They still gang up on you, so the fight is harder and their loot is better, and the map doubles all of it. You get the whole reward, and the whole risk.

- **It makes long chains possible.** Without it, a chain ends at the first card that isn't part of it.
- **It passes on everything, good and bad.** A chest's noise or a fire's heat gets through as well, so a conductor can carry trouble to a card you thought was safe.
- **It gives every card a second question.** Not only what it does, but whether it connects the cards around it or keeps them apart.

**Cards that block are still useful.** A camping kit between two monsters splits them up, for when you can't take them both. So you'd pack some cards to build chains, and some to break them.

**The choice:** do I connect this, or cut it off?

**[Open]**

- Which cards conduct? *Suggestion: only a few, clearly marked, or everything ends up touching everything. The prototype has two, the Treasure Map and the Open Vault.*
- Does a chain get weaker the further it goes? *Suggestion: no. Keep it simple, and let the length of the row be the limit.*
- Could something make a card conductive, such as an item you stack on it, or water?

### Side rooms [Idea]

**Some cards could add a place above or below the row,** so you build the dungeon as well as fill it. The row itself stays seven places long. [More than one floor](row.md#more-than-one-floor-idea) is a newer idea that would replace this.

**[Example]** Play a Corridor on place 3, and a side room opens above it:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| | | *side room* | | | | |
| Rats | Skeletons | Ogre | | | | |

- **A side room gives a card another neighbour.** With one above and one below, a card could have four, so you can build a combination around it.
- **It doesn't split monsters up,** even if the card inside isn't [conductive](#conductive-cards-direction). That's strong, so the room has to cost something.
- **The cost is the Corridor itself.** It's a card you packed instead of something else.

**How it could work, kept simple:**

- **You [stack it](items.md#stacking-items-on-cards-direction) on a place,** so it doesn't use one up.
- **A side room only touches the place it opens from.** Rooms don't join up with each other, or there'd be too much to work out.
- **You always go in,** straight after the place it opens from. Otherwise, it's somewhere to dump monsters you don't want to face.
- **It closes when the round ends.**

**The choice:** which card is worth building a room around?

**The risks:** more places means you hold fewer cards, so threat rises more slowly. There's also more to read in a row that's already busy.

**[Open]** Could the dungeon open side rooms too, with something already waiting inside?

## Levelling up [Direction]

**Cards you hold back can level up, good or bad.** Monsters [learn to do more](#levels-and-groups-direction), and [obstacles](#obstacles-direction) grow on both sides. Chests and your own cards get more powerful, but the good ones can raise [threat](threat.md#threat-and-exertion-direction) by more too.

**[Example]** A treasure chest:

| When you open it | What you might find | Threat |
|---|---|---|
| Straight away | Probably something small | A little |
| After holding it back | A better chance of something good | More |

**When a card levels up depends on what kind it is.**

**[Example]**

| Levels up | Cards | Why |
|---|---|---|
| Every round | Skeletons, Chasm | They remember how they used to fight, and the ground keeps crumbling |
| Each time you go down a level | Potion, chest | The deeper you carry it, the more it's worth |
| Never | Rope | It's just a rope |

Each card should say which it is, so you always know what waiting will do.

**[Idea]** Some ways to keep this a hard choice:

- **Cards you hold back stay in your hand,** and you only draw back up to seven. [Holding them raises threat](threat.md#holding-cards-direction), so there's no need for a limit on how many you can hold.
- **Monsters could get better as well as worse.** Skeletons you left behind might carry better gear.
- **Leaving cards at the end of a level isn't free.** They follow you down to the next level.
- **The Keeper gets whatever monsters you never faced.** They're waiting for you in the final fight.

## Resting [Direction]

**These are the only ways to clear [Strain](combat.md#strain-direction),** because you can't in a fight:

- **Pack for it.** A camping kit is a card in your [delve deck](items.md#preparing-your-delve-deck-direction). It clears Strain when you reach it, and [heals more beside fires](combat-prototype.md#the-row), but it takes a place in the row, and you have to draw it. A Waterskin clears one, and is used up.
- **Stop between levels,** or **[Idea]** at a camp on [the map](#the-map-direction). *The prototype only has camps.* Each rest clears one Strain, and adds [threat](threat.md). You can eat something while you rest, to be [Well Rested](#rations-direction).

**The choice:** recover now and bring the Keeper closer, or go down hurt and hope to draw a camping kit?

## Rations [Direction]

Eating while you rest puts **Well Rested** cards in your combat deck. **Better food gives you more of them,** but costs more.

A Well Rested card is free to play, and you choose one:

- **Find 2 cards** in your draw pile, and put them in your hand. You see what's in there, but not the order.
- **Heal** a little.

How it works:

- **Each one works once,** then it's gone for good. Until you use it, it stays in your deck from fight to fight.
- **It finds 2 cards so it's never just in the way.** Playing it leaves you with one more card than you had.
- **It isn't one of your own cards,** so leaving it unplayed doesn't get your breath back.
- **Eating doesn't heal you by itself.** The healing is on the card, so you have to draw it.

**The choice:** eat now, or save it? And once you have the card, is this the turn to use it?

| Food **[Example]** | Well Rested cards | What it costs |
|---|---|---|
| Ration | 2 | Easy to find |
| Luxurious ration | 4 | Rare |

## The director [Idea]

A hidden system that watches how you're doing and adjusts the dungeon to keep it interesting, inspired by the AI Director in Left 4 Dead. It should keep you on edge, but always leave you a way to carry on.

It works alongside threat. Threat is the pressure you can see and cause yourself. The director decides what turns up in later rounds. **It never changes your threat, or anything you can already see.**

| It notices | It might |
|---|---|
| You're badly hurt or worn out | Make boons, or an easier fixed card, more likely |
| You're low on rations | Put food in some treasure |
| You're doing well and carrying plenty | Send tougher monsters, or tempt you with better treasure |

- **Keep it unpredictable.** Help should be likely, never guaranteed. Otherwise, players will wear themselves out on purpose to get free help.
- **It has to be repeatable.** Its choices depend only on the state of the game and the run's seed, so replays and automated tests still work. See [Tech](tech.md).

## Open questions [Open]

1. **What makes left to right matter, and not only who's beside whom?** Most neighbour effects work both ways, so about half of all rows cost the same to walk backwards. *Suggestion: keep both-sided effects, and add a few things that only change what comes after them, such as [traps](#boons-and-banes-direction) that weaken you for your next fight.*
2. **How does a deeper level feel different,** besides more fixed cards and stronger monsters?
3. **How far can a card level up?** *Suggestion: twice.* It also sets how many items a card can hold.
4. **What is an event, and what happens after you play it?** [The row](row.md#events-idea) has newer ideas for what they could be. Praying is the first real one: it takes a place in the row, and changes [what the dungeon rolls](#boons-and-banes-direction) from then on. *Suggestion: that's what makes an event different from an item. It changes the dungeon, not one card. It's done for this run once you play it, but you can bring it again on the next.*
5. **Where do fixed cards come from?** *Suggestion: each dungeon has its own set, separate from its deck. The prototype does this.*
6. **Can exploring give you Strain?** Exertion is [meant to come from combat only](threat.md#threat-and-exertion-direction), but a Flooded Room gives you one. *Suggestion: no. Let obstacles cost health, threat, or cards. The prototype keeps it at one for now, because Strain is harder to be rid of than it was.*
7. **How many Well Rested cards should food give you?** *The prototype uses 2. Too many could crowd out your own cards.*
8. **Do we need camping kits, resting between levels, and camps on [the map](#the-map-direction)?** *The prototype has kits and camps, but no resting between levels, so where you rest is part of your route. Suggestion: keep it that way if you can reach a camp when you need one, which matters more now that only resting clears Strain.*
9. **Should traps and boons still do something if you leave the place empty?** *Suggestion: yes, or a gap on a trap would be free. But keep it small, so using the place is the interesting part. The prototype does this.*
10. **What if a group of monsters covers several places, and only one has a trap?** *Suggestion: that trap is in the fight. With two, you get the cards from both, so it's a lot to deal with. The prototype does this.*
11. **What does a boon that isn't about treasure do for a fight,** such as a shrine? *Suggestion: the opposite of a trap. It adds a good card or two to your deck for that fight. The prototype does this.*
12. **Does a trap do anything to enemies by itself,** or only through the cards you play? *Suggestion: only through the cards. Then it's something you did to them, and there's less to keep track of. The prototype does this.*
13. **Does the director still fit,** now that you can see everything ahead of you? If it does, should players be told it exists?
14. **How many levels should a run have?** *Suggestion: two, then try three if runs feel short. The prototype has two.*
15. **How many dashes and choices should a level have?** *Suggestion: four or five choices, with one or two dashes on most paths and three on a long way round. The prototype has four choices, and mostly one or two dashes. Time a few levels before settling it.*
16. **Does merging monsters need a new price?** It used to get you to the key more slowly. *Suggestion: try it without one. The bigger fight may be enough.*
17. **What should happen once per place on the map, instead of once per level?** With fewer, longer levels, anything that waits for the next one happens less often: some cards levelling up, resting, and changing gear. *Suggestion: let camps do the last two, and look at the rest one by one. In the prototype, camps only do resting so far.*
18. **What happens if the deck runs out before you reach the stairs?** The map decides when a level ends now, so the deck has to last. *Suggestion: shuffle in more of the dungeon's cards, and none of yours. The prototype does this.*
