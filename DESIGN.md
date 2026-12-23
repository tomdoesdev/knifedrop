# Knifedrop: Design Index

*Working title, a play on Daggerfall, which first inspired it. Living document, last updated 2026-12-24.*

**Fights and the row work together now.** You can [play them](docs/combat-prototype.md). Enemies' attacks now [take time to land](docs/combat.md#timers-direction). Next is playing with that, to see if it makes fights feel like their own game. The biggest thing still to design is [how an adventurer grows](docs/adventurers.md#growing-stronger-direction).

**Start here, then open only the document you need.** Each rule is written in one place, and other documents link to it.

## Pitch

A 2D roguelite dungeon crawler where **your gear is your deck, and the dungeon is a deck too**. You draw a hand of trouble and treasure, lay it out as a row, and walk it. When you meet monsters, you fight them with cards that come from what you're wearing.

You choose the order you face things in, but you can't hold back the bad ones forever. The more you avoid, and the greedier you are, the more **threat** builds. When it's full, the dungeon's **Keeper** comes for you, ready or not.

**The Keeper is the boss at the end of the run [Decided].** There are several, and you choose which one to go after. Beat him, and you win the run and open his chest.

You choose who to send in from the adventurers who come to town. The ones who survive grow stronger, in ways that make each one a different build. If one dies, someone else has to win back their gear.

**One adventurer at a time [Direction].** There's no party. The variety comes from how that one adventurer grows.

**The central question of every run:** how much can I take on before the Keeper comes?

## The spirit of the game

Every system should serve at least one of these. If it doesn't, question it.

1. **Your gear is your deck.** You build a deck by choosing what to carry and wear, not by collecting loose cards. Every item brings its own strengths and its own price.
2. **Push yourself now, pay for it later.** You can always do more this turn, but it costs you for the rest of the fight, and maybe the rest of the run.
3. **Greed has a price.** You can always take the treasure, but it brings the Keeper closer. The question is whether you'll be ready for him.
4. **Prepare well, then adapt.** What you packed decides your options, and how you use them is how you cope when the plan fails.
5. **You can always see what's coming.** Enemies show you their plans, and the row shows you what's in it before you walk. What you can't see is what you'll draw next.
6. **Losing hurts, but it isn't the end.** You lose someone you cared about, but not your town or your unlocks, and you can go back for what they carried.
7. **Depth shows your power.** You should be able to feel yourself getting stronger by how far you get.

## The shape of the game [Direction]

1. **Prepare in town.** Choose a Keeper to go after and an adventurer to send, and pack your delve deck.
2. **Set out the row.** Put your cards in order, around the ones the dungeon has already placed.
3. **Walk it.** Fight what you meet, gather the loot, and choose cards to add to the deck.
4. **Choose your path.** The map shows how many rounds each way takes, and what's at the end of it.
5. **Fight the Keeper,** when threat fills, or at the end of the last level.
6. **Win or die,** unlock something new, and go again.

## The documents

| Document | What it covers | Often affects |
|---|---|---|
| [The dungeon](docs/dungeon.md) | The row: what's in it, how cards change each other, levels, the map, resting, and the director | Everything |
| [Threat and the Keepers](docs/threat.md) | What raises and lowers threat, what it does, the Keepers, and affixes | Dungeon, combat, items |
| [Combat](docs/combat.md) | Ranks, turns, timers, quick actions, exertion, Strain, and Exhaustion | Gear, items, threat, auras |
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

- **The row:** seven places for cards. The dungeon fills some, and you fill the rest from your hand, in the order you want to face them. Cards change their neighbours, so where you put them matters.
- **The map:** each level is about as long as an act in *Slay the Spire*, and has its own map of places to reach, with paths between them. Each dash on a path is one row to walk, so a long way round costs more rounds. The stairs down are at the end.
- **Monsters:** ones side by side fight together. Stack the same kind, and they merge into a different fight.
- **Traps and boons:** some places have one waiting. Fight on a trap, and it's shuffled into your deck for that fight, as cards that catch you and cards that let you use it on them. A boon adds to whatever you put on it, such as more gold in the loot.
- **Loot:** a beaten monster turns into its loot, right where it stood.
- **The delve deck:** items and events you pack before you go, shuffled in with the dungeon's cards.
- **Threat:** holding cards back and being greedy raise it. Fighting doesn't, but some of what you use in a fight does. Each level you cross makes the dungeon nastier, and you can't go back below it.
- **The Keepers:** you choose which one to go after. He comes when threat is full, or waits at the end.
- **Affixes:** extra rules you turn on for a harder dungeon and better loot.
- **Timers:** attacks count down over several turns, and you can see when each one lands. Block it, break it, delay it so it hits harder later, or kill them first. Some of your own attacks are slow too.
- **Combat deck:** your equipped gear always gives you 12 cards.
- **Classes:** the same weapon has a different card in it for each class.
- **Techniques:** after every second fight, you're offered three, and can learn one in place of a card on your weapon or offhand. They stay on that item, so a better sword isn't always worth swapping for.
- **Exertion:** playing cards tires you, and leaving them unplayed gets your breath back. Push too far and you get a **Strain** card, which stays in your deck until you hold back in a fight, or rest after it. Let them build up and they become **Exhaustion**, which lowers your maximum health and puts a bad card in your deck for the rest of the run.
- **Resting:** at a camp or between levels, each rest clears a Strain, but adds threat. Eat while you rest and you get **Well Rested** cards, which find the cards you need, clear a Strain, or heal you. Each works once.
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

**Next to build:** [your own slow attacks](docs/combat.md#your-own-slow-attacks-direction), if enemies' timers turn out to be fun. **Next to discuss:** [how adventurers grow](docs/adventurers.md#growing-stronger-direction). [First prototype](docs/prototype.md) lists what's still to build.
