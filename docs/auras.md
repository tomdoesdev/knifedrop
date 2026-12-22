# Auras

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers conditions, such as burning or bleeding, that change you or an enemy for a while.*

**An aura is a condition on someone. A grant is one source's part in it.** Good and bad ones work the same way, like buffs and debuffs in World of Warcraft. **[Direction]**

Before this, every condition was its own special case in the rules. Now they share one system, so a new one is a few lines of Lua, and everything that cares about conditions can see it.

## How they work

- **Who:** you, or one enemy.
- **Every source is kept separately.** If your shield and a thrown knife both knock someone off balance, that's two grants.
- **What you see is the total, up to the aura's limit.** Two grants of an aura with a limit of 1 show as 1.
- **Using one up can leave another.** With two sources of Off balance, the first hit uses one, and the enemy is still off balance for the second.
- **The same source again** adds to its own grant, up to the limit, and starts its time again.
- **When only some get used up,** the one that would have run out first goes first.
- **They end with the fight.** Anything longer, such as Fatigue, is a fact about your run, not an aura.

### When things happen

1. **As your turn starts,** auras that hurt do their damage. Enemies go first, so you win if the last one burns to death before you'd bleed to death. Block doesn't help.
2. **Then each one loses a turn of its time,** and ends if there's none left. An aura an enemy gives you counts the turn that's about to start.
3. **When a hit lands,** auras change its damage. Then any that are used up by a hit lose one stack.
4. **When an enemy dies,** its own auras go, and so does anything it was keeping up on others.

### Forecasts

**The page shows exactly what a card would do to an enemy before you play it,** by trying it on a copy of the fight. This matters most for the card that fills the bar, because it happens twice. The first hit might use up an aura the second was counting on.

## The auras so far

All of these are **[Example]**, in `sim/content/auras.lua`.

| Aura | What it does | Where it comes from | What it shows |
|---|---|---|---|
| Overexerted | Enemies hit you for 2 more, for each stack | Filling the bar, or a very heavy load | A price that lasts all fight |
| Blinded | Loses its next action | Flash Powder | Something the rules look for |
| Burning | Loses 2 health a turn, for 3 turns | Sweep, from the torch | Damage that needs time |
| Off balance | The next hit does 3 more | Bash, from the shield | Something you set up, then use |
| Bleeding | You lose 2 health a turn, for 2 turns | The Cutthroat | Block it all, and it never starts |
| Inspired | Hits for 2 more | The Drummer, while it lives | Who should you kill first? |

The Drummer isn't in any of the five fights yet.

## What isn't an aura

Conditions belong here when **several things share them**. These stay in the rules, because the rules own them:

- **Exertion, block, being winded, and Fatigue.** Scripts can still read most of them.
- **Items applied to gear,** such as oil. They're on a piece of gear, not a person, and each piece only holds one.
- **An adventurer's passive.** It never starts or ends.

## Open questions

1. **Should anything remove your own auras?** *Suggestion: a bandage could stop bleeding, as well as going on gear.*
2. **Should some work against each other,** such as water putting out fire? *Suggestion: only once two of them meet often enough to notice.*

## Left for later

- **Auras on squares, objects, or doors,** such as burning ground. The dungeon would need them first.
- **Hidden auras.** So far you can see everything that affects a fight. If that changes, each grant needs to say who can see it.
- **Auras that weaken,** such as hitting for less. Every number only adds for now.
