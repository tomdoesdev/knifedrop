# Knifedrop: Design Index

*Working title, a play on Daggerfall, which first inspired it. Living document, last updated 2026-12-25.*

**We're heading for a smaller game [Direction].** [The core game](docs/core.md), [Your character](docs/character.md), and [Talents](docs/talents.md) are what we want to build properly. The other documents, and the systems listed below, describe the bigger game that [the prototype](docs/combat-prototype.md) plays. Where they disagree, those three win. The rest is still right about how the prototype works.

**Start here, then open only the document you need.** Each rule is written in one place, and other documents link to it.

## Pitch

A 2D roguelite dungeon crawler where **you wake at the bottom of a dungeon and have to fight your way out**. You have no gear, and no idea who you were. You're dealt a hand of trouble, lay it out as a row, and walk it. As you fight, you remember, and you choose what kind of person you turn out to have been.

You choose the order you face things in, but you can't hold back the bad ones forever. The more you avoid, and the greedier you are, the more **threat** builds. When it's full, the dungeon's **Keeper** comes for you, ready or not.

**The Keeper is the boss at the end of the run [Decided].** He stands between you and the way out. Beat him, and you escape.

**One character at a time [Direction].** There's no party. The variety comes from [who they turn into](docs/character.md).

**The central question of every run:** how much can I take on before the Keeper comes?

## The spirit of the game

Every system should serve at least one of these. If it doesn't, question it.

1. **You find out who you are by playing.** You start with nothing, and choose what to become as you go. Your talents are your plan, and what you find might change it.
2. **Push yourself now, pay for it later.** You can always do more this turn, but it costs you for the rest of the fight, and maybe the rest of the run.
3. **Greed has a price.** You can always take the treasure, but it brings the Keeper closer. The question is whether you'll be ready for him.
4. **Plan, then adapt.** You can always set out to build something. What the dungeon gives you is how you cope, or why you change your mind.
5. **You can always see what's coming.** Enemies show you their plans, and the row shows you what's in it before you walk. What you can't see is what you'll draw next.
6. **Losing hurts, but it isn't the end.** You lose who you'd become, and go again as someone else.
7. **The climb shows your power.** You should be able to feel yourself getting stronger by how far up you get.

## The shape of the game [Direction]

1. **Wake up.** Choose a character, who already remembers a little.
2. **Set out the row.** Put your cards in the order you want to face them.
3. **Walk it.** Fight what you meet, remember who you were, and take what you find.
4. **Choose your way on.** There are two, and each says what it brings.
5. **Fight the Keeper,** when threat fills, or at the way out.
6. **Escape or die,** and go again.

## The documents

| Document | What it covers | Often affects |
|---|---|---|
| [The core game](docs/core.md) | The smaller game we're heading for: one rule, four parts, what it leaves out, and what to test first | Everything |
| [The row](docs/row.md) | Ideas for building your own fights: grounds that change the rules for both sides and dare you to fight a certain way, prizes that pay for danger, new cards from memories that aren't yours, arriving tired, monsters the dungeon makes you play, a board of three floors where winning changes what comes next, events to stop for, curios to gamble on, and what the Keeper brings | Core game, dungeon, threat, combat |
| [Your character](docs/character.md) | Waking up with nothing, prepared cards, gear, blessings, and forgetting | Core game, talents |
| [Talents](docs/talents.md) | Remembering who you were: keystones, majors, and minors, opening a second tree, earning memories with experience, and the first two trees | Core game, character, combat |
| [The dungeon](docs/dungeon.md) | The row: what's in it, how cards change each other, levels, finding items, the map, resting, and the director | Everything |
| [Threat and the Keepers](docs/threat.md) | What raises and lowers threat, what it does, who it brings, the Keepers, and affixes | Dungeon, combat, items |
| [Combat](docs/combat.md) | Ranks, turns, your hand, chains, timers, quick actions, exertion, Strain, and Exhaustion | Gear, items, threat, auras |
| [Auras](docs/auras.md) | Anything that's true about you or an enemy for a while, such as burning, or seeing through illusions: how it starts, ends, and reacts, and how the row changes a fight | Combat, gear, items, dungeon |
| [Gear and your deck](docs/gear-and-deck.md) | Gear slots, weapon styles, techniques, finding gear, negative cards, offhand items, and draw odds | Combat, adventurers, dungeon |
| [Items and your inventory](docs/items.md) | How the row and fights share items, your delve deck, stacking items on cards, the belt, and items in a fight | Dungeon, combat, threat |
| [Treasure and relics](docs/treasure.md) | The Keeper's chest, valuables, relics, and who you give them to | Progression |
| [Runs and progression](docs/progression.md) | Starting a run, winning or dying, unlocks, and saving | Treasure, adventurers |
| [Adventurers](docs/adventurers.md) | Who you play as, classes, passives and abilities, growing stronger, retiring, and what happens when they die | Everything |
| [First prototype](docs/prototype.md) | What's built, what's next, and what to look for when you play | |
| [The prototype](docs/combat-prototype.md) | The prototype's exact rules, content, and numbers, and where they are in the code | |
| [Tech](docs/tech.md) | Code structure, testing, and the choice of engine | |
| [Content in Lua](docs/content.md) | How to write cards, items, adventurers, enemies, auras, and effects, and the limits on scripts | |

## The main systems in a sentence

*These are the bigger game's. The prototype has most of them, but its cards come from [talents](docs/talents.md) instead of gear, classes, and techniques.*

- **The row:** seven places for cards. The dungeon fills some, and you fill the rest from your hand, in the order you want to face them. Cards change their neighbours, so where you put them matters.
- **The map:** each level is about as long as an act in *Slay the Spire*, and has its own map of places to reach, with paths between them. Each dash on a path is one row to walk, so a long way round costs more rounds. The stairs down are at the end.
- **Monsters:** ones side by side fight together. Stack the same kind, and they merge into a bigger group. Their level says what they can do, and never only makes them tougher.
- **Traps and boons:** some places have one waiting. Fight on a trap, and it's shuffled into your deck for that fight, as cards that catch you and cards that let you use it on them. A boon adds to whatever you put on it, such as more gold in the loot, or good cards for a fight.
- **Loot:** a beaten monster turns into its loot, right where it stood.
- **Finding items:** items you use on other cards are never drawn. You only find them, in treasure and in what monsters leave behind.
- **The delve deck:** camping kits and events you pack before you go, shuffled in with what the dungeon has.
- **Threat:** holding cards back and being greedy raise it. Fighting doesn't, but some of what you use in a fight does. Each level you cross gives every monster a new ability, or makes every group bigger, and you can't go back below it.
- **The Keepers:** you choose which one to go after. He comes when threat is full, or waits at the end.
- **Affixes:** extra rules you turn on for a harder dungeon and better loot.
- **Timers:** attacks count down over several turns, and you can see when each one lands. Block it, break it, delay it so it hits harder later, or kill them first. With the right cards, you can slip one as it lands, and the Striker dodges everything until they run out of breath. Some of your own attacks are slow too.
- **Your hand:** cards you don't play stay in your hand, and you draw a couple more each turn. If you're holding too many, you choose what to discard.
- **Chains:** a few cards earn you another if you play them in order, in one turn.
- **Combat deck:** your equipped gear always gives you 12 cards. Not in the prototype any more, and neither are the next two.
- **Classes:** the same weapon has a different card in it for each class.
- **Techniques:** after every second fight, you're offered three, and can learn one in place of a card on your weapon or offhand. They stay on that item, so a better sword isn't always worth swapping for.
- **Exertion:** playing cards tires you, and leaving them unplayed gets your breath back. Push too far and part of the bar locks for a few turns. Keep doing it until it's all locked, and you lose a turn. You also get a **Strain** card, which takes up room in your hand in every fight until you rest. Let them build up and they become **Exhaustion**, which lowers your maximum health and puts a bad card in your deck for the rest of the run.
- **Resting:** at a camp or between levels, each rest clears a Strain, but adds threat. Eat while you rest and you get **Well Rested** cards, which find the cards you need or heal you. Each works once.
- **Auras:** anything that's true about someone for now, such as being on fire, or seeing through illusions because of a gem you carry. It's also how the row changes a fight. The rest of the game looks for the aura, never where it came from.
- **Quick action:** one a turn, for using a belt item or your ability.
- **Items:** the row and fights share them. Most are in your delve deck, and a few are on your belt, ready for either. Stack one on some monsters before a fight, or keep it for the middle of one.
- **Relics:** rare treasures you give to someone in town for big, permanent changes.
- **Adventurers:** a random mix of a class, starting gear, a passive, and an active ability. Survivors grow stronger, up to a limit. Pick someone else and they retire.
- **The fallen:** your last dead adventurer rises as a weaker, corrupted version of themselves, in the dungeon they died in. Beat them to get their gear back.

## How to read these documents

**They're about systems and ideas, not final details.** Every named item, card, enemy, and number is an example, even where it isn't labelled. What matters is the idea it shows.

**Status tags**

- **[Decided]**: settled unless playtesting says otherwise
- **[Direction]**: where the design is currently heading
- **[Idea]**: suggested, not settled
- **[Open]**: needs a decision
- **[Example]**: only there to show how an idea might play. Not a planned feature, and not final

Each document ends with its own open questions, and its example numbers if it has any.

**Next:** find out whether [each talent changes how you play](docs/core.md#what-to-test-first), by playing [the two trees](docs/combat-prototype.md#remembering) in the prototype. Then whether the row is interesting with only neighbours. The lists of what's still to build in [First prototype](docs/prototype.md) are for the bigger game, so they wait until then.
