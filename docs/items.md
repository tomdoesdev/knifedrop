# Equipment

## What a find changes

**[An item works once it has a place, and takes a free one by itself](../DESIGN.md#equipment-decided).** An ongoing benefit then applies right away. A triggered benefit works when its condition is met. You never have to draw the item.

If no free place fits, it goes in your **backpack**. You can always take a reward, because the backpack holds everything you aren’t using. Items there do nothing yet. Is it worth moving something to make room? The card on the table says “Won’t fit” before you choose it.

[Example] Take [the sword in the stone](threat.md#the-sword-in-the-stone). Its benefit applies to the first attack of your next fight, as long as it has a place, even if you go straight to the Ogre already on the table. You can plan around it before you see your hand.

A find from [an elite](../DESIGN.md#equipment-from-elites-idea) or from [digging at Camp](../DESIGN.md#camp-decided) would follow the same rule. Both sources of equipment are ideas. Two of the same item both work. A limit on the backpack, or losing it when you die, remains open.

## Making it fit

A class can have slots, a grid, both or neither.

- **A slot** holds one item of the right kind. Which weapon do you want today?
- **A grid** holds any items whose shapes fit together. Can you turn one to make room for another?

A big item can be worth more than two small ones, or an awkward shape can be the price of a strong effect. Those are the choices a grid is for. If everything always fits, the grid is only tidying up.

[Example] The sample class has a weapon slot and a small pack. It starts with four items. The game places three, and the fourth fits if you move things around.

Some items [add cards](content.md#equipment-and-recipes) to each fight while they have a place. Your deck stays the same. You see the cards before you take the item.

An item can also get stronger for [each item that touches it](content.md#items-that-touch). Then where you put it matters, and not only whether it fits.

[Stage 12](engine-plan.md#12-between-runs-and-comfort) covers leaving an item for a later run.

## Improving gear at the blacksmith

Combine two eligible pieces into one stronger item. The result takes a place like any other item, and can use the ones the pair leaves. There are no equipment stars or level prerequisites. What makes the result worth giving up the pair? [Recipes, access and which effects carry over](../DESIGN.md#open-questions-for-the-owner) remain open. You can use the result in another combination.

[Example] If you have two copies of Jab in a ten-card deck, you still have those same copies in ten after finding and combining gear. Your draw odds and [each Jab’s upgrade choice](../DESIGN.md#card-upgrades-decided) stay the same.

A blacksmith might also [sell equipment](dungeon.md#shops-worth-saving). Combining gear is the only confirmed service.

## Spending a spare die

[Stage 8](engine-plan.md#8-abilities-and-dice) will let you spend dice on equipment in combat for a special effect or to build up a charge. Is the effect worth a roll you could spend on a card? Spending a result leaves your [dice pool](dice.md#your-dice-and-this-turns-roll) unchanged.

[Example] **Gambler’s Flask** could take **one spare die per turn** and give you a random die based on what you’ve put in. Unlike [borrowing](combat.md#when-a-turn-looks-bad), this idea starts with a die you have now. The Flask is an example of equipment, separate from the potion idea below.

How and when you get a die back, how often, what the Flask keeps between uses and which properties of a die matter are open. There’s no promise of a better roll. Any die it introduces during combat belongs only to the combat dice pool and is gone by the end of that fight.

## Single-use items

A potion could be worth saving for a dangerous fight. Potions and [single-use exploration items](board.md#other-ways-to-explore) will share [one system](engine-plan.md#11-more-to-find-and-own). You find them and use them up. How many you can carry, and whether they have their own slots, are open. Equipment benefits never depend on having a consumable slot.

## In the engine

A piece has a name and [effects](combat.md#effects-that-react). The game writes its description from them, as it does for a card. It can also have a kind, which a slot checks, and a shape, which a grid checks. You can own any number, and two copies of the same piece both work.

A new item goes in the first free place that fits: slots before grids if the class lists them in that order, and unturned before turned. Nothing you already placed moves by itself. If nothing fits, the item goes in your backpack.

Outside a fight you can move an item, turn it or take it out. If you drop it on one other item, that item moves to the first free place that fits, or goes in your backpack. You can’t drop it on two items at once. During a fight nothing moves.

A class with no places works as before, and every item it owns is active.

A recipe names two pieces and what they make. Combining uses up both. You see the result before you agree, and whether it would have a place. The two pieces can be the same kind if a recipe says so, and a result can be part of another recipe. [How to write them](content.md#equipment-and-recipes) and [where items go](content.md#places-for-equipment).
