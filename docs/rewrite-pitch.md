# Rewrite pitch

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This is a proposal for the rewrite, and it doesn't replace the other documents until it's agreed. **[Direction]** is where we've said we're heading. **[Idea]** is only a suggestion.*

## The pitch

**The dungeon is a deck, and you choose the order you face it in.** Draw a hand of trouble and treasure, lay it out as a path, and send your party down it. Anything you leave behind comes back stronger. The Keeper is playing against you the whole way, and **you win by beating him**.

It's inspired by *Chronicle: RuneScape Legends*, but you're up against the dungeon instead of another player.

## Two phases [Direction]

1. **The dungeon phase.** Draw cards, choose their order, and travel through them.
2. **The combat phase.** An enemy card starts a fight, which uses a separate combat deck. The fights are being rethought in [Combat ideas](combat-ideas.md).

### Seeing it from the side [Idea]

**You plan with cards, then watch what you made.** Planning looks like a card game, and walking looks like Darkest Dungeon.

1. **Plan.** You set out your cards in order. They stay cards, so you can read them and see what changes what.
2. **Set off.** Your cards turn into a corridor of rooms, seen from the side. You can't change the order now.
3. **Watch.** Your party walks through by themselves, and things happen to them on the way. [Example] Past a Hidden Alcove, into some Skeletons, through an empty room, then more Skeletons.
4. **Fight.** When they meet monsters, the walk stops and you play the fight in the same view, like Slay the Spire. Then they walk on.

**Swapping views shows that your choices are made.** While you see cards, you can change your mind. Once you see rooms, you live with it.

**Combat changes to match.** Seen from the side, there's no room for a grid. Enemies stand in a line of **ranks** instead, and what matters is who can **reach** whom. Most enemies have to be near the front to hit you, and it costs you more to reach past them.

**You can play this now,** in [the row](combat-prototype.md#the-row). It has a first guess at [the rules for ranks](combat-prototype.md#ranks).

**Still to settle**

- **Does [your party](#a-party-direction) stand in ranks too?** *Suggestion: yes. Then where you stand decides who gets hit, and what you can reach.*
- **Should cards say which ranks they reach,** like Darkest Dungeon, or should reaching further only cost more, as it does now? *Suggestion: keep the cost. It uses exertion, which is already the heart of combat.*
- **Should anything break into the walk,** apart from fights and choosing cards? At the moment you can use [your belt](#your-belt-direction) while you walk, which stops you in the next room. *Suggestion: keep it. It's the one way to change your mind, and it's used up.*
- **How many ranks are there, and how many enemies can hit you at once?** Only the front ones can, so a big group is now a long fight more than a deadly one.

## The dungeon phase [Direction]

**A dungeon has several levels.** Three is a starting point, as in the prototype.

**Two decks are shuffled together:**

| Deck | Who builds it | What's in it |
|---|---|---|
| **Dungeon deck** | The game generates it for each dungeon | Mostly monsters and obstacles, with some chests and events |
| **Delve deck** | You do, before you go in | Items from your inventory, events, and obstacles |

**Each level takes several rounds.** In a round:

1. The dungeon fills some of the seven places on the board with [its own cards](#fixed-cards-direction).
2. Draw seven cards from the shuffled deck. Seven is a starting point.
3. Put your cards in the empty places, in the order you want to face them. You don't have to use them all.
4. Your party travels along the row, one card at a time.
5. You gather up the [loot](#loot-lands-in-the-row-direction) lying in the row.
6. Any cards you didn't place stay in your hand. Some kinds [level up](#levelling-up-direction) while they wait.
7. [Threat](#threat-and-exertion-direction) goes up for every card you're still holding.

**The choice:** do I play this now, or hold off and let it grow?

### How long a run takes [Direction]

**A run should take about 30 minutes.** With three levels, that's about 10 minutes each, fights included.

**A level shouldn't end by its deck running out,** because so many cards add more to it. When it did, one playtest reached round 7 on level 1, with 12 fights. That's fine when a fight is one click, but not once each one is a proper combat.

**[Direction] You find a key to go down.** Monsters and obstacles can give you key fragments. Three fragments make a key, which is a card you play to reach the next level.

**The choice:** do I leave as soon as I have the key, or stay and get stronger while threat builds?

**[Idea]** How the key could work:

- **You always get a fragment, instead of having a chance of one.** Every group of monsters you beat and every obstacle you clear gives you one. With luck involved, a bad run of it would make a level drag again. This way, a level is about three challenges long, plus however long you choose to stay.
- **The key goes straight to your hand,** so you never have to wait to draw it.
- **When your party reaches it, you leave.** The dungeon's cards after it are skipped, so you could use it to escape a fixed Ogre. Yours go back to your hand, or it would be a free way to lose monsters.
- **Whatever's left in the deck stays behind,** including your own cards for that level. So going early costs you something.
- **You can't get stuck.** If the deck runs out before you have a key, the way down opens anyway, but threat jumps.
- **On the last level, the key opens the Keeper's door.**

**Fewer, bigger fights.** Ten minutes a level only leaves room for about three proper fights, so [monsters fight in groups](#monster-groups-direction).

### Fixed cards [Direction]

**Some places on the board are already taken, and you can't avoid them.** You don't get to choose everything that happens to you. There might be Skeletons waiting halfway along, whatever you drew.

**You see them before you place your own cards,** so you can plan around them.

**[Example]** A round where the dungeon has taken two places:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| | | **Chasm** | | | **Skeletons** | |

Your camping kit could go just after the Skeletons, and you could [stack your Rope](#stacking-items-on-cards-direction) on the Chasm.

**The first place is always yours.** Nothing can come before the first card, so a fixed card there could never be planned for.

**[Idea]** Making them matter more:

- **They leave less room for your cards.** With two places taken, you can only play five of your seven, so you always have to hold something back.
- **There are more of them on deeper levels,** such as one, then two, then three.

### Obstacles [Direction]

**Every obstacle has two sides: a challenge and a reward.** In the first version of the prototype, they were all challenge, so holding them forever was simply the right thing to do.

**Clearing obstacles is how you answer the Keeper.** He fills the deck with nasty cards as threat rises. Each obstacle you clear lets you add a good card of your own, so you're both pulling the deck your way. The higher the obstacle's level, the better the card.

- **You can say no.** [Idea] Taking a card raises threat, and better cards raise it by more. When they were free, saying no was never the right answer. Every extra card makes the level longer, too.
- **Some obstacles [become something else](#making-the-order-matter-direction) once you're past them.** Cross the Chasm, and its place on the board becomes a Chest. The Chest then does what a Chest always does, so its noise can wake whatever's beside it.
- **You can pack your own.** Put obstacles in your delve deck, and you're choosing to face more danger for a stronger deck.

**[Example]**

| Obstacle | Challenge | Reward |
|---|---|---|
| Chasm | Lose health | Becomes a Chest, and pick a card for the way ahead |
| Iron Door | Bashing it raises threat | Becomes an Open Vault, which improves treasure beside it, and pick a card |
| Flooded Room | Gain Strain | Pick from the treasure under the water |
| Scorched Hall | Lose health | Its fire weakens monsters beside it, and pick a card |

**Both sides grow while you hold it,** so it needs a carrot and a stick.

- **The carrot:** a bigger reward.
- **The stick [Idea]:** hold it for too long, and it blocks your way. At its highest level, it becomes a [fixed card](#fixed-cards-direction). It lands in the row by itself, and you can't move it. You wanted to choose when to face it, and now you can't.

**The choice:** do I face it now, or let it grow and risk losing control of it?

**[Idea]** Getting more out of them:

- **Each obstacle offers different cards,** so which one you want depends on what you need right now.
- **Dealing with a nasty card lowers threat.** It still hurts, but a deck full of them isn't a lost cause.
- **The right tool skips the challenge and keeps the reward,** which makes Rope worth packing.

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

### Merging monsters [Direction]

**Stack monsters of the same kind on top of each other, and they become one bigger encounter.** It doesn't raise their level or add up their strength. Each one you add gives the fight a new modifier, so it's a different challenge, not only a harder one.

**[Example]** What the modifiers might be, once there's a [real combat](combat-ideas.md) to use them in:

| Merged | Becomes | How the fight changes |
|---|---|---|
| 2 Rats | A pack | They take turns, so something's always about to bite |
| 3 Rats | A swarm | Lots of tiny attacks, so stopping one of them hardly helps |
| 2 Skeletons | A patrol | One gets back up unless you beat them both at once |
| 2 Ogres | Brothers | Beat one, and the other flies into a rage |

**Different monsters go side by side, and the same kind goes on top.** [Side by side](#monster-groups-direction), they combine what they're each good at. Merged, they become more of what they already are.

- **It turns a bad hand into a plan.** Three Rats are dull one at a time, but a swarm is something you chose to make.
- **It frees up places, and empties your hand.** That's worth a lot, because it saves you the threat of holding them.
- **You can add to the dungeon's own monsters,** so a fixed Rat could be the start of a swarm.

**The choice:** do I fight them one by one, or all at once on my own terms?

**[Idea]** Getting this right:

- **The loot merges too,** into something you can't get any other way. **[Example]** A swarm leaves a nest.
- **It's one fight, so it gives one [key fragment](#how-long-a-run-takes-direction).** Three separate fights would give you three. Merging is faster, but gets you to the key more slowly.
- **You can see the modifier before you walk,** as with everything else in the row.

**The risk:** if the modifier is weak, merging is a cheap way to get rid of three monsters at once. It has to change the fight enough to make you think twice. The prototype has stand-ins, such as extra Strain, or not being able to push. With those, merging costs less health than fighting side by side, so it can't tell us if the idea is balanced.

**[Open]** What happens when merged monsters have different levels? *Suggestion: it takes the highest.*

### Loot lands in the row [Direction]

**When you beat a monster, its card turns into its loot, right where it stood.** When the round ends, you gather up everything that's lying in the row. Loot belongs to the dungeon, so you can't pack it, only win it.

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

**[Open]** What happens to loot you'd want to use, such as a shield? *Suggestion: you gather it into your hand, and gold and treasure go straight to your pile.* The prototype only has treasure.

### Experience [Idea]

*Only a sketch for now.*

**Beating monsters gives you experience, which you use to level something up,** such as your characters or your cards.

**Why:** a hand full of monsters should feel like a chance, not just bad luck. One playtest began with four monsters. Taking on a fight that big should be worth something.

- **It could go by how hard the fight was,** so hard fights teach you more than easy ones.

**[Open]** What does it level up, and does it last beyond the run?

## Preparing your delve deck [Direction]

**You pack for the trip before you leave, and you live with it.** If you didn't bring enough camping kits for your party to rest, you prepared poorly.

**The choice:** do I pack for safety, or for power?

**It holds items and events,** and you can add [obstacles](#obstacles-direction) too:

| | Items | Events |
|---|---|---|
| What they are | Things from your inventory | Things that happen on the way |
| **[Example]** | Potion, camping kit, rope, lockpicks, a fireproof cloak | Praying to a goddess, or finding a hidden chest |
| When you play one | It may be used up, and gone from your delve deck | **[Open]** |

- **Your inventory is what you own.** Your delve deck is what you chose to bring from it, plus your events.
- **Holding on to an item makes it stronger.** Drink the potion now, or carry it deeper and it'll do more.
- **The dungeon deck can have events too,** but the ones in your delve deck are the kind you want.

**Some items go on top of a card, and some take up a place of their own.** Rope is [stacked on](#stacking-items-on-cards-direction) whatever it helps with. A camping kit or a Treasure Map goes in the row like any other card, and affects its neighbours.

**[Idea]** Making preparation a real choice:

- **Your delve deck has a fixed size.** Every camping kit is a rare item you left at home. Without a limit, you'd pack everything, and your good cards would bury the dungeon's bad ones.
- **It's dealt out evenly across the levels.** Otherwise, you could draw and use most of it on the first one.

### Stacking items on cards [Direction]

**You put some items on top of a card in the row, and they change that card.** You don't wear anything in the dungeon phase. Items here are for changing what's ahead of you, and some of them [come from your party's gear](#your-partys-gear-gives-you-items-direction).

**[Example]** Put a cloak on a Scorched Hall, and the fire hurts you less. Put boots on a Flooded Room, and you stay dry. Put a sword on some monsters, and you start that combat with a buff.

**Stacking on monsters links the two phases.** What you spend in the dungeon phase changes the combat you're about to walk into.

**Once you're past the card, the item is either lost or recycled,** depending on what it is:

- **Lost:** it's used up, and gone.
- **Recycled:** it's shuffled back into the deck, so you can draw it again.

**[Idea]** Why it should work well:

- **It always has a target,** so there's no guessing whether you'll need it later. You can see the problem, and you choose what to spend on it.
- **It doesn't use up a place,** and it works on fixed cards too. The dungeon can still force a card on you, but you decide how to meet it.
- **It can change either side of a card.** Make the challenge easier, or the reward better, or both harder and richer.
- **A card holds as many items as its level.** Without a limit, the best plan could be to pile everything onto the worst card. This way, bigger problems give you more room to solve them.

**The choice:** which card in this row is worth spending an item on?

**The risk:** order could matter less, because items no longer need the right place. [Cards that change their neighbours](#making-the-order-matter-direction) have to make up for it.

**[Idea] The Keeper is a card you can stack on, too,** so some items are worth saving for him.

**[Open]** If you leave a level while a recycled item is still in the deck, do you lose it? *Suggestion: yes. It's one more reason to stay a little longer.*

### Your belt [Direction]

**A few items sit on your belt instead of in your deck,** so they're there whenever you want them. It's the dungeon phase's version of the [belt pouch](items.md#belt-pouch-decided-core-mechanic).

**Why:** drawing is random, and that's fun for finding out what the dungeon throws at you. It's less fun when you packed lockpicks for exactly this door, and never drew them. **Luck picks the problem, and you pick the answer.**

**[Idea]** How it could work:

- **It holds two items,** and you load it before you go in. Only items you [stack on a card](#stacking-items-on-cards-direction) fit.
- **You can use one at any time:** while you're setting out the row, partway along it, or against the Keeper.
- **It doesn't add threat,** because it isn't in your hand.
- **Each one works once, and then it's gone.** That's true even for items that are normally recycled into the deck.
- **You refill an empty slot from your hand,** while you're setting out the row. It stays on your belt until you use it.

**Refilling it is a trade.** Putting lockpicks on your belt gets a card out of your hand, which saves you threat every round, and means you'll have them when you need them. But you only get to use them once more, where in your deck they'd keep coming back.

**Belt or deck?**

| | On your belt | In your deck |
|---|---|---|
| When you have it | Until you use it | When you draw it |
| Holding it | Free | Adds threat every round |
| Levels up | No | Some items do |
| Used | Once, and it's gone | Some items are recycled |
| How many | Two | As many as you pack |

**The choice:** which two problems do I never want to be caught out by?

**The risk:** if the belt has an answer for everything, the dungeon can't surprise you. It has to stay small.

**[Open]** Could the belt be where [your party's gear](#your-partys-gear-gives-you-items-direction) goes? Gear would always be dependable, and it wouldn't crowd out the deck. But a slot for each character is too many for a full party, so you'd choose whose accessories go on it.

### Your party's gear gives you items [Direction]

**Each character has about three accessory slots,** for things like a cloak, a necklace, and boots, as in *World of Warcraft*. Whatever's in them also turns up as an item card in the dungeon phase. **[Example]** If someone's wearing an Ash Cloak, you have an Ash Cloak card to stack on a fire.

**Your delve deck is a combination of the two:** cards from your party's accessories, and cards you pack yourself. This is for later, and the prototype only has the cards you pack.

**It makes one choice matter in both phases.** The best gear for a fight might not be the gear that gets you safely to it.

**The choice:** do I dress for the fight, or for the way there?

**[Idea]** How it could work:

- **Only accessories do this.** Weapons and armour are for combat. A party of three already brings up to nine items this way.
- **You can use each one once per level.** Its card is shuffled in at the start of every level, so gear is dependable, and you never lose it. Supplies you pack, such as rope, are used up for good.

**[Open]**

- Is it once per level, or once per round? *Suggestion: once per level. Once a round, you'd hardly have to think about when to use it.*
- How much of your delve deck comes from accessories, and how much do you pack? Nine accessories on every level could crowd out the dungeon, unless some go on [your belt](#your-belt-direction).
- Does each slot only take one kind of thing, such as a cloak, or can you fill them with anything?
- Do accessories do anything in combat, too?

### Combining cards [Open]

**To think about later:** could you combine cards to level them up? **[Example]** Two level 1 Potions become one at level 2. It'd be another way to grow a card, without paying threat to hold it. It could be the same action as [stacking an item](#stacking-items-on-cards-direction).

## Making the order matter [Direction]

**Cards work together, in three ways:**

- **Neighbours:** a card can change the cards beside it, on both sides.
- **Becoming:** a card you've dealt with turns into something else, and stays in the row until the round ends.
- **Stacking:** [an item goes on top of a card](#stacking-items-on-cards-direction) and changes it.

**An empty place breaks a chain,** so where you leave gaps matters too. A gap isn't free: every place you leave empty is another card in your hand, [adding threat](#holding-cards-direction).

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
- **You see it all before you walk.** The row says what each fight will cost, what you'll gather, and why.

**[Example]** You draw a Chest, a Chasm, and some Skeletons, and you have a Rope to stack.

- **Where does the Chest go?** Its noise wakes more Skeletons if they're beside it, and the Chasm turns into a second noisy Chest once you've crossed it.
- **You only have one Rope.** Stack it on the Chasm to cross safely, or on the Skeletons to surprise them?
- **Leave the Skeletons behind:** this round is easy, but they'll be back, and there'll be more of them.

### Boons and banes [Direction]

**Any place in the row could have something waiting in the background:** a bane, such as a trap, or a boon, such as a shrine. Many have nothing.

**The dungeon rolls for each place on a table,** like a loot table, at the start of every round.

**You can see them before you place your cards,** so you can plan around them.

**[Idea] They only affect you if you leave the place empty.** Put a card there, and it's covered. Good ones follow the same rule as traps, so there's only one to learn.

**[Example]**

| In the background | Kind | If you leave the place empty |
|---|---|---|
| Loose floor | Bane | You have less power in your next fight |
| Tripwire | Bane | Threat goes up |
| Shrine | Boon | You're healed |
| Hidden alcove | Boon | You find some gold |

- **Banes make a gap cost something.** You might still want one to [break a chain](#making-the-order-matter-direction), but it matters which place you leave.
- **Boons make a gap tempting.** Do you rest there, or do you need the place for a card?
- **They make left to right matter.** A trap that weakens you for your next fight is harmless after your last one.

**The choice:** which places do I fill, and what am I willing to walk into?

**You can nudge the table.** Some event cards change the odds instead of doing something straight away. **[Example]** Pray to the Goddess, and you'll see more shrines and fewer traps.

**[Idea]** What could nudge it:

| What | Which way |
|---|---|
| Threat | Every level makes banes more likely, so you can see the dungeon turning on you |
| Prayer, and events like it | Boons become more likely, for the rest of the level |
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

**Some cards could add a place above or below the row,** so you build the dungeon as well as fill it. The row itself stays seven places long.

**[Example]** Play a Corridor on place 3, and a side room opens above it:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| | | *side room* | | | | |
| Rats | Skeletons | Ogre | | | | |

- **A side room gives a card another neighbour.** With one above and one below, a card could have four, so you can build a combination around it.
- **It doesn't split monsters up,** even if the card inside isn't [conductive](#conductive-cards-direction). That's strong, so the room has to cost something.
- **The cost is the Corridor itself.** It's a card you packed instead of something else.

**How it could work, kept simple:**

- **You [stack it](#stacking-items-on-cards-direction) on a place,** so it doesn't use one up.
- **A side room only touches the place it opens from.** Rooms don't join up with each other, or there'd be too much to work out.
- **Your party always goes in,** straight after the place it opens from. Otherwise, it's somewhere to dump monsters you don't want to face.
- **It closes when the round ends.**

**The choice:** which card is worth building a room around?

**The risks:** more places means you hold fewer cards, so threat rises more slowly. There's also more to read in a row that's already busy.

**[Open]** Could the dungeon open side rooms too, with something already waiting inside?

## Levelling up [Direction]

**Cards you hold back can level up, good or bad.** Monsters get more dangerous, and [obstacles](#obstacles-direction) grow on both sides. Chests and your own cards get more powerful, but the good ones can raise [threat](#threat-and-exertion-direction) by more too.

**[Example]** A treasure chest:

| When you open it | What you might find | Threat |
|---|---|---|
| Straight away | Probably something small | A little |
| After holding it back | A better chance of something good | More |

**When a card levels up depends on what kind it is.**

**[Example]**

| Levels up | Cards | Why |
|---|---|---|
| Every round | Skeletons, Chasm | More of them gather while you wait, and the ground keeps crumbling |
| Each time you go down a level | Potion, chest | The deeper you carry it, the more it's worth |
| Never | Rope | It's just a rope |

Each card should say which it is, so you always know what waiting will do.

**[Idea]** Some ways to keep this a hard choice:

- **Cards you hold back stay in your hand,** and you only draw back up to seven. [Holding them raises threat](#holding-cards-direction), so there's no need for a limit on how many you can hold.
- **Monsters could get better as well as worse.** Skeletons you left behind might carry better gear.
- **Leaving cards at the end of a level isn't free.** They follow you down to the next level.
- **The Keeper gets whatever monsters you never faced.** They're waiting for you in the final fight.

## Threat and exertion [Direction]

**Each phase has its own pressure, and its own way to ease it:**

| | Threat | Exertion and Strain |
|---|---|---|
| Comes from | Exploring only | Combat only |
| Goes up when | You [hold cards back](#holding-cards-direction), or you're greedy, such as opening a chest | You overexert yourself in a fight |
| Goes down when | You [sacrifice a good card](#sacrifices-direction), or deal with one of the Keeper's nasty cards | You clear your Strain, such as with a rest card |

**Threat** is a working name for what used to be attention. Fights no longer add to it.

**Avoiding monsters is what gets you in trouble.** You can skip the scary cards, but holding them adds the most threat. Dodge too many, and it builds up fast.

**Winning a fight doesn't lower threat.** We're trying this first. When it did, fights wiped out most of the threat you'd built up, and one playtest finished a whole level on 5 out of 100. Now threat mostly climbs, so it's a clock: how much can you get done before he comes?

**The choice:** do I fight this now, or skip it and be in a worse spot later?

### Holding cards [Direction]

**Every card you hold at the end of a round adds threat, and bad ones add more.** This replaces a flat amount each round, which seemed to come from nowhere. Now you can look at your hand and see what's coming.

**[Example]**

| Card you're holding | Threat each round |
|---|---|
| Any good card | 1 |
| Monster or obstacle, level 1 | 2 |
| Monster or obstacle, level 2 | 4 |
| Monster or obstacle, level 3 | 6 |

- **It pushes you to face things.** Clearing an obstacle also stops it adding threat.
- **It stops you hoarding good cards.** Growing one is an investment you pay for every round.
- **Deeper levels get tenser by themselves.** Fixed cards take up places, so you're forced to hold more.

**The choice:** is this card worth what it costs to keep?

### Sacrifices [Direction]

**Give up a good card to lower threat.** It replaces cards that simply lowered threat, such as spring water, which never asked you to decide anything. A party that's too hurt to fight still has a way out, but it has to lose something.

**[Idea]** How it could work, and how to make it a real sacrifice:

- **Place a good card face down.** When the party reaches it, it's destroyed. It uses up a place, and higher-level cards lower threat by more.
- **Whatever you give up goes to the Keeper,** and makes him stronger. You're putting him off, but arming him for later. The prototype does this, with the same boost for every kind of card.
- **He could use the card itself.** Give him a sword and his attacks get sharper. Give him a potion and he heals.
- **Or it only happens at altars,** which each want a certain kind of card.

**The choice:** what am I willing to lose, and do I want him to have it?

### Threat levels and the Keeper [Direction]

**Threat has five levels, evenly spaced:**

| Level | What happens |
|---|---|
| 1 to 4 | The dungeon adds more nasty cards to the deck |
| 5 | Threat is full. Everything stops, and **you fight the Keeper straight away** |

- **Beating the Keeper wins the dungeon,** whenever you do it. If threat never fills, he's waiting at the end of the last level.
- **He's a very hard fight,** and you don't want it before you're ready. Beating him early should feel like a miracle: a sign of real skill, a deck that works together, and some luck.
- **You can't go back down a level.** Once threat reaches a level, it never drops below it again. **[Example]** Reach level 1 at 20 threat, and 20 is the lowest it can go. So you're always trying to stay inside the level you're in, and every line you cross counts.
- **Lowering threat doesn't take the nasty cards out.** You have to face them. The damage is done, but you've put off the Keeper, so it's always worth doing.
- **You're buying time to get stronger.** The longer you keep threat down, the more you get out of the good cards in your delve deck before you face him.

**The choice:** do I spend this round getting stronger, or keeping him away?

### Choosing your Keeper [Direction]

**There are several Keepers, and you pick which one to go after.** You know who's down there before you pack, so you can build your delve deck and your party to beat them. Their dungeon is full of their own kind of trouble.

**[Example]**

| Keeper | What's in their dungeon | How the fight might go |
|---|---|---|
| The Bone King | Skeletons, open graves | He keeps raising the dead, so you need to hit whole groups |
| The Drowned Abbess | Flooded rooms, rusted gear | She slows you down, so your big attacks take longer |
| The Furnace | Scorched halls, fire traps | One huge attack, coming from a long way off |

**[Idea]** Each Keeper could have loot you can't get anywhere else, so there's a reason to go after all of them.

### Affixes [Direction]

**You choose how hard to make it.** Affixes are extra rules that make a dungeon harder, and the harder you make it, the better the loot. It's like Heat in *Hades*, or Mythic+ in *World of Warcraft*.

**[Example]**

| Affix | What it does | Difficulty |
|---|---|---|
| Restless | Cards that grow every round start a level higher | 1 |
| Cursed | Each threat level adds three nasty cards instead of two | 1 |
| Watched | Every card you hold adds 1 more threat | 2 |
| Crowded | One more fixed card every round | 2 |
| Famine | Healing is halved | 2 |
| Furious | The Keeper hits harder | 3 |

**The choice:** how much harder can I make this, and still win?

**[Idea]** Affixes should change how you play, not just make numbers bigger. Crowded changes how you plan a row, which is more interesting than the Keeper hitting harder.

### The Keeper's chest [Direction]

**Beat the Keeper, and you open a huge chest with all your loot from the dungeon.** It should be the best moment of a run: one thing after another bursting out, like a chest in *Vampire Survivors*.

- **The harder the dungeon, the better the chest.**
- **[Idea] Some of the treasure you gather on the way down adds to it.** So being greedy raises threat now, and pays off at the end.
- **[Idea] Leave early, and you only keep your gold.** The big chest is only for beating the Keeper.

### Exertion and rest [Direction]

**Exertion stays as it is.** Overexerting gives you Strain cards, which stay in your deck until you clear them, and five of them become Exhaustion. [Combat](combat.md#exertion-direction) has the rules.

**Rest cards, such as camping kits, go in your [delve deck](#preparing-your-delve-deck-direction),** along with anything else that clears Strain. Pushing too hard in fights means you need to have packed enough of them.

**[Idea]** How they could work together:

- **Greed leads to fights, and fights lead to rest.** A chest raises threat and wakes monsters, the fight leaves you with Strain, and resting uses up a card you could have spent on something else.
- **Leaving a monster behind can be a plan.** It'll be a harder fight, but it'll leave better loot.
- **The nasty cards are the Keeper's,** so threat is how he plays against you.
- **He's no weaker early on,** or rushing him would be the best way to win. Only what you do changes him, such as the [cards you sacrifice](#sacrifices-direction) and the monsters you never faced.
- **You could let threat fill on purpose.** If your party is as strong as it's going to get, fight him now, before you're worn down.

## How it fits what we already have [Idea]

- **What you pack goes in your delve deck.** Rope, lockpicks, torches, and rations are item cards. Your gear is still your combat deck, and [some of it gives you item cards too](#your-partys-gear-gives-you-items-direction).
- **Dead adventurers become cards.** Their corpse joins that dungeon's deck, with their gear on it.

## A party [Direction]

You send in a party instead of one adventurer, for more interesting combat builds.

**[Idea]** Three adventurers could bring about five cards each to one shared combat deck. Three full decks of 12 would be 36 cards, and you'd rarely draw the one you built around.

## What we'd keep from the first game [Direction]

**Keep the engine, and drop the tile exploring.** What's worth keeping is mostly *how* the first game works, not its exact combat rules. Those are still [being rethought](combat-ideas.md).

**Keep:**

| What | Why it still fits |
|---|---|
| [Content in Lua](content.md) | Dungeon cards, obstacles, tools, and Keepers can be written the same way as cards and enemies are now. Mistakes are caught as the game starts, and scripts can't break a replay |
| [Auras](auras.md) | They're how the two phases talk to each other. See below |
| The same seed always gives the same run, and everything that happens is an event | Both phases need this, and it's what makes recorded runs possible |
| Trying a card on a copy of the fight, to show exactly what it would do | The row's preview makes the same promise: you always see what's coming |
| [Playing without a screen](tech.md), and scenarios that check each rule | Every new rule can be tested the same way |

**Keep, but change:**

| What | What has to change |
|---|---|
| The combat engine: decks, exertion, Strain, and negative cards | It only knows about one of you. A [party](#a-party-direction) needs health and auras for each hero |
| Enemies that repeat a plan | [Timers](combat-ideas.md#timers-idea) would mean each step says when it lands, not only what it does |
| Gear that's made of cards, classes, and techniques | Each hero brings fewer cards |
| Attention | It becomes [threat](#threat-and-exertion-direction) |

**Drop:** exploring tile by tile, along with floor maps, packs that wander, line of sight, and automatic exploring.

**[Open]** Rummaging and weight. Both came from carrying a pack around. The delve deck and [your belt](#your-belt-direction) might do their jobs now.

### Auras join the two phases [Idea]

**Whatever happens in the row becomes an aura as the fight starts.** Combat never needs to know about rows, neighbours, or traps. It only asks who has which aura, which is what auras were made for. Catching someone asleep already works this way: they start the fight Surprised.

**[Example]**

| In the row | As the fight starts |
|---|---|
| A fire beside the monster | It's Burning |
| A Flooded Room beside it | It's Soaked, so it can't burn |
| A swarm of [merged](#merging-monsters-direction) Rats | They have a Swarm aura, with its own rules |
| You left a Loose Floor uncovered | You're Off balance |
| A noisy chest beside it | It's awake, and acts first |

A new dungeon card then only has to say which aura it gives, in Lua, and the combat rules don't change.

**You can play this now.** [The row](combat-prototype.md#the-row) lists which auras the prototype uses.

## Trying it out

**There are two ways to play it.**

- **[The row](combat-prototype.md#the-row)** joins the dungeon phase to the first game's combat, with one hero. Run `mise run web`, and choose a dungeon that starts with "The row". Use this to see how exploring and fighting affect each other.
- **The paper prototype** is only the dungeon phase, with stand-ins for fights. It's quicker for trying out ideas about the row itself.

**The paper prototype** is in `prototypes/delve/index.html`. Open the file in a browser to play. It's throwaway, and shares nothing with the real rules in `sim/`.

- **It uses the suggestions in this pitch,** so playing it is a way to test them. Under "Change the numbers", you can try others.
- **It's only half the game.** Fights are a stand-in for the combat phase, as explained below.
- **Every card and number in it is an [Example].** They've only been checked enough to know a dungeon can be won.
- **Its tests** run with `bun test prototypes/delve`.

**What's real, and what's a placeholder, in the paper prototype**

| We're testing this | This is only a placeholder |
|---|---|
| Choosing an order, and what to hold back | Which cards there are, and what each one does |
| Threat, and what makes it rise and fall | Every number |
| Finding a key, and choosing when to leave | Strength, power, and losing health in one click |
| What an empty place does, and what shifts the odds | How likely boons and banes are, and how strong |
| Cards that change each other, and what they become | How many cards work together, and how strongly |
| Which monsters you fight, and which fight together | How a fight plays out, the Keeper's included |

**In the real game, walking into monsters starts a proper combat,** played with your equipment and combat deck. The dungeon phase decides who you fight, how strong they are, and what shape you're in when you get there. So how hard fights are in the paper prototype says nothing about how hard they'll be.

**Lessons that should carry over**

- **Threat shouldn't go away by itself.** If something you'd do anyway lowers it, you never have to think about it.
- **High threat has to be scary.** If it isn't, there's no reason to turn anything down. **[Idea]** It could make monsters stronger.
- **Threat has to rise more slowly once it can't drop below its level.** Every mistake now lasts for the whole run.

**What to look for when the row and real fights are joined**

- Do you set out the row differently, knowing you have to play the fights?
- Can you feel what the row did once you're in a fight, or is it lost among everything else?
- Does a bad fight change how you play the next row?
- Is it worth making noise in a fight, now that it's threat?
- How long does a fight take, next to setting out a row? Do they get in each other's way?
- Does watching yourself walk make the row feel like a place? Do you start hurrying through it after a few rounds?
- Do you use your belt while you walk, or forget it's there?
- Do you care who's in which rank? Do you push, drag, or kill to decide who can hit you?
- Is a big merged group scary, or do most of them only wait their turn?

**What to look for in the row**

- Do you ever find a combination of cards that feels clever?
- Do you move cards around before you walk, to see what changes?
- Can you see why a fight costs what it does, or is there too much to read?
- Do you merge monsters because it sounds fun, or only to empty your hand?
- What do you keep on your belt? Does it make draws feel fairer, or the dungeon too predictable?
- Do you ever leave a place empty for a boon, or put up with a bane to keep a gap?
- Is praying worth the place it takes? Do you play it early?
- Do you notice the row getting nastier as threat climbs?
- Do you use a conductive card to link monsters on purpose, or does it feel like a trap?
- Do you ever want to break a chain? Do you leave gaps to do it, and does the extra threat make you think twice?
- Do you save items for the right card, or stack them on the first thing they fit?
- Do you ever hold a card back on purpose, hoping it grows?
- Are obstacles worth facing now, or do you still hold on to them?
- How many rounds does a level take, and how many fights are in it?
- Do you ever put monsters together on purpose?
- Once you have the key, do you leave straight away, or stay?
- Do you ever turn down a card for the deck? Would you pack your own obstacles?
- Do you feel threat closing in? Is there still enough you can do about it?
- Does a sacrifice hurt, or is it just a way to get rid of spare cards?
- Can you always see why threat went up?
- Do you run out of rest, and does that feel like your own fault?
- Did knowing the Keeper change what you packed?
- Were you tempted to add another affix? Did opening the chest feel worth it?

## Open questions [Open]

**The big ones**

1. **How does threat become something you feel?** Fights [no longer lower it](#threat-and-exertion-direction), so now it climbs. But crossing a level only shuffles cards into the deck, so you hardly notice it happen. *Suggestion: each threat level makes [banes](#boons-and-banes-direction) more likely.*
2. **What makes left to right matter, and not only who's beside whom?** Most neighbour effects work both ways, so about half of all rows cost the same to walk backwards. *Suggestion: keep both-sided effects, and add a few things that only change what comes after them, such as [traps](#boons-and-banes-direction) that weaken you for your next fight.*
3. **What do neighbour effects do in a real combat?** "4 weaker" only makes sense while fights are one number. *Suggestion: each one gives someone [an aura as the fight starts](#auras-join-the-two-phases-idea). You can try this in [the row](combat-prototype.md#the-row).*

**Smaller ones**

4. **Can exploring give you Strain?** Exertion is [meant to come from combat only](#threat-and-exertion-direction), but a Flooded Room gives you Strain. *Suggestion: no. Let obstacles cost health, threat, or cards.*
5. **Does an item stacked on one monster help against its whole group?** *Suggestion: yes, because it's one fight.*
6. **What's gold for,** and what do you bring home from a run besides the Keeper's chest?
7. **What do you lose if the party dies?** *Suggestion: your loot and whatever you packed, and [their corpses join the dungeon's deck](#how-it-fits-what-we-already-have-idea).*
8. **Can you leave with your loot without beating the Keeper?** *Suggestion: yes, but only between levels, and it doesn't count as a win.*
9. **Is treasure still heavy?** Weight is how [greed has a price](../DESIGN.md#the-spirit-of-the-game) at the moment, and nothing here replaces it yet. *Suggestion: drop weight, and let threat be the price.*
10. **How does a deeper level feel different,** besides more fixed cards and stronger monsters?
11. **How far can a card level up?** *Suggestion: twice.* It also sets how many items a card can hold.
12. **How big is your delve deck, and how is it spread across the levels?** *Suggestion: 15 cards, dealt five to a level. With 12 dungeon cards, a level starts with 17.*
13. **Is a [lost item](#stacking-items-on-cards-direction) gone for the run, or for good?** *Suggestion: for good, so you have to find or buy another.*
14. **What is an event, and what happens after you play it?** Praying is the first real one: it takes a place in the row, and changes [what the dungeon rolls](#boons-and-banes-direction) from then on. *Suggestion: that's what makes an event different from an item. It changes the dungeon, not one card. It's done for this run once you play it, but you can bring it again on the next.*
15. **Does a party share one exertion bar,** or does everyone have their own? The same goes for Strain and Exhaustion.
16. **Where do fixed cards come from?** *Suggestion: each dungeon has its own set, separate from its deck.*
17. **Can you turn on any affix from the start, or do you unlock them?** *Suggestion: unlock more each time you beat a Keeper, so a new player isn't choosing from a long list.*
