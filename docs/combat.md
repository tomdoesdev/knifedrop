# Combat

[Design intent](../DESIGN.md#what-makes-a-choice-matter) · [Starting classes](../DESIGN.md#starting-class-decided) · [Dice](dice.md)

This is how the engine plays a fight. The cards, enemies and numbers in [Core](../assets/core) are examples to tune.

## Reading the forecast

**Look above each enemy.** Its next move comes down the [timeline](look.md#read-a-fight) as it counts down. The red line means it’s due when you end this turn. Higher lines show moves already under way. An empty line doesn’t promise a safe turn, because an enemy can start a new move.

**Hover over a move.** The panel on the right explains what it does and when it lands. A blue glow shows who it targets in the current formation. A heart shows the amount of healing. A person inside a shield means the enemy plans to guard an ally. A person with a plus sign means reinforcements.

**If you end now**, the number above you shows how much health you’ll lose after block. When the forecast is certain and you lose no health, the space above you stays clear. The yellow section of your health bar shows how much you stand to lose. A skull beside **End turn** warns that ending right now will kill you. Previewing a card leaves that warning in place until you play it.

**Aim a card before you play it.** The target’s bar shows the predicted loss in yellow, with a skull if the card kills it. Each interval between ticks is 10% of maximum health. The side panel summarizes the play. A move fades if the card would kill its owner, break the move or interrupt it. Point at the timeline marker to read the full move rules while aiming.

The forecast above you now assumes you play the card and then end your turn. A skull here warns that the proposed play would leave you dead. A question mark means something you can’t see yet could change the answer, such as a choice you haven’t made.

The forecast looks as far as the start of your next turn. If something heals you at that moment, the loss you see already allows for it.

[Example] You see 14 damage due now and 12 later. With 11 block, only 3 gets through now. The 12 stays on the timeline. Your block will be gone by then.

## How a turn works

1. **Start.** Unused block expires. Draw 5 cards and roll your [dice](dice.md#your-dice-and-this-turns-roll). Effects that happen at the start of a turn take place too, [conditions first](#conditions).
2. **Act.** Play cards, change a die with your class ability, borrow a die or redraw. Check the forecast again after each one.
3. **End your turn.** Enemies act from front to back. Moves that need more time count down, then the next turn starts.

At the end of the turn, you lose the dice you didn’t spend and discard the cards you didn’t play. Some cards stay in your hand instead. You still draw the usual number, until your hand is full. When you run out of cards to draw, you shuffle the discards. Some cards go away once you play them, and come back in the next fight.

The fight ends as soon as the last enemy falls or you do. Everything that belongs only to the fight goes with it, including [extra dice](../DESIGN.md#dice-pools-decided), conditions and cards you were given.

## When a turn looks bad

[All three responses are part of the design](../DESIGN.md#managing-bad-luck-decided). Start with what’s missing.

| Problem | What you can do |
|---|---|
| The hand won’t help | Redraw once each fight. Choose the cards to replace, or replace them all. You only get one of them back if there’s nothing else to draw. |
| You have the card but can’t pay for it | Use your [class ability](classes.md#changing-dice) to change a die. |
| You could do more with another die | Borrow one of your dice. Roll it again now for an extra result. It sits out next turn, and you can’t borrow again until the turn after that. |

## How to stop a hit

| If you can… | Try… | Watch for… |
|---|---|---|
| Take the hit safely | Gain block. | Unused block expires when your next turn starts. |
| Deal enough damage in time | **Break** the move. Hits from earlier turns count towards it. | Only some moves can be broken. The enemy chooses its next move when your card is over, and that one takes longer than usual. [One more turn](content.md#numbers-for-the-whole-game), for now. |
| Win with more time | **Delay** the move. | It still lands, as hard as before. You keep your progress towards breaking it. Some moves can’t be delayed. |
| Stop a move without the damage | **Interrupt** it. | Only some moves can be interrupted. It works like a break. |
| Win now | Defeat the enemy. | Check the forecast. Someone could be guarding it. |

**One move can do several things,** such as hit three times, guard an ally and make the others stronger. The marker shows the total damage, with a small symbol for each other part. Point at the enemy to read every part in order. Stopping the move stops all of it.

**The number already counts what happens first.** If an enemy in front will make the Archer stronger this turn, the Archer’s number includes it. It doesn’t count your block.

**A number that fades won’t land this turn.** Something gets in its way first, such as an item that delays everyone after the first hit. The number stays, because what you do next can bring the attack back.

**A move that has begun always finishes,** unless the enemy dies. If something you have answers one hit, that answer can’t stop the rest. It can’t stop the next move either, because the enemy hasn’t chosen one yet. It can still hurt the enemy, or delay its next move.

**One card stops at most one move of each enemy.** If you hit three times and the first hit breaks the move, the other two still hurt. They don’t count towards breaking the next one.

**An enemy can change its plan.** Its details say when, such as “At 30% health or less, it changes its plan”. They don’t say what it will do then. The move you see stays as it is. The enemy only changes when it chooses its next move.

Each move says for itself whether damage can break it and whether you can interrupt it. That’s the [design’s rule for breaking a move](../DESIGN.md#breaking-a-move-decided).

## Where enemies stand

A rank is a place in the enemy line. Rank 1 is closest to you, and there are up to 6. A defeated enemy leaves its rank empty. An enemy that summons fills the first empty rank, or adds one at the back. The new enemy waits until the next round to act.

A card can reach every rank or only some, and it says so.

**Enemies can change places.** A **push** sends one towards the back and a **pull** brings it towards the front, one place at a time. A **swap** makes two change places at once. An enemy takes its health, conditions, next move and guard along. Some enemies hold their place, and nothing moves them or pushes past them.

- **Passing an enemy can set something off.** Its details say so, such as “After it changes places with another enemy”.
- **Your card uses the line as it was when you played it.** It can’t push an enemy to a better rank for its own bonus. Your next card can.
- **A guard that’s still to come protects a rank**, and not an enemy. Push the defender into that rank, or leave the rank empty, and the guard does nothing. Its sign turns grey.
- **Each enemy still acts once a turn**, wherever it ends up.

Before you play, an arrow and a number by an enemy’s feet show the rank it goes to. After the sign for the end of your turn, they show where it will be by your next one.

### Who guards whom?

A **guard** takes a share of the damage from each hit on one ally, for a number of turns. You can still aim at that ally, and a hit always does at least 1 damage. If several enemies guard the same ally, only the strongest guard counts.

Once protection begins, a shield appears **below the protected enemy’s health bar**. Hover over it to light up the defenders and see how much protection each gives and for how long. A slash through the shield while aiming means the play would remove the last guard.

You can deal with a guard at two different times.

- **Before it’s up**, break or interrupt the move that would start it.
- **Once it’s up**, wait it out, defeat the defender, or end it with a card that **dispels** guards.

Each move decides which of those work. A guard can also end when you break the defender’s next move, if that move says so. [Why that’s a separate choice](enemy-plan.md#stopping-a-taunt-or-ending-a-guard).

### Conditional bonuses

**Can I play it?** Check the card’s [cost](dice.md#what-a-card-can-ask-for) and the ranks it can reach. **What more could I get?** A [conditional bonus](../DESIGN.md#conditional-bonuses-decided) rewards one legal play over another.

- **Where you aim.** A card can do more damage in some ranks and still reach the others.
- **Which dice you spend.** A card can do more if you pay with a marked die. Only the dice you put into that card count. Having the right die left in your tray won’t earn the bonus.

[Example] Two dice show 3. The attack accepts either. One carries a mark that earns a bonus on this card. Switch dice and compare the damage, whether the target dies and what would still hit you. See [how a payment differs from a requirement](dice.md#payment-and-bonuses).

## Effects that react

Cards, dice, equipment, conditions and enemies can all have effects that wait for something to happen, such as a direct hit or the start of your turn. They happen in a fixed order: the card, the dice you paid with, your equipment in the order you got it, your conditions, then each enemy and its conditions from front to back.

A reaction isn’t a direct hit, so it can’t set off another “after a direct hit” effect. [Every moment an effect can wait for](core-reference.md#hooks).

Some effects only happen every few times, or once a card, a turn or a fight. Each copy counts for itself. Its description shows how far along it is, such as “2 of 3” or “used this turn”.

### Conditions

You and enemies can both have **conditions**, such as bleeding. Each one shows its strength, its turns left and what it does. Some act every turn, and some only every few turns.

At the start of your turn, conditions act before anything else. One that hurts three times does so whoever gave it. Most add up if you get them again, and getting one again never makes it shorter. [How authors write them](content.md#auras).

## Cards that ask you to choose

A card can show you three cards and let you keep one for this fight. You pay first, then see the offers. You can stop there and come back later. The same three cards will be waiting. Because you can’t know the offers in advance, the forecast shows a question mark.

## Equipment

[Equipment](items.md) works once it [has a place](items.md#making-it-fit). You never draw it or play it. Most items cost nothing to use. Items you [spend a die on](items.md#spending-a-spare-die) are planned. You can’t move items during a fight.
