# Chapters and levels

## Climbing into a new chapter

**[From the title screen, start a fresh run in any chapter you’ve unlocked](../DESIGN.md#chapters-and-bosses-decided).** You can return to a favourite chapter or go straight to the newest one. You start there with your chosen class. There’s no need to replay earlier chapters or carry over a character.

Beating the chapter’s boss opens the next chapter if it exists and is locked. Tell the player which chapter they’ve just unlocked. That access survives closing the game and losing later runs.

[Example] You begin at the bottom of the dungeon. Defeating a Skeleton King could open the next chapter higher up. Later, you beat the boss of Chapter 2 and see **“Chapter 3 unlocked. Start a new run there from the title screen.”** You can still replay Chapters 1 and 2.

You choose where to start. The game determines who waits at the end. A chapter could have a fixed boss or several possible opponents. [Reaching maximum threat](threat.md#at-maximum-threat) leaves you free to keep exploring.

### Replaying a chapter for a challenge

[Idea] A player might choose a class and try Chapter 2 on Hard. They might set themselves the goal of beating every chapter on Hard with every class. A record of wins by class, chapter and difficulty could help them see what’s left to try.

Difficulty settings and completion records are optional ideas. Chapter access needs no particular class, difficulty or set of wins across classes.

## Phases within a chapter

**[Each phase](../DESIGN.md#moving-through-a-chapter-decided) gives you a fresh deal of [Three Stacks](board.md#finding-the-way-forward).** Taking a portal changes the opportunities in front of you. Your character, deck, dice and equipment go with you. A portal keeps you in this chapter. Beating the boss can unlock the next one.

[Example] You might search for one portal in each of three phases, then hunt for the boss card in a fourth. The number of phases and the number of portals in a deal are examples. **Where the boss card lies** is a separate question from **who the boss is**.

## Who did you wake?

[Idea] A hidden boss might already be waiting when the run begins. **Another possibility is that no boss has been chosen yet.** A choice on the stacks could determine who you’ll face. Placing the boss card in advance can still leave that outcome open.

[Example] Relight an abandoned forge to claim a powerful reward. Doing so awakens the Furnace as this run’s boss. A different event might summon the Skeleton King instead. The forge here is an event. It needn’t offer [blacksmith services](items.md#improving-gear-at-the-blacksmith) or change threat.

What happens if you pass every such event, or take more than one? When does the choice become final? Would a clue about what’s sleeping below be enough, or should accepting the reward explicitly warn you that you’ll wake the boss? How much of the fight could stay a surprise?

## Reaching Camp before the boss

**[You can count on a normal Camp](../DESIGN.md#camp-before-the-boss-decided) somewhere on the way to the boss.** Rest to heal, forget a card for free or move on without using Camp. [Today’s rest](#at-a-camp) restores 40% of maximum health. Show the health you’d have after resting and make it clear when a choice would commit you to the boss fight.

[Example] Camp is on the left. You could rest now or keep it available while you fight on the right. Waiting could make the heal worth more, but you have to survive that fight and you can’t reach the card under Camp. Resuming a save preserves the offer if you kept it open. It never restores a Camp you used or passed.

[Placement experiment] If resting immediately before the boss makes the approach too easy, [try offering Camp earlier](plan.md#when-do-players-use-camp), perhaps two or three layers back. The piles advance independently. This is a way to test timing, with no fixed number of fights between Camp and the boss.

## Starting a run in the current build

Today the graphical game offers [a choice of doors](../cmd/game/start.go) after [choosing an adventurer](../cmd/game/cell.go). Each door shows the Keeper’s name and picture. Each [dungeon](../assets/content/dungeons.lua) sets one Keeper, so choosing the door also picks the boss. This older flow has no chapter unlocks.

Today’s three dungeons each have two levels with a win goal. This build has no portals. The [table](board.md) gives you three opportunities at once. **You can finish a level using just one stack.** Keeping two services open is possible, but you’ll have fewer chances to find something better.

The deals, counts and rewards below come from the [current dungeons](../assets/content/dungeons.lua) and [stops](../assets/content/board/stops.lua). Equipment cards, class borrowing, stars and imbuing still appear here. The design changes how [class choice](../DESIGN.md#starting-class-decided), [card upgrades](../DESIGN.md#card-upgrades-decided), [equipment](../DESIGN.md#equipment-decided) and [risk](threat.md#the-sword-in-the-stone) work. [Specialist shops](#shops-worth-saving) are still an idea.

## What each card offers

| Card | What to weigh |
|---|---|
| Fight | Can you beat the team shown without losing too much health? You earn [currency and a card choice](classes.md#cards-or-currency). |
| Elite | Is the harder fight worth the extra danger? Today you also win an [imbue slot and a fragment choice](classes.md#memory-fragments-in-this-build). In the design, winning can earn upgrade currency. [Equipment from elites](../DESIGN.md#equipment-from-elites-idea) is still an idea. |
| Chest or Unknown memory | Is this [prize](board.md#danger-and-rewards) worth the threat? Its value was set when you first saw it. |
| Quiet Corner | Rest now or leave it available for later. It heals 15% of maximum health and gives an extra opening card next fight. |
| Vault | Open it for several equipment choices at a high [threat cost](threat.md#what-raises-threat). |
| Merchant | Buy, trade or leave the shop open while you earn more. |
| Unknown | The card reveals an [event](#events) at first sight. You still decide whether to use it. |

## How a level unfolds

In [today’s orders](../assets/content/dungeons.lua), Gaol always opens with a merchant and Chapel with an ordinary fight. Vault starts with a fight or a draw from its pool. A draw can be an Unknown event, which can reveal the Strange Merchant. That’s how [two shops can open together](board.md#what-makes-a-good-deal). A vault lies deeper in the Vault pile, and an elite in each of the other two.

Today each pile is dealt independently. Services run out. Each pile has enough fights to reach the goal, and wins count together across all three.

Before committing to a fight you can change [equipment](items.md#in-the-current-build), merge spares or imbue a card in this build. After a win, finish choosing rewards. If you’ll return to the table, only the cleared pile exposes a new card.

**In this build, the level ends after 6 wins.** You take your rewards and the remaining cards and shops expire. [Camp opens](../sim/dungeon_stacks_fight.go) unless the [Keeper catches you](threat.md#when-the-keeper-arrives), which can happen even earlier. Leaving the first Camp starts a new deal and refills the tools. Leaving the last one brings you to the Keeper.

## Who you’ll fight

Until your third ordinary victory of the run, ordinary encounters draw from Rats and Skeletons. Elites advance you towards Camp without counting towards those first 3. After that, the [dealer](../sim/dungeon_stacks_deal.go) uses the pile’s or level’s eligible groups and any foes the Keeper has sent. Elite leaders rotate as you reveal them. A team you’ve seen stays fixed even if another fight ends the introductory period.

When comparing [whole deals](content.md#checking-a-whole-level), look for chances to [recognize a team](enemy-plan.md#two-warriors-and-an-archer) after other encounters. Can a player try what they learned without repeating the same fight over and over? The current opening pool doesn’t guarantee that spacing.

[Example] Newly revealed danger 1 fights after the introduction get **Desperate**. Their starting enemies have 40% more health and deal 50% more damage. The Keeper’s starting team gets **Unleashed** for 25% more health and 15% more damage. Those are current balance settings. [Changing how a monster fights](../DESIGN.md#threat-direction) can present a different decision from scaling its health or damage.

## At a camp

[Camp](../DESIGN.md#camp-decided) lets you choose whether to heal or remove a card. Digging for a chance to find [equipment](items.md#what-a-find-changes) is only an idea. Dream belongs to the older star system. Under the new [upgrade rule](../DESIGN.md#card-upgrades-decided), you can spend upgrade currency as soon as you earn it or keep it for later.

At [Camp in this build](../assets/content/board/stops.lua) you can take one action or leave. Camp adds no threat.

- **Sleep** to heal 40% of your maximum health and end effects that last until rest.
- **Dream** to spend currency on a [card star](classes.md#stars-in-this-build). You see the card before and after.
- **Forget** to remove a card from your deck for the rest of the run. This costs no currency.

Older scenarios check [sleeping](../scenarios/camp-sleeping.jsonl), [dreaming](../scenarios/camp-adding-a-star.jsonl) and [forgetting](../scenarios/camp-forgetting-a-card.jsonl).

## Merchants

Today a merchant sells cards, equipment, card stars, equipment slots and imbue slots. You can also pay to forget a card or [trade spare equipment](items.md#copies-and-stars). This trade is separate from the planned blacksmith. You can make several purchases if you can afford them and threat hasn’t filled.

[Leave and return after a fight](../scenarios/stacks-merchant.jsonl). Sold items stay sold. The stock stays the same, but service prices can depend on the card you choose and past purchases.

## Events

- **Echoing Hall.** Copy a fragment you own or take currency.
- **Old Bandolier.** Gain an equipment slot or take a piece of equipment.
- **Strange Merchant.** A shop with lower prices and the same rules for returning.
- **Bone Carver.** Choose an enchantment. One offer also curses the opposite side.
- **The Last Game.** Swap a die for one with unusual numbers or enchant a side.

The last 2 change your [dice](dice.md) for the rest of the run. You see the die before you decide.

## Shops worth saving

[Idea] Different shops on the stacks could make you weigh what you need now against what you might need after another fight.

- **A card shop** might sell only cards from your [starting class](../DESIGN.md#starting-class-decided). Keep it while you earn enough for a card that fits your deck.
- **A blacksmith** [combines gear](../DESIGN.md#equipment-decided). Your first piece works while you look for a second. The stronger one works as soon as you combine them. Selling equipment too is a possibility. How you reach the blacksmith is still open.
- **A mysterious merchant** might offer abilities. Whether this merchant exists and what those abilities would be are open. The restriction on borrowing another class’s strengths still applies. Today’s Strange Merchant is simply a cheaper shop.

**Another idea for the blacksmith** is a free first card removal, with each later removal costing more. This would be a separate choice. Buying or combining equipment leaves the deck unchanged. Is the first one free per run or per shop? Would it be an offer on the first visit or wait until the first removal? Browsing or returning to check prices doesn’t count as buying or using a service. How fast prices rise and how this interacts with [free forgetting at Camp](#at-a-camp) are open.
