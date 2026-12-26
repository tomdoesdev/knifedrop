# Equipment

*Part of the [Knifedrop design](../DESIGN.md). See also [combat](combat.md) and [the dungeon](dungeon.md).*

You start each run empty-handed. A chest, monster drop, vault, crypt or successful coffin can offer equipment. Inspect each card and decide whether to keep it. Every copy you accept goes into your combat deck for the rest of the run. Passing leaves the deck smaller. Gear never takes up space in the board hand or adds threat for holding it.

## Before a fight

Open **Equipment** while arranging the board. Select a card from your deck to prepare it, or select a prepared card to send it back. You have three slots, or five as Pip. Each piece takes one slot. You also have two hands, so a Greatsword fits alongside Iron Boots but conflicts with a Buckler. You can wear two copies of the same piece if they fit.

Each fight starts with your chosen copies already active. Shuffle the rest of your deck and draw the opening hand. Your selection stays in place across fights until you change it on the board.

## During a fight

Play a drawn piece for its printed exertion. It equips once, even on overexertion. If you run out of hands or slots, choose which copies to remove and confirm the trade. Those cards sit in the graveyard for this fight. What they were giving you ends immediately, but you keep any card they already gave you. Your starting selection stays unchanged.

Each equipped copy has its own passive, and its own charges if it has a quick action. A Burning Gauntlet has none, because it works by itself. Spend one charge and your **one quick action** to activate a piece for zero exertion. This shares the turn's action with your character ability and Shifting Ground. Passives keep working at zero charges. Charges refill at the next fight.

**What a piece does while you wear it is [an aura](auras.md),** which starts when you put it on and ends when you take it off. Two copies give you twice as much. If it only works once a turn, that's once for both together, and putting on another copy doesn't give you a second go.

A granted card is available immediately. Preview it before activating. It takes no hand space and stays until played or combat ends, unless it says otherwise. Pay its own cost when you play it. It goes to the graveyard and never reshuffles. A bonus draw from your existing deck still belongs to that deck.

## Prototype values

| Card | Hands | Equip cost | Passive | Quick action | Charges |
|---|---:|---:|---|---|---:|
| Burning Gauntlet | 1 | 2 | [Fierce](auras.md#boons-decided) 1, so each blow does 1 more, including all three of a Flurry. Kindled: gain a Flamethrower at the start of each turn. | None | |
| Hookblade | 1 | 1 | Snagging 3: the first blow each turn against an enemy you moved that turn deals 3 extra damage. | Pull a chosen enemy forward one rank. | 2 |
| Buckler | 1 | 1 | Deflecting 3: gain 3 block on the first enemy miss each turn. | Gain 5 block. | 2 |
| Greatsword | 2 | 2 | Cleaving 3: your first hit on rank 1 or 2 each turn deals 3 damage to the enemy directly behind the target. | Gain Wide Swing. Spend 2 exertion to deal 6 damage to ranks 1 and 2. | 1 |
| Iron Boots | 0 | 1 | Stomping 3: the first enemy you push each turn takes 3 damage after moving. | Push a chosen enemy back one rank. | 2 |
| Bell Charm | 0 | 1 | Resounding 3: gain 3 block the first time you break an enemy move each turn. | Draw a bonus card. | 1 |

**Flamethrower** costs 2 exertion, and applies Burning 2 to ranks 1–3 for two turns. It's a temporary card. If you haven't played it when your turn ends, it's gone, and it's never in your deck or discard pile. Put a Gauntlet on during a fight, and you get the first one next turn.

## Controls

In combat, click an equipped piece or use **Z, X, C, V, B** in slot order. Choose a target for movement. For a granted card, confirm with **Activate** or Enter. Escape cancels the preview. Choose a replacement by clicking a listed option or pressing its number.

The terminal accepts `equip buckler`, `unequip buckler`, `play greatsword remove hookblade buckler` and `activate iron_boots r2`. Use a printed copy number such as `buckler#17` to distinguish duplicates. See [scenario commands](tech.md) and [a complete swap example](../scenarios/equipment-replacement.jsonl).
