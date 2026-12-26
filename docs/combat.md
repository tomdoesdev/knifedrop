# Combat

**Check which attacks will land when you end your turn.** You can see each enemy’s next move and how long you have to stop it. You can also see how much health you stand to lose.

You don’t have to answer every attack. If you can survive a small hit, saving a card for the next turn might prevent a bigger one.

## How a turn works

1. **Start.** Unused block expires. Auras and placed cards take effect. You recover exertion and draw cards. If you have too many, choose what to discard before doing anything else.
2. **Act.** Play cards, clear negative cards or use your quick action. Check the forecast again after each move.
3. **End your turn.** Keep unplayed cards unless they say otherwise. Enemies act from front to back. Moves that need more time count down.

[Example] You normally start with 5 cards and draw 2 more each turn. You see the new cards [before you choose what to discard](../scenarios/a-hand-too-full.jsonl). A [bonus card](../scenarios/bonus-cards-dont-fill-your-hand.jsonl) takes no hand space and gives no recovery for holding it.

Played cards usually go to the discard pile. When you run out of cards to draw, you shuffle the discards. Cards in the graveyard stay out of that shuffle.

## How to stop a hit

| If you can… | Try… | Watch for… |
|---|---|---|
| Take the hit safely | Gain block. | Unused block expires next turn. Some hits have extra effects if any damage gets through. |
| Deal enough damage in time | Hit the enemy until you break its move. Hits from earlier turns count. | The enemy loses that move. Each time you break a move, that enemy’s next move gets harder to break. |
| Win with one more turn | Delay the attack. | The attack hits harder when it lands. |
| Make an attack miss | Blind the attacker. | A short Blind can wear off before the attack. |
| Stop a move for a turn | Stun the enemy. | [Stability](auras.md#control) prevents a stun. |
| Move the enemy out of range | Push a close attacker back or pull an archer forward. | The enemy can move back into range. |

[Example] An Ogre will hit for 24 this turn. Delay it once and the hit rises to 36. Delay it again and it rises to 48. You keep any [progress towards breaking it](../scenarios/delaying-doesnt-undo-the-damage.jsonl).

Breaking usually leaves an enemy **off balance** until it starts its next move. Damage from [Burning](../scenarios/burning-doesnt-break-attacks.jsonl) can defeat an enemy, but it won’t break a move.

## Where enemies stand

A rank is a place in the enemy line. Rank 1 is closest to you. The first two ranks are the front. The last two of the six active ranks are the back. Enemies beyond them wait for room.

An enemy that needs a particular rank must get there before its [attack can count down](../scenarios/a-clock-stops-out-of-range.jsonl). Moving it can buy time without making its attack stronger.

A **taunting** enemy reduces the damage your hits deal to enemies behind it. Move your target in front of the defender or [stun the defender](../scenarios/taunting-stunned.jsonl).

### Super effective range [Decided]

The marked ranks on a card show where it gives a bonus. You can still use the card against other enemies. This keeps the card useful while giving you a reason to move a target.

[Example] A Jab deals damage anywhere in the active line. Against an enemy in rank 1 or 2, it also draws a bonus card.

Play two Jabs in a row to earn an Uppercut. Playing another card between them or [clearing Fumble](../scenarios/fumble-breaks-a-chain.jsonl) breaks the chain. Use the Uppercut this turn or lose it.

### Cards you place

A placed card affects a rank. [Lightning](../scenarios/talent-lightning.jsonl) hits whoever stands there when it lands. If the rank is empty, it misses. A [Totem](../scenarios/talent-totem.jsonl) needs an empty rank and hurts enemies beside it.

## Quick action [Decided]

Each turn, choose at most one of these actions.

- Use your [adventurer’s ability](character.md) once per fight.
- Spend a charge to [activate equipment](items.md).
- Use Shifting ground to move a card you placed.

You can still play cards after using your quick action unless you’re winded.

## Exertion

Cards fill your exertion bar. Most unplayed cards from your deck help you recover exertion next turn, on top of your [adventurer’s base recovery](character.md). Keeping a defensive card can help you afford it later.

### Overexertion

A card that fills or exceeds the usable part of your bar makes you overexert. A free card never does.

- The card usually takes effect twice. [Equipment only equips once](../scenarios/equipment-overexertion.jsonl).
- You add a Strain card to your discard pile, [even if you win](../scenarios/overexerting-to-win.jsonl).
- Your turn ends. Part of your bar locks unless that card defeated an enemy or an effect prevented the lock.

You regain more of the locked bar each turn. Overexert again and [recovery starts over](../scenarios/locked-pips-start-over.jsonl). If the whole bar locks, you’re winded. You draw nothing and can only use your quick action or end the turn. The bar then opens again.

### Fleet Footwork

A Striker dodges automatically after block absorbs what it can. Dodging uses exertion but stops before it would fill the bar.

[Example] You can normally spend up to 3 exertion on dodging each turn. Each attack card you play reduces that limit by 1. A card that hits several times still counts as one attack card.

If you overexert, you lose Fleet Footwork and get Pocket Sand. Blind an enemy to regain your footing. [Pocket Sand](../scenarios/pocket-sand-only-what-is-coming.jsonl) needs an enemy that will attack this turn.

## Strain and Exhaustion

**Discarding Strain leaves it in your deck.** It takes up a draw and leaves your hand at the end of your turn. [Rest at a camp or take a Quiet Corner](dungeon.md#at-a-camp) to remove it.

[Example] At the end of a won fight, every 5 Strain become 1 stack of Exhaustion. Each stack cuts your maximum health by 20% for the rest of the run. The fifth [ends the run even after a win](../scenarios/dying-of-exhaustion.jsonl).

Exhaustion also adds Worn Out to later fights. While you hold it, unplayed cards give no extra recovery. Discard 2 cards to clear it.

Other negative cards have their own costs. To clear Fumble, you must discard an attack card. If you need that attack this turn, you can keep Fumble for later.
