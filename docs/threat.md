# Threat and the Keeper

The Keeper is hunting you. Threat rises from 0 to 100 and follows you into the next level. Take as long as you like to think.

## What raises threat?

| Action | Threat |
|---|---:|
| Win an ordinary fight, including a Hound pack | +4 |
| Win an elite fight | +6 total |
| Claim a stack prize, rest in Quiet Corner or consume an event | +2 |
| First purchase or trade at each merchant | +2 once |
| Open a vault | +10 on level 1, +14 on level 2 |

Combat cards can make noise of their own. Taking combat rewards is free. So are passing, browsing, returning to a merchant, changing gear, using tools and visiting Camp. Unchosen enemies add nothing. The [vault](../assets/content/board/stops.lua) has an 18-point third rank for longer dungeons. Its cost replaces the usual service charge.

## What changes as threat rises?

At 20, 40, 60 and 80 the Keeper sends Hounds and can strengthen unseen groups. [Revealed encounters](../sim/dungeon_stacks_deal.go) stay fixed, including Lantern discoveries. Shops keep their wares.

**At 100, finish what you started.** Death ends the run. If you survive, take your earned rewards, including fragments, collars or item choices. The Keeper then takes priority over Camp, the next level and any further shopping. You can still equip gear and imbue cards before the fight. Only the Keeper’s own team enters. Defeat that Keeper to escape.

For example, [open a vault at 95](../scenarios/vault-loud.jsonl). Its 10 threat fills the meter. You get both item choices and go straight to the Keeper. You can’t buy another item on the way.

## The Keeper [Decided]

You choose a dungeon and its Keeper. If threat never fills, the Keeper waits at the last exit. Win the fight to escape.

[Example] Each Keeper calls for a different plan.

| Keeper | What to prepare for |
|---|---|
| [The Bone King](../assets/content/keepers/bone_king.lua) | He calls up more Skeletons. Can you reach him through the crowd? |
| [The Drowned Abbess](../assets/content/keepers/drowned_abbess.lua) | She adds Strain to your deck. Can you break her move before the water rises? |
| [The Furnace](../assets/content/keepers/furnace.lua) | Its slow fire attack hits hard. Can you stop it or survive it? |

Win a fight against the [Keeper’s Hound and its pack](../assets/content/monsters/hounds.lua) to earn [collars](../assets/content/board/treasure.lua). Each collar makes the Keeper more vulnerable to hits. That gives you a reason to take a fight you could avoid.

If your deck is ready, you might want the Keeper to come early. Check what you’ll give up before you fill the bar.
