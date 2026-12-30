# What was built, and what to decide

Memory fragments, stars, elites, merchants and linked grids are all in the game. This page lists what was chosen for you along the way, so you can change it. The guides to [classes](classes.md) and [each level](dungeon.md) have the rules. The [design note](talent-redesign.md) says why.

## Play it

Run `mise run game`. Press **I** while you plan a route to see your classes, slots and cards, and to put a fragment into a card. In the terminal, run `mise run play` and type `help`.

## Choices to check [Open]

Each of these was picked to finish the build. Keep it, or change the number or rule.

| What | Picked | Where to change it |
|---|---|---|
| Grids on each level | 4 on level 1, and 5 on level 2 | `count`, under `grids` in [dungeons.lua](../assets/content/dungeons.lua) |
| Ways to start a grid | 3 | `starts`, in the same place |
| Paths on a grid | 5, which leaves about 9 of the 25 squares empty | `paths`, in the same place |
| First row for elites and rests | 3 | `from_row` in [hidden.lua](../assets/content/monsters/hidden.lua) and [events.lua](../assets/content/board/events.lua) |
| Elites | 2 in each deck | `deck`, in the same place |
| Easy fights at the start | 3, against rats or skeletons | `easy` and `early` in [dungeons.lua](../assets/content/dungeons.lua) |
| Who a fight could be | Harder groups are more likely on level 2 | `meets` in [dungeons.lua](../assets/content/dungeons.lua) |
| How often each card turns up | About half are fights | `deck` in [dungeons.lua](../assets/content/dungeons.lua) |
| Rests | 3 Quiet Corners in each deck. A simple auto-player won 43 runs in 300, or 14%. With the map we had before, it won 20% | `deck` in [dungeons.lua](../assets/content/dungeons.lua) |
| Memories after a fight | 2, and 1 for each danger. Turning down the cards adds 3, and 1 for each danger | `learn` in [dungeons.lua](../assets/content/dungeons.lua) |
| A star | 12 memories for the second, and 24 for the third. A merchant asks for 4 more | [stops.lua](../assets/content/board/stops.lua) |
| Imbue slots from merchants | Up to 2 in a run, for 24 and then 40 | [stops.lua](../assets/content/board/stops.lua) |
| Sleeping at a camp | Heals 40% of your maximum health | [stops.lua](../assets/content/board/stops.lua) |
| A camp, merchant or event | Adds 1 threat | [stops.lua](../assets/content/board/stops.lua) |
| Looking for other fragments | Once for each elite | [rewards.go](../sim/rewards.go) |
| The Pugilist’s 2 new starting cards | Punch and Guard | [class.lua](../assets/content/classes/pugilist/class.lua) |
| Cards from Heavy hands and Grappler | The Pugilist can find them | [cards.lua](../assets/content/classes/pugilist/cards.lua) |
| What a fragment is worth | A guess for each one | [prices.lua](../cmd/budget/prices.lua) |

## What the auto-player found [Example]

A simple auto-player played 100 runs for each row. It isn’t as clever as a person, so only use this to compare. These runs were before the map was replaced by grids, so they’re out of date.

| Adventurer and Keeper | Runs won |
|---|---|
| Marta, the Furnace | 54% |
| Marta, the Drowned Abbess | 81% |
| Marta, the Bone King | 65% |
| Pip, the Drowned Abbess | 43% |
| Pip, the Bone King | 25% |

A run had about 15 fights. It ended with about 66 threat, 32 cards, 5 or 6 imbue slots, 4 fragments in use, 2 added stars and nearly 40 memories left over. So slots are easier to get than fragments, and memories may be too easy to come by. [Play a run](plan.md) before you change either.

## Not built yet

- A wider set of cards for the Pugilist
- Stars for any card outside the Pugilist’s starting deck
- Cards for the Berserker and the Trapper, and a balanced deck for the Shaman
- Things you keep between runs, such as more chances to look for fragments
- A stronger elite at the end of level 1
