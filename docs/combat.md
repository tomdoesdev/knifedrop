# Combat

[Design intent](../DESIGN.md#what-makes-a-choice-matter) · [Starting classes](../DESIGN.md#starting-class-decided) · [Dice](dice.md)

This is how the engine plays a fight. The cards, enemies and numbers in [Core](../assets/core/core.lua) are a sample for trying it out.

## Reading the forecast

**Look above each enemy.** Its next move comes down the [timeline](look.md#read-a-fight) as it counts down. The red line means it’s due when you end this turn. Higher lines show moves already under way. An empty line doesn’t promise a safe turn, because an enemy can start a new move.

**If you end now**, the number above you shows how much health you’ll lose after block. The stripes on your health bar show the same loss. A skull warns you that you’ll die.

**Aim a card before you play it.** The target’s bar shows what it will lose, with a skull if the card kills it. Your own forecast now assumes you play the card and then end your turn. A question mark means something you can’t see yet could change the answer, such as a choice you haven’t made.

The forecast looks as far as the start of your next turn. If something heals you at that moment, the loss you see already allows for it.

[Example] You see 14 damage due now and 12 later. With 11 block, only 3 gets through now. The 12 stays on the timeline. Your block will be gone by then.

## How a turn works

1. **Start.** Unused block expires. Draw 5 cards and roll your [dice](dice.md#your-dice-and-this-turns-roll). Then effects that happen at the start of a turn take place.
2. **Act.** Play cards, change a die with your class ability, borrow a die or redraw. Check the forecast again after each one.
3. **End your turn.** Enemies act from front to back. Moves that need more time count down. Conditions count down too, then the next turn starts.

Cards you don’t play and dice you don’t spend are gone at the end of the turn. When you run out of cards to draw, you shuffle the discards.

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
| Deal enough damage in time | **Break** the move. Hits from earlier turns count towards it. | Only some moves can be broken. The enemy starts its next move, which takes one turn longer than usual. |
| Win with more time | **Delay** the move. | It still lands, as hard as before. You keep your progress towards breaking it. |
| Stop a move without the damage | **Interrupt** it. | Only some moves can be interrupted. It works like a break. |
| Win now | Defeat the enemy. | Check the forecast. Someone could be guarding it. |

Each move says for itself whether damage can break it and whether you can interrupt it. That’s the [design’s rule for breaking a move](../DESIGN.md#breaking-a-move-decided).

## Where enemies stand

A rank is a place in the enemy line. Rank 1 is closest to you, and there are up to 6. A defeated enemy leaves its rank empty. An enemy that summons fills the first empty rank, or adds one at the back. The new enemy waits until the next round to act.

A card can reach every rank or only some, and it says so.

### Who guards whom?

A **guard** takes a share of the damage from each hit on one ally, for a number of turns. You can still aim at that ally, and a hit always does at least 1 damage. If several enemies guard the same ally, only the strongest guard counts.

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

Cards, dice, equipment, conditions and enemies can all have effects that wait for something to happen, such as a direct hit or the start of your turn. They happen in a fixed order: the card, the dice you paid with, your equipment in the order you got it, conditions, then enemies.

A reaction isn’t a direct hit, so it can’t set off another “after a direct hit” effect. [Every moment an effect can wait for](core-reference.md#hooks).

A **condition** lasts for a number of turns. If you get one you already have, its strength adds up and its time starts again.

## Cards that ask you to choose

A card can show you three cards and let you keep one for this fight. You pay first, then see the offers. You can stop there and come back later. The same three cards will be waiting. Because you can’t know the offers in advance, the forecast shows a question mark.

## Equipment

[Equipment](items.md) works from the moment you find it. You never draw it, play it or pay to use it.
