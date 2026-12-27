# Talents

You earn memories by winning fights. Spend them between fights to learn talents. You can see the choices ahead, so you can plan for a later talent or change course when you find [equipment](items.md).

[Direction] Memory fragments will replace this system. See the [redesign note](talent-redesign.md).

## Experience [Decided]

A victory earns experience equal to the fight’s [danger](board.md#danger-and-rewards-decided). The game turns experience into memories and keeps any progress towards the next one.

[Example] You have 4 experience. Win a fight worth 3 danger and you earn 1 memory, with 2 experience left. See [how experience carries over](../sim/delve_unknown.go).

## Which talent should I take?

| Talent | What it changes | Current cost and limits [Example] |
|---|---|---|
| Keystone | Sets your starting cards and which majors you can learn first. Some also give you a special ability. | Choose one free when you open a tree. |
| Major | Changes how you fight and which majors you can choose next. | 3 memories each, up to 3 in all. |
| Minor | Helps you use a move or card in a new way. You can take minors in any order. | 1 memory each, up to 3 in all. |

Your first decision after a win may be whether to take a minor now or save for a major. A minor should give you a reason to play differently before the next big choice.

## Open another tree

You can find a keepsake at the end of a journey. Spend one to open another tree. Choose a keystone there to add its cards. You keep the special ability of your first keystone and gain no second keystone ability.

Both trees share the same limits on majors and minors. Taking a major from another tree means giving up one you could have taken in your first tree.

[Try opening a second tree](../scenarios/talent-opening-a-tree.jsonl) · [Check prices and choices](../sim/talents.go)

## Brawler [Example]

### Striker

A [Striker](../assets/content/talents/brawler/striker/striker.lua) can break a move with several small hits. Each hit counts for extra damage towards the break. Each attack card also makes them [harder to hurt](combat.md#hard-to-hurt) until their next turn, so attacking is also how they stay safe.

Your first major changes the attacks you draw.

- [Boxer](../assets/content/talents/brawler/striker/boxing.lua) replaces your starting Flurries with Jabs. Play two Jabs in a row to earn a free Uppercut. Your first completed chain each turn also draws a card.
- [Monk](../assets/content/talents/brawler/striker/monk.lua) replaces your starting Jabs with Flurry of Blows. Each hit adds Poison. The enemy still acts before the Poison hurts it.

These swaps affect the cards the keystone gave you. A copy you found elsewhere stays in your deck.

### Heavy hands and Grappler

[Heavy hands](../assets/content/talents/brawler/heavy_hands.lua) gives you powerful attacks that cost more exertion. [Grappler](../assets/content/talents/brawler/grappler.lua) lets you push and pull enemies to change who can attack. They currently share the same major choices.

[Open] Can Heavy hands reward waiting for one strong hit as clearly as Striker rewards a series of hits? Compare them in the [next playtest](plan.md).

## Shaman [Example]

The [Shaman](../assets/content/talents/shaman/tree.lua) asks you to think about where enemies will stand next turn.

- [Lightning](../assets/content/talents/shaman/lightning.lua) strikes a rank next turn. You can move another enemy into it.
- [Totem](../assets/content/talents/shaman/totem.lua) occupies an empty rank and hurts enemies on either side each turn.
- [Rain](../assets/content/talents/shaman/rain.lua) heals you and makes all enemies vulnerable to hits.

The three keystones share the same majors. This tree has no minors yet. [Open] Does Rain give players a way to fight that’s distinct enough to deserve a keystone?
