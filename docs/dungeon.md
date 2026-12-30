# What’s on each level

Each of the three dungeons has two levels. Win six fights on a level to reach Camp. The [three stacks](board.md) stay in place while you decide what to do next.

## What each card offers

| Card | Why choose it? |
|---|---|
| Fight | Earn memories and a choice of cards. See the actual team and danger before starting. |
| Elite | Win a [memory fragment and an imbue slot](classes.md#memory-fragments-decided) from a tougher team. |
| Chest or Unknown memory | Take a [prize](board.md#danger-and-rewards-decided) based on the last fight won when you first saw the prize. |
| Quiet Corner | [Heal](#rest-on-the-way) and prepare for the next fight. |
| Vault | Find several pieces of equipment at a high [threat](threat.md) cost. |
| Merchant | Check stock, trade or spend memories, then come back later. |
| Unknown | Discover an [event](#events) as soon as it comes into view. You still choose whether to use it. |

## What every level promises

Gaol starts with a merchant, Chapel opens with a fight and Vault contains a vault. Two elites are deeper in the piles. Each pile has enough fights to finish the level, even if you hold both other cards the entire time. Services are finite.

At six wins, collect the last fight’s rewards. The table closes. If the Keeper hasn’t caught you, take a free visit to Camp. Leaving the first Camp starts a fresh level with both tools recharged. Leaving the last one brings you to your Keeper.

## On the way

Change [equipment](items.md), merge spares and imbue cards before selecting a fight. After combat and rewards you return directly to your next decision. Check the [level and win count](look/screens.md#where-am-i) before leaving something for later.

## Who you’ll fight [Direction]

Until your third ordinary victory, ordinary draws come from Rats and Skeletons. Elites count toward Camp but leave this introductory count alone. After that the [dealer](../sim/stack_deal.go) uses eligible groups in each level’s or pile’s `meets` list, plus enemies sent by the Keeper. Repeating a group makes it more likely.

Elites rotate through eligible leaders from `led_by`. A team stays fixed once it’s shown, even if the Lantern revealed it and you then crossed a threat threshold elsewhere.

## At a camp

Choose 1 [Decided]. You can also leave without doing any of them.

- **Sleep** to heal 40% of your maximum health [Example]. It also ends anything that lasts until you rest.
- **Dream** to spend memories on a [star](classes.md#stars-decided) for 1 card. You see the card before and after.
- **Forget** to take 1 card out of your deck for the rest of the run.

Try [sleeping](../scenarios/camp-sleeping.jsonl), [dreaming](../scenarios/camp-adding-a-star.jsonl) or [forgetting](../scenarios/camp-forgetting-a-card.jsonl).

## Merchants

A merchant sells cards from your classes, equipment, stars, equipment slots and imbue slots. They’ll also make you forget a card, for a high price. Buy as much as you can pay for, or [swap spare copies](items.md#copies-and-stars-decided) for equipment.

A camp is cheaper, but you only get one action. [Visit a shop](../scenarios/stacks-merchant.jsonl), leave and return after a fight. The same wares remain, including sold items. Prices for upgrades can change with your cards and past purchases.

## Events

An Unknown card reveals one of five encounters.

- **Echoing Hall.** Copy a fragment you already have, or take some memories.
- **Old Bandolier.** Gain an equipment slot, or take a piece of equipment.
- **Strange Merchant.** They sell what other merchants do, for less.
- **Bone Carver.** Put 1 of 4 enchantments on one of your dice. The strongest puts a curse on the opposite side.
- **The Last Game.** Swap a die for one with unusual numbers, or put an enchantment on a side.

The last 2 [change your dice](dice-effects-plan.md) for the rest of the run. You see the die before you decide.

## Rest on the way

Quiet Corner heals 15% of maximum health and gives you an extra opening card in the next fight. It adds 2 threat.
