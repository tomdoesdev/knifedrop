# Runs and progression

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers starting a run, escaping or dying, saving, and what you unlock between runs.*

## What you start a run with [Direction]

You choose an [adventurer](adventurers.md), who comes with **their own starting gear, plus one item you pick from storage**. You find the rest as you go, so every run is a new deck.

- Starting gear is free, so you can always go back in.
- Your belt and backpack come with you too. They don't count as your one item, because they don't add cards.
- Your one item sets the direction for the run, and can be picked to suit whoever you're sending.
- **[Idea]** Bringing a second item could be a late unlock.

## Escaping and dying [Direction]

Loot is only yours once you get it out.

**If you escape:** everything you carried or found is safe. You can sell it, or put it in storage. Your adventurer lives, and grows stronger if they beat a boss.

**If you die:** you keep your town, your unlocks, and anything in storage. You lose the adventurer, everything they'd learned, and everything they were carrying. You have a chance to get their equipped gear back, but you'll have to fight for it. See [Adventurers](adventurers.md).

## Meta progression [Direction]

There are two kinds of progress. **Adventurers grow while they survive, and lose it all when they die. Unlocks are permanent,** whatever happens on a run.

Each unlock is one of two kinds, and the game needs both:

| Kind | What it's for | Examples |
|---|---|---|
| **More power** | Getting deeper in one run | Attention that rises more slowly, another belt slot, better shrines |
| **More options** | Making runs different from each other | New gear to find, and new starting gear, passives, and abilities for adventurers |

Power feels good, but if it's all you get, later runs are just the same run with bigger numbers. Options keep the game interesting after the power runs out.

**You can swap upgrades for free in town.** Trying a different build should never mean grinding for it again.

**Where unlocks come from**

| Source | What it unlocks |
|---|---|
| Valuables | Small, steady upgrades |
| Relics | Big changes, depending on who you give them to |
| Adventurers who retire | A small, lasting benefit from each one |
| Beating a boss for the first time [Idea] | New gear, and new parts for adventurers. This counts **even if you die afterwards**, so a failed run can still move you forward |

**The first boss should be beatable with no unlocks.** Upgrades should make you stronger, but never feel like a toll you have to pay before the game starts. Power upgrades also need a limit, or early bosses become trivial.

**[Idea] Endings.** Beating the Keeper is the true ending. Who you gave your relics to could decide what happens next, which gives players a reason to start again.

**Considered and left out:** a debt with a deadline. It would add pressure, but punish players who are still learning or having bad luck.

## Saving [Direction]

*The prototype does this. [Tech](tech.md#saving) explains how.*

**The game saves by itself at the beginning and end of every fight.** If you quit in the middle of one, you start that fight again.

**Each fight has a fixed seed,** so starting it again gives you the same enemies, the same cards in the same order, and the same luck. Quitting doesn't get you a better hand.

**We don't try to stop players from replaying fights.** This is a single-player game. Players who don't want to cheese it won't, and players who do are playing the way they enjoy. It isn't worth adding rules to police it.

**[Idea]** The game could also save while you explore, so you don't lose progress made since the last fight. The prototype does this after every step.

## Open questions [Open]

1. **How strong can unlocks make you?** They add up with how much an adventurer has grown. *Suggestion: cap both, so skill and deck-building still matter most.*
