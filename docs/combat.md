# Combat in the current build

[Design intent](../DESIGN.md#what-makes-a-choice-matter) · [Starting classes](../DESIGN.md#starting-class-decided) · [Card upgrades](../DESIGN.md#card-upgrades-decided)

## Reading the forecast

**Look above each enemy.** In the graphical game, its next move comes down the [timeline](look.md#read-a-fight) as it counts down. The red line means it’s due when you end this turn. Higher lines show moves already under way. An empty line doesn’t promise a safe turn. Enemies can start new moves.

**If you end now**, the attack total shows how much damage gets through your defenses, [even if it’s more than enough to kill you](../scenarios/what-gets-through-when-it-kills-you.jsonl). Your health bar shows the health you stand to lose. A death mark warns you if you won’t survive.

**Aim a card before you play it.** Check the target’s health bar and look for a death mark. Then check your own. The forecast now assumes you play the card and stop. A card can also cost or restore health, so your loss can differ from the attack total. A question mark means the result is uncertain.

[Example] You see [14 damage due now and 12 later](../scenarios/block-comes-off-this-turns-hits.jsonl). With 11 block, only 3 gets through now. The 12 stays on the timeline. Ordinary block will be gone by then.

## When a turn looks bad

[All three responses are part of the design](../DESIGN.md#managing-bad-luck-decided). Start with what’s missing.

| Problem | What you can do in this build |
|---|---|
| The hand won’t help | Use your one redraw this fight. Replace all eligible cards or keep the ones you need. |
| You have the card but can’t pay for it | Choose a die for your [class ability](classes.md#your-class-in-this-build). For example, [flip a plain die from 1 to 6](../scenarios/dice-ability-flip.jsonl). |
| You could do more with another die | [Borrow](#dice) one now. If the fight continues you’ll have one fewer next turn. |

## How a turn works

1. **Start.** Unused block expires. Auras and placed cards take effect. Reroll your available [dice](#dice) and draw a new hand.
2. **Act.** Play cards, clear negative cards, use an item or use your ability. Check the forecast again after each move.
3. **End your turn.** Unused rolls expire unless you kept them. Discard the rest of your hand. Enemies act from front to back. Moves that need more time count down.

[Example] You draw [5 cards each turn](../scenarios/a-new-hand-each-turn.jsonl). A bonus card you didn’t play goes [with the rest](../scenarios/found-cards-are-discarded-too.jsonl). If an enemy’s move gives you a card after your turn ends, you have it [next turn](../scenarios/a-card-handed-late-waits.jsonl).

**Redrawing is free in this build.** [Redraw selected cards](../scenarios/redraw-your-first-hand.jsonl) or [all eligible cards](../scenarios/redraw-more-than-you-have-left.jsonl). The [current rule](../sim/card_redraw.go) excludes bonus cards. Either spends your one redraw for the fight. Use it on your first hand, or [save it for later](../scenarios/redraw-later-in-a-fight.jsonl). You draw the new cards first, then the old ones go back into your draw pile. If the pile runs out, you [shuffle your discards](../scenarios/redraw-shuffles-your-discards.jsonl). You only get a card back if there’s nothing else to draw.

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

A [fragment](classes.md#memory-fragments-in-this-build), an item or an aura can [give your cards a keyword](../scenarios/effects-change-keywords.jsonl), or [take one away](../scenarios/effects-take-keywords-away.jsonl).

[Example] Cards you keep don’t use up your draws, so you have them as well as your new hand. A negative card [takes the place of a draw](../scenarios/bad-cards-you-keep-take-up-draws.jsonl), but you [always draw at least 2](../scenarios/you-always-draw-two.jsonl). You stop drawing at [10 cards](../scenarios/a-hand-holds-ten.jsonl).

## How to stop a hit

| If you can… | Try… | Watch for… |
|---|---|---|
| Take the hit safely | Gain block. | Unused block expires next turn. Some hits have extra effects if any damage gets through. |
| Deal enough damage in time | Hit the enemy while it prepares a breakable move. Hits from earlier turns count. | The enemy loses that move. Each time you break a move, that enemy’s next move gets harder to break. |
| Win with one more turn | Delay the attack. | The attack hits harder when it lands. |
| Make an attack miss | Blind the attacker. | A short Blind can wear off before the attack. |
| Stop a move for a turn | Stun the enemy. | Stability prevents a stun. |
| Move the enemy out of range | Push a close attacker back or pull an archer forward. | The enemy can move back into range. |

[Example] An Ogre will hit for 28 this turn. Delay it once and the hit rises to 42. Delay it again and it rises to 56. You keep any [progress towards breaking it](../scenarios/delaying-doesnt-undo-the-damage.jsonl).

### Breaking a move or delaying it

You can break [an attack](../scenarios/breaking-an-attack.jsonl) or [a move that does no damage](../scenarios/breaking-what-isnt-an-attack.jsonl). Break the [Skeleton Mage’s chant](../assets/content/monsters/skeletons.lua) and its allies miss out on Mending. Break the Gravedigger’s move and it loses that chance to summon a Warrior. A [delay](../scenarios/delaying-what-does-no-damage.jsonl) gives you longer to act. The move is still coming.

Breaking usually leaves an enemy **off balance** until it starts its next move. Damage from [Burning](../scenarios/burning-doesnt-break-attacks.jsonl) can defeat an enemy, but it won’t break a move.

## Where enemies stand

A rank is a place in the enemy line. Rank 1 is closest to you. The first two ranks are the front. The last two of the six active ranks are the back. Enemies beyond them wait for room.

An enemy that needs a particular rank must get there before its [attack can count down](../scenarios/a-clock-stops-out-of-range.jsonl). Moving it can buy time without making its attack stronger.

### Who guards whom?

An enemy can **taunt** you to [guard another](../scenarios/guarding.jsonl). Inspect its [plan](../player/inspect.go) to see whom it intends to protect. When the taunt lands, it picks the [most valuable eligible ally](../sim/fight_guarding.go). A Skeleton Mage comes before an Archer, and an Archer before another Warrior. It skips [anyone already guarded](../scenarios/guarding-never-twice.jsonl) and [anyone guarding it](../scenarios/guarding-each-other.jsonl).

A Skeleton Warrior’s guard reduces hit damage by 75% for your next 2 turns, wherever the ally stands. You can still target that ally and [a hit still deals at least 1](../scenarios/guarding-a-hit.jsonl).

**Before the taunt lands**, an [interrupt](../scenarios/interrupting-wears-off.jsonl) can prevent the guard. The [Warrior’s taunt](../assets/content/monsters/skeletons.lua) has no ordinary damage threshold for a break.

**Once the guard is active**, you can wait it out, [defeat](../scenarios/guarding-defeated.jsonl) or [stun](../scenarios/guarding-stunned.jsonl) the defender, or [break its later swing](../scenarios/guarding-broken.jsonl). In this fight, going off balance ends that Warrior’s guard.

An [interrupt](../scenarios/interrupting-ends-a-guard.jsonl) can also end the guard while leaving the swing on schedule. The interrupt lasts one turn. The old guard won’t return on its own. [Which effects can be stopped and when](enemy-plan.md#stopping-a-taunt-or-ending-a-guard) is a design choice for each move.

### The Skeletons in play

[Example] Start `mise run play -- -as marta -delve crown -seed 2` and fight on the second stack with `use 2`. The [Skeleton team](../assets/content/monsters/skeletons.lua) [lines up](../sim/fight_ranks.go) with Warriors in ranks 1 and 2 and the Archer in rank 6.

1. **Before the taunts land**, the Archer is unguarded. On this seed it’s aiming a 14-damage shot due in 2 turns. Its [opening move can vary](../sim/enemy_turns.go).
2. **Let both taunts land.** The Warrior in rank 1 guards the Archer. The Warrior in rank 2 guards the one in rank 1. The shot is now due when you end your turn.
3. **Break the swing of the Warrior in rank 2 or defeat it.** Only the Warrior in rank 1 loses protection. Stop that Warrior’s guard to hit the Archer at full strength. Check the shot again before ending your turn.

With a different hand, a Shaman who has acquired [Hawk’s Cry](../assets/content/classes/shaman/cards.lua) can [interrupt both guards before the hit](../scenarios/interrupting-everyone.jsonl). The interruption alone won’t stop the shot.

### Cards that only reach some ranks

Most cards can hit any enemy. Some only reach certain ranks, and say so first. [Example] Dazing Headbutt only reaches ranks 1 and 2, so use Sidestep to [bring a distant enemy closer](../scenarios/close-cards-only-reach-the-front.jsonl).

### Conditional bonuses

**Can I play it?** Check the card’s [cost](#dice) and any limit on where you can aim. **What more could I get?** A [conditional bonus](../DESIGN.md#conditional-bonuses-decided) rewards one legal play over another.

- **Where you aim.** [Jab](../assets/content/classes/pugilist/cards.lua) hits anywhere in the active line. Aim at rank 1 or 2 and you also draw a bonus card. You could move an enemy closer to earn the draw.
- **Which dice you spend.** A card can [reward a particular payment](../scenarios/dice-paid-with.jsonl). Only the dice you put into that card count. Having the right die left in your tray won’t earn the bonus.

[Design example] Two dice show 3. The attack accepts either. One carries a spirit that earns a bonus on this card. Switch dice and compare the damage, whether the target dies and what would still hit you. See [how a payment differs from a requirement](dice.md#what-a-card-can-ask-for).

### Cards you place

A placed card affects a rank. [Lightning](../scenarios/lightning.jsonl) hits whoever stands there when it lands. If the rank is empty, it misses. A [Totem](../scenarios/totem.jsonl) needs an empty rank and hurts enemies beside it.

### Enemies that help each other

Some enemies help the others for as long as they live. [Example] A Drummer makes the others hit harder. **Break its move or stun it, and that help pauses.** It comes back once every enemy has acted. A buff that lasts a number of turns doesn’t pause, such as the healing from a Skeleton Mage.

Try [breaking a Drummer’s move](../scenarios/breaking-the-drummer.jsonl) or [stunning it](../scenarios/stunning-the-drummer.jsonl). [How the game decides](../sim/aura_helping.go).

## Equipment and your class ability

**In the design, finding [equipment](items.md#what-a-find-changes) makes it ready.** When a piece was a free card, you waited to draw it and then clicked it almost without thinking. Charging just to put it on interrupted the fight. Now the benefit is available without a draw, an equip action or a fee. [Choosing to spend a spare die on an effect](items.md#spending-a-spare-die) is an idea to try.

**Your class ability lets you change your dice.** It comes from your [starting class](../DESIGN.md#starting-class-decided). You can use it even if you’ve never found any equipment.

### Item actions in the current build

Here you still [draw and play gear](items.md#finding-and-wearing-a-piece) unless it’s in a slot. Spend a charge to use an equipped piece’s action. You can use one item per turn. Separately, you can use your [class ability](classes.md#your-class-in-this-build) several times while it has charges. You can do both in one turn and still play cards.

## Block

Block stops damage from attacks. What’s left goes when your next turn starts.

**Permanent block stays until damage uses it up,** or the fight ends. Damage [uses up your other block first](../scenarios/equipment-cloak-keeps-your-block.jsonl).

## Dice

**You keep your dice and spend the results.** Your [dice pool](dice.md#your-dice-and-this-turns-roll) starts with 4 dice. Your **combat dice pool** draws on those dice and includes temporary dice. Any die introduced during the fight disappears by the end of that encounter, however it ends.

At the start of a turn, reroll the dice available to roll. See what they show, then choose which results to spend on cards. Each result pays once. When you roll an owned die again, its carvings are still there.

| A card that says | Takes |
|---|---|
| **1–6** | Any die |
| **3+** | [A die that shows 3 or higher](../scenarios/dice-sockets.jsonl) |
| **1–3** | A die that shows 1, 2 or 3 |
| **6** | [Only that number](../scenarios/dice-cost-any-exact-or-free.jsonl) |
| **Odd** or **Even** | An odd die, or an even one |
| **Odd and odd** | 2 odd dice, such as 1 and 3 |
| **Even and even** | 2 even dice, such as 2 and 4 |
| **5 and 5** | 2 separate dice showing 5 |
| **0 of 12** | [Any dice, added up](../scenarios/dice-charge.jsonl). The copy keeps what you add until you play it or the fight ends. Once it’s full, [play it when you like](../scenarios/dice-charge-waits-until-you-play-it.jsonl). |

A [free card](../scenarios/dice-cost-any-exact-or-free.jsonl) takes no dice. For [multiple sockets](dice.md#sockets-in-the-current-build), use one die per socket, all at once and in any order. A [matching pair of any value](dice.md#a-matching-pair-idea) is an idea for discussion.

**Borrowing in this build.** [Roll one of your dice again now](../scenarios/dice-borrow.jsonl) for an extra result. [That die sits out](../scenarios/dice-own-borrow.jsonl) next turn, so you roll 1 fewer. You can’t borrow again until the turn after that.

**Dice can have enchantments.** Some [help the card you spend the die on](../scenarios/dice-enchanted-hit.jsonl). Some [only work while their side is up](../scenarios/dice-side-flip.jsonl). Some cards [cost a certain enchantment](../scenarios/dice-cost-enchantment.jsonl). You find them at [events](dungeon.md#events), and choose the die. The current dice [hold 3 added enchantments](../scenarios/dice-build-enchant.jsonl).

**Temporary effects.** The rules also support enchantments during a fight. [Cards](../scenarios/dice-enchant-from-a-card.jsonl), [abilities](../scenarios/dice-enchant-from-an-ability.jsonl), [equipment](../scenarios/dice-enchant-from-an-item.jsonl) and [enemies](../scenarios/dice-enchant-from-an-enemy.jsonl) can all do it. It lasts for some turns, or until the fight ends. It never counts towards the 3. If an enemy does it, it waits until you next roll.

Some cards let you [roll more dice](../scenarios/dice-roll-more-now.jsonl). Some enemies [reduce your next roll](../scenarios/dice-enemies-can-take-some.jsonl). You [always roll at least 1](../scenarios/dice-you-always-roll-one.jsonl), and [never more than 8](../scenarios/dice-you-never-roll-more-than-eight.jsonl).

[Dice pools and payment choices](dice.md) · [How to write a cost](../assets/content/README.md#dice)

## Negative cards

A negative card gets in your way until you deal with it. To clear Fumble, you must discard an attack card. If you need that attack this turn, you can clear Fumble later, but you’ll draw 1 less card until you do.

**Strain takes the place of a better card.** You can’t play it or clear it. You discard it at the end of your turn, but you can draw it again. It leaves your deck when the fight ends. The [Drowned Abbess](../assets/content/keepers/drowned_abbess.lua) can still give you Strain.

## Older rules in scenarios

In debug scenarios, **chains** can give a free card for playing others in sequence. No current deck uses them. The design leaves their future open. [Clearing Fumble](../scenarios/fumble-breaks-a-chain.jsonl) breaks a chain. [Playing equipment](../scenarios/equipment-never-breaks-a-chain.jsonl) leaves it intact.
