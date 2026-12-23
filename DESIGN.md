# Knifedrop: Design Index

*Working title, a play on Daggerfall, which first inspired it. Living document, last updated 2026-12-24.*

**The game is being rewritten.** The [rewrite pitch](docs/rewrite-pitch.md) is where it's heading, and the only version you can [play](docs/combat-prototype.md). Everything else here is the first design, where you explored on foot. It's kept until we agree what carries over, so where the two disagree about the dungeon, follow the pitch.

**Start here, then open only the document you need.** Each rule is written in one place, and other documents link to it.

## Pitch

A 2D roguelite dungeon crawler where **your gear is your deck**. You explore a dungeon one step at a time, fight with cards that come from what you're wearing, and decide how deep you dare to go before getting out with your loot.

The louder and greedier you are, the more the dungeon notices you. Attract too much attention, and its **Keeper** comes for you.

Early on, you'll struggle to reach the first boss. As you unlock more and learn to build better decks, you'll get deeper and deeper. One day, you might be strong enough to stop running and fight the Keeper.

You choose who to send in from the adventurers who come to town. The ones who survive grow stronger. If one dies, the next has to face their risen corpse to win back their gear.

**One adventurer at a time [Direction].** There's no party.

**The central question of every run:** how much can I take before I have to run?

## The spirit of the game

Every system should serve at least one of these. If it doesn't, question it.

1. **Your gear is your deck.** You build a deck by choosing what to carry and wear, not by collecting loose cards. Every item brings its own strengths and its own price.
2. **Push yourself now, pay for it later.** You can always do more this turn, but it costs you for the rest of the fight, and maybe the rest of the run.
3. **Greed has a price.** You can always take the treasure, but it's heavy, and taking it gets you noticed. The question is whether you can get it out.
4. **Prepare well, then adapt.** What you packed decides your options, and rummaging through your pack mid-fight is how you cope when the plan fails.
5. **Fights are readable, the dungeon isn't.** You can see what enemies are about to do, but not what's around the corner.
6. **Losing hurts, but it isn't the end.** You lose someone you cared about, but not your town or your unlocks, and you can go back for what they carried.
7. **Depth shows your power.** You should be able to feel yourself getting stronger by how far you get.

## The shape of the game [Direction]

1. **Prepare in town.** Choose an adventurer and one item from storage, buy supplies, and load your belt.
2. **Go into the dungeon.** Explore, fight, and build your deck from what you find.
3. **Reach a boss.** Beat it, then leave with your loot or go deeper.
4. **Escape or die.**
5. **Unlock something new,** and go again.

## The documents

| Document | What it covers | Often affects |
|---|---|---|
| [Rewrite pitch](docs/rewrite-pitch.md) | Where the game is heading: the dungeon as a deck you put in order, and a party | Everything |
| [Combat](docs/combat.md) | Rows, turns, enemy plans, quick actions, exertion, Strain, and Exhaustion | Gear, items, attention |
| [Combat ideas](docs/combat-ideas.md) | A scratch pad for the combat rewrite. Nothing in it is a rule yet | Combat |
| [Auras](docs/auras.md) | Anything that's true about you or an enemy for a while, such as burning, or seeing through illusions: how it starts, ends, and reacts | Combat, gear, items, dungeon |
| [Gear and your deck](docs/gear-and-deck.md) | Gear slots, weapon styles, techniques, finding gear, negative cards, offhand items, and draw odds | Combat, adventurers, dungeon |
| [Items in your pack](docs/items.md) | Weight, Rummage, items with several uses, the belt, and combining items with gear | Combat, attention |
| [Attention and the Keeper](docs/attention.md) | What's loud, attention levels, events, the hunt, and the final boss | Dungeon, combat, items |
| [The dungeon](docs/dungeon.md) | Floors, bosses, shortcuts, moving around, resting, shrines, and the director | Attention |
| [Treasure and relics](docs/treasure.md) | Valuables, relics, and who you give them to | Progression |
| [Runs and progression](docs/progression.md) | Starting a run, escaping or dying, unlocks, and saving | Treasure, adventurers |
| [Adventurers](docs/adventurers.md) | Who you play as, classes, passives and abilities, growing stronger, retiring, and fighting your own corpse | Everything |
| [First prototype](docs/prototype.md) | What's built, what's next, and what it needs to prove | |
| [The prototype](docs/combat-prototype.md) | The prototype's exact rules, content, and numbers, and where they are in the code | |
| [Tech](docs/tech.md) | Code structure, testing, and the choice of engine | |
| [Content in Lua](docs/content.md) | How to write cards, items, adventurers, enemies, auras, and effects, and the limits on scripts | |

## The main systems in a sentence

- **Deck:** your equipped gear always gives you 12 cards.
- **Classes:** the same weapon has a different card in it for each class.
- **Techniques:** after every second fight, you're offered three, and can learn one in place of a card on your weapon or offhand. They stay on that item, so a better sword isn't always worth swapping for.
- **Exertion:** playing cards tires you, and leaving them unplayed gets your breath back. Push too far and you get a **Strain** card, which stays in your deck until you hold back in a fight, or rest after it. Let them build up and they become **Exhaustion**, which lowers your maximum health and puts a bad card in your deck for the rest of the run.
- **Resting:** each rest clears a Strain, but gets you noticed. Eat while you rest and you get **Well Rested** cards, which find the cards you need, clear a Strain, or heal you. Each works once.
- **Auras:** anything that's true about someone for now, such as being on fire, or seeing through illusions because of a gem you carry. The rest of the game looks for the aura, never where it came from.
- **Rummage:** find three combat items in your pack, and take one, or take none and see the next three next time. What you take is an extra card in your hand next turn. It takes your quick action, and each item you take in a fight is louder than the last.
- **Quick action:** one a turn, for using an item or ability, rummaging, or dropping something.
- **Weight:** carrying too much blocks part of your exertion bar.
- **Attention:** being loud or greedy gets you noticed. Higher levels mean better loot and more danger.
- **The Keeper:** hunts you when attention is full. He's also the final boss.
- **Relics:** heavy, loud treasures you give to someone in town for big, permanent changes.
- **Adventurers:** a random mix of a class, starting gear, a passive, and an active ability. Survivors who beat a boss grow stronger, up to a limit. Pick someone else and they retire.
- **The fallen:** your last dead adventurer rises as a weaker, corrupted version of themselves. Beat them to get their gear back.

## How to read these documents

**They're about systems and ideas, not final details.** Every named item, card, enemy, and number is an example, even where it isn't labelled. What matters is the idea it shows.

**Status tags**

- **[Decided]**: settled unless playtesting says otherwise
- **[Direction]**: where the design is currently heading
- **[Idea]**: suggested, not settled
- **[Open]**: needs a decision
- **[Example]**: only there to show how an idea might play. Not a planned feature, and not final

Each document ends with its own open questions, and its example numbers if it has any.

**Next to discuss, then build:** the [combat ideas](docs/combat-ideas.md), and the rewrite pitch's [open questions](docs/rewrite-pitch.md#open-questions-open). [First prototype](docs/prototype.md) lists what's still to build.
