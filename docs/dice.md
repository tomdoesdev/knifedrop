# Dice and card costs

[Your class determines your four starting dice](../DESIGN.md#starting-class-decided). How many dice you can use this turn can change. A die you can change gives you a way to act on a poor roll.

## Your dice and this turn’s roll

| What are you counting? | What changes? |
|---|---|
| **Dice pool** | All dice you own for the run. Each keeps its own faces, marks, enchants and binding. Between fights, a find might change a die or replace it. |
| **Combat dice pool** | The dice available in this encounter, drawn from your dice pool plus temporary additions. Every die introduced during combat belongs only here. |
| **Results you can spend now** | At turn start, reroll the dice available to roll. Pay with a result once. An unspent result is lost at the end of the turn, unless you [hold the die](#marks-enchants-and-bindings). Borrowing gives you one more roll now and one fewer next turn. |

**[Every combat ends with the same rule](../DESIGN.md#dice-pools-decided).** Remove every die introduced in that fight, even on an immediate win or a loss. None is added or copied to your dice pool. A temporary die can expire earlier. Its effect determines whether you can use it again within the fight.

[Example] You own four dice, one with a carved mark. An effect gives you a fifth die in combat. Save while it’s available and resume. You still have five in the fight and own four. End the encounter. With no other changes, you start the next fight with your original four, with the mark still there.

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

[Example] The 3 on one of your dice is carved. You roll two 3s. Either can pay for the same attack, but only the carved 3 helps it. Roll a 2 on that die next turn and the mark on the 3 is still there. Here the die itself helps the attack. A card can also offer a bonus of its own.

## Adding one to a die

[Example for discussion] A [class ability](../DESIGN.md#managing-bad-luck-decided) might let you drag a die onto it to add 1. [Stage 8](engine-plan.md#8-abilities-and-dice) starts by excluding sixes. To test that choice, compare two plays with **2, 3, 5, 6** available.

- Choose the 5 to make a second 6. That could pay for a card requiring two sixes.
- Choose the 6 and keep it playable. The extra point could become a **new die showing 1**. You now have **2, 3, 5, 6, 1**. What could you do with the extra die?

In that example four playable dice become five. The fifth belongs only to the combat dice pool. It’s a bonus, so you don’t owe a die next turn.

The gesture and effect are suggestions. Which class could use this, how often, what happens to effects tied to a face and whether the bonus die could be targeted or rolled again within this fight are open.

## Marks, enchants and bindings

| What | Where it is | What it does |
|---|---|---|
| **Mark** | One on each face | Nothing by itself. Cards and effects can ask for it, so it tells two dice with the same number apart. |
| **Enchant** | One on each face | [Effects](combat.md#effects-that-react) for when you spend the die with that face up, such as extra damage |
| **Binding** | One on each die | [Effects](combat.md#effects-that-react) for the whole die, such as extra damage when you pay with it |

To **carve** a die is to put a mark or an enchant on one of its faces. To **bind** a die is to give the whole die a binding. [Some rewards](content.md#rooms-and-chapters) let you do one of these. You choose the die, and the face if you carve. It replaces what was there, even what [the die came with](content.md#dice), and lasts for the rest of the run. You can also turn it down.

Turning a die over gives you the enchant of its new face. A die you borrowed can pay twice, and each roll brings the enchant on its own face.

Point at a die to see what its binding does and how far along it is, and what each of its enchants does. You also see its six faces, with what’s on each. An ordinary die shows nothing more. The dice button beside your deck, or **F**, shows all your dice at any time.

Once you’ve spent a die, it stays beside the tray without a number until your next turn. So does a die that sits out because you borrowed it. You can’t use either, but you can still point at it.

Some enchants let you **hold** the die while their face is up. It stays for your next turn with the same face, and you don’t roll it. You choose again each turn, and you can change your mind. Turning the die or spending it ends the hold. You can’t hold a die you borrowed, or one that’s about to leave. An enchant can also make the number on a held die grow. Past 6, the rest becomes another die for that turn. [All the rules](carving.md#holding-a-die)

A card can **cover** one die you’ve rolled with a mark. It hides the mark on the face until you spend the die or roll it again, even if you flip or hold it. Then the face has its own mark again. It never hides an enchant.

| Question | What the engine does |
|---|---|
| Can I fill two sockets over two turns? | No. You pay for all the sockets at once. Only charge cards keep part of a payment. |
| Which dice pay if I don’t choose? | A die you’re holding pays last. Otherwise it’s the lowest total that fits, then fewer dice, then fewer marks, then fewer enchants. You can always choose by hand. |
| What if I borrow? | You roll [one of your own dice](combat.md#when-a-turn-looks-bad) again. It sits out next turn. |
| What if a card gives me extra dice? | You roll them now. They have what their kind comes with, and nothing that you carved or bound. They stay for the fight, or for as many turns as the card says. One you get after ending your turn rolls at the start of the next. |
| What changes my dice between fights? | [Carving and binding](#marks-enchants-and-bindings). [Stage 11](engine-plan.md#11-more-to-find-and-own) covers rewards that replace a die. |
