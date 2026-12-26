# Knifedrop: Design Index

*Working title, a play on Daggerfall, which first inspired it. Living document, last updated 2026-12-26.*

**This is one game, with one set of documents.** [The core game](docs/core.md) has all of it on one page. [The plan](docs/plan.md) says how far along it is, and what's next. Ideas from an older, bigger design that are still worth keeping are in [Later](docs/later.md).

**Start here, then open only the document you need.** Each rule is written in one place, and other documents link to it.

## Pitch

A 2D roguelite dungeon crawler where **you wake at the bottom of a dungeon and have to fight your way out**. You have no gear, and no idea who you were. You're dealt a hand of trouble, and you build your own fights out of it: who you face, where, and what it's worth. As you win, you remember, and you choose what kind of person you turned out to have been.

You can put things off, but you can't hold back the bad ones forever. The more you avoid, and the greedier you are, the more **threat** builds. When it's full, the dungeon's **Keeper** comes for you, ready or not.

**The Keeper is the boss at the end of the run [Decided].** He stands between you and the way out. Beat him, and you escape.

**One character at a time [Direction].** There's no party. The variety comes from [who they turn into](docs/character.md).

**The central question of every run:** how much can I take on before the Keeper comes?

## The spirit of the game

Every system should serve at least one of these. If it doesn't, question it.

1. **You find out who you are by playing.** You start with nothing, and choose what to become as you go. Your talents are your plan, and what you find might change it.
2. **Push yourself now, pay for it later.** You can always do more this turn, but it costs you for the rest of the fight, and maybe the rest of the run.
3. **Greed has a price.** You can always take the treasure, but it brings the Keeper closer. The question is whether you'll be ready for him.
4. **Plan, then adapt.** You can always set out to build something. What the dungeon gives you is how you cope, or why you change your mind.
5. **You can always see what's coming.** Enemies show you their plans, and the board shows you what's on it before you walk. What you can't see is what you'll draw next.
6. **Losing hurts, but it isn't the end.** You lose who you'd become, and go again as someone else.
7. **The climb shows your power.** You should be able to feel yourself getting stronger by how far up you get.

## The shape of the game [Direction]

1. **Wake up.** Choose a character, and what kind of fighter they were.
2. **Set out the board.** Build your fights out of what you're dealt.
3. **Walk it.** Fight what you meet, and get paid for how dangerous you made it.
4. **Remember.** Spend what comes back to you on talents.
5. **Choose your way on,** towards the stairs.
6. **Fight the Keeper,** when threat fills, or at the way out.
7. **Escape or die,** and go again.

## The documents

| Document | What it covers | Often affects |
|---|---|---|
| [The core game](docs/core.md) | The whole game on one page: one rule, four parts, what it leaves out, and what to test first | Everything |
| [The board](docs/board.md) | Building your own fights: three floors of three, rooms and what each floor asks for, monsters, terrain and its challenges, danger, prizes, unknown memories, gaps, events, and curios. Then ideas that aren't built, such as terrain with sides | Everything |
| [The dungeon](docs/dungeon.md) | What's around the board: levels, the map, finding items, growing, resting, and how long a run takes | Board, threat, items |
| [Threat and the Keepers](docs/threat.md) | What raises threat, what each level of it changes, and the Keepers | Board, dungeon, combat |
| [Combat](docs/combat.md) | Ranks, super effective range, taunting, turns, your hand, chains, timers, quick actions, exertion, Strain, and other cards that get in your way | Talents, items, auras |
| [Your character](docs/character.md) | Waking up with nothing, where your cards come from, gear, blessings, and forgetting | Talents, board |
| [Talents](docs/talents.md) | Remembering who you were: keystones, majors, and minors, experience, keepsakes, and the first two trees | Character, combat |
| [Items](docs/items.md) | Stacking items on monsters, your belt, and items in a fight | Board, combat |
| [Auras](docs/auras.md) | Anything that's true about you or an enemy for a while: the short list that everything shares, types of damage, how each one stacks, ends, and reacts, and how the board changes a fight | Combat, board, talents |
| [The look](docs/look.md) | How the real game looks: symbols instead of sentences, attacks that hang over an enemy and drop each turn, colours, [a mockup of every screen](docs/look/screens.md), and [how it's built](docs/look/building.md) | Combat, board |
| [Later](docs/later.md) | Ideas for once a single run is fun: unlocks, the last one who didn't get out, affixes, relics, and the director | |
| [The plan](docs/plan.md) | How far along everything is, what doesn't have a job any more, what to build next, and what to look for when you play | |
| [Exact rules](docs/rules.md) | Every rule and number in the prototype, and where it is in the code | |
| [Content in Lua](docs/content.md) | How to write cards, items, characters, enemies, auras, and dungeons, and the limits on scripts | |
| [Tech](docs/tech.md) | Code structure, testing, saving, and the engine | |

## The main systems in a sentence

**On the board**

- **The board:** three floors of three places. You put your cards where you like, then walk across each floor and take the stairs down.
- **Monsters:** one card is a mixed band of at least three. Ones side by side fight together. Stack the same kind, and they merge into a bigger group. Their level says what they can do, and never only makes them tougher.
- **Rooms:** each floor asks for something about how you set it out. Do it, and you weaken a boss, or earn more on the way to treasure.
- **The dungeon's own monsters:** it puts a few on the board each round. You can slide them along their floor, but not leave them out.
- **Terrain:** changes a rule for both sides in every fight it touches, and grows each time you win one. It also dares you to fight a certain way.
- **Danger:** how hard a fight is, as one number you can add up in your head. Everything pays by it.
- **Prizes:** pay for the danger of the fights they touch. An unknown memory offers you cards that were never yours.
- **Gaps:** leave one just before a fight, and you start it with an extra card. Go straight from one to the next, and you start it tired.
- **Loot and items:** you start with nothing. What a monster leaves lies where it stood. You never draw an item, only find one, and it works on the board or in a fight.
- **The map:** each level has its own, with paths between places. Each path is one board to walk, and where it leads says what kind of room it is.
- **Threat:** holding cards back raises it. Each level of it changes something, such as who you meet, and nothing brings it back down.
- **The Keepers:** the boss of each dungeon. He comes when threat is full, or waits at the end.

**In a fight**

- **Timers:** attacks count down over several turns, and you can see when each one lands. Block it, break it, delay it so it hits harder later, or kill them first.
- **Ranks:** enemies stand in a line, and most can only hit you from the front, or only from the back. You can hit anyone, push and drag them, and some cards do more to whoever's in the right place. Some enemies protect whoever's behind them.
- **Exertion:** playing cards tires you, and leaving them unplayed gets it back. Push too far, and part of the bar locks for a few turns.
- **Strain:** the bad card you get for that. Whenever you draw it, it takes up room in your hand for a turn, in every fight until you rest.
- **Your hand:** cards you don't play stay in it, and you draw a couple more each turn.
- **Chains:** a few cards earn you another if you play them in order, in one turn.
- **Quick action:** one a turn, for using a belt item or your ability.
- **Auras:** anything that's true about someone for now, such as Burning or Fierce. Cards, monsters, and terrain share one short list of them. It's also how the board changes a fight. The rest of the game looks for the aura, never where it came from.

**Who you become**

- **Experience:** winning fights earns it, and enough brings back a memory to spend.
- **Talents:** a keystone says who you were, majors change how you fight, and minors change what those are worth.
- **Keepsakes:** rare finds that let you open a second tree.

## How to read these documents

**They're about systems and ideas, not final details.** Every named item, card, enemy, and number is an example, even where it isn't labelled. What matters is the idea it shows.

**Status tags**

- **[Decided]**: settled unless playtesting says otherwise
- **[Direction]**: where the design is currently heading
- **[Idea]**: suggested, not settled
- **[Open]**: needs a decision
- **[Example]**: only there to show how an idea might play. Not a planned feature, and not final

Each document ends with its own open questions, and its example numbers if it has any.

**Next:** [make a run the right length](docs/plan.md#1-make-a-run-the-right-length), then finish a second way to fight. [The plan](docs/plan.md) has the rest.
