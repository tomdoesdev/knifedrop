# Equipment

*Part of the [Knifedrop design](../DESIGN.md). See also [combat](combat.md) and [the dungeon](dungeon.md).*

You start each run empty-handed. A chest, monster drop, vault, crypt or successful coffin can offer equipment. Inspect each card and decide whether to keep it. Every copy you accept goes into your combat deck for the rest of the run. Passing leaves the deck smaller. Gear never takes up space in the board hand or adds threat for holding it.

## Before a fight

Open **Equipment** while arranging the board. Select a card from your deck to put it in a slot, or select one that's in a slot to send it back.

### Slots [Decided]

**A slot holds one piece of equipment, of any kind, and it's in play from the start of every fight.** Anything that isn't in a slot stays in your deck, and has to be drawn and played.

- **Everyone starts with a different number, and some with none.** [Adventurers](rules.md#adventurers) says how many. The numbers are **[Example]**.
- **You get more by [preparing equipment at a camp](dungeon.md#preparing-equipment-decided),** instead of resting there. There's no limit yet.
- **You can use two copies of the same piece,** in a slot each.
- **If they're full, take something out first.** Your selection stays in place across fights until you change it on the board.

Each fight starts with those copies already active. Shuffle the rest of your deck and draw the opening hand.

## During a fight

Play a drawn piece for its printed exertion. It equips once, even on overexertion. It doesn't need a slot, and nothing has to come off for it. It goes back in your deck after the fight, and what's in your slots stays the same.

Each equipped copy has its own passive, and its own charges if it has a quick action. A Burning Gauntlet has none, because it works by itself. Spend one charge and your **one quick action** to activate a piece for zero exertion. This shares the turn's action with your character ability and Shifting Ground. Passives keep working at zero charges. Charges refill at the next fight.

**What a piece does while you wear it is [an aura](auras.md),** which starts when you put it on. Two copies give you twice as much. **Each copy has its own effect [Decided],** so if it only works once a turn, that's once for each copy. Put a second one on after the first has had its go, and it still has its own.

A granted card is available immediately. Preview it before activating. It takes no hand space and stays until played or combat ends, unless it says otherwise. Pay its own cost when you play it. It goes to the graveyard and never reshuffles. A bonus draw from your existing deck still belongs to that deck.

## Prototype values

[Equipment definitions](../assets/content/items/) own each cost, passive, charge and granted card. Try [independent copies](../scenarios/equipment-each-copy-acts.jsonl), [temporary cards](../scenarios/equipment-gauntlet-comes-and-goes.jsonl), [Rupture](../scenarios/rupture.jsonl) and [Fierce recalculation](../scenarios/rupture-axe-fierce.jsonl).

**[Example]** Spiked Knuckles and a Rupture Axe are for the Striker's many small blows. The Knuckles make them bleed, and the Axe makes every blow after that hit harder.

## Controls

In combat, click an equipped piece or use **Z, X, C, V, B** for the first five. Choose a target for movement. For a granted card, confirm with **Activate** or Enter. Escape cancels the preview.

The terminal accepts `equip buckler`, `unequip buckler`, `play greatsword`, `activate iron_boots r2`, and `prepare` at a camp. Use a printed copy number such as `buckler#17` to distinguish duplicates. See [scenario commands](tech.md) and [an example that starts without slots](../scenarios/equipment-without-slots.jsonl).
