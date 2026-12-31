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

**[You can count on a normal Camp](../DESIGN.md#camp-before-the-boss-decided) on the way to the boss.** Rest to heal, forget a card for free or move on without using Camp. Show the health you’d have after resting and make it clear when a choice would commit you to the boss fight.

[Example] Camp is on the left. You could rest now or keep it available while you fight on the right. Waiting could make the heal worth more, but you have to survive that fight and you can’t reach the card under Camp. Resuming a save preserves the offer if you kept it open. It never restores a Camp you used or passed.

[Placement experiment] If resting immediately before the boss makes the approach too easy, [try offering Camp earlier](plan.md#when-do-players-use-camp), perhaps two or three layers back. The piles advance independently. This is a way to test timing, with no fixed number of fights between Camp and the boss.

## What each card offers

These are the kinds of card the engine can deal. [Authors](content.md#rooms-and-chapters) decide what each one holds.

| Card | What to weigh |
|---|---|
| Fight | Can you beat the team shown without losing too much health? |
| Chest or event | Is this worth uncovering what’s below? |
| Shop | One offer at a set price. Buy it, or leave it on top while you earn more. |
| Blacksmith | [Combine two pieces of equipment](items.md#improving-gear-at-the-blacksmith) that fit a recipe. It stays open for more. |
| Bargain | Is the reward worth [a step of threat](threat.md#the-sword-in-the-stone)? |
| Camp | [Rest or forget a card](#at-a-camp). |
| Unknown | It becomes one of several other cards when the stacks are dealt. You see which when you reach it. |
| Portal or boss | [The way forward](board.md#finding-the-way-forward). Take it when you’re ready. |

An elite isn’t a kind of its own yet. For now, it’s a fight with a harder team and a better reward.

## Who you’ll fight

Look for chances to [recognize a team](enemy-plan.md#two-warriors-and-an-archer) after other encounters. Can a player try what they learned without repeating the same fight over and over? An author can ask the dealer to [prefer deals](content.md#checking-a-whole-level) where a familiar team comes back after a different one.

## At a camp

[Camp](../DESIGN.md#camp-decided) lets you choose whether to heal or remove a card. You can do one, or leave and come back.

- **Rest** to heal 40% of your maximum health. You see how much you’d get first. That number is an [Example].
- **Forget** to remove a card from your deck for the rest of the run. It costs nothing.

Digging for a chance to find [equipment](items.md#what-a-find-changes) is only an idea. You don’t need Camp to [upgrade a card](classes.md#upgrading-a-card).

## Shops worth saving

[Idea] Different shops on the stacks could make you weigh what you need now against what you might need after another fight.

- **A card shop** might sell only cards from your [starting class](../DESIGN.md#starting-class-decided). Keep it while you earn enough for a card that fits your deck.
- **A blacksmith** [combines gear](../DESIGN.md#equipment-decided). Your first piece works while you look for a second. The stronger one works as soon as you combine them. Selling equipment too is a possibility. How you reach the blacksmith is still open.
- **A mysterious merchant** might offer abilities. Whether this merchant exists and what those abilities would be are open. The restriction on borrowing another class’s strengths still applies.

**Another idea for the blacksmith** is a free first card removal, with each later removal costing more. This would be a separate choice. Buying or combining equipment leaves the deck unchanged. Is the first one free per run or per shop? Would it be an offer on the first visit or wait until the first removal? Browsing or returning to check prices doesn’t count as buying or using a service. How fast prices rise and how this interacts with [free forgetting at Camp](#at-a-camp) are open.
