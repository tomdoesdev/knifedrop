# Dice and card costs

[Your class determines your four starting dice](../DESIGN.md#starting-class-decided). How many dice you can use this turn can change. A die you can change or save gives you a way to act on a poor roll.

## Your dice and this turn’s roll

| What are you counting? | What changes? |
|---|---|
| **Dice pool** | All dice you own for the run. Each keeps its own faces, carvings and lasting enchantments. Between fights, a find might change a die or replace it. |
| **Combat dice pool** | The dice available in this encounter, drawn from your dice pool plus temporary additions. Every die introduced during combat belongs only here. |
| **Results you can spend now** | At turn start, reroll the dice available to roll. Pay with a result once. A kept result can wait. Borrowing gives you one more roll now and one fewer next turn. |

**[Every combat ends with the same rule](../DESIGN.md#dice-pools-decided).** Remove every die introduced in that fight, even on an immediate win or a loss. None is added or copied to your dice pool. A temporary die can expire earlier. Its effect determines whether you can use it again within the fight.

[Example] You own four dice, one with a carving. An effect gives you a fifth die in combat. Save while it’s available and resume. You still have five in the fight and own four. End the encounter. With no other changes, you start the next fight with your original four, carving intact.

## What a card can ask for

The engine needs to tell the player **which payments work** and **what each would do**. A free card takes nothing. A flat cost of one die takes any one result. More specific costs can make two cards compete for the same die. The choice of costs for particular decks comes later.

### Sockets in the current build

A socket is a place for one die. Fill all the sockets together with **distinct dice**, in any order. Each socket checks its own die. The [current rules](../sim/dice_costs.go) support up to three. These examples use the printed cost before discounts.

| Cost | Works | Fails |
|---|---|---|
| One die showing 5 | 5 | 6 |
| One die from 2 to 4 | 2, 3 or 4 | 5 |
| One die showing at least 4 | 4, 5 or 6 | 3 |
| Any two dice | 1 and 6 | A single 6 |
| Two odd dice | 1 and 3 | 1 and 2 |
| Two even dice | 2 and 4 | 2 and 3 |
| Two fives | 5 and 5 | 2 and 2, or a single 5 |
| An even die and two twos | 2, 4 and 2 | 4 and 2 |

[Current author syntax](../assets/content/README.md#dice) · [Cost checks](../sim/dice_test.go) · [Paying in either order](../scenarios/dice-doubles.jsonl)

**Charge works differently.** Put results towards a total on that copy, even [across turns](../scenarios/dice-charge.jsonl). A 5 and a 3 can fill a charge of 8. You can play the full card without another die. Two sockets asking for 4 each would reject that same payment.

### A matching pair [Idea]

A card could ask for **any two distinct dice showing the same number**. Two ones, two twos and two fives would each work. A 2 and a 4 would fail even though both are even. Only the numbers need to match. One die can carry a spirit while the other is plain.

This compares the dice to each other. Today’s sockets can require two fives or accept any two dice, but can’t express that comparison. There’s no current cost syntax for it.

With three 2s, one marked, which pair would you spend? Both a plain pair and a pair containing the marked die qualify. If the card rewards that mark, you must spend the marked die to earn the bonus.

### Payment and bonuses

Try two dice showing 3. One bears a spirit. The other is plain.

| Example card text | What the player can do |
|---|---|
| Spend any die. | Either 3 works. |
| Spend an even die. | Neither works. |
| Spend a die with the spirit. | Only the marked 3 works. |
| Spend any die. Deal extra damage if you spend the spirit. | Either works. The marked 3 earns the bonus only if you pay with it. |

A card can take more than one die. Use the actual payment to judge a [conditional bonus](combat.md#conditional-bonuses). If you change the dice or your target, check the [forecast](combat.md#reading-the-forecast) again. A payment can change which enemy dies and which attack still gets through.

### When two dice show the same number

[Example] You’ve carved [Jagged](../assets/content/dice.lua) into the 3 on one die. You roll two 3s. Either can pay for the same attack, but only the carved 3 adds damage to each hit. Roll a 2 on that die next turn and the carving on the 3 is still there. Here the die itself helps the attack. A card can also offer a bonus of its own.

## Adding one to a die

[Example for discussion] A [class ability](../DESIGN.md#managing-bad-luck-decided) might let you drag a die onto it to add 1. Suppose you have **2, 3, 5, 6** available.

- Choose the 5 to make a second 6. That could pay for a card requiring two sixes.
- Choose the 6 and keep it playable. The extra point could become a **new die showing 1**. You now have **2, 3, 5, 6, 1**. What could you do with the extra die?

In that example four playable dice become five. The fifth belongs only to the combat dice pool. It’s a bonus, so you don’t owe a die next turn.

The gesture and effect are suggestions. Which class could use this, how often, what happens to effects tied to a face and whether the bonus die could be targeted or rolled again within this fight are open.

## What happens in this build

In the playable game [the adventurer](../assets/content/adventurers.lua) supplies the dice pool. A card’s [upgrade](../DESIGN.md#card-upgrades-decided) is independent of a die’s kind, enchantments and temporary effects. The [current Raise rule](../scenarios/dice-ability-raise.jsonl) spends health to reach a higher number on an existing die. It can’t produce the bonus die above. A die’s kind sets its six numbers and any built-in enchantments. Cards can require an enchantment, whichever kind of die carries it.

| Question | Current rule |
|---|---|
| Can I fill two sockets over two turns? | No. A socket takes one die and all sockets are paid together. Only charge cards keep partial payment. |
| When does a full charge card act? | Play it when it’s in hand. It needs no more dice. Playing it empties it. Any remaining charge expires at the end of the fight. |
| How do discounts work? | They lower the bottom of a numeric range or the required charge. Odd, even and any-die costs don’t get easier. |
| How much can I put on a die? | The current kinds allow 3 added enchantments, counting whole-die and single-side effects together. Built-in and temporary effects don’t use those places. |
| Can effects repeat? | Each copy works. If two change the same side’s number, the last one added wins. |
| What if I borrow? | [Roll one of your own dice again](../scenarios/dice-own-borrow.jsonl). It sits out next turn and comes back the turn after. |
| What if I keep a die? | The [kept die](../scenarios/dice-kept-keeps-enchantments.jsonl) keeps its result. A plain die takes its place in the roll next turn. |
| What if I roll more or fewer? | [Extra rolls](../scenarios/dice-extra-are-plain.jsonl) give plain dice for the turn. [Reductions](../sim/dice_own.go) skip dice with the fewest enchantments first. |
| What changes my dice pool between fights? | [Swapping a die](../scenarios/dice-build-swap.jsonl) changes its kind and keeps enchantments you added. The [test menu](../scenarios/dice-build-in-the-test-menu.jsonl) can add an owned die. |
| Can I match or raise to a missing number? | No. The die needs an actual side showing it. |
| Which dice pay if I don’t choose? | The [payment calculation](../sim/dice_paying.go) favours the lowest total that fits, then fewer dice and fewer enchantments. |

A [temporary enchantment](../scenarios/dice-enchant-ends-alone.jsonl) can wear off while the carving underneath stays. A [kept result](../scenarios/dice-ability-keep.jsonl) is an exception to [unused results expiring](../scenarios/dice-are-lost-each-turn.jsonl).

[Pay and borrow in combat](combat.md#dice) · [Costs and enchantments in Lua](../assets/content/README.md#dice) · [Edit in Studio](content.md#studio)

[Budget scores](content.md#points-and-scores) count dice without measuring how hard a cost is to meet. The [Roller prototype](../prototypes/dice/content/dice.lua) is a separate experiment with a wider mix of costs. Try it with `mise run dice`, `mise run dice-game` or `mise run dice-fight`. Its cards don’t ship with the game.
