# Equipment

## What a find changes

**[Ownership makes the piece ready](../DESIGN.md#equipment-decided).** An ongoing benefit applies right away. A triggered benefit works when its condition is met. You never have to draw the piece, equip it, find a slot or pay just to make it available.

[Example] Take [the sword in the stone](threat.md#the-sword-in-the-stone). Its benefit applies to the first attack of your next fight, even if you go straight to the Ogre already on the table. You can plan around it before you see your hand.

A find from [an elite](../DESIGN.md#equipment-from-elites-idea) or from [digging at Camp](../DESIGN.md#camp-decided) would follow the same rule. Both sources of equipment are ideas. How duplicate benefits interact and any limits on ownership remain open.

## Improving gear at the blacksmith

Combine two eligible pieces into one stronger item. It works immediately. There are no equipment stars or level prerequisites. What makes the result worth giving up the pair? [Recipes, access and which effects carry over](../DESIGN.md#open-questions-for-the-owner) remain open. Using the result in another combination is only an idea.

[Example] If you have two copies of Jab in a ten-card deck, you still have those same copies in ten after finding and combining gear. Your draw odds and [each Jab’s upgrade choice](../DESIGN.md#card-upgrades-decided) stay the same.

A blacksmith might also [sell equipment or remove cards](dungeon.md#shops-worth-saving). Combining gear is the only confirmed service. Removing a card would be a separate choice.

## Spending a spare die

[Idea] Some equipment could let you spend dice in combat for a special effect or to build up a charge. Is the effect worth a roll you could spend on a card? Spending a result leaves your [dice pool](dice.md#your-dice-and-this-turns-roll) unchanged.

[Example] **Gambler’s Flask** could take **one spare die per turn** and give you a random die based on what you’ve put in. Unlike [borrowing](combat.md#dice), this idea starts with a die you have now. The Flask is an example of equipment, separate from the potion idea below.

How and when you get a die back, how often, what the Flask keeps between uses and which properties of a die matter are open. There’s no promise of a better roll. Any die it introduces during combat belongs only to the combat dice pool and is gone by the end of that fight.

## Single-use items

[Idea] A potion could be worth saving for a dangerous fight. Consumables might have dedicated slots. Whether they share any rules or space with [single-use exploration items](board.md#other-ways-to-explore), how many you could carry and whether they refill are all open. Equipment benefits never depend on having a consumable slot.

## In the current build

The playable game still [treats equipment as cards](../sim/card_loadout.go) and uses spare copies and stars. There’s no blacksmith yet. The slots, timing, charges and effects below describe existing runs.

### Finding and wearing a piece

Each find offers up to 3 different pieces. Take 1 or [leave them all](../scenarios/equipment-choosing-a-find.jsonl). A new piece becomes a card in your deck for the run. You can [play it for free](../scenarios/equipment-free.jsonl) to wear it for that fight, even with no slots. It returns to the deck afterwards.

Open **Equipment** [before a fight](../scenarios/equipment-before-every-fight.jsonl) to put a piece in a slot. You’ll start wearing it instead of having to draw it. Any piece fits any slot. You can buy a slot from a [merchant](dungeon.md#merchants) or find one in an [event](dungeon.md#events).

### Copies and stars

You can only have [1 of each piece](../scenarios/equipment-spares.jsonl) in your deck or a slot. Other copies are spares. On the Equipment screen, [merge spares](../scenarios/equipment-merging.jsonl) for free to give that piece a star, up to 3. It stays equipped if you were wearing it.

- A piece [stops being offered](../scenarios/equipment-nothing-left-to-find.jsonl) once you have enough copies for 3 stars. If there’s nothing left to find, you get currency instead.
- A merchant [trades equipment for 2 spares](../scenarios/equipment-swapping-spares.jsonl) of other pieces.
- [Forgetting a piece](../scenarios/equipment-forgetting-takes-spares.jsonl) takes its spares too.

The [dungeon settings](../assets/content/dungeons.lua) give a find a 50% chance to include a piece you own when there’s a choice. [Merchants](../assets/content/board/stops.lua) use their own setting. If there aren’t enough new pieces, the [dealer](../sim/dungeon_copies.go) can offer several you own.

[Example] At 3 stars, Spiked Knuckles let you [deal all the target’s Bleeding at once](../scenarios/equipment-knuckles-tear-it-open.jsonl). Spend it to break a move now or leave it to hurt them over time.

### What works while you wear it

A passive effect starts as soon as you equip the piece. If 2 different pieces have the same effect, [each works by itself](../scenarios/equipment-each-piece-acts.jsonl).

Some pieces have an action that costs a charge. You can use [1 item each turn](combat.md#item-actions-in-the-current-build). The passive still works when the charges run out. Charges refill next fight.

If a piece gives you a card, you can play it right away. A [temporary card](../scenarios/equipment-gauntlet-comes-and-goes.jsonl) leaves the fight after you play it or at the end of the turn.
