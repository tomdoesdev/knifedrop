# Equipment

**Equipment rewards [Decided].** You can find equipment after a fight, in a Chest, at a vault, in a crypt or with a merchant. Each find lets you [choose 1 of 3 different pieces](../scenarios/equipment-choosing-a-find.jsonl), or leave them all. A new piece becomes a card in your combat deck for the rest of the run. It takes no space in your hand on the stair.

**Equipment is [free to play](../scenarios/equipment-free.jsonl).** It never overexerts you. It [never breaks a chain](../scenarios/equipment-never-breaks-a-chain.jsonl) either [Decided].

## Slots [Decided]

Open **Equipment** while planning a route, or [at any stop on the map](../scenarios/equipment-on-the-map.jsonl). Put a piece in a slot to start every fight wearing it. Take it out to put it back in your deck. Your choices stay in place until you change them.

A slot fits any piece. You can buy a slot from a [merchant](dungeon.md#merchants), or find one in an [event](dungeon.md#events).

**You can use equipment even if you have no slots.** Draw the card and play it to wear it for that fight. It returns to your deck after the fight.

## Copies and stars [Decided]

**You can only have [1 of each piece](../scenarios/equipment-spares.jsonl) in your deck or a slot.** Any other copies are spares. They stay in your inventory, so you never draw them.

**Copies are the only way to make a piece better.** Enough spares [merge into your piece](../scenarios/equipment-merging.jsonl) to give it another star, up to 3. [Example] The second star takes 2 spares, and the third takes 3 more. You merge them yourself on the **Equipment** screen, for free. A star on the button shows that something is ready. A piece in a slot stays there.

**Spares are never wasted:**

- A piece [stops being offered](../scenarios/equipment-nothing-left-to-find.jsonl) once you have enough copies for 3 stars. If there’s nothing left to find, you get a few memories instead.
- A merchant [swaps 2 spares](../scenarios/equipment-swapping-spares.jsonl) for a piece on sale. They can be of any other piece.

[Forgetting a piece](../scenarios/equipment-forgetting-takes-spares.jsonl) takes its spares too [Idea].

[Example] With 2 stars, [Spiked Knuckles](../assets/content/items/spiked_knuckles.lua) give twice the Bleeding. With 3, you can also use them once a fight to [deal all of an enemy’s Bleeding at once](../scenarios/equipment-knuckles-tear-it-open.jsonl). It adds no damage, but it can break a move, and Bleeding can’t.

[The plan](equipment-plan.md#the-first-5-items-example) covers what every piece does at each star, and the odds of finding copies.

## What works while you wear it

A passive effect starts working as soon as you equip the piece. If 2 different pieces have the same effect, [each works by itself](../scenarios/equipment-each-piece-acts.jsonl). An effect that works once per turn then works once for each piece.

You can also use some pieces, often once they have 3 stars. This costs a charge. You can use [1 item each turn](combat.md#items-and-your-ability-direction), and it doesn’t stop you from using your ability. The passive still works when the charges run out. Charges refill next fight.

[Example] The [Shepherd’s Crook](../assets/content/items/shepherds_crook.lua) gives back exertion when a card moves an enemy. With 3 stars, you can use it so that your next card that moves an enemy also [stuns everyone it moves](../scenarios/equipment-crook-stuns-who-you-move.jsonl).

If a piece gives you a card, you can play it right away. Check the card’s own cost. A [temporary card](../scenarios/equipment-gauntlet-comes-and-goes.jsonl) leaves the fight after you play it, or at the end of the turn. A bonus draw from your deck still belongs to you.

## Try it

In the terminal, use `equip grudge plate` between fights, or `play grudge plate` if you draw it. Use `merge grudge plate` once you have enough spares, and `activate grudge plate r1` once it has 3 stars. In the game, select the piece to see what you can do.
