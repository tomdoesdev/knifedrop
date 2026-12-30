# Knifedrop: Design Index

*Working title, a play on Daggerfall, which first inspired it. Working design.*

**This is one game, with one set of documents.** [The core game](docs/core.md) has all of it on one page. [The plan](docs/plan.md) says how far along it is, and what's next. Ideas from an older, bigger design that are still worth keeping are in [Later](docs/later.md).

**Start here, then open only the document you need.** Each rule is written in one place, and other documents link to it.

## Pitch

A 2D roguelite dungeon crawler where **you wake at the bottom of a dungeon and have to fight your way out**. You have no gear, and no idea who you were. You're dealt a hand of trouble, and you build your own fights out of it: who you face, where, and what it's worth. As you win, you remember, and you choose what kind of person you turned out to have been.

You can put things off, but you can't hold back the bad ones forever. The more you avoid, and the greedier you are, the more **threat** builds. When it's full, the dungeon's **Keeper** comes for you, ready or not.

**You’re a prisoner [Decided].** Everyone you can play as starts in a cell at the bottom of the dungeon, in chains and in the dark. The cell only has lanterns.

**A hooded stranger lets you out, and the Keeper hunts you [Decided].** You wake up in the cell. The stranger opens the gate, and you run. That’s why there’s [threat](docs/threat.md): it’s how close the Keeper is to finding you. [Open] Who is the stranger, and why did they help you?

**The dungeon is a strange realm, not an ordinary prison [Direction].** The cell is only where you wake up. The whole realm is what’s holding you, so what’s beyond the cell doesn’t have to look like a prison. You can find a [camp](docs/dungeon.md) with a fire out there, for example.

**You choose who to be in that cell [Direction].** They all sit asleep on the floor. Point at someone, and a lantern lights, their chain rattles and they stand up. A panel along the bottom says what they can do. Look away, and they sit back down in the dark. See [the screen](docs/look/screens.md#who-do-i-wake-up-as).

**The Keeper is the boss at the end of the run [Decided].** He stands between you and the way out. Beat him, and you escape.

**One character at a time [Direction].** There's no party. The variety comes from [who they turn into](docs/character.md).

**The central question of every run:** how much can I take on before the Keeper comes?

## The spirit of the game

Every system should serve at least one of these. If it doesn't, question it.

1. **You find out who you are by playing.** You start with nothing, and choose what to become as you go. The elite you go after is your plan, and what it offers might change it.
2. **Push yourself now, pay for it later.** You can always do more this turn, but it costs you for the rest of the fight, and maybe the rest of the run.
3. **Greed has a price.** You can always take the treasure, but it brings the Keeper closer. The question is whether you'll be ready for him.
4. **Plan, then adapt.** You can always set out to build something. What the dungeon gives you is how you cope, or why you change your mind.
5. **You can always see what's coming.** Enemies show you their plans, and the grid shows you where every fight and prize is before you walk. What you can't see is who's waiting there, and what you'll draw next.
6. **Losing hurts, but it isn't the end.** You lose who you'd become, and go again as someone else.
7. **The climb shows your power.** You should be able to feel yourself getting stronger by how far up you get.

## The documents

| Design question | Read together |
|---|---|
| What makes a run worth playing? | [Core](docs/core.md), [playtest plan](docs/plan.md), [later ideas](docs/later.md) |
| What risks can I take? | [Hollow Stair](docs/board.md), [dungeon](docs/dungeon.md), [threat](docs/threat.md), [stair playtest](docs/hollow-stair-plan.md) |
| Who am I becoming? | [Character](docs/character.md), [items](docs/items.md), [equipment plan](docs/equipment-plan.md), [classes](docs/classes.md), [Shaman design](docs/shaman.md), [why fragments](docs/talent-redesign.md), [what was built](docs/build-plan.md) |
| What can I do this turn? | [Combat](docs/combat.md), [dice plan](docs/dice-plan.md), [dice effects plan](docs/dice-effects-plan.md), [auras](docs/auras.md), [enemy ability plan](docs/enemy-plan.md), [executable rules](docs/rules.md) |
| What can I see and hear? | [Visual design](docs/look.md), [screens](docs/look/screens.md), [symbols](docs/look/symbols.md), [art and animation](docs/look/building.md), [sound](docs/sound.md) |
| How do I change it? | [Authoring](docs/content.md), [judging a deck](docs/decks.md), [writing](docs/writing.md), [running and testing](docs/tech.md) |

## How to read these documents

**They're about systems and ideas, not final details.** Every named item, card, enemy, and number is an example, even where it isn't labelled. What matters is the idea it shows.

**Status tags**

- **[Decided]**: settled unless playtesting says otherwise
- **[Direction]**: where the design is currently heading
- **[Idea]**: suggested, not settled
- **[Open]**: needs a decision
- **[Example]**: only there to show how an idea might play. Not a planned feature, and not final

Keep one source for each decision. Link related systems to it and remove a question when the user settles it.

Next, [time a full run](docs/plan.md#1-make-a-run-the-right-length) and compare two ways to fight.
