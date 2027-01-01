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

The reward, numbers, retaliation and alternative price illustrate one event. The [promise about exposed cards](../DESIGN.md#three-stacks-decided) holds even if you cover the sword or resume a save. The price and the reward stay fixed. Your threat when you accept decides which price applies, and which change to monsters you’re warned about.

## At maximum threat

**[Keep exploring](../DESIGN.md#maximum-threat-decided).** Threat sets the danger of newly revealed encounters. Filling the meter never skips rewards, services or Camp. Under the [phase design](board.md#finding-the-way-forward), you still choose when to take an exposed portal or face the boss.

**Already at maximum when you accept? An event that would raise threat requires its alternative price.** Pay it or leave the reward. Threat stays at maximum. There’s no free reward, reset or extra danger beyond the cap.

## One possible model

[Idea] Five pips could show threat. Major events might raise it by one and some events could lower it by one. Each step could have a pool of changes to monsters’ abilities or behavior. Different runs could present different bargains at the same step. You’d see the specific change on offer in time to turn it down.

**Still open**

- How many steps are there, and where do you start? Can you lower threat? Could some steps become a floor you can’t go below again?
- When are changes chosen and first shown?
- Do changes accumulate or replace one another? On the way down, which effects go away? When crossing a step again, what returns?
- Could the maximum lock, for example at the fifth step?

## In the engine

The engine has one working version of this, for trying out the idea.

- **Each chapter lists its steps.** A step can change several enemies. Each one gets a new first move, a [condition](combat.md#conditions) to start with or both. The number of steps is the maximum.
- **Only a bargain raises threat.** Accepting one takes you up a step. At maximum, it takes some of your maximum health instead. Nothing lowers threat yet.
- **Each step replaces the last.** At step 2, new fights follow step 2 alone.
- **A card keeps the threat it had when it first reached the top.** It still does after a swap or a reload. Looking under a card doesn’t fix it.
- **You see what changed.** A condition shows on the enemy. If a change can’t be seen, the author has to describe it.

You carry threat from one phase to the next. [How to write the steps](content.md#rooms-and-chapters).
