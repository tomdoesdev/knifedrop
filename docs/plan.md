# The plan

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This is where the prototype is, what we found when we went through all of it on 2026-12-25, and what to do next on the way to the real game.*

**The prototype has found its game: you build your own fights on [a board](board.md), and what you put off costs you later.** The rules work from start to finish. What's left is making a run the right length, giving people more than one way to play, and clearing out what's left of the older, bigger design.

**Everything below is a suggestion [Idea],** unless it says otherwise. Nothing has been changed because of it yet.

## Where we are

| Part | How far along it is |
|---|---|
| [The board](board.md) | Built: three floors, terrain, challenges, prizes, unknown memories, danger, gaps, and the dungeon's own monsters |
| [Fights](combat.md) | Built. Your own slow attacks are only the Shaman's |
| [Threat, and three Keepers](threat.md) | Built |
| [Talents](talents.md) | One keystone of six is finished |
| [The map](dungeon.md#the-map-direction), camps, and [items](items.md) | Built, but parts of them have lost their job |
| [Events](board.md#events-idea) | Two, and both are left over from before |
| [Gear](character.md#gear-direction), blessings, and forgetting | Not started |
| Sound, art, and [a real client](#building-the-real-game) | Not started |

## What to do next

**In this order, because each one changes what the next should be.**

### 1. Make a run the right length

**We want [five or six proper fights a level](dungeon.md#how-long-a-run-takes-direction), and we're still at about twice that.** Every path is one board now, so a run is eight boards and the Keeper. That took the run we recorded from 44 fights to 28, or about three a board.

**Play it before cutting any more.** Some of those fights are quick, and some were only there because the board was set out greedily. So time a run, and don't only count the fights.

If it's still too long, there are two more ways to bring it down:

| What we could change | What it does |
|---|---|
| **Have the dungeon add its monsters as one group** *(suggested)* | Fewer fights, and each is bigger. But you'd have less to move around |
| Have fewer monsters in the deck | More room for terrain and prizes, but less of the board is up to you |

**What to check in the first few runs:**

- **Does your build come together around the middle of level 2?** A memory takes 5 experience now, down from 8, because there are fewer boards to earn it on. In the run we recorded, the last talent came right after the second board of level 2.
- **Does threat still get anywhere?** There are fewer rounds to pay for cards you hold. The run we recorded met the Keeper at 37 threat, where it used to be 69. *Suggestion: if it hardly ever gets past 40, make holding cards cost more.*
- **Do you find enough items, and a keepsake?** There are fewer boards to find them on, and a keepsake is only a 10% chance at the end of each.

### 2. Finish a second way to fight

**[Heavy hands](talents.md#heavy-hands-and-grappler) should be next.** They're patient, with one big blow, which is the opposite of the Striker. Until they have a rule and paths of their own, we can't answer the biggest question the board asks: **is terrain worth something different to each build?**

- **Heavy silence should be the first thing they look for,** and the last thing a Striker wants.
- **They'd be the first to make noise.** Haymaker is the only loud card there is, so [threat from fights](threat.md#threat-from-fights-decided) hardly happens.

### 3. Clear out what doesn't have a job

**See [the list](#what-doesnt-have-a-job-any-more).** It's quicker than building anything, and leaves less to carry into the real game. Do it before adding events, because some of those jobs are what events are for.

### 4. Give the board more to stop for

**A handful of [events](board.md#events-idea) and [curios](board.md#curios-idea).** Without obstacles, every card is a fight, or something that pays for one. These are where the surprises would come from, and they could make the three dungeons feel different.

- **Start with three:** one that rests you, one that's a gamble, and one that takes a card off your hands for a price.
- **You wanted to talk about obstacles coming back.** Curios are the best idea we have for that, so this is the time.

### 5. Then find something to wear

**[Gear](character.md#gear-direction) comes after there are two builds to pull between.** It gives chests, monsters' loot, shrines, and gold something to do, so it fixes several gaps at once. It's also the biggest piece of work here, so it might be better done in [the real game](#building-the-real-game).

## What doesn't have a job any more

**These were built for the older design, where you packed for a trip and brought treasure home.** They still work, but nothing needs them.

| What | What's wrong | Suggestion |
|---|---|---|
| **Rations, and eating** | You start with 3 and never find more. You can only eat at a camp, so you might as well eat all of them at the first one | Take them out. Resting gives you a Well Rested card by itself |
| **Gold** | You finish with hundreds, and there's nothing to buy | Take it out until something needs it. If gear comes with rerolls or a merchant, it could come back |
| **Cards you "pack"** (2 Camping Kits, 2 prayers) | You wake up as a prisoner with nothing, so there was no packing. You don't choose them either | Put a rest in the dungeon's own deck, as an [event](board.md#events-idea) |
| **Praying** | It used to bring shrines and keep traps away. Now it's only a chance of a keepsake | Replace it with a better event |
| **Starting with a full belt** | The same story. It also means that finding your first item isn't exciting | Start with it empty, or with one thing |
| **Sacrifices** | [The core game](core.md#what-it-leaves-out) says that threat only goes up. They're also a way to get rid of cards you'd otherwise have to play | Take them out, along with the Keeper being "well fed" |
| **Keeper's Collars** | Only a Hound drops one, and Hounds only come with threat | Keep them only if the Hound stays. It's a good reason to fight one |
| **Exhaustion and Worn Out** | Three systems for being tired is a lot to learn, and the core game wants one kind of bad card | Play without them, and keep Strain |
| **Vaults** | Gold and items, and neither is worth much | They need gear, or an unknown memory |
| **The map** | Vaults and crypts used to change the boards on the way to them. Now the path to one is much like any other, and they're all the same length too | Keep it, and give each path something of its own. [Where you're heading](dungeon.md#the-map-direction) could change the board on the way |

## Half built

**We started these, and they'd be worth finishing:**

- **Five keystones of six.** Heavy hands and the Grappler have cards, but no rule or paths. All three of the Shaman's are the same, and the Shaman has no minors. Rain has almost nothing.
- **Four enemies that nothing brings:** the Ghoul, Drummer, Stalker, and Gravedigger. They're written and tested, and only appear in scenarios. With so few monsters on the board, they're the cheapest variety we have. *Suggestion: the Drummer and Gravedigger make good groups, and could turn up with threat, as Ogres do.*
- **The three dungeons.** Each has its own Keeper, but their decks only differ by a card or two.
- **Traps have no [challenge](board.md#challenges-direction),** so walking across one still does nothing.
- **The Keeper brings the monsters you're holding, and not [your terrain](board.md#what-the-keeper-brings-idea).** So holding terrain when he comes costs you nothing.
- **Only one [chain](combat.md#chains-direction),** and only the Striker has it.
- **[Threat doesn't touch the map](threat.md#threat-on-the-map-idea).**
- **Items are mostly the same idea:** monsters start the fight with something bad. Only the Lure makes you think about [danger](board.md#danger-decided).
- **Unknown memories are eight plain cards.** They were meant to start that way. The strange ones are what would send a build somewhere new.

## Leftovers in the code

**None of these are bugs. They're things that can't happen, or that nothing uses:**

- **Groups of 5.** Every monster lists who's in one, but the most you can meet is 4. A group starts at 3 or less, and threat only adds 1.
- **The Burning aura.** Fire on the board is gone, so nothing gives it. A Scroll of Fireball uses Immolated instead. Only scenarios still use Burning.
- **A Striker can't be beaten by two Rats.** If you only end your turn, you dodge them forever, and the fight never ends. Quick attacks need to wear you down eventually, as they do in Heavy silence.
- **"Breath" and "exertion" are two words for one thing.** *Suggestion: only say exertion on cards.*
- **The code says "row"** for all the places on the board, in scenarios and saves too. It's harmless, and renaming it would touch nearly every file. *Suggestion: do it when we start the real client, or not at all.*

### Lua that isn't hooks yet

**The board has no switches left, and fights still have some.** They were there before, and changing them wouldn't change how anything plays, so they've been left alone.

| Switch | What it could be |
|---|---|
| `marker`, on 20 effects | The biggest one. Each means that Go looks for the effect by name. Some could be hooks, such as `on_dodge_cost` or `can_break`. Others really are changes to the rules |
| `loud` | `on_play = { threat(1) }` |
| `no_breath` | A hook on what you recover |
| `stuck`, `lasts`, `ground` | What happens to a card as a fight ends, such as `on_fight_end = { keep() }` |
| `once_a_turn` | Part of the hook itself |
| `loses_turn`, `held` | They say what an aura is, so they may be fine as they are |

*Suggestion: do `loud` and the ones about cards while finishing [Heavy hands](#2-finish-a-second-way-to-fight), because their cards need them. Leave `marker` until a new keystone wants something it can't say.*

## Building the real game

**The rules can move across as they are.** `sim` never draws anything, `player` says everything the player can see and do, and the terminal and the page are both only clients. So the real game is a third client, and the prototype can stay playable next to it.

**Don't wait for the design to be finished, but do steps 1 to 3 above first.** They change how many boards, fights, and cards there are, and that decides what the screens need to show.

1. **Choose an engine.** Build one small scene in Ebitengine and in raylib-go: a board you can drag cards around, with a hand below it. [Tech](tech.md#tech-stack-options-open) compares them. *Suggestion: start with Ebitengine, because it's the easiest to build and ship. Only try the other if dragging cards is a fight.*
2. **Build one whole round in it,** with plain shapes: set out a board, walk it, fight, and choose a card. It should start from `player`, the same as the page does.
3. **Make it feel good before adding more.** Cards that move, hits that land, and the walk from one room to the next. This is the first time we can tell if it's fun to *do*, and not only to think about.
4. **Then art and sound,** starting with one dungeon.
5. **Then content,** which can carry on in Lua at the same time.

**What the real client needs that the prototype never had:**

- **A first run that teaches you.** There are a lot of rules to meet at once: timers, exertion, reach, terrain, danger, gaps, threat, and talents. *Suggestion: let the first few boards hold back terrain, then challenges, then threat.*
- **Less text.** The page explains itself in sentences. The board has to show most of it with pictures.
- **Settings, a controller, and different screen sizes.**

## What to look for when you play

**Playing is how we judge balance.** The recorded runs only show that the rules still work.

| On the board | What it means |
|---|---|
| You build a safe board some of the time, and a greedy one the rest | It works |
| You're always greedy | Arriving tired is too cheap, or danger pays too much |
| You're always safe | Danger pays too little, or the fights are too hard |
| The middle always gets the same kind of card | The board has one right answer, so it needs [sides](board.md#sides-idea) sooner |
| You put terrain anywhere | It doesn't change a fight enough to notice |
| You never plan around a challenge | The rewards are too small, or they're too easy to forget |
| You're worn out before the last floor | There are too many fights |

**On the board**

- Do you move cards around to change which fight comes last?
- Do you ever leave a gap on purpose, for the extra card?
- Do you ever hold something back, hoping it grows? Is the threat worth it?
- Is it exciting to find an unknown memory? Do you ever turn one down?
- Do you plan a route across the map, or only pick the next stop?
- Do you feel threat closing in, and is there still enough you can do about it?

**In a fight**

- Does exertion make you think twice before playing another card? Is overexerting ever worth it, and is it always?
- Can you tell which turn is going to hurt? What do you do with a quiet one?
- Do you use every answer to an attack, or does one always win?
- Can you feel what the board did once you're in the fight?
- Do you use your belt, or forget it's there?
- Are there fights you find boring?

**Your build**

- Does each talent change what you do on a turn, or only make the numbers bigger?
- When does your build start to work? Is there enough of the run left to enjoy it?
- Is it ever better to open the other tree than to go further in your own?
- As the Striker, are groups hard in a way you could plan for, or only unfair?

## What we've learned so far

- **Threat shouldn't go away by itself.** If something you'd do anyway lowers it, you never have to think about it.
- **High threat has to be scary.** Making everyone hit harder wasn't enough. Now it changes who you meet, and what they can do.
- **A price you only pay isn't a choice.** That's what went wrong with obstacles, boons, and banes.
- **Rewards need to be reachable.** Memories as prizes looked generous on paper, and nobody got them.
- **If you can't see what something's worth, you won't plan for it.** Gaps were ignored until the board showed what they give you.

## Questions for you

1. **How long should a run be?** The target is still 30 to 40 minutes. *Suggestion: keep it, and [time a run](#1-make-a-run-the-right-length) before cutting more fights.*
2. **Can everything in [the list](#what-doesnt-have-a-job-any-more) go?** *Suggestion: yes, apart from collars and the map.*
3. **Should there be three dungeons at the start of the real game?** *Suggestion: make one good one first, and keep the other two Keepers for later.*
4. **Are the numbers about right?** What prizes pay, and when threat changes things, were chosen without anyone playing them. 5 experience for a memory comes from recorded runs, and those can't say how it feels.
