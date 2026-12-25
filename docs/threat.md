# Threat and the Keepers

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers how the dungeon notices you, what that does, and the Keeper at the end of every run.*

**Threat is how much the dungeon has noticed you.** It takes the place of a timer, but you decide how fast it goes. When it's full, the Keeper comes for you.

## Threat and exertion [Direction]

**Each half of the game has its own pressure:**

| | Threat | Exertion and Strain |
|---|---|---|
| Comes from | Exploring, and a few things you can choose to do in a fight | Combat, and breaking [Thin air's challenge](board.md#challenges-direction) |
| Goes up when | You [hold cards back](#holding-cards-direction), you're greedy, such as opening a vault, or you use something [loud](#threat-from-fights-decided) | You overexert yourself in a fight |
| Goes down when | You [sacrifice a good card](#sacrifices-open) | You hold back in a fight, for exertion, or [rest](dungeon.md#resting-direction), for Strain |

- **Avoiding monsters is what gets you in trouble.** You can skip the scary cards, but holding them adds the most threat.
- **Nothing is hidden or random.** You always see your threat, and how much something will add before you do it.
- **It never punishes you for doing badly.** Being hurt doesn't raise it.

**Winning a fight doesn't lower threat.** When it did, fights wiped out most of what you'd built up, so you never had to think about it. Now it's a clock: how much can you get done before he comes?

**The choice:** do I fight this now, or skip it and be in a worse spot later?

### Threat from fights [Decided]

**Fighting doesn't add threat by itself. Some things you use in a fight do,** as a price for using them. It's a way to balance something strong, and never a tax on having a fight, however long it goes on.

**[Direction]** Only some cards are loud, such as heavy hammer blows. Most add nothing, or you'd pay for every card twice.

### Holding cards [Direction]

**Every card you hold at the end of a round adds threat, and bad ones add more.** You can look at your hand and see what's coming.

**[Example]**

| Card you're holding | Threat each round |
|---|---|
| Any good card | 1 |
| Monster or terrain, level 1 | 2 |
| Monster or terrain, level 2 | 4 |
| Monster or terrain, level 3 | 6 |

Levels that [came from threat](#threat-makes-monsters-worse-direction) don't count.

- **It pushes you to face things.**
- **It stops you hoarding good cards.** Growing one is an investment you pay for every round.

**The choice:** is this card worth what it costs to keep?

## Threat levels [Direction]

**Threat has five levels, evenly spaced. Each one changes something you can see:**

**[Example]**

| Threat | What changes |
|---|---|
| 20 | [Ogres turn up](#threat-decides-who-you-meet-direction) |
| 40 | Every monster is at least level 2 |
| 60 | Every group is one bigger |
| 80 | Every monster is level 3 |
| 100 | Everything stops, and **you fight the Keeper straight away** |

- **Each level also shuffles in a few of the Keeper's own cards,** including his Hound.
- **You can't go back down a level.** Reach 20, and it never drops below 20 again. So every line you cross counts.
- **If threat never fills,** the Keeper is waiting at the end of the last level.

**High threat has to be scary.** If it isn't, there's no reason to turn anything down.

### Threat decides who you meet [Direction]

**While the dungeon hasn't noticed you, you only meet its weaker monsters. The dangerous ones turn up as threat climbs.** That goes for the ones you draw, and the ones [the dungeon adds](board.md#the-dungeons-own-monsters-direction).

- **It gives a run a shape.** It starts gently, and you can feel it turn.
- **It never happens at the same level as [making monsters worse](#threat-makes-monsters-worse-direction),** or it would jump too much at once.
- **Staying quiet costs you something.** Weak monsters are worth less [danger](board.md#danger-decided), so prizes and [experience](talents.md#experience-decided) come more slowly.
- **Guards are different.** You chose to go past them, and you saw them on the map.

*Ogres are the only ones who wait for this so far, because there are only three kinds of monster to draw.*

**The choice:** do I stay unnoticed, or go looking for something worth fighting?

### Threat makes monsters worse [Direction]

**After that, each threat level makes every monster worse.** It takes turns between [the two things that make them dangerous](board.md#monsters-direction): what they can do, and how many there are.

- **It's every monster,** including the ones in your hand and the ones you haven't drawn yet.
- **It starts from the next round,** so a board you've planned never changes while you walk it.
- **It never makes a monster cost more to hold.** Otherwise, being noticed would get you noticed.
- **It doesn't add damage.** Bigger numbers would only make the same fight take longer.
- **They're worth more [danger](board.md#danger-decided) too,** so staying noticed is a gamble, and not only a punishment.

### Threat on the map [Idea]

**When threat crosses a level, places you haven't reached get nastier, and you watch it happen.** The Keeper could be on [the map](dungeon.md#the-map-direction) too. Each level brings him a step closer, and when it's full, he's caught you. So you'd see him coming, instead of watching a number go up.

## Sacrifices [Open]

**Give up a good card to lower threat.** You place it face down, and it's gone when you reach it. Whatever you give up goes to the Keeper, and makes him stronger. So you're putting him off, but arming him for later.

**[The core game](core.md#what-it-leaves-out) says threat should only go up, so this may have to go.** *Suggestion: take it out, and see if you miss it. If you're too hurt to fight, a [rest](dungeon.md#resting-direction) should be the way out.*

## The Keeper [Decided]

**The Keeper is the boss at the end of a run.** There are several, you choose which one to go after, and beating him wins the run. "Keeper" is only the name for that role, so each one is a different character with a dungeon of their own.

**[Direction]** How he fits into a run:

- **He's a very hard fight,** and you don't want it before you're ready. Beating him early should feel like a miracle.
- **It's a real fight with no special rules,** so a great build can beat him however he arrives.
- **He brings the monsters you're still holding.** [He could bring your terrain too](board.md#what-the-keeper-brings-idea).
- **He's a card on the last board,** in the last place, and you can build around him like any other fight.
- **He's no weaker early on,** or rushing him would be the best way to win.
- **You can let threat fill on purpose.** If you're as strong as you're going to get, fight him now, before you're worn down.

### Choosing your Keeper [Direction]

**Their dungeon is full of their own kind of trouble,** so you know what you're planning for.

**[Example]**

| Keeper | What's in their dungeon | How the fight might go |
|---|---|---|
| The Bone King | Skeletons, Heavy silence, and spikes | He keeps raising the dead, so you need to hit whole groups |
| The Drowned Abbess | Thin air, and rotten floors | She fills your deck with Strain |
| The Furnace | Blood in the air, and tripwires | One huge attack, coming from a long way off |

*The three dungeons play much the same for now. They need monsters, events, and terrain of their own.*

## Open questions [Open]

1. **Can you feel threat rising?** *Suggestion: play it now that the first level brings new monsters. If it still isn't enough, make it change [the map](#threat-on-the-map-idea), where you can't miss it.*
2. **How fast should threat climb?** *Suggestion: a careful player should just about reach the stairs on the last level before he comes.*
3. **Is there still something to be greedy about?** Opening a vault is the only thing you can choose that adds threat, apart from holding cards. *Suggestion: [events](board.md#events-idea) and [curios](board.md#curios-idea) should bring more.*
