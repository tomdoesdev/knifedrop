# Write for the player

[Show the stakes](../DESIGN.md#what-makes-a-choice-matter) before players choose. Say who is affected, what it costs and which results are still uncertain. Use the same words on cards, in the terminal and in the combat log.

## Write the action first

Address the player as “you”. Name the target. Put a condition first when it tells the player whether the action applies.

| If the player needs to know… | Write something like… [Example] |
|---|---|
| Who a card affects | Stun the target. |
| When an effect applies | When you break a move, gain 4 block. |
| What a choice costs | Discard 1 attack to clear Fumble. |
| Why an action failed | That enemy is too far away. Aim at rank 1 or 2. |

Use digits for quantities and write ranges as “1 to 3”. Spell out health and experience. Give each sentence one job. Aim for 15 words and keep each sentence within 25.

## Use one term for each idea

These are current player terms. The same word should help a player recognize the same choice. For example, **Leave shop** keeps the merchant and **Pass** gives it up. When discussing design, call money currency. In this build [Memories, memory fragments and Unknown memory](classes.md#cards-or-currency) label three different things.

| Term | Meaning |
|---|---|
| Hit | One instance of direct damage. An attack can hit several times. |
| Break a move | Cancel a breakable attack or ability by dealing enough damage with hits while it’s being prepared. |
| Delay a move | Make it land later. |
| Interrupt | In this build, prevent a guard or end it without delaying the defender’s attack. |
| Off balance | The pause after an enemy’s move breaks. |
| Rank | A place in the enemy line. You can place a Totem in an empty rank. |
| Defeat | What you do when you reduce an enemy’s health to zero. |
| Negative card | A card such as Fumble or Strain that makes a turn harder. |

For the [dice design](../DESIGN.md#dice-pools-decided), use **dice pool** for what you own across the run, **combat dice pool** for the dice in this encounter and **results** for what you can spend this turn. Explain whether a marked die is required or [earns a bonus](dice.md#payment-and-bonuses).

## Check the wording in play

Use [placeholders](content.md#card-descriptions) for values that can change. Check the text before and after aiming. Make sure the terminal gives the same information without relying on symbols or colour.

[Automated checks](../sim/text_plain_test.go) flag long sentences and terms to avoid in Lua text. To check understanding, ask a player what they expect the card to do before they use it. This is how we apply ISO 24495-1:2023 to game text.
