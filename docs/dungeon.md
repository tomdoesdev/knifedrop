# Choose a destination

The map shows every stop on the level, and the paths between them. You can plan a way to a camp, a merchant or an elite several stops ahead.

Some stops have a [stair](board.md) on the way, and you fight to reach them. You arrive at the others at once. Those are quiet stops.

## What each stop offers

| Stop | What happens | What to weigh |
|---|---|---|
| Fight | You cross a stair. Nothing guards the end. | It’s the easiest way to earn memories and cards. |
| Elite | A strong enemy guards the end. Beat it for a [memory fragment and an imbue slot](classes.md#memory-fragments-decided). | The map shows its class. Is that the one your deck needs? |
| Vault | You cross a stair, then open it for equipment or leave it shut. | Opening it raises [threat](threat.md) a lot. |
| Crypt | An Ogre guards the equipment. | Can you survive one more fight after the route? |
| Camp | You choose 1 of 3 things to do. | What does your deck need most? |
| Merchant | You spend memories. | Is anything here worth more than a star? |
| Unknown | You find out when you get there. | It’s quiet, but you can’t plan for it. |
| Stairs | You go to the next level, or face the Keeper at the last exit. | Enemies on the next level hit harder. |

**A quiet stop adds 1 threat [Example].** So a long, safe path brings the Keeper closer.

## What every map promises

However you go through a level, you meet the same number of elites and pass at least 1 camp. No path is a dead end.

[Example] Each level has 8 stops before its stairs. Every path meets 2 elites on level 1, and 3 on level 2. To change that, change 1 number for each level in the [dungeon’s file](../assets/content/dungeons.lua).

[How a map is drawn](../sim/map_plan.go) · [Every stop](../assets/content/board/stops.lua) · [Checks on hundreds of maps](../sim/delve_map_test.go)

## At a camp

Choose 1 [Decided]. You can also leave without doing any of them.

- **Sleep** to heal 40% of your maximum health and remove 3 [Strain](combat.md#strain-and-exhaustion) [Example]. It also ends anything that lasts until you rest.
- **Dream** to spend memories on a [star](classes.md#stars-decided) for 1 card. You see the card before and after.
- **Forget** to take 1 card out of your deck for the rest of the run.

Try [sleeping](../scenarios/camp-sleeping.jsonl), [dreaming](../scenarios/camp-adding-a-star.jsonl) or [forgetting](../scenarios/camp-forgetting-a-card.jsonl).

## Merchants

A merchant sells cards from your classes, equipment, stars, equipment slots and imbue slots. They’ll also make you forget a card, for a high price. Buy as much as you can pay for, or [swap spare copies](items.md#copies-and-stars-decided) for equipment.

A camp is cheaper, but you only get to do 1 thing. [See a visit](../scenarios/merchant.jsonl).

## Events

An Unknown stop is one of these [Example]:

- **Echoing Hall.** Copy a fragment you already have, or take some memories.
- **Old Bandolier.** Gain an equipment slot, or take a piece of equipment.
- **Strange Merchant.** They sell what other merchants do, for less.

## Rest on the way

A Quiet Corner on the stair heals 15% of the health you’ve lost on that stair, removes Strain, and lets you start the next fight with an extra card. It costs a pick. A Chest can separate 2 fights too, but it won’t help you recover.
