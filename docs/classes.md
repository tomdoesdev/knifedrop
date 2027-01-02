# Classes and upgrades

> **Not now.** This page is about what the engine lets any class do. We aren’t designing classes yet. The Pugilist in [Core](../assets/core) is a sample, because the game needs a class to run. It may go, so don’t balance it.

Your [starting class](../DESIGN.md#starting-class-decided) sets your deck, abilities and the four dice in your initial [dice pool](../DESIGN.md#dice-pools-decided). Your class cards come from your starting class all run. You shape your style through choices within that class, including [upgrading individual cards](#upgrading-a-card).

The loader refuses content that breaks this. A class can’t start with, find or be shown another class’s card. A card without a class is neutral, so anyone can have it.

## Changing dice

**Every starting class can [manipulate dice in combat](../DESIGN.md#managing-bad-luck-decided).** The engine has two ways to do it so far.

- **Flip** a die to its opposite face. The opposite of the first face is the last.
- **Rotate** a die to its next face. The last face goes back to the first.

An author chooses which one a class has, which dice it works on, how many charges it has and whether they come back each turn or each fight. Check the die’s [mark](dice.md#payment-and-bonuses) as well as its number, because a face can carry its own.

A simple flip can leave the choice of die obvious. Look for ways a player could use the same ability to pursue different plans. [Adding one to a die](dice.md#adding-one-to-a-die) is one possibility. [Stage 8](engine-plan.md#8-abilities-and-dice) covers new ways to change a die and several abilities per class.

A separate [exploration action for each class](board.md#other-ways-to-explore) is planned for [stage 11](engine-plan.md#11-more-to-find-and-own).

## Upgrading a card

[Card upgrades](../DESIGN.md#card-upgrades-decided) belong to one copy of a card. Any reward can include upgrades to spend. Outside combat, spend one on a copy and choose one of its two versions, or save it for later. No visit to Camp or a shop is required. During a fight, you can look through your deck but not change it.

A version is a whole card, so it can change anything, including the card’s effects. It can also take something away. The copy keeps its place in your deck. [How to write one](content.md#cards).

The two versions should do different jobs or want different dice. “The same card, but bigger” isn’t a choice.

## Cards or currency

Coins and upgrades are [separate](../DESIGN.md#card-upgrades-decided). Coins pay for what a shop sells.

You can turn down a card from a reward and still keep the rest. Taking another card means you draw your favourites less often. Saving up can be worth more than adding a card now. Can the player say what they’re saving for and what they’re giving up?

[Equipment](items.md) can give you a reason to value a different card within your class. Your upgrade choices and class pool stay the same.
