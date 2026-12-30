# What’s on each level

A level is a row of [grids](board.md). You choose a route through one, then the next is dealt. There’s no map. Merchants, vaults and events are cards on the grid, next to the fights and the prizes.

A strip along the top shows every grid on the level and what each one ends with. So you know when the next camp is.

## What each card offers

| Card | What happens | What to weigh |
|---|---|---|
| Fight | You find out who it is when you get there. | It brings memories and cards, and makes a prize worth having. |
| Elite | You find out who it is when you get there. It’s a level above the other fights, and always [fights alone](../scenarios/elite-on-the-grid.jsonl). | It gives you a [memory fragment and an imbue slot](classes.md#memory-fragments-decided). Go through several, or go around them all? |
| Chest or Unknown memory | You get a [prize](board.md#danger-and-rewards-decided) for the last fight you won. | How hard a fight can you put before it? |
| Quiet Corner | You [rest](#rest-on-the-way). There’s never one before row 3 [Example]. | It costs a pick. |
| Vault | You open it for equipment, or leave it shut. | Opening it raises [threat](threat.md) a lot. |
| Merchant | You spend memories. | Is anything here worth more than a star? |
| Unknown | You find out what it is when you get there. | It’s safe, but you can’t plan for it. |

A merchant, a vault, an event or a camp is a **stop**. You can’t [take one into your hand](../scenarios/stop-on-the-board.jsonl), or an elite, but you can force a way to it. Merchants, events and camps each add 1 threat [Example], so stopping at all of them brings the Keeper closer.

## What every level promises

After the last row of the last grid, you always reach a **camp**, and then **the way down**, or the Keeper on the last level.

Elites aren’t promised. They’re dealt like any other card, so how many you meet is up to your route.

[Example] Level 1 has 4 grids, and level 2 has 5. Each deck has 2 elites, and you can’t meet one before row 3 of a grid. To change that, change `count` and `deck` in the [dungeon’s file](../assets/content/dungeons.lua).

## On the way

You don’t walk through each room. A [small map](look/screens.md#where-am-i) shows your route from left to right, with a dot for you. You go straight past prizes and rests, and get what they give you.

**You stop to get ready before every fight**, unless you’ve just come from a stop or the grid. In all of those places you can [change your equipment](../scenarios/equipment-before-every-fight.jsonl), merge spares and imbue cards.

[How a level is laid out](../sim/grid_plan.go) · [Every stop](../assets/content/board/stops.lua) · [Tests](../sim/grid_plan_test.go)

## Who you’ll fight [Direction]

A Fight card shows how dangerous it is, but not who’s there. An elite doesn’t say who it is either. Each could be easy or hard for you, so a route is a risk and not a sum.

- **The first 3 fights of a run are easy [Example].** They’re only against the weakest groups, and [small fights](board.md#how-tough-a-fight-is-example) aren’t any tougher yet.
- **After that, a fight is anyone from the level’s list.** To make a level harder, put harder groups in `meets`. To make a group more likely, list it more than once.
- **An elite is anyone from `led_by`.** You meet each one once before any comes back.

The [game](../sim/encounters.go) decides who it is as you arrive, so no forecast can give it away. [See one](../scenarios/hidden-fight.jsonl).

[Open] You choose how many elites to fight, but luck chooses your next class. [Should you win fragments in another way?](classes.md#memory-fragments-decided)

## At a camp

Choose 1 [Decided]. You can also leave without doing any of them.

- **Sleep** to heal 40% of your maximum health [Example]. It also ends anything that lasts until you rest.
- **Dream** to spend memories on a [star](classes.md#stars-decided) for 1 card. You see the card before and after.
- **Forget** to take 1 card out of your deck for the rest of the run.

Try [sleeping](../scenarios/camp-sleeping.jsonl), [dreaming](../scenarios/camp-adding-a-star.jsonl) or [forgetting](../scenarios/camp-forgetting-a-card.jsonl).

## Merchants

A merchant sells cards from your classes, equipment, stars, equipment slots and imbue slots. They’ll also make you forget a card, for a high price. Buy as much as you can pay for, or [swap spare copies](items.md#copies-and-stars-decided) for equipment.

A camp is cheaper, but you only get to do 1 thing. [See a visit](../scenarios/merchant.jsonl).

## Events

An Unknown card is one of these [Example]:

- **Echoing Hall.** Copy a fragment you already have, or take some memories.
- **Old Bandolier.** Gain an equipment slot, or take a piece of equipment.
- **Strange Merchant.** They sell what other merchants do, for less.
- **Bone Carver.** Put 1 of 4 enchantments on one of your dice. The strongest puts a curse on the opposite side.
- **The Last Game.** Swap a die for one with unusual numbers, or put an enchantment on a side.

The last 2 [change your dice](dice-effects-plan.md) for the rest of the run. You see the die before you decide.

## Rest on the way

A Quiet Corner heals 15% of the health you’ve lost on that grid, and lets you start the next fight with an extra card. It costs a pick. A Chest can separate 2 fights too, but it won’t help you recover.
