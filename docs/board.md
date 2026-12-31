# Exploring Three Stacks

**[Three Stacks is how you explore](../DESIGN.md#three-stacks-decided).** You can see the top card of each of three piles. You want the shop on the left, but can’t afford what you need. Do you keep it there and risk a fight in the middle? Give it up to find help underneath? Spend a tool to find out first?

**You can count on every card that’s been face up on top.** If you accept [a bargain that raises threat](threat.md#the-sword-in-the-stone), all three exposed choices are protected from that increase. The event itself still resolves. Any other top card you covered earlier keeps its identity too. A newly revealed encounter can be harder.

**A held offer keeps its terms.** [The sword in the stone](threat.md#the-sword-in-the-stone) shows a threat cost and an alternative for when you’re already at maximum. If you reach the maximum elsewhere, that same alternative now applies. Pay it or leave the sword.

## Finding the way forward

**[Design decision](../DESIGN.md#moving-through-a-chapter-decided)** In every phase before the last, look for a way out. We’re calling that card a **portal**. You don’t know which pile holds it. Explore, use a tool or get lucky. You might find it early. Revealing it leaves you on the same table.

[Example] The portal turns up on the left. You could take it now, or open the chest on the right first. **Choose the exposed portal** to continue with the same build and a new mix of cards on three fresh stacks. You’re still in the [same chapter](dungeon.md#phases-within-a-chapter).

In the last phase, one of the piles holds the **boss card** in place of a portal. Revealing it doesn’t start the fight. You can count on a [chance to use Camp](dungeon.md#reaching-camp-before-the-boss) before committing, even if a swap brings the boss forward. Camp might have been available earlier.

## The chest behind an elite

[Design example] A chest lies directly beneath an elite. Beat the elite and you might earn [card-upgrade currency](../DESIGN.md#card-upgrades-decided). The chest then becomes your next choice on that stack.

Or use the [Hook](#look-or-swap) to swap the chest forward and claim it first. The same elite is back on top, undefeated. Only winning the fight earns its reward. There’s just one chest, and beating the elite later won’t bring it back.

## Choose a top card

These controls and costs describe the current game. It [counts wins](#when-the-table-closes) and has no portals.

Only the pile you use advances. The other two cards stay where they are. You can keep choosing the same pile or switch after each decision.

| Action | What you keep or give up |
|---|---|
| **Fight** | Start [combat](combat.md) against the team shown. Win to clear the card and take your rewards. Enemies block their stack. You can fight elsewhere or move one back with the Hook. |
| **Use** or **Claim** | Take a room’s effect or a prize. Finish any reward choices before you see the next card. |
| **Visit** | Inspect the offers. Leave without choosing to keep the card. Taking a one-use offer clears it. |
| **Visit shop** | Check prices, buy or trade. **Leave shop** keeps the merchant on top with the same remaining stock. The shop still blocks the next card. |
| **× Pass** | Give up this copy of a service or prize, including any remaining stock, to uncover the next card. Passing adds no threat. You can pass even when you can’t afford the offer. |

Before a fight, check the team, opening effects, danger, rewards and [threat](threat.md). The risk to your health depends on how you fight. Once the last reward is settled, you return to the stacks unless the level ends or [this build’s Keeper catches you](threat.md#when-the-keeper-arrives).

## Look or swap

Each tool starts a level with 1 charge in the current game. They use no combat equipment slots. Both need a second card in the pile.

- **Lantern** reveals the second card without moving it. You can review a known card underneath for free.
- **Hook** swaps the top two, even if one is an enemy. Use it blind to save the Lantern, or look first to avoid a bad swap. Neither card triggers. The old top waits underneath.

**In this build, revealing a card settles what it is.** A peek can fix an enemy team before threat rises, reveal which event an Unknown contains or set a prize’s value before you win a harder fight. Looking doesn’t open a shop or draw the actual loot. A shop first stocks up when you visit. A swap, another fight or a reload won’t replace the team, reset a purchase or change a known prize tier.

The [design](../DESIGN.md#three-stacks-decided) protects every former top card. Whether a peek alone also fixes every threat effect on a card that has **never** reached the top is [open](threat.md#one-possible-model).

## When the table closes

**In the design, [maximum threat](threat.md#at-maximum-threat) leaves the table open.** Keep a shop on one stack, reach the maximum on another and finish taking your reward. You can return to the shop. You decide when to [take the portal](#finding-the-way-forward), regardless of how many fights you’ve won.

In the [current dungeons](dungeon.md#how-a-level-unfolds), 6 wins on any mix of stacks finish a level. Ordinary fights, Hounds and elites all count. A service left on the table is lost, even if you just earned enough to pay. You get the last fight’s rewards, then Camp opens unless [full threat brings the Keeper](threat.md#when-the-keeper-arrives). In this build that can happen even before the sixth win.

## Keep the shop or pass

[Example] Start [wounded beside a merchant](../scenarios/stacks-start.jsonl) with `mise run game -- -replay scenarios/stacks-start.jsonl` or `mise run play -- -from scenarios/stacks-start.jsonl`.

1. Visit the merchant on the left, then leave. In the terminal, type `use 1` then `leave`. The shop stays available.
2. Press **L**, then **1**. Quiet Corner is underneath. Close the preview with **Escape**. In the terminal, type `tool lantern 1`.
3. Press **H**, then **1** to bring Quiet Corner forward. Press **1** again to rest. In the terminal, type `tool hook 1` then `use 1`. Health rises from 27 to 35 and threat from 38 to 40. The same merchant is back on top.
4. Restart and **Pass** the shop instead (`pass 1`). Quiet Corner is now exposed. You’ve kept both charges but lost the shop. You still have to use the room to heal.

With the keyboard, use the arrows to select a stack. **Enter** uses its top card, **X** passes when allowed and **R** reviews a known card below. **Escape** cancels tool targeting before you spend a charge.

## Danger and rewards

A fight’s danger is its level, from 1 to 3. In this build a win on a stack pays 2 plus danger in [currency](classes.md#cards-or-currency) and offers a card. Decline the cards for another 3 plus danger. [Elites](dungeon.md#what-each-card-offers) and some other enemies also give their own rewards.

A separate [prize](../assets/content/board/prizes.lua) uses the danger of your last victory **on this level when you first see it**. Before any win it uses 1. Claiming adds 2 threat even if you decline the contents.

| Danger | Chest | Unknown memory |
|---|---|---|
| 1 | Find 1 item | Take 1 of 3 cards |
| 2 | Find 2 items | Take 1 of 4 cards |
| 3 | Find 3 items | Take 2 of 4 cards |

For future play, [class-card upgrades](../DESIGN.md#card-upgrades-decided) are available outside combat as soon as you earn the currency. There’s no need to hold a service open to spend it. A [blacksmith](items.md#improving-gear-at-the-blacksmith) combines two pieces of equipment. The new piece works immediately without changing your deck or draw odds. There’s no blacksmith on today’s table. How you’ll reach one is open.

[How the card offers are weighted](../sim/dungeon_unknown.go) · [Shop visit and fight](../scenarios/stacks-merchant.jsonl) · [Full run](../scenarios/whole-run-three-stacks.jsonl) · [Author a stack](../assets/content/README.md#three-stacks-and-exploration-items)

## What makes a good deal?

[Designers need control over the three piles together](../DESIGN.md#designing-the-whole-table-decided). For example, a fight, an Unknown event and a merchant could offer three different reasons to act, in any order. But what if the event turns out to be another merchant?

[Example] Suppose the opening must include a fight and **at most one shop**. Here are two actual deals for Marta in the Bone King’s dungeon. Both are legal today.

| Seed | Gaol | Chapel | Vault | Under the example rule |
|---|---|---|---|---|
| 2 | Merchant | Skeletons | Chest | Allowed. You can shop, fight or take the prize. |
| 11 | Merchant | Rats | Strange Merchant | Rejected. Two shops, even though one began as an Unknown. |

Three shops would also fail this example. [Today’s fixed opening fight](dungeon.md#how-a-level-unfolds) already prevents three shops at the start. No particular mix or blanket ban on repeats is settled. Would a card shop and a blacksmith [serve different enough purposes](dungeon.md#shops-worth-saving) to count separately?

**Compare complete deals.** Before showing the stacks for a phase, generate several complete deals and try different sequences of choices through each. Pick the best valid deal under the designer’s rules. Once play starts, the order stays put unless you change it. The game doesn’t pick your path for you.

**Later choices are different.** You may have kept that first shop open for several fights or pulled another one forward yourself. Should a new reveal avoid offering more of what you kept? A rule about the opening alone says nothing about that. A later preference can’t change a card you’ve already had on top.

[How today’s dealer works](content.md#the-board) · [How to compare deals](content.md#checking-a-whole-level)

## Other ways to explore

These [exploration ideas](../DESIGN.md#ideas-for-exploration) could change the choice between holding a useful card and reaching the one below.

**Spend an item.** A wider pool of single-use items could let you learn something or manipulate the stacks outside combat. The Lantern’s peek and the Hook’s pull are examples. What else would be worth spending an item on? How you get them, how many you can carry and whether they replace or accompany the current tools are open. Today’s charge and refill rules apply only to the tools described above. Whether these items overlap with [possible consumables](items.md#single-use-items) is open.

**Use your class.** Each starting class could have one distinct action outside combat. It might affect only the table or prepare you for an upcoming fight. With the same three cards showing, would a change of class lead you to do something different? Its effect and how often you could use it are open. This is separate from [changing a roll in combat](classes.md#your-class-in-this-build).

**Save a specialist shop.** [Different shops](dungeon.md#shops-worth-saving) might be worth keeping for different reasons. Would you hold a pile longer for a chance to buy a particular class card or to combine two pieces of gear?

In each case, a change in threat still leaves every former top card as shown.
