# Threat and the Keeper

You’ve [broken out of your cell](../DESIGN.md#pitch), and the Keeper is hunting you. Threat shows how close he is to finding you. It can only rise. You can take as long as you like to think.

## What raises threat?

- **Starting a route** costs threat. Each monster you keep in hand adds more. Other cards in hand cost nothing.
- **Opening a vault** brings the Keeper a lot closer. Each camp, merchant and event [adds a little](dungeon.md#what-each-card-offers).
- **In a fight [Decided]**, some cards raise threat when you play them. Taking damage and spending turns cost no threat by themselves.

[Example] Start a route holding a level 1 Ogre and a Quiet Corner. You pay 1 for the journey and 2 for the Ogre. The Quiet Corner adds nothing. The Ogre grows after the journey. On the next stair, you could spend it to force a path instead of paying to keep it again.

[The cost calculation](../sim/stair.go) leaves out levels a monster gained from threat. Otherwise, a high threat level would make the next increase harder to avoid.

## What changes as threat rises?

New enemies can appear, including Ogres. Later deals can bring stronger groups. If a card shows you a team, that’s who you’ll meet. [The deal](../sim/stair_deal.go) fixes it before you choose. A hidden fight stays hidden until you arrive.

**When threat fills, the Keeper cuts the journey short.** Finish any fight in progress and choose any rewards you’ve earned. You lose the rest of the route, including prizes you haven’t reached. A full threat bar can bring the Keeper as soon as you commit.

Monsters you kept in hand can join the Keeper. So can enemies you still owe for forcing a path. See [how the interruption works](../sim/stair_walk.go) and [when it happens](../sim/stair_test.go).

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
