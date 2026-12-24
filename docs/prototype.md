# First prototype [Idea]

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers what to build first, and what it needs to prove.*

**Start with the row and the fights, and find out if they belong together.** Everything else can wait until they're fun by themselves.

| Part | Where it is |
|---|---|
| **The row** | Built. [The prototype](combat-prototype.md#the-row) has three dungeons following [The dungeon](dungeon.md) and [Threat and the Keepers](threat.md), plus [The Trial](#next-building-your-own-fights-idea) and [The Descent](combat-prototype.md#the-descent). Each level has [a map](combat-prototype.md#the-map) |
| **Combat** | Built, following [Combat](combat.md). Enemies have [clocks](combat-prototype.md#clocks), and your own attacks don't yet |
| **Talents** | [Built](combat-prototype.md#remembering), with [keystones, majors, and minors](talents.md#keystones-majors-and-minors-direction). The Striker is finished. The other keystones only have their cards |
| **Gear** | Not started. It comes [after talents](core.md#what-to-test-first) |
| **The town** | Not started |

## Still to build in combat

- **[Your own slow attacks](combat.md#your-own-slow-attacks-direction),** but only if enemies' clocks are fun. Play with those first.

## Still to build in the row

- [Threat changing the map](threat.md#threat-on-the-map-idea), and the Keeper moving across it
- Packing your own delve deck
- [Affixes](threat.md#affixes-direction), and [the Keeper's chest](treasure.md#the-keepers-chest-direction)
- Something to spend gold on

## Next: building your own fights [Idea]

**A small test of [the row's new ideas](row.md).** It has to answer one question: can one hand make a safe plan and a greedy one, and do you want both?

**It's a fourth dungeon, called The Trial,** so the other three and their recorded runs keep working. It has one level with the Bone King at the end, and nothing waiting in the background.

**What's in it:** three [grounds](row.md#grounds-idea), one [prize](row.md#prizes-idea), and [arriving tired](row.md#arriving-tired-idea). It leaves out echoes, events, and the Keeper bringing the grounds you're holding.

### The numbers [Example]

Where there are three numbers, they're for levels 1, 2, and 3.

| Card or rule | You | Them |
|---|---|---|
| Heavy silence | An attack card hits 1, 2, or 3 harder for each turn you've held it | Slow attacks hit 3, 5, or 7 harder for each turn they wind up. Quick ones hit 1, 2, or 3 harder for each turn the fight has lasted |
| Blood in the air | Your attacks do 1, 2, or 3 more for each quarter of your health you've lost | The same for them |
| Thin air | You recover 1, 2, or 3 less breath a turn | Slow attacks take a turn longer |
| Arriving tired | You start with 3 exertion | |
| Prize | 1 memory at [danger](row.md#danger-idea) 3, 2 at 5, and 3 at 7 | |

- **The deck has 7 monsters, 6 grounds, and 5 prizes.** About 7 in 10 first hands have all three.
- **Holding a ground adds as much threat as holding a monster.**
- **A ground with no fight beside it goes back in the deck at the same level.**
- **Merged monsters count for as much danger as if they were side by side.**

**Why these three grounds:** only the Striker is finished, so we can't compare builds yet. Each of these should be worth something different depending on the fight it's beside. Thin air should help a Striker against an Ogre, and hurt them against Rats. Narrow passage can wait, because it changes who can reach whom, which is used all over combat, and it has nothing that could grow.

### The steps

Each new rule gets a scenario, and `mise run check` passes after every step.

1. **Add the dungeon and the two kinds of card.** The code already uses "ground" for what's in the background, so these are `terrain` there.
2. **Give out the row's auras before enemies choose their first attack.** They come just after it now, which is too late for Thin air and arriving tired. The scenarios we have should all still pass, unchanged.
3. **Add arriving tired,** for when there's no gap since your last fight.
4. **Add the three grounds,** as auras, so combat still knows nothing about the row. A ground counts for everyone in the fight, and not only for the monsters it's touching.
5. **Add danger, and the prize.** Each fight's danger is kept when you win it, because its monsters have turned into loot by the time the prize pays.
6. **Show it before you walk:** each fight's danger, whether you'd arrive tired, and what the prize would pay. The terminal comes first, then the page, with no new art.

### What to look for

Play three or four runs. Before you walk, find a safe layout and a greedy one for the same hand, then pick the one you want.

| What you notice | What it means |
|---|---|
| You pick each of them some of the time | It works. Go on to [the board](#then-a-board-of-three-floors-idea) |
| You're always greedy | Arriving tired is too cheap, or prizes pay too much |
| You're always safe | Prizes pay too little, or the fights are too hard |
| You put grounds anywhere | They don't change a fight enough to notice |

**Watch whether splitting fights up is always better.** A fight only has two sides, so one with a prize beside it has room for one ground. Two fights with the prize between them have room for two. That's 5 danger instead of 4, though it takes one more card.

## Then: a board of three floors [Idea]

**It's built, and it's been played.** It has to answer one question: on a board where each win makes the next fight harder, do you care what goes in the middle, and which fight comes last?

**It's a fifth dungeon, called [The Descent](combat-prototype.md#the-descent),** with the Trial's cards. You can play the line and the board side by side, and the Trial's scenarios and saved runs keep working. Once you've picked one, delete the other.

**What's in it:** [three floors](row.md#more-than-one-floor-idea), [two monsters from the dungeon](row.md#what-the-dungeon-adds-idea), and [grounds that grow when you win](row.md#winning-changes-whats-beside-it-idea). It leaves out [marked sides](row.md#sides-idea), [traps](row.md#traps-as-grounds-idea), [curios](row.md#curios-idea), extra dungeon monsters, and anything already on the board.

**The Bone King stands in the last place.** Any ground you've grown beside him makes his fight harder too.

### The board's numbers [Example]

| | The Trial | The board |
|---|---|---|
| Your deck | 7 monsters, 6 grounds, 5 prizes | 5 monsters, 6 grounds, 5 prizes |
| [Danger](row.md#danger-idea) for 1, 2, or 3 memories | 3, 5, 7 | 6, 9, 12 |

Everything else uses [the Trial's numbers](#the-numbers-example).

- **There are fewer monsters in the deck,** because the dungeon brings its own, at level 1.
- **Being greedy should be worth it.** On an average first hand, the best plan could pay about 2.7 memories. The best one with every monster apart, and no arriving tired, could pay 1.3. This only counts what prizes could pay, and says nothing about how hard the fights are.

### What to look for on the board

Play three or four runs with `mise run web`, or `mise run play -- -delve descent`.

| What you notice | What it means |
|---|---|
| You move cards around to change which fight comes last | It works. Marked sides and traps come next |
| The middle always gets the same kind of card | The board has one right answer, so it needs marked sides sooner |
| You always play safe | The last fights get too hard, or prizes pay too little |
| You're worn out before the last floor | There are too many fights. Try one monster from the dungeon |
| You can't tell why a fight is hard | Fix how it's shown before adding any rules |

**The biggest worry is being worn out.** Play your whole hand, and that's three or four monster cards a round.

### What playing it showed

The idea works, but parts of it need more to them:

| What happened | What we could do |
|---|---|
| Walking across a ground is boring, because nothing happens | [Challenges](row.md#challenges-idea) |
| There wasn't enough danger to get much from a prize, even on a board. Memories were hard to get, and didn't feel rewarding | [Experience](talents.md#experience-idea) for memories, and [other kinds of prize](row.md#kinds-of-prize-idea) |
| Your deck hardly changes after you pick a keystone | [Unknown memories](row.md#unknown-memories-idea) |
| Two Ogres turned up at the very start | [Threat decides who you meet](threat.md#threat-decides-who-you-meet-idea) |
| Gaps weren't planned, because it wasn't clear what they were worth | [Rewarding them, and showing it on the board](row.md#arriving-tired-idea) |

"Breath" and "exertion" are also two words for the same thing. *Suggestion: only say exertion on cards.*

## After that: grounds that change waiting [Idea]

**The test after the board,** in whichever dungeon you keep. The board comes first because it changes what every ground is worth. This adds two things and nothing else:

- **Numbing cold,** one of the [grounds that change waiting](row.md#grounds-that-change-waiting-idea). It takes the place of Blood in the air, so the deck stays the same size.
- **[The Keeper's ground](row.md#the-keepers-ground-idea):** he brings the grounds you're still holding. You can already place one beside him, but any you hold do nothing.

**What to look for:**

| What to ask | What a good answer looks like |
|---|---|
| Do two grounds together make a fight you couldn't get from either one? | You put two in the same fight because of what they do to each other, and not only for the [danger](row.md#danger-idea) |
| Do you ever hold a ground on purpose? | You keep one for the Keeper, and worry about the threat it adds |
| Can you follow it all? | You're never surprised by damage that lands late |

**What it leaves out:** Held breath, Listening dark, echoes, and events.

**What it can't tell us:** whether a ground is worth something different to each build, because only the Striker is finished. [Heavy hands](talents.md#heavy-hands-and-grappler) is the natural opposite, patient and with one big blow. *Suggestion: finish it before adding any more grounds.*

## What it needs to prove

**Combat**

- Does exertion make you think twice before playing another card, or do you just play everything?
- Do players use their belt in most fights, or forget it's there?
- Do they stack items on monsters, keep them for the fight, or only ever do one?
- Can they adapt when a fight goes wrong, with only their belt?

**Your hand**

- Do you save cards for a hit you can see coming, or just hold what's left over?
- When you have to discard, is it a real choice, or is there always something you don't want?
- Does a turn after a big one feel empty in a good way, or do you have nothing to do?
- How often are you stuck with a hand that doesn't help?

**Chains**

- Do you hold cards back to finish one, or does it only happen by luck?
- Does finishing one feel like a big moment? Is it still worth it when you have to block?
- Does a Fumble make you think about when to clear it, and which attack to give up?
- Does starting a turn with a chain already going make you want to slip more?

**Talents**

- Does each one change what you do on a turn, or only make the numbers bigger?
- Does mixing the two trees make something neither could do alone?
- Is it ever better to open the other tree than to go further in your own?
- Do you reach your last major early enough to enjoy it?
- Do your majors build on each other, or are you still only picking the strongest?
- Does a minor ever change which major you want?
- Is defending without block more fun? Is there always something you can do?
- Do you ever let a monster grow, because it's more likely to bring back a memory?
- Is finding a keepsake exciting? Do you find one early enough?

**Timers**

- Can you feel the quiet turns and the dangerous ones? What do you do with a quiet turn?
- Do you use all four answers to an attack, or does one always win?
- Does delaying something feel like borrowing, or like getting rid of it?
- Do you plan a few turns ahead, or still play one turn at a time?
- Can you tell which turn is going to hurt without adding anything up?

## What to look for

**Lessons so far**

- **Threat shouldn't go away by itself.** If something you'd do anyway lowers it, you never have to think about it.
- **High threat has to be scary.** If it isn't, there's no reason to turn anything down. Making everyone hit harder wasn't enough, and monsters stayed the same however high it got. Now it [makes every monster worse](threat.md#threat-makes-monsters-worse-direction).
- **Threat has to rise more slowly once it can't drop below its level.** Every mistake now lasts for the whole run.
- **Items in fights went unused.** This was when the row and fights had separate belts. In six recorded sessions, nobody used a fight item, including in a fight lost with a potion still on the belt. Most did use the row's belt, perhaps because the problem is right there, and the item clearly fits it. There's one belt now, so see whether that changes it.

**What to look for when the row and real fights are joined**

- Do you set out the row differently, knowing you have to play the fights?
- Can you feel what the row did once you're in a fight, or is it lost among everything else?
- Does a bad fight change how you play the next row?
- Is it worth making noise in a fight, now that it's threat?
- Do you ever drag a fight out, now that long fights don't add threat?
- How long does a fight take, next to setting out a row? Do they get in each other's way?
- Does watching yourself walk make the row feel like a place? Do you start hurrying through it after a few rounds?
- Do you use your belt while you walk, or forget it's there?
- Do you care who's in which rank? Do you push, drag, or kill to decide who can hit you?
- Is a big merged group scary, or do most of them only wait their turn?
- Do you change how you fight because of what a monster's level lets it do, or only notice it's harder?
- Are there still fights you find boring? Are they early on, before threat has done anything?
- Is one ability too much on a big group?

**What to look for in the row**

- Do you ever find a combination of cards that feels clever?
- Do you move cards around before you walk, to see what changes?
- Can you see why a fight costs what it does, or is there too much to read?
- Do you merge monsters because it sounds fun, or only to empty your hand?
- What do you keep on your belt? Does it make draws feel fairer, or the dungeon too predictable?
- Do you usually have something to use an item on, and an item for what's in your way? Now that you only find items, does finding one feel good?
- Do you take the way to a vault or a crypt because of what it does to your hand?
- Do you ever fight on a trap on purpose? Does it change how the fight plays, or only add a few bad cards?
- Do you set traps in the line, or always play them straight at someone?
- Do you ever change where a fight or a chest goes because of a boon?
- Do you ever leave a place empty for a boon, or put up with a bane to keep a gap?
- Is praying worth the place it takes? Do you play it early?
- Do you notice the row getting nastier as threat climbs? Do you ever stay noticed on purpose, for better loot?
- Do you use a conductive card to link monsters on purpose, or does it feel like a trap?
- Do you ever want to break a chain? Do you leave gaps to do it, and does the extra threat make you think twice?
- Do you save items for the right card, or stack them on the first thing they fit?
- Do you ever hold a card back on purpose, hoping it grows?
- Are obstacles worth facing now, or do you still hold on to them?
- How many rounds does a level take, and how many fights are in it?
- Do you ever put monsters together on purpose?
- Does a level feel about as long as an act in *Slay the Spire*? How many minutes does it take?
- Do you plan a route across the map, or only pick the next stop? Do you ever take the longer path?
- Do you still face monsters when you don't have to, or walk past them and hold the cards?
- Is pressing on from a camp ever worth it? Do you miss resting between levels?
- Do you ever turn down a card for the deck? Would you pack your own obstacles?
- Do you feel threat closing in? Is there still enough you can do about it?
- Does a sacrifice hurt, or is it just a way to get rid of spare cards?
- Can you always see why threat went up?
- Do you run out of rest, and does that feel like your own fault?
- Did knowing the Keeper change what you packed?
- Were you tempted to add another affix? Did opening the chest feel worth it?
