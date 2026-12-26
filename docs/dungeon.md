# Choose a destination

Each path on the map takes you across one [stair](board.md). Look beyond the next stop. If you need to rest before a hard fight, choose a path that still lets you reach a camp.

## What each stop offers

| Stop | What happens | What to weigh |
|---|---|---|
| Camp | You can rest or prepare equipment. | Do you need relief now or a stronger start in every later fight? |
| Vault | You can open it for equipment or leave it shut. | Opening it raises [threat](threat.md). |
| Crypt | An Ogre guards the equipment. | Can you survive one more fight after the route? |
| Stairs | You move to the next level or face the Keeper at the last exit. | Enemies on the next level hit harder. |

See [stop effects](../assets/content/board/stops.lua) and [map paths](../sim/delve_map.go).

## At a camp

Your first choice rules out the other one for this visit. You can also leave without doing either.

- **Rest** to remove one [Strain](combat.md#strain-and-exhaustion) and end effects that last until you rest. You can rest again. Your first rest here gives you Well Rested, a single-use card that lets you heal or find cards in your draw pile.
- **Prepare equipment [Decided]** to gain one [slot](items.md#slots-decided) for the rest of the run. You can do this once per camp.

Each rest and each new slot costs the same amount of threat. [Resting can bring the Keeper](../scenarios/resting-can-bring-the-keeper.jsonl).

## Rest on the way

A Quiet Corner heals you, removes Strain and lets you start the next fight with an extra card. It costs a pick on the stair. A Chest can separate two fights too, but it won’t help you recover.
