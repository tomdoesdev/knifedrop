# Read the screens

## Who do I wake up as?

![Marta stands under a lit lantern while Pip sleeps in the dark. The panel below shows what Marta can do.](built/who.png)

Everyone starts asleep in the dark. Point at someone to light the lantern over them, and the panel says what they can do. Click to choose them, and they stand up. Then choose **Go on**. You can also use the left and right arrows, then **Enter**.

Everyone needs the poses in [cell.lua](../../assets/look/moves/cell.lua) to sit down and get up.

## How do I get out?

![A hooded stranger holds a key as Marta runs toward the open gate.](built/escape.png)

After you choose **Go on**, a hooded stranger unlocks the gate and you run through it. Then you choose a dungeon. Click, or press **Space**, **Enter** or **Escape**, to skip this. **Less movement** leaves it out.

Change how long each part takes in [escape.lua](../../assets/look/moves/escape.lua). Everyone you can play as needs the poses there to run.

## What’s on this level?

![The Gaol offers a merchant, Chapel has three Skeletons and Vault has a chest. The two charged items sit below the table.](built/stacks.png)

Click a card or press **1**, **2** or **3**. The arrows focus a stack. **Enter** takes the shown action and **X** permanently passes a service or prize. A fight starts immediately. To compare what you can buy, visit the merchant. Leaving keeps the shop on the table.

## Where am I?

The top left tracks your level and wins toward Camp. The eye shows threat across both levels. The counters on the right show health, fragments, imbue slots, memories and deck size. Use **E** to change equipment.

![The Lantern shows Quiet Corner beneath the merchant. Its healing and threat are visible while the shop remains in place.](built/stacks-peek.png)

Press **L** for Lantern or **H** for Hook, then select a stack. **Escape** cancels before spending a charge. Click the reminder under a known card or press **R** on its stack to review it. Try the [wounded start](../board.md#try-the-fork-example).

## Can I come back to the shop?

![The same shop after using Quiet Corner. Marta has 35 health, 24 memories and the choice of a Ragged Cloak or Grudge Plate.](built/stacks-shop.png)

**Leave shop** keeps the merchant and the stock you saw. Buy with a number key or click an offer. Only the first purchase or trade at this shop raises threat. **× Pass** on the table gives up the whole shop for this run.

## Which fragment should I take?

![Three memory fragments to choose from: Chain Lightning, Ember and Spirit Ward.](built/fragments.png)

Each one says what it adds to a card. **Look for others** swaps all 3, once. To put a fragment into a card, press **I** between fights.

## What would a star change?

![A camp shows every card in the deck. The one picked costs 1 now, and would cost 0 with 2 stars.](built/camp.png)

Point at a card to see what it turns into. The price is in memories, and goes up for a card that has 2 stars already.

## What happens at 100 threat?

![At 100 threat the Bone King appears with a Skeleton Warrior and an Archer. Marta can prepare gear and cards before fighting.](built/stacks-keeper.png)

Finish choosing earned rewards. You can then change gear, merge spares or imbue cards before facing the Keeper. **Enter** starts the final fight.

## Is this hand any good?

**Redraw** is next to your draw pile, or press **Q**. It works once each fight, and fades once you’ve used it. The enemies and their next moves stay in view while you choose, because they decide which cards you need. A card you mark sinks and gets a cross. **Not now** becomes **Redraw 2** when you’ve marked 2. You can’t end your turn or play anything while you choose. **Not now** and **Escape** both keep the redraw for later.

## How much damage will I take?

The example below uses a fixed combat scenario.

![Two attacks on the red line deal 9 and 3 damage. The forecast above the adventurer shows 12.](built/fight.png)

The Ghoul and the first Crawling Hand can hit you this turn. The other hand needs to move closer. The striped part of your health bar shows how much you’ll lose if you end your turn now.

The cards in this example are for testing, so they’re plain. Try aiming Debug Hit at each enemy. The [dots on the card](symbols.md#which-enemy-should-i-aim-at) show when you’ll also gain 2 block. Hit the first Crawling Hand. It deals 6 damage, enough to defeat it and stop its attack. Your 2 block absorbs part of the Ghoul’s hit. While you aim, the forecast already shows it: 12 is crossed out, and 7 is beside it.

## What just happened?

Press **L** to open the [combat log](../rules.md#the-combat-log). Press **Tab** to switch between what you did and what happened to you. Use **Page Up** and **Page Down** to scroll. Press **Escape** to return to the fight.

## What should the ending show? [Direction]

After a loss, show the enemy and the move that ended the run. After a win, show daylight for the first time. In both cases, show how far the player got and who they became. Let them start again in one step.

The [early sketches](mockups/index.html) show the art direction. They use an older board and card layout.
