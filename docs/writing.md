# Write for the player

Before players choose, they need to know what will happen, who it affects and what it costs. Use the same words on cards, in the terminal and in the combat log.

## Write the action first

Address the player as “you”. Name the target. Put a condition first when it tells the player whether the action applies.

| If the player needs to know… | Write something like… [Example] |
|---|---|
| Who a card affects | Stun the target. |
| When an effect applies | When you break a move, recover 4 exertion. |
| What a choice costs | Discard 1 attack to clear Fumble. |
| Why an action failed | That path is locked. Use a monster from your hand to force it. |

Use digits for quantities and write ranges as “1 to 3”. Spell out health and experience. Give each sentence one job. Aim for 15 words and keep each sentence within 25.

## Use one term for each idea

| Term | Meaning |
|---|---|
| Exertion | What most cards cost. You use exertion when you play them. Holding cards back helps you recover it. |
| Locked exertion | The part of the bar you can’t use until the fight ends. |
| Hit | One instance of direct damage. An attack can hit several times. |
| Break a move | Stop a move by dealing enough damage with hits. |
| Off balance | The pause after an enemy’s move breaks. |
| Route | The cards you choose on the stair. |
| Rank | A place in the enemy line. You can place a Totem in an empty rank. |
| Defeat | What you do when you reduce an enemy’s health to zero. |
| Negative card | A card such as Fumble or Strain that makes a turn harder. |

## Check the wording in play

Use [placeholders](content.md#card-descriptions) for values that can change. Check the text before and after aiming. Make sure the terminal gives the same information without relying on symbols or colour.

[Automated checks](../sim/plain_test.go) flag long sentences and terms to avoid in Lua text. To check understanding, ask a player what they expect the card to do before they use it. This is how we apply ISO 24495-1:2023 to game text.
