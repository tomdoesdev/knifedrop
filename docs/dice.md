# Dice and card costs

[Your class determines your four starting dice](../DESIGN.md#starting-class-decided). How many dice you can use this turn can change. A die you can change gives you a way to act on a poor roll.

## Your dice and this turn’s roll

| What are you counting? | What changes? |
|---|---|
| **Dice pool** | All dice you own for the run. Each keeps its own faces, carvings and lasting enchantments. Between fights, a find might change a die or replace it. |
| **Combat dice pool** | The dice available in this encounter, drawn from your dice pool plus temporary additions. Every die introduced during combat belongs only here. |
| **Results you can spend now** | At turn start, reroll the dice available to roll. Pay with a result once. An unspent result is lost at the end of the turn. Effects that let you keep one are [planned](engine-plan.md). Borrowing gives you one more roll now and one fewer next turn. |

**[Every combat ends with the same rule](../DESIGN.md#dice-pools-decided).** Remove every die introduced in that fight, even on an immediate win or a loss. None is added or copied to your dice pool. A temporary die can expire earlier. Its effect determines whether you can use it again within the fight.

[Example] You own four dice, one with a carving. An effect gives you a fifth die in combat. Save while it’s available and resume. You still have five in the fight and own four. End the encounter. With no other changes, you start the next fight with your original four, carving intact.

## What a card can ask for

The engine needs to tell the player **which payments work** and **what each would do**. A free card takes nothing. A flat cost of one die takes any one result. More specific costs can make two cards compete for the same die. The choice of costs for particular decks comes later.

### Sockets

A socket is a place for one die. Fill all the sockets together with **distinct dice**, in any order. Each socket checks its own die. The [engine](../content/cost.go) supports up to three.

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

[How to write a cost](content.md#costs) · [Tests of who pays for what](../engine/internal/run/payment_test.go)

**Charge works differently.** Put results towards a total on that copy, even across turns. A 5 and a 3 can fill a charge of 8. Once it’s full, you can play the card without another die. Playing it empties it. So does the end of the fight. Two sockets asking for 4 each would reject that same payment.

### A matching pair

A card can ask for [two or three dice](content.md#costs) **showing the same number**. Two ones, two twos and two fives each work. A 2 and a 4 fail even though both are even. Only the numbers need to match. One die can carry a spirit while the other is plain.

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

[Example] The 3 on one of your dice is carved. You roll two 3s. Either can pay for the same attack, but only the carved 3 helps it. Roll a 2 on that die next turn and the carving on the 3 is still there. Here the die itself helps the attack. A card can also offer a bonus of its own.

## Adding one to a die

[Example for discussion] A [class ability](../DESIGN.md#managing-bad-luck-decided) might let you drag a die onto it to add 1. Suppose you have **2, 3, 5, 6** available.

- Choose the 5 to make a second 6. That could pay for a card requiring two sixes.
- Choose the 6 and keep it playable. The extra point could become a **new die showing 1**. You now have **2, 3, 5, 6, 1**. What could you do with the extra die?

In that example four playable dice become five. The fifth belongs only to the combat dice pool. It’s a bonus, so you don’t owe a die next turn.

The gesture and effect are suggestions. Which class could use this, how often, what happens to effects tied to a face and whether the bonus die could be targeted or rolled again within this fight are open.

## Marks and carvings

A **mark** is what makes one die different from another with the same number. A whole die can carry a mark, or each face can have its own, which we call a carving. A die can also have [effects](combat.md#effects-that-react) of its own, such as extra damage when you pay with it. Point at the die to see what they do and how far along they are. You can also see this when you choose a die to borrow.

Once you’ve spent a die, it stays beside the tray without a number until your next turn. So does a die that sits out because you borrowed it. You can’t use either, but you can still point at it.

A card can change the mark on one die you’ve rolled. That lasts until you spend it or roll again. The carving underneath stays.

| Question | What the engine does |
|---|---|
| Can I fill two sockets over two turns? | No. You pay for all the sockets at once. Only charge cards keep part of a payment. |
| Which dice pay if I don’t choose? | The lowest total that fits, then fewer dice, then fewer marks. You can always choose by hand. |
| What if I borrow? | You roll [one of your own dice](combat.md#when-a-turn-looks-bad) again. It sits out next turn. |
| What if a card gives me extra dice? | You roll them now. They stay for the fight, or for as many turns as the card says. One you get after ending your turn rolls at the start of the next. |
| What changes my dice between fights? | Nothing yet. Rewards that change or replace a die are [planned](engine-plan.md). |
