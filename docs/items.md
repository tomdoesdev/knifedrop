# Equipment

**Equipment is what links your classes [Direction].** Your class sets how you start, and a fragment changes 1 card. Only equipment works across your whole deck.

**Each find lets you choose 1 of 3 different pieces [Decided].** You can also [leave them all](../scenarios/equipment-choosing-a-find.jsonl). A new piece becomes a card in your deck for the rest of the run. It’s [free to play](../scenarios/equipment-free.jsonl), and it [never breaks a chain](../scenarios/equipment-never-breaks-a-chain.jsonl).

## Slots [Decided]

Open **Equipment** [any time before a fight](../scenarios/equipment-before-every-fight.jsonl). Put a piece in a slot to start every fight wearing it. Slots are the only way to be sure of a piece. A slot fits any piece, so you can wear any mix. There are no hand, head or body slots. You can buy a slot from a [merchant](dungeon.md#merchants), or find one in an [event](dungeon.md#events).

**You can use equipment even if you have no slots.** Draw the card and play it to wear it for that fight. It returns to your deck afterwards.

## Copies and stars [Decided]

**You can only have [1 of each piece](../scenarios/equipment-spares.jsonl) in your deck or a slot.** Any other copies are spares. You used to add every copy’s full effect, and 10 pairs of Spiked Knuckles ended most fights before the enemy acted.

**Copies are the only way to make a piece better.** Enough spares [merge into your piece](../scenarios/equipment-merging.jsonl) to give it another star, up to 3. You merge them yourself on the **Equipment** screen, for free.

- A piece [stops being offered](../scenarios/equipment-nothing-left-to-find.jsonl) once you have enough copies for 3 stars. If there’s nothing left to find, you get a few memories instead.
- A merchant [swaps 2 spares](../scenarios/equipment-swapping-spares.jsonl) for a piece on sale.
- [Forgetting a piece](../scenarios/equipment-forgetting-takes-spares.jsonl) takes its spares too [Idea].

**Half of all finds include a copy [Decided].** Third stars are a fair goal, but not a sure thing. Never offer more than 1 copy at a time. If third stars are too common, raise the merchant’s price before you change the odds. Both are in the [dungeon’s settings](../assets/content/dungeons.lua) and the [merchant’s](../assets/content/board/stops.lua).

## What makes a good piece

- It starts from something at least 2 classes can do.
- It pays you back in a different way, so more hits don’t only mean more damage.
- **The second star does the same job better. The third changes how you use the piece.** [Example] 3-star Spiked Knuckles don’t add more Bleeding. They let you [deal all of it at once](../scenarios/equipment-knuckles-tear-it-open.jsonl) to break a move now.

## What works while you wear it

A passive effect starts working as soon as you equip the piece. If 2 different pieces have the same effect, [each works by itself](../scenarios/equipment-each-piece-acts.jsonl).

You can also use some pieces, often once they have 3 stars. This costs a charge. You can use [1 item each turn](combat.md#items-and-your-ability-direction). The passive still works when the charges run out. Charges refill next fight.

If a piece gives you a card, you can play it right away. A [temporary card](../scenarios/equipment-gauntlet-comes-and-goes.jsonl) leaves the fight after you play it, or at the end of the turn.
