# Threat and the Keepers

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how the dungeon notices you, what that does, and the Keeper at the end of every run.*

**Threat is how much the dungeon has noticed you.** It takes the place of a timer, but you decide how fast it goes. When it's full, the Keeper comes for you.

## Threat and exertion [Direction]

**Each phase has its own pressure, and its own way to ease it:**

| | Threat | Exertion and Strain |
|---|---|---|
| Comes from | Exploring, and a few things you can choose to do in a fight | Combat only |
| Goes up when | You [hold cards back](#holding-cards-direction), you're greedy, such as opening a chest, or you use something [loud](#threat-from-fights-decided) | You overexert yourself in a fight |
| Goes down when | You [sacrifice a good card](#sacrifices-direction), or deal with one of the Keeper's nasty cards | You hold back in a fight, for exertion, or [rest](dungeon.md#resting-direction), for Strain |

- **Avoiding monsters is what gets you in trouble.** You can skip the scary cards, but holding them adds the most threat. Dodge too many, and it builds up fast.
- **Nothing is hidden or random.** You always see your threat, and how much something will add before you do it.
- **It never punishes you for doing badly.** Being hurt, or low on supplies, doesn't raise it.

**Winning a fight doesn't lower threat.** We're trying this first. When it did, fights wiped out most of the threat you'd built up, and one playtest finished a whole level on 5 out of 100. Now threat mostly climbs, so it's a clock: how much can you get done before he comes?

**The choice:** do I fight this now, or skip it and be in a worse spot later?

### Threat from fights [Decided]

**Fighting doesn't add threat by itself. Some things you use in a fight do,** as a price for using them. It's a way to balance something strong, and never a tax on having a fight, however long it goes on.

**[Direction]** Only some cards are loud, such as heavy hammer blows. Most add nothing, or you'd pay for every card twice.

[The prototype](combat-prototype.md#the-row) lists what adds threat now.

### Holding cards [Direction]

**Every card you hold at the end of a round adds threat, and bad ones add more.** This replaces a flat amount each round, which seemed to come from nowhere. Now you can look at your hand and see what's coming.

**[Example]**

| Card you're holding | Threat each round |
|---|---|
| Any good card | 1 |
| Monster or obstacle, level 1 | 2 |
| Monster or obstacle, level 2 | 4 |
| Monster or obstacle, level 3 | 6 |

Levels that [came from threat](#threat-makes-monsters-worse-direction) don't count.

- **It pushes you to face things.** Clearing an obstacle also stops it adding threat.
- **It stops you hoarding good cards.** Growing one is an investment you pay for every round.
- **The dungeon gets tenser the further you go.** Fixed cards take up places, so you're forced to hold more.

**The choice:** is this card worth what it costs to keep?

### Threat on the map [Idea]

**[The map](dungeon.md#the-map-direction) gives threat more to do.** Right now it's easy to forget until it's high.

- **It's what makes you face things.** You no longer have to beat anything to go down, so the price of holding cards is what stops you from walking past them.
- **It's a price you can put on a path.** A dangerous or greedy way can raise threat, and you see how much before you choose.
- **It changes what's ahead.** When threat crosses a level, places you haven't reached get nastier, and you watch it happen.
- **The Keeper could be on the map too.** Each threat level brings him a step closer, and when it's full, he's caught you. So you'd see him coming, instead of watching a number go up.

**The choice:** is that place worth being noticed for?

*In the prototype, [the map](combat-prototype.md#the-map) only has the first two. Opening a vault adds threat, and the map says how much.*

### Sacrifices [Direction]

**Give up a good card to lower threat.** It replaces cards that simply lowered threat, such as spring water, which never asked you to decide anything. If you're too hurt to fight, you still have a way out, but you have to lose something.

**[Idea]** How it could work, and how to make it a real sacrifice:

- **Place a good card face down.** When you reach it, it's destroyed. It uses up a place, and higher-level cards lower threat by more.
- **Whatever you give up goes to the Keeper,** and makes him stronger. You're putting him off, but arming him for later. The prototype does this, with the same boost for every kind of card.
- **He could use the card itself.** Give him a sword and his attacks get sharper. Give him a potion and he heals.
- **Or it only happens at altars,** which each want a certain kind of card.

**The choice:** what am I willing to lose, and do I want him to have it?

### Threat levels [Direction]

**Threat has five levels, evenly spaced:**

| Level | What happens |
|---|---|
| 1 to 4 | Every monster [gets worse](#threat-makes-monsters-worse-direction), and the dungeon adds more nasty cards to the deck. **[Idea]** It also makes [banes](dungeon.md#boons-and-banes-direction) more likely |
| 5 | Threat is full. Everything stops, and **you fight the Keeper straight away** |

- **If threat never fills,** the Keeper is waiting at the end of the last level.
- **You can't go back down a level.** Once threat reaches a level, it never drops below it again. **[Example]** Reach level 1 at 20 threat, and 20 is the lowest it can go. So you're always trying to stay inside the level you're in, and every line you cross counts.
- **Lowering threat doesn't take the nasty cards out.** You have to face them. The damage is done, but you've put off the Keeper, so it's always worth doing.
- **You're buying time to get stronger.** The longer you keep threat down, the more you get out of the good cards in your delve deck before you face him.

**The choice:** do I spend this round getting stronger, or keeping him away?

### Threat makes monsters worse [Direction]

**Each threat level makes every monster in the dungeon worse, in a way you can see.** It takes turns between [the two things that make them dangerous](dungeon.md#levels-and-groups-direction): what they can do, and how many there are.

**[Example]**

| Threat | What changes |
|---|---|
| 20 | Every monster is at least level 2 |
| 40 | Every group is one bigger |
| 60 | Every monster is level 3 |
| 80 | Every group is one bigger again |

- **It's every monster,** including the ones in your hand and the ones you haven't drawn yet.
- **It starts from the next round,** so a row you've planned never changes while you walk it.
- **It never makes a monster cost more to hold.** You only pay for levels it gained while you held it. Otherwise, being noticed would get you noticed.
- **It doesn't add damage.** Bigger numbers would only make the same fight take longer.
- **Better monsters leave better things behind,** so staying noticed is a gamble, and not only a punishment.

**The choice:** do I calm things down, or stay noticed for what the harder monsters leave behind?

### Threat decides who you meet [Idea]

**While the dungeon hasn't noticed you, you only meet its weaker monsters. The dangerous ones turn up as threat climbs.** That goes for the ones you draw, and the ones [the dungeon adds](row.md#what-the-dungeon-adds-idea).

**Why:** an Ogre should be close to an elite. But in [The Descent](combat-prototype.md#the-descent), about 1 first board in 4 has two of them, before you've done anything to be noticed.

**[Example]** With no threat, you meet Rats and Skeletons. Ogres join them at the first threat level, and worse things later.

- **It gives a run a shape.** It starts gently, and you can feel it turn.
- **It works with [making monsters worse](#threat-makes-monsters-worse-direction).** One decides who's there, and the other how bad they are. *Suggestion: don't let both happen at the same level, or it'll jump too much at once.*
- **Staying quiet should cost you something.** Weak monsters are worth less [danger](row.md#danger-idea), so prizes and [experience](talents.md#experience-idea) come more slowly.
- **Guards are different.** You chose to go past them, and you saw them on the map.

**The choice:** do I stay unnoticed, or go looking for something worth fighting?

## The Keeper [Decided]

**The Keeper is the boss at the end of a run.** There are several, you choose which one to go after, and beating him wins the run. "Keeper" is only the name for that role, so each one is a different character with a dungeon of their own.

**[Direction]** How he fits into a run:

- **He's a very hard fight,** and you don't want it before you're ready. Beating him early should feel like a miracle: a sign of real skill, a deck that works together, and some luck.
- **The nasty cards are his,** so threat is how he plays against you.
- **It's a real fight with no special rules,** so a great build can beat him however he arrives.

**[Idea]** Getting him right:

- **He's no weaker early on,** or rushing him would be the best way to win. Only what you do changes him, such as the [cards you sacrifice](#sacrifices-direction) and the monsters you never faced.
- **He could bring the grounds you're holding,** as well as the monsters. [The row](row.md#the-keepers-ground-idea) explains how that lets you shape the fight.
- **You could let threat fill on purpose.** If you're as strong as you're going to get, fight him now, before you're worn down.

### Choosing your Keeper [Direction]

**There are several Keepers, and you pick which one to go after.** You know who's down there before you pack, so you can choose your gear and build your delve deck to beat them. Their dungeon is full of their own kind of trouble.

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

### Relaxed mode [Idea]

Threat never brings the Keeper early, so he always waits at the end of the last level. Everything else about threat still works. It's there for anyone who wants it, but the game is designed around him coming for you.

## Greed, fights, and rest [Idea]

- **Greed leads to fights, and fights lead to rest.** A chest raises threat and wakes monsters, the fight leaves you with Strain, and resting costs you a card or more threat.
- **Leaving a monster behind can be a plan.** It'll be a harder fight, but it'll leave better loot.

## Open questions [Open]

1. **Can you feel threat rising?** Nasty cards, more banes, and harder hits weren't enough. Now each level [makes every monster worse](#threat-makes-monsters-worse-direction). *Suggestion: play with that first. If it still isn't enough, make it change [the map](#threat-on-the-map-idea), where you can't miss it.*
2. **Can you turn on any affix from the start, or do you unlock them?** *Suggestion: unlock more each time you beat a Keeper, so a new player isn't choosing from a long list.*
3. **Should each round on a path add a little threat by itself?** We took out a flat amount each round, because it seemed to come from nowhere. On the map, you'd see it before you chose the path. *Suggestion: not at first. Holding cards already makes a long path cost more, so see if that's enough.*
4. **How fast should threat climb, now that [levels are longer](dungeon.md#how-long-a-run-takes-direction)?** You hold cards for more rounds, so it could fill too early. *Suggestion: work it out by playing the prototype's map. A careful player should just about reach the stairs on the last level before he comes.*
5. **What does beating every Keeper lead to?** Is there an ending, or only harder affixes?
