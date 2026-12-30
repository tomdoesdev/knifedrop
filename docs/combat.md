# Combat

**Check which attacks will land when you end your turn.** You can see each enemy’s next move and how long you have to stop it. You can also see how much health you stand to lose.

You don’t have to answer every attack. If you can survive a small hit, spend your [dice](#dice) on something better.

## How a turn works

1. **Start.** Unused block expires. Auras and placed cards take effect. You roll your [dice](#dice) and draw a new hand.
2. **Act.** Play cards, clear negative cards, use an item or use your ability. Check the forecast again after each move.
3. **End your turn.** You lose the dice you didn’t use, and discard the rest of your hand. Enemies act from front to back. Moves that need more time count down.

[Example] You draw [5 cards each turn](../scenarios/a-new-hand-each-turn.jsonl). A bonus card you didn’t play goes [with the rest](../scenarios/found-cards-are-discarded-too.jsonl). If an enemy’s move gives you a card after your turn ends, you have it [next turn](../scenarios/a-card-handed-late-waits.jsonl).

**You can fix a bad hand.** Once each fight, choose any cards you don’t want and [redraw them](../scenarios/redraw-your-first-hand.jsonl). It’s free. Use it on your first hand, or [save it for later](../scenarios/redraw-later-in-a-fight.jsonl). You draw the new cards first, then the old ones go back into your draw pile. If the pile runs out, you [shuffle your discards](../scenarios/redraw-shuffles-your-discards.jsonl). So you only get one back if there’s [nothing else to draw](../scenarios/redraw-more-than-you-have-left.jsonl).

Played cards usually go to the discard pile. When you run out of cards to draw, you shuffle the discards. Cards in the graveyard stay out of that shuffle.

### Keywords

A keyword is a rule that many cards share. It’s a label on the card’s picture. Point at the word to see what it means.

| Keyword | What it does |
|---|---|
| **Unplayable** | You [can’t play it](../scenarios/keyword-unplayable.jsonl). |
| **Innate** | It’s always in your [first hand of a fight](../scenarios/keyword-innate.jsonl). |
| **Retain** | You [keep it](../scenarios/keyword-retain.jsonl) when your turn ends. |
| **Ethereal** | If you don’t play it this turn, it’s [gone until the fight ends](../scenarios/keyword-ethereal.jsonl). |
| **Expend** | Once you play it, it’s [gone until the fight ends](../scenarios/keyword-expend.jsonl). |
| **Purge** | Once you play it, it’s [gone for the rest of the run](../scenarios/keyword-purge.jsonl). |

A fragment, an item or an aura can [give your cards a keyword](../scenarios/effects-change-keywords.jsonl), or [take one away](../scenarios/effects-take-keywords-away.jsonl).

[Example] Cards you keep don’t use up your draws, so you have them as well as your new hand. A negative card [takes the place of a draw](../scenarios/bad-cards-you-keep-take-up-draws.jsonl), but you [always draw at least 2](../scenarios/you-always-draw-two.jsonl). You stop drawing at [10 cards](../scenarios/a-hand-holds-ten.jsonl).

## How to stop a hit

| If you can… | Try… | Watch for… |
|---|---|---|
| Take the hit safely | Gain block. | Unused block expires next turn. Some hits have extra effects if any damage gets through. |
| Deal enough damage in time | Hit the enemy until you break its move. Hits from earlier turns count. | The enemy loses that move. Each time you break a move, that enemy’s next move gets harder to break. |
| Win with one more turn | Delay the attack. | The attack hits harder when it lands. |
| Make an attack miss | Blind the attacker. | A short Blind can wear off before the attack. |
| Stop a move for a turn | Stun the enemy. | [Stability](auras.md#control) prevents a stun. |
| Move the enemy out of range | Push a close attacker back or pull an archer forward. | The enemy can move back into range. |

[Example] An Ogre will hit for 28 this turn. Delay it once and the hit rises to 42. Delay it again and it rises to 56. You keep any [progress towards breaking it](../scenarios/delaying-doesnt-undo-the-damage.jsonl).

Breaking usually leaves an enemy **off balance** until it starts its next move. Damage from [Burning](../scenarios/burning-doesnt-break-attacks.jsonl) can defeat an enemy, but it won’t break a move.

## Where enemies stand

A rank is a place in the enemy line. Rank 1 is closest to you. The first two ranks are the front. The last two of the six active ranks are the back. Enemies beyond them wait for room.

An enemy that needs a particular rank must get there before its [attack can count down](../scenarios/a-clock-stops-out-of-range.jsonl). Moving it can buy time without making its attack stronger.

An enemy can **taunt** you to [guard another](../scenarios/guarding.jsonl). Hits on whoever it’s guarding do much less damage, wherever they stand. It guards [whoever’s worth the most](../scenarios/guarding-the-most-valuable.jsonl), so a mage comes before an archer, and an archer before another warrior. [Example] A Skeleton Warrior’s guard stops 75% of a hit, and holds for your next 2 turns.

You can wait for the guard to end, or end it yourself. [Defeat](../scenarios/guarding-defeated.jsonl) the enemy that’s guarding, [stun](../scenarios/guarding-stunned.jsonl) it, [interrupt](../scenarios/interrupting-ends-a-guard.jsonl) it or [break its move](../scenarios/guarding-broken.jsonl). The guard is then lost for good, and it has to taunt you again.

**An interrupt stops what an enemy does for the others, and nothing else [Direction].** Its own attack still lands [on time](../scenarios/interrupting-ends-a-guard.jsonl). If it’s about to taunt, [that taunt fails and its next one works](../scenarios/interrupting-wears-off.jsonl). The interrupt lasts one turn. For now it only stops guarding. Later, it could stop other things, such as a drummer’s beat.

### Cards that only reach some ranks

Most cards can hit any enemy. Some only reach certain ranks, and say so first. [Example] Dazing Headbutt only reaches ranks 1 and 2, so use Sidestep to [bring a distant enemy closer](../scenarios/close-cards-only-reach-the-front.jsonl).

### Super effective range [Decided]

The marked ranks on a card show where it gives a bonus. You can still use the card against other enemies. This keeps the card useful while giving you a reason to move a target.

[Example] A Jab deals damage anywhere in the active line. Against an enemy in rank 1 or 2, it also draws a bonus card.

### Chains

A chain gives you a free card for playing others in a row. Playing something else between them, or [clearing Fumble](../scenarios/fumble-breaks-a-chain.jsonl), breaks the chain. Use the free card this turn or lose it. No card in the game has a chain at the moment.

### Cards you place

A placed card affects a rank. [Lightning](../scenarios/lightning.jsonl) hits whoever stands there when it lands. If the rank is empty, it misses. A [Totem](../scenarios/totem.jsonl) needs an empty rank and hurts enemies beside it.

### Enemies that help each other

Some enemies help the others for as long as they live. [Example] A Skeleton Warrior protects whoever’s behind it, and a Drummer makes the others hit harder. **Break its move or stun it, and that help pauses.** It comes back once every enemy has acted. An enemy that’s stunned for longer can’t help until it has used up its stuns.

A buff that lasts a number of turns doesn’t pause, such as the healing from a Skeleton Mage. Break the move that gives it instead.

Try [breaking a Drummer’s move](../scenarios/breaking-the-drummer.jsonl) or [stunning it](../scenarios/stunning-the-drummer.jsonl). [How the game decides](../sim/helping.go).

## Items and your ability [Direction]

You can use an item and your ability in the same turn. Using one doesn’t stop you from using the other.

- **An item:** spend a charge to [use equipment](items.md) you’re wearing. You can only use 1 item each turn, however many you wear [Idea].
- **Your ability:** this comes from your [class](character.md), and changes your dice. Use it as often as you like in a turn, until you run out of charges for the fight. With Shifting ground, you can move a card you placed instead [Idea].

You can still play cards afterwards.

## Block

Block stops damage from attacks. What’s left goes when your next turn starts.

**Permanent block stays until damage uses it up,** or the fight ends [Idea]. Damage [uses up your other block first](../scenarios/equipment-cloak-keeps-your-block.jsonl) [Idea].

## Dice

You pay for cards with dice. You [roll new ones each turn](../scenarios/dice-are-lost-each-turn.jsonl), and see them all before you choose anything. Each die works once. [Example] Marta and Pip roll 4.

| A card that says | Takes |
|---|---|
| **1–6** | Any die |
| **3+** | [A die that shows 3 or higher](../scenarios/dice-sockets.jsonl) |
| **1–3** | A die that shows 1, 2 or 3 |
| **6** | [Only that number](../scenarios/dice-cost-any-exact-or-free.jsonl) |
| **Odd** or **Even** | An odd die, or an even one |
| Two of these | [2 dice at once](../scenarios/dice-doubles.jsonl), one for each |
| **0 of 12** | [Any dice, added up](../scenarios/dice-charge.jsonl). The card keeps what you add until the fight ends. Once it’s full, [play it when you like](../scenarios/dice-charge-waits-until-you-play-it.jsonl). |

**Every card takes any die for now [Example].** We’ll give each deck its own costs, one at a time.

**You can borrow a die.** Once in your turn, [roll 1 more now](../scenarios/dice-borrow.jsonl). Next turn you roll 1 fewer, and you can’t borrow. If your dice aren’t all the same, [choose which one](../scenarios/dice-own-borrow.jsonl).

**Dice can have enchantments.** Some [help the card you spend the die on](../scenarios/dice-enchanted-hit.jsonl). Some [only work while their side is up](../scenarios/dice-side-flip.jsonl). Some cards [cost a certain enchantment](../scenarios/dice-cost-enchantment.jsonl). You find them at [events](dungeon.md#events), and choose the die. Each die [holds 3](../scenarios/dice-build-enchant.jsonl) [Example]. [The plan](dice-effects-plan.md)

**A fight can enchant your dice too.** [Cards](../scenarios/dice-enchant-from-a-card.jsonl), [abilities](../scenarios/dice-enchant-from-an-ability.jsonl), [equipment](../scenarios/dice-enchant-from-an-item.jsonl) and [enemies](../scenarios/dice-enchant-from-an-enemy.jsonl) can all do it. It lasts for some turns, or until the fight ends. It never counts towards the 3. If an enemy does it, it waits until you next roll [Idea].

Some cards let you [roll more dice](../scenarios/dice-roll-more-now.jsonl). Some enemies [take dice from your next turn](../scenarios/dice-enemies-can-take-some.jsonl). You [always roll at least 1](../scenarios/dice-you-always-roll-one.jsonl), and [never more than 8](../scenarios/dice-you-never-roll-more-than-eight.jsonl).

[Why dice, and what we’re still deciding](dice-plan.md) · [How to write a cost](../assets/content/README.md#dice)

## Exertion

**Dice have replaced this.** Nobody you can play as uses it. The rules are still in the game, because many test scenarios need them. We’ll take them out later.

Cards fill your exertion bar. Most cards from your deck that you discard at the end of your turn help you recover exertion, on top of your [adventurer’s base recovery](character.md). Playing less now lets you do more next turn.

### Overexertion

A card that fills or exceeds the usable part of your bar makes you overexert. A free card never does.

- The card usually takes effect twice. Equipment is [free](../scenarios/equipment-free.jsonl), so it never does this.
- You add a Strain card to your discard pile.
- Your turn ends. Part of your bar [locks until the fight ends](../scenarios/locked-until-the-fight-ends.jsonl), unless that card defeated an enemy or an effect prevented the lock.

[Example] Each time, 2 of your 10 exertion lock. The last 4 never do. Once they’re all you have, overexerting [costs you your next turn](../scenarios/overexerting-again-and-again.jsonl) instead. You draw nothing and can only use an item, use your ability or end your turn. To change these numbers, edit `overexertion` in [overexerting.lua](../assets/content/cards/overexerting.lua).

**Overexerting only costs you in that fight.** You start the next one with [your whole bar and no Strain](../scenarios/overexerting-ends-with-the-fight.jsonl). So if you know a card will win the fight, there’s no reason to hold back.

### Hard to hurt

A Pugilist is safest in the middle of the fight. Each attack card they play gives them Protection until their next turn, so every hit they take does less damage. A hit always does at least 1.

[Example] Each attack card gives [2 Protection](../scenarios/attacking-gives-protection.jsonl). A card that hits several times still counts as one attack card. An attack that overexerts you happens twice, so it gives Protection twice.

## Strain and other negative cards

**Strain takes the place of a better card.** You can’t play it or clear it. You discard it at the end of your turn, but you can draw it again. It leaves your deck when the fight ends.

Other negative cards have their own costs. To clear Fumble, you must discard an attack card. If you need that attack this turn, you can clear Fumble later, but you’ll draw 1 less card until you do.
