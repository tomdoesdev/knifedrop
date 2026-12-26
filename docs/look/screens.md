# Read the stair and your first fight

To try these choices, run `mise run game -- -replay scenarios/stair-start.jsonl`. Pick Ghouls, then the Chest. You can also [try the same route in the terminal](../board.md#try-the-fork-example).

## Which path can I take?

![The Chest opens Skeletons and Rats. A lock covers the Unknown memory between them.](built/board.png)

Read the stair from the bottom up. The gold borders show your next choices. To try the locked memory, select Skeletons in **Your hand** on the left, then the memory. You’ll have to fight the Skeletons first. Choose **Undo** to return to the fork.

**Why does the route cost 3 threat?** The journey costs 1. Keeping Skeletons in hand costs another 2. Point at a choice to see how it changes the forecast on the right. The rewards assume you win every fight.

Use the left and right arrows to compare choices. **Tab** cycles through your hand and back to an empty selection. **Enter** picks a card. **Z** or **Backspace** undoes a pick. Once you’ve picked every row, **Enter** starts the journey.

## How much damage will I take?

From the Chest, pick Skeletons on the stair. Choose Quiet Corner on the far right, then Unknown memory. Choose **Start**.

![Two attacks on the red line deal 7 and 2 damage. The forecast above the adventurer shows 9.](built/fight.png)

The Ghoul and the first Crawling Hand can hit you this turn. The other hand needs to move closer. The striped part of your health bar shows how much you’ll lose if you end your turn now.

Try aiming Punch at each enemy. The [dots on the card](symbols.md#which-enemy-should-i-aim-at) show when you’ll also gain 2 block. Hit the first Crawling Hand. Punch deals 6 damage, enough to defeat it and stop its attack. Your 2 block absorbs part of the Ghoul’s hit. The forecast drops from 9 to 5.

## What just happened?

Press **L** to open the [combat log](../rules.md#the-combat-log). Press **Tab** to switch between what you did and what happened to you. Use **Page Up** and **Page Down** to scroll. Press **Escape** to return to the fight.

## What should the ending show? [Direction]

After a loss, show the enemy and the move that ended the run. After a win, show daylight for the first time. In both cases, show how far the player got and who they became. Let them start again in one step.

The [early sketches](mockups/index.html) show the art direction. They use an older board and card layout.
