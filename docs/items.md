# Equipment

**Equipment rewards [Decided].** You can find equipment after a fight, in a Chest, at a vault, in a crypt or with a merchant. Each piece you accept becomes a card in your combat deck for the rest of the run. It takes no space in your hand on the stair. You can inspect an offer and pass.

## Slots [Decided]

Open **Equipment** while planning a route. Put a piece in a slot to start every fight wearing it. Take it out to put it back in your deck. Your choices stay in place until you change them.

A slot fits any piece. Two copies take two slots. You can buy a slot from a [merchant](dungeon.md#merchants), or find one in an [event](dungeon.md#events).

**You can use equipment even if you have no slots.** Draw the card and pay its exertion cost to wear it for that fight. It equips once, even if you [overexert](../scenarios/equipment-overexertion.jsonl). It returns to your deck after the fight.

## What works while you wear it

A passive effect starts working as soon as you equip the piece. Each copy has its own effect [Decided]. If it works once per turn, a second copy can still work that turn.

Some pieces also have an action. Activating one costs a charge and your [quick action](combat.md#quick-action-decided). The passive still works when the charges run out. Charges refill next fight.

[Example] The [Buckler](../assets/content/items/buckler.lua) gives block the first time an attack misses you each turn. You can also spend a charge to gain block before a hit. [Two Bucklers](../scenarios/equipment-two-bucklers.jsonl) give you two sets of charges, but you still have only one quick action.

If a piece gives you a card, you can play it right away. Check the card’s own cost. A [temporary card](../scenarios/equipment-gauntlet-comes-and-goes.jsonl) leaves the fight after you play it, or at the end of the turn. A bonus draw from your deck still belongs to you.

## Try it

In the terminal, use `equip buckler` before a fight, `play buckler` if you draw it, or `activate buckler` while wearing it. Use the copy number, such as `buckler#17`, to tell identical pieces apart. In the game, select the piece to see what you can do.
