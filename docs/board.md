# Three Stacks

After a fight, pick one of three face-up cards. Each stack advances on its own. Leave a merchant where it is while you earn memories, or give up the shop to uncover the next card. [See the table](look/screens.md#whats-on-this-level).

## Choose one card

| Choice | What changes |
|---|---|
| Fight | Start [combat](combat.md) against the team shown. Win to remove the card and collect its rewards. |
| Use a room or claim a prize | Take its effect and uncover the next card after any choices. |
| Visit shop | Inspect the offers and buy what you want. Leave to keep the shop and its remaining stock on the table. |
| × Pass | Give up that service or prize for the run. You can pass even if you can’t afford anything. Enemies block their own stack until beaten. |

**Six wins** bring you to [Camp](dungeon.md#at-a-camp). The last fight’s rewards are yours, but all other rooms and shops expire. A full [threat meter](threat.md) brings the Keeper even sooner.

## Look underneath

Your two exploration items each start the [level](dungeon.md) with one charge. They leave your combat equipment slots free.

- **Lantern** shows the second card. You can review it for free while it stays covered.
- **Hook** switches the first two cards. You can do this blind, even against an enemy. The old top is still there, so the fight or purchase can wait.

Both leave the other two piles alone. Moving a card never triggers it. Nobody draws fresh stock, changes teams or rerolls a prize you’ve seen.

## Danger and rewards [Decided]

The danger shown on a fight is its level, from 1 to 3. Victory pays 2 plus danger in [memories](classes.md#cards-or-memories-decided) and offers a card. Turn the cards down for another 3 plus danger in memories.

A separate [prize](../assets/content/board/prizes.lua) uses your last victory on this level when you first see it, including by Lantern. Before any victory it uses danger 1. Claiming adds 2 threat even if you decline the contents. Passing costs nothing.

| Danger | Chest | Unknown memory |
|---|---|---|
| 1 | Find 1 item | Take 1 of 3 cards |
| 2 | Find 2 items | Take 1 of 4 cards |
| 3 | Find 3 items | Take 2 of 4 cards |

Unknown memories [favor cards that suit your deck](../sim/delve_unknown.go).

## How tough a fight is [Example]

After the first three ordinary victories, newly revealed danger 1 encounters get **Desperate**. Their starting enemies have 40% more health and deal 50% more damage. The Keeper’s starting team gets **Unleashed** for 25% more health and 15% more damage. See the [dungeon settings](../assets/content/dungeons.lua).

## Try the fork [Example]

Run `mise run game -- -replay scenarios/stacks-start.jsonl` or `mise run play -- -from scenarios/stacks-start.jsonl`.

1. Visit the merchant on the left. Look at the prices, then leave. In the terminal, enter `use 1` and `leave`.
2. Press **L**, then **1**. Quiet Corner is under the shop. Close the preview with **Escape**. In the terminal use `tool lantern 1`.
3. Press **H**, then **1** to bring Quiet Corner forward. Use it with **1**. In the terminal use `tool hook 1` and `use 1`. Health rises from 27 to 35 and threat from 38 to 40.
4. Visit the same shop again, or fight the Skeletons in the middle. Restart the example and try **× Pass** on the shop instead. You save both charges and lose the merchant.

[Recorded shop visit and fight](../scenarios/stacks-merchant.jsonl) · [Full run](../scenarios/whole-run-three-stacks.jsonl) · [Author a stack](../assets/content/README.md#three-stacks-and-exploration-items)
