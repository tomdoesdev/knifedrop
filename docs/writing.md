# Write for the player

[Show the stakes](../DESIGN.md#what-makes-a-choice-matter) before players choose. Say who is affected, what it costs and which results are still uncertain. Use the same words on cards and in the combat log.

## Write the action first

Address the player as “you”. Name the target. Put a condition first when it tells the player whether the action applies.

| If the player needs to know… | Write something like… [Example] |
|---|---|
| Who a card affects | Stun the target. |
| When an effect applies | After a direct hit, deal 2 more damage. |
| What a choice costs | Lose 10 maximum health. |
| Why an action failed | That enemy is too far away. Aim at rank 1 or 2. |

Use digits for quantities and write ranges as “1 to 3”. Spell out health and experience. Give each sentence one job. Aim for 15 words and keep each sentence within 25.

## Use one term for each idea

The same word should help a player recognize the same choice. For example, **Leave** keeps the shop and **Pass** gives it up. When discussing design, call money currency. In the game it’s coins for now.

| Term | Meaning |
|---|---|
| Hit | One instance of direct damage. An attack can hit more than once, or hit every enemy. Each hit counts as a hit. |
| Break a move | Stop a breakable move by dealing enough damage while the enemy prepares it. |
| Delay a move | Make it land later. |
| Interrupt | Stop a move before it lands, without the damage to break it. |
| Stop a move | Break it or interrupt it. |
| Change its plan | What an enemy does when it moves on to other moves. Say when, and never to what. |
| Guard | Take a share of the damage from hits on an ally. |
| Dispel | End a guard that’s already up. |
| Rank | A place in the enemy line. Rank 1 is closest to you. |
| Push back, pull forward | Move an enemy towards the back or the front of the line, a number of places. |
| Swap with rank 1 | Two enemies change places at once. |
| Defeat | What you do when you reduce an enemy’s health to zero. |

For the [dice design](../DESIGN.md#dice-pools-decided), use **dice pool** for what you own across the run, **combat dice pool** for the dice in this encounter and **results** for what you can spend this turn. Explain whether a marked die is required or [earns a bonus](dice.md#payment-and-bonuses).

## Check the wording in play

The game writes the words for [cards](../engine/internal/words/card.go) and [equipment](../engine/internal/words/effect.go) from what they do, so they can’t disagree with the rules. You write their names, the text for rooms, tools and class abilities, and [the words for a few effects](content.md#hidden-auras). Check that those match what they do. Check the card again while aiming it. Make sure the words give the same information without relying on symbols or colour.

No test checks for long sentences or words to avoid yet. To check understanding, ask a player what they expect the card to do before they use it. This is how we apply ISO 24495-1:2023 to game text.
