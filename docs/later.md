# Earlier ideas

These sketches explored questions about replaying a run. They were never a release plan. [Design decisions](../DESIGN.md) and [current playtest questions](plan.md) are separate.

[Any unlocked chapter can start a fresh run](../DESIGN.md#chapters-and-bosses-decided). [Optional difficulty and completion records](dungeon.md#replaying-a-chapter-for-a-challenge) are under discussion. The earlier ideas below don’t set conditions for chapter access.

| Question | Earlier suggestion | What made it uncertain |
|---|---|---|
| What could make a fresh run different? | Unlock more starting choices or offer a harder rule. | Would a new player still have a fair chance? Would the rule change anyone’s decisions? |
| Could a loss leave a trace? | Encounter the previous adventurer. | A powerful earlier run could make the next one unwinnable. |
| Could pressure be adjustable? | A relaxed mode could delay the Keeper until the exit. | Without an early confrontation, what keeps an extra reward risky? |
| Could a declined reward matter? | Give the Keeper something the player passed up. | Getting stronger could feel like a punishment. |
| Could gear change target selection? | Spread an ailment after a defeat or leave a trap in an emptied rank. | The effect might decide the rest of a fight for you. |

The Keeper was the boss of the first version, and hunted you through the dungeon. In the design, [maximum threat](../DESIGN.md#maximum-threat-decided) lets you keep exploring at full danger. Ordinary chapter progress brings you to the boss.

## What the first version had

The first version of the game was removed on 31 December 2026, when the new engine took over. Its last commit is `5b4f94f`. To read one of its files, use `git show 5b4f94f:sim/doc.go`. Its rules were in `sim`, its content in `assets/content` and its examples in `scenarios`.

The new engine doesn’t have these. Bringing one back means deciding it still belongs in the [design](../DESIGN.md), then adding a general operation for it.

| Mechanic | What it did |
|---|---|
| Moving enemies | Push or pull an enemy to another rank, so its attack or yours can’t reach. |
| Cards you place | Leave something in a rank, such as a trap or a Totem. |
| Conditions on enemies | Burning, Bleeding, Blind, a stun and the Shaman’s [hexes](shaman.md#hexes). |
| Keywords | Keep a card between turns, always start with it, or lose it once it’s played. |
| Negative cards | Cards that get in your way until you clear them. |
| Chains | A free card for playing others in order. Whether to keep them was never settled. |
| Hits that grow when delayed | A delayed attack landed harder. |
| Permanent block | Block that lasted until damage used it up. |
| Moments an effect can wait for | A move breaking, an enemy dying, being hit, a die being rolled and others. |

The design has already replaced stars, memory fragments, imbue slots, equipment cards, threat points and the six-win goal.
