# Choose a route on the Hollow Stair

The Hollow Stair is a grid of cards. Each [level](dungeon.md) has several, one after another.

Choose any card in the bottom row. Follow its paths to the next row. Keep going until you’ve chosen one card from every row. If the grid ends with a camp, you reach that next, whichever way you went. You can scout a choice or undo a pick until you start walking.

## Read the paths

- **Paths split, join and never cross.** Each one goes straight up, or up to the column on either side. So your first choice decides a lot of what you can reach.
- **Some squares are [empty](../scenarios/grid-with-gaps.jsonl).** No path goes there, and you can’t force your way in.
- **The first row is only ordinary fights.** Rests and elites start on row 3 [Example].

Each level sets how many places you can start from and how many paths go up from them. They’re `starts` and `paths` in [dungeons.lua](../assets/content/dungeons.lua). To keep a card off the lower rows, set `from_row` where the card is, such as in [events.lua](../assets/content/board/events.lua). See [how paths are made](../sim/stair_paths.go).

## Use the cards in your hand

| What you want | What you do | What it costs |
|---|---|---|
| Follow a path | Pick an open card. | You face what’s on it. |
| Change an open card | Swap it with a card in your hand. The paths stay the same. You can’t swap a [stop or an elite](dungeon.md#what-each-card-offers). | You take the old card into your hand. |
| Reach a locked card | Spend a monster from your hand to force the path. | An extra enemy joins that fight. If the card has no fight, you face the monster’s group first. |
| Save a monster for later | Leave it in your hand. | It adds [threat](threat.md) when you commit and can grow after the journey. |

The forecast assumes you win. It shows possible rewards, but keeps the exact loot hidden. It can’t predict how much health you’ll lose or which cards you’ll play.

## Read the fights

Consecutive monster cards form pairs, starting with the first. Three in a row give you a pair and a separate fight. A prize or event breaks the sequence. An [elite](../scenarios/elite-on-the-grid.jsonl) or a [guard](../scenarios/grid-a-guard-never-pairs.jsonl) always fights separately.

- **Different monsters** bring enemies from both groups.
- **Matching monsters** form one stronger group, up to the level limit.

You can’t tell whether 2 hidden Fight cards match until you get there.

[Fighting again without a rest](../scenarios/board-fighting-again.jsonl) costs you nothing. If you rest just before a fight, at a [Quiet Corner](dungeon.md#rest-on-the-way) for example, you start it with an extra card.

See [how the game pairs monsters](../scenarios/stair-mixed-pairs.jsonl).

## Danger and rewards [Decided]

Danger measures what a fight is worth. Add the levels of the monster cards involved, including any you spent to force the path. Add 1 for a pair. Count each card once, however many enemies it brings.

A more dangerous fight brings back more [memories](classes.md#cards-or-memories-decided). A prize uses the danger of your last victory on this route. A prize before the first fight waits for your first win. If you win no fights, you get no prize.

A **Chest** offers [equipment](items.md). You can take a piece or pass. See [what a harder fight earns](../assets/content/board/prizes.lua).

An **Unknown memory** [Decided] gives you a choice of cards. The game [favors cards that suit your deck](../sim/delve_unknown.go). They’re common cards that no class has. It costs no memories to take one.

## How tough a fight is [Example]

Small fights used to cost almost nothing, so these settings even fights out:

| Fight | Every enemy starts with |
|---|---|
| Small: 1 danger | Desperate: 40% more health and 50% more damage |
| Big: 5 danger or more | Bedraggled: 20% less health |
| The Keeper’s | Unleashed: 25% more health and 15% more damage |

Small fights only get tougher once your first few are over. See [who you’ll fight](dungeon.md#who-youll-fight-direction).

The route preview tells you before you commit. In the fight, each enemy shows the aura. Enemies who arrive later don’t get it.

Change the numbers at the top of [dungeons.lua](../assets/content/dungeons.lua). Set health and damage to 0 to turn one off. Dungeons can also have different settings, using the `fights` field. See [small](../scenarios/fights-small-ones-can-be-harder.jsonl), [big](../scenarios/fights-big-ones-can-be-softer.jsonl) and [Keeper](../scenarios/fights-keepers-can-be-harder.jsonl) fights.

## Try the fork [Example]

Run `mise run play -- -from scenarios/stair-start.jsonl` or `mise run game -- -replay scenarios/stair-start.jsonl`.

1. Pick Ghouls, then the Chest. In the terminal, enter `select 3` and `select 9`. The Chest leads to two fights. The Unknown memory next to them stays locked.
2. Try `swap quiet_corner 13`. You can rest, but now you’re holding two Skeletons. Enter `undo`.
3. Try `scout force skeletons 12`. The preview shows a separate Skeletons fight before the memory. Scouting leaves the choice open.
4. To follow the [recorded route](../scenarios/stair-fork.jsonl), enter `select 13`, `select 18`, `select 22`, then `commit`.

The [screen guide](look/screens.md) shows the same fork and explains the first fight.
