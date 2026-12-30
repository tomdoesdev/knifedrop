# Read the screens

## Who do I wake up as?

![Marta stands under a lit lantern, chained to the wall of a cell. Pip is asleep in the dark. Along the bottom is what Marta can do.](built/who.png)

Everyone starts asleep in the dark. Point at someone to light the lantern over them, and the panel says what they can do. Click to choose them, and they stand up. Then choose **Go on**. You can also use the left and right arrows, then **Enter**.

Everyone needs the poses in [cell.lua](../../assets/look/moves/cell.lua) to sit down and get up.

## How do I get out?

![A hooded stranger stands in the passage with a key. The gate is open, and Marta is running for it. The chain is on the floor.](built/escape.png)

After you choose **Go on**, a hooded stranger unlocks the gate and you run through it. Then you choose a dungeon. Click, or press **Space**, **Enter** or **Escape**, to skip this. **Less movement** leaves it out.

Change how long each part takes in [escape.lua](../../assets/look/moves/escape.lua). Everyone you can play as needs the poses there to run.

## What’s on this level?

![A strip along the top shows 4 grids. The first is lit, and the last ends with a camp and the stairs. Below it is a grid with some empty squares. Lines join the cards, and Pip stands under 3 fights. One card further up is an elite, with a gold skull.](built/grid.png)

The strip along the top is every grid on the level. The one you’re on has a gold edge. Point at any of them to see what’s after its last row. If there’s nothing in one, it ends when you reach the top.

The lines are your ways up. The bright ones are those you can take next. A square with nothing in it has no way through.

A Fight and an elite don’t say who’s there. You find out when you arrive. An elite has a gold skull, so you can plan a way to it or around it.

The numbers at the top right are the fragments in your bag, your imbue slots, your memories and your cards. Your health is next to you, at the bottom.

## Where am I?

![A line runs from left to right, with a symbol for each place on the route. A pale dot is under the third, which is a skull. Below, Pip is next to a picture of the next fight, with buttons for equipment, cards and Fight.](built/ready.png)

The line is your route across the grid, and the dot is you. A smaller one stays at the top of the screen in fights, at stops and as you choose rewards. Red is a fight, and gold is an elite. Point at any symbol to see what it is.

You don’t see the places you pass. You only stop here to get ready for the next fight.

## Which fragment should I take?

![Three memory fragments to choose from: Chain Lightning, Ember and Spirit Ward.](built/fragments.png)

Each one says what it adds to a card. **Look for others** swaps all 3, once. To put a fragment into a card, press **I** while you plan a route.

## What would a star change?

![A camp shows every card in the deck. The one picked costs 1 now, and would cost 0 with 2 stars.](built/camp.png)

Point at a card to see what it turns into. The price is in memories, and goes up for a card that has 2 stars already.

## Try a stair and a fight

To try the choices below, run `mise run game -- -replay scenarios/stair-start.jsonl`. Pick Ghouls, then the Chest. You can also [try the same route in the terminal](../board.md#try-the-fork-example).

## Which path can I take?

![The Chest leads to Skeletons and Rats. A lock covers the Unknown memory next to them.](built/board.png)

Read the stair from the bottom up. The gold line is the way you’ve picked, and the lit cards are your next choices. Point at one to light up the cards it leads to. Everything else falls into shadow. To try the locked memory, select Skeletons in **Your hand** on the left, then the memory. You’ll have to fight the Skeletons first. Choose **Undo** to return to the fork.

**Why does the route cost 3 threat?** The journey costs 1. Keeping Skeletons in hand costs another 2. Point at a choice to see how it changes the forecast on the right. The rewards assume you win every fight.

Use the left and right arrows to compare choices. **Tab** cycles through your hand and back to an empty selection. **Enter** picks a card. **Z** or **Backspace** undoes a pick. Once you’ve picked every row, **Enter** starts the journey.

## Is this hand any good?

**Redraw** is next to your draw pile, or press **Q**. It works once each fight, and fades once you’ve used it. The enemies and their next moves stay in view while you choose, because they decide which cards you need. A card you mark sinks and gets a cross. **Not now** becomes **Redraw 2** when you’ve marked 2. You can’t end your turn or play anything while you choose. **Not now** and **Escape** both keep the redraw for later.

## How much damage will I take?

From the Chest, pick Skeletons on the stair. Choose Quiet Corner on the far right, then Unknown memory. Choose **Start**.

![Two attacks on the red line deal 9 and 3 damage. The forecast above the adventurer shows 12.](built/fight.png)

The Ghoul and the first Crawling Hand can hit you this turn. The other hand needs to move closer. The striped part of your health bar shows how much you’ll lose if you end your turn now.

The cards in this example are for testing, so they’re plain. Try aiming Debug Hit at each enemy. The [dots on the card](symbols.md#which-enemy-should-i-aim-at) show when you’ll also gain 2 block. Hit the first Crawling Hand. It deals 6 damage, enough to defeat it and stop its attack. Your 2 block absorbs part of the Ghoul’s hit. While you aim, the forecast already shows it: 12 is crossed out, and 7 is beside it.

## What just happened?

Press **L** to open the [combat log](../rules.md#the-combat-log). Press **Tab** to switch between what you did and what happened to you. Use **Page Up** and **Page Down** to scroll. Press **Escape** to return to the fight.

## What should the ending show? [Direction]

After a loss, show the enemy and the move that ended the run. After a win, show daylight for the first time. In both cases, show how far the player got and who they became. Let them start again in one step.

The [early sketches](mockups/index.html) show the art direction. They use an older board and card layout.
