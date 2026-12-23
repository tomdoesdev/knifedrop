# Runs and progression

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers starting a run, escaping or dying, saving, and what you unlock between runs.*

## What you start a run with [Direction]

1. **Choose [which Keeper](threat.md#choosing-your-keeper-direction) to go after.**
2. **Choose an [adventurer](adventurers.md),** who comes with their own starting gear.
3. **Pack your [delve deck](items.md#preparing-your-delve-deck-direction).**

You find the rest as you go, so every run is a new deck.

- Starting gear is free, so you can always go back in.
- **[Open]** You could also pick one piece of gear from storage, to set the direction for the run.

## Escaping and dying [Direction]

Loot is only yours once you get it out. **You win by beating the Keeper.**

**If you beat him:** everything you carried or found is safe, and you open [his chest](treasure.md#the-keepers-chest-direction). You can sell things, or put them in storage. Your adventurer lives, and grows stronger.

**If you die:** you keep your town, your unlocks, and anything in storage. You lose the adventurer, everything they'd learned, and everything they were carrying. You might get their equipped gear back, but you'll have to fight for it. See [Adventurers](adventurers.md).

## Meta progression [Direction]

There are two kinds of progress. **Adventurers grow while they survive, and lose it all when they die. Unlocks are permanent,** whatever happens on a run.

Each unlock is one of two kinds, and the game needs both:

| Kind | What it's for | Examples |
|---|---|---|
| **More power** | Beating harder dungeons | Threat that rises more slowly, a bigger delve deck, better boons |
| **More options** | Making runs different from each other | New Keepers, new cards to pack, new gear to find, and new starting gear, passives, and abilities for adventurers |

Power feels good, but if it's all you get, later runs are just the same run with bigger numbers. Options keep the game interesting after the power runs out.

**You can swap upgrades for free in town.** Trying a different build should never mean grinding for it again.

**Where unlocks come from**

| Source | What it unlocks |
|---|---|
| Valuables | Small, steady upgrades |
| Relics | Big changes, depending on who you give them to |
| Adventurers who retire | A small, lasting benefit from each one |
| Beating a Keeper for the first time [Idea] | New gear, new parts for adventurers, and harder [affixes](threat.md#affixes-direction) |

**The first Keeper should be beatable with no unlocks.** Upgrades should make you stronger, but never feel like a toll you have to pay before the game starts. Power upgrades also need a limit, or the easier dungeons become trivial.

**[Open]** Should a failed run still move you forward? Reaching a deeper level for the first time could unlock something, even if you die there.

**[Idea] Endings.** Beating every Keeper could be the true ending. Who you gave your relics to could decide what happens next, which gives players a reason to start again.

**Considered and left out:** a debt with a deadline. It would add pressure, but punish players who are still learning or having bad luck.

## Saving [Direction]

*The prototype does this. [Tech](tech.md#saving) explains how.*

**The game saves by itself after everything you do in the row, and as each fight starts.** If you quit in the middle of a fight, you start that fight again.

**Each fight has a fixed seed,** so starting it again gives you the same enemies, the same cards in the same order, and the same luck. Quitting doesn't get you a better hand.

**We don't try to stop players from replaying fights.** This is a single-player game. Players who don't want to cheese it won't, and players who do are playing the way they enjoy. It isn't worth adding rules to police it.

## Open questions [Open]

1. **How strong can unlocks make you?** They add up with how much an adventurer has grown. *Suggestion: cap both, so skill and deck-building still matter most.*
2. **Can you leave with your loot without beating the Keeper?** *Suggestion: yes, but only between levels, and it doesn't count as a win.*
3. **What do you lose if you die?** Is it also whatever you packed in your delve deck? *Suggestion: yes.*
