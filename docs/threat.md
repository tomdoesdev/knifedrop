# Choosing risk before the boss

**[Design direction](../DESIGN.md#threat-direction)** Give players a reason to stop and weigh a major reward against a whole step of threat. Tell them what that step will do to the monsters they may face. The point is to let them decide whether their build can handle the change. A warning that the dungeon will get harder leaves them guessing.

[The game determines the boss](../DESIGN.md#chapters-and-bosses-decided). Its identity can still be a surprise. [An event could even decide which boss you face](dungeon.md#who-did-you-wake), independently of threat. The player can understand what a threat bargain changes without knowing the boss’s identity.

## The sword in the stone

[Example] Suppose threat runs from 0 to 5. At 4, you find the sword on the first [stack](board.md). A shop is open on the second. An Ogre waits on the third. You see both terms when the sword appears.

> **Take the sword.** Your first attack each fight strikes twice.
>
> **Below maximum, pay +1 threat.** At 4, this takes you to 5. In newly revealed fights, each Ogre hits back for 5 damage the second time you hit it in a turn.
>
> **Already at maximum, lose 10 maximum health instead.** Threat stays at 5.

**Take it at 4.** You pay the last threat step. You keep your maximum health. The [sword works immediately](items.md#what-a-find-changes). The Ogre on stack three keeps its moves, stats, allies and rewards. Only a newly revealed Ogre can gain the retaliation. If there’s more of the level to explore, you can return to the shop with its stock intact.

**Wait until 5.** Leave the sword in place and reach maximum threat elsewhere. The same offer still stands. Now show the effect on your maximum health before you commit. For example, your maximum would fall from 50 to 40. The price lowers your health limit. It deals no damage. You can walk away.

The reward, numbers, retaliation and alternative price illustrate one event. The [promise about exposed cards](../DESIGN.md#three-stacks-decided) holds even if you cover the sword or resume a save. The terms stay fixed. Your threat when you accept determines which price applies.

## At maximum threat

**[Keep exploring](../DESIGN.md#maximum-threat-decided).** Threat sets the danger of newly revealed encounters. Filling the meter never skips rewards, services or Camp. Under the [phase design](board.md#finding-the-way-forward), you still choose when to take an exposed portal or face the boss.

**Already at maximum when you accept? An event that would raise threat requires its alternative price.** Pay it or leave the reward. Threat stays at maximum. There’s no free reward, reset or extra danger beyond the cap.

## One possible model

[Idea] Five pips could show threat. Major events might raise it by one and some events could lower it by one. Each step could have a pool of changes to monsters’ abilities or behavior. Different runs could present different bargains at the same step. You’d see the specific change on offer in time to turn it down.

**Still open**

- How many steps are there, and where do you start? Can you lower threat? Could some steps become a floor you can’t go below again?
- When are changes chosen and first shown? If you’ve only scouted a card below the top, does that fix all its threat effects too?
- Do changes accumulate or replace one another? On the way down, which effects go away? When crossing a step again, what returns?
- Could the maximum lock, for example at the fifth step?

## In the current build

Today [choosing a dungeon](dungeon.md#starting-a-run-in-the-current-build) determines which Keeper hunts you. The points below, Hounds, rising danger and early confrontation are rules of this version. They explain existing runs. Neither the hunt nor a meter that only goes up is essential to the design.

### What raises threat?

The current meter runs from 0 to 100 and carries between levels. These are the [dungeon settings](../assets/content/dungeons.lua) and [vault costs](../assets/content/board/stops.lua) in the playable build.

| Action | Threat |
|---|---:|
| Win an ordinary fight, including a Hound pack | +4 |
| Win an elite fight | +6 total |
| Claim a stack prize, rest in Quiet Corner or take an event offer | +2 |
| First purchase or trade at each merchant, including the Strange Merchant | +2 once |
| Open a vault | +10 on level 1, +14 on level 2 |

Some combat actions make extra noise. Taking rewards from a fight costs no further threat. The vault pays its own listed cost in place of the usual service charge.

**Take your time.** Thinking, leaving an enemy alone, passing a card, browsing, returning to a shop, changing gear, using tools and visiting Camp add nothing. The price of keeping a card on top is what you can’t reach underneath it.

### What changes as threat rises?

At 20, 40, 60 and 80 the Keeper adds Hounds to the possible opposition. At 40 and 80 the minimum danger of new ordinary fights rises. [Already revealed teams](../sim/dungeon_stacks_deal.go) stay fixed, including Lantern discoveries. You can trust a known fight while taking a risk elsewhere.

### When the Keeper arrives

**Current build only.** The [design retires this forced encounter](#at-maximum-threat). At 100, finish the action or fight in progress. If you die, the run ends. If you survive, resolve all earned rewards first. The Keeper then takes priority over further shopping, Camp and the next level. This build still lets you [choose what to wear](items.md#finding-and-wearing-a-piece) and [imbue cards](classes.md#imbue-slots). Unchosen fights stay behind. Only the Keeper’s team enters.

[Example] [Open a vault at 95](../scenarios/vault-loud.jsonl). Its 10 threat fills the meter. You get both item choices before the Keeper. You can’t make another purchase on the way.

If the meter never fills, you face your chosen dungeon’s Keeper after the last Camp. Defeat the Keeper to escape. If you’re ready, an early confrontation may be worth giving up what’s left on the table.

### Who waits at the exit in this build

| Keeper | What to prepare for |
|---|---|
| [The Bone King](../assets/content/keepers/bone_king.lua) | He calls up more Skeletons. Can you reach him through the crowd? |
| [The Drowned Abbess](../assets/content/keepers/drowned_abbess.lua) | She adds Strain to your deck. Can you break her move before the water rises? |
| [The Furnace](../assets/content/keepers/furnace.lua) | Its slow fire attack hits hard. Can you stop it or survive it? |

Defeat the [Keeper’s Hound and its pack](../assets/content/monsters/hounds.lua) to earn [collars](../assets/content/board/treasure.lua). Each makes the Keeper more vulnerable to hits. A fight you could leave untouched may make the final one easier.
