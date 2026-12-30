# Playtest questions

Test the [design intent](../DESIGN.md) by asking what players expect **before** they commit. Afterwards, ask whether the outcome changed their plan. A [recording](tech.md#recorded-runs) can show what happened. Only the player can tell you what they thought was at stake.

## Play Three Stacks today

Use the [wounded start beside a merchant](board.md#keep-the-shop-or-pass). Offer no hints at first. Then watch a whole run.

Compare [two seeded openings](board.md#what-makes-a-good-deal). When does the second shop add a choice? Repeat while saving a shop through several fights, then while passing services as soon as possible. Do the piles keep offering different reasons to act?

| Watch for | Ask the player |
|---|---|
| First time they leave a shop | What’s still available? How would you reach the next card? |
| A fight they avoid | What did waiting cost? What would make you choose it now? |
| A Lantern peek or blind Hook swap | Which card will be on top? What could change if you fight elsewhere first? |
| A turn with a poor roll | Which attack matters most? Would you borrow, change a die, redraw or take the hit? Why? |
| A card turned down | What was worth saving for? Would an extra card help you draw what you need? |
| Last fight of a level | Which rewards will you keep? Can you still visit the shop or Camp? |
| End of a run | Which choice changed how you fought? What would you try next time? |

Time decisions separately from waits and repeated moves. Compare time between meaningful decisions, opportunities to recover and when the level ends.

### Did the player learn the fight?

Try [two Warriors and an Archer](combat.md#the-skeletons-in-play). Before the taunts land, ask who will protect whom. Once both guards are up, ask **“If you stop just that Warrior, who will take full damage, and what will still hit you?”**

Come back to the team after other encounters. Keep damage output comparable and change the hand or the Archer’s timing. Can the player explain when a different first target makes sense? A quicker win alone could come from hitting harder or remembering a single order.

### Can players read the forecast?

With a lethal shot due soon, ask the player to follow the [sign above the Archer](look.md#read-a-fight) to the turn it lands. What does an empty later line tell them? When the shot is due, ask **“How much damage gets through if you stop now? Will you live?”**

Aim a card without committing. Will the guarded target die? What would still hit you? Compare a kill, a delay and a break. Play each from the same position and check the [predictions](combat.md#reading-the-forecast) against what happens.

Vary only a [hidden draw](../sim/fight_forecast_test.go). If it can change survival, the warning should show uncertainty in both cases. If it can’t affect a kill, that kill should remain clear. Repeat with a random effect.

## Discuss the target design separately

### What does stopping a move change?

Compare [two versions of a taunt](enemy-plan.md#stopping-a-taunt-or-ending-a-guard) on paper. In one you can only prevent the guard. In the other you can only end it once active. Can players tell when to act? Before breaking a later swing, ask which protection will remain. Would delaying a summon give them the same safety as breaking it?

### What did the win unlock?

Walk through [chapter access](dungeon.md#climbing-into-a-new-chapter) from the player’s point of view.

1. Start a fresh run in Chapter 2 while Chapter 3 is locked. Defeat the boss. Can the player tell which chapter just opened and how to get there?
2. Restart the game. From the title screen, start directly in Chapter 3. Check that the chosen class starts fresh, without the previous run’s deck upgrades or equipment.
3. Lose and return to the title screen. Start fresh in Chapter 2 again. Chapter 3 should stay available. Clear Chapter 2 again or beat the last chapter. Neither win should announce a new chapter.

[Idea] Show [a record of wins](dungeon.md#replaying-a-chapter-for-a-challenge) with one class still missing a Hard win. Would the player see an interesting challenge or think they had to fill that gap to progress?

### When do players move on?

Uncover a [portal](board.md#finding-the-way-forward) early. Does the player know they can keep exploring? Compare taking it immediately with claiming a chest first. Only choosing the portal should start a fresh deal. Check that the build and chapter stay the same.

Try [pulling a chest past an elite](board.md#the-chest-behind-an-elite). With the elite still there, can the player reach the exit? Try other legal swaps and passes. Check that no sequence loses the last way forward.

### Who will the player face?

Start a run without choosing the boss. Compare an early clue with a late reveal. Could the player prepare for danger without knowing the boss’s name? Keep the consequences of threat bargains equally clear in both cases.

Try [the forge idea](dungeon.md#who-did-you-wake) on the same deal. Pass the forge once and relight it once. Can players tell whether they woke a boss or simply learned who was waiting? Compare a clue with an explicit warning. Would that change their choice?

### When do players use Camp?

Take each portal as soon as you uncover it. In the final phase, uncover the boss early by luck or with a swap. Repeat at maximum threat. Can the player tell that finding the boss still leaves them free to prepare? On each approach, did they get a chance to [use Camp](dungeon.md#reaching-camp-before-the-boss) before committing?

Keep the ordinary heal the same. At 20 of 100 health, today’s rest brings you to 60. If that feels too generous just before the boss, try making Camp available earlier. Record **when the player could first use it** and **when they actually did**. Did they rest early, save it through a risky fight, forget a card or pass? Did the earlier offer change what they risked?

Check that passing gives no health. Save and resume with Camp held open, then again after using it. The first save should preserve the offer and the second should keep it spent.

### Which opportunities are worth saving?

For [whole-level generation](content.md#checking-a-whole-level), compare several deals and the different ways to play each. Which would you choose under the same rules? After choosing, check that a player can take an untested sequence without having a saved opportunity silently replaced.

Walk through [the sword in the stone](threat.md#the-sword-in-the-stone) on paper. Before accepting, ask which Ogre would hit back, the one on stack three or a new one revealed later. Would the player take the sword with a different deck?

Check [the promise about exposed cards](../DESIGN.md#three-stacks-decided). Note the moves, stats, allies and rewards of the Ogre on top. Cover it, take the sword, then resume from a save and uncover it. Everything about that encounter should match. Compare it with a newly revealed Ogre. Ask why only the new Ogre gains the ability. A purchase should still remove the goods from the shop.

**[Try both prices](threat.md#at-maximum-threat)** with more of the level to explore. Before accepting, ask which price applies and what would change.

- **At 4 of 5**, take the sword. Threat reaches 5. Maximum health stays the same. Return to the merchant’s unchanged stock and keep playing. No boss interrupts after rewards.
- **Leave the sword at 4**, reach 5 elsewhere, save and resume. Check that the original offer still shows both terms. Taking it now lowers maximum health from 50 to 40 in this example. Threat stays at 5. Repeat and decline. You should pay nothing and receive no sword.

Repeat with a portal in sight. Check that the player can finish taking rewards, revisit the merchant and choose when to advance.

If discussing [reductions](threat.md#one-possible-model), ask which monster abilities the player expects to remain.

Try [single-use exploration items and class actions](board.md#other-ways-to-explore) separately. At the same three cards, would a player spend a single-use item or keep it? With no such item, would two classes choose differently because of their exploration action? Ask what the player expects to change on the table or in the next fight.

Show a [card shop and a blacksmith](dungeon.md#shops-worth-saving). Which would the player keep, and what find would reverse that choice? Have them browse, leave and return. If a first removal were free, when would they expect to pay? Would they still use Camp to forget a card?

After the player takes [the sword](items.md#what-a-find-changes), ask what happens on the first attack. Can they tell it works without equipping or drawing it? If discussing a [single-use potion](items.md#single-use-items), ask which benefit happens automatically and which the player could save.

Offer [Gambler’s Flask](items.md#spending-a-spare-die) on paper. Would the player give it a die that could also pay for a card? If they always put in the last die without thinking, have we brought back the extra click?

Try a [gear combination](items.md#improving-gear-at-the-blacksmith) on paper. Show what the result does before asking whether it’s worth giving up both pieces. Can players predict which effects apply immediately afterwards? Compare the deck before acquiring either piece, after each find and after smithing. Each copy should keep its upgrade choice and draw odds.

The build still uses [stars and fragments](classes.md). Its results can’t tell us how the [new upgrades](../DESIGN.md#card-upgrades-decided) feel. For discussion, give two players the same class and different hands or deck goals. Show them the two possibilities for the same card. Ask which copy they would improve, which option they’d take and whether they’d spend immediately or wait. What change to their deck would reverse that choice?

At [Camp](../DESIGN.md#camp-decided), when would a healthy player forget a card? When would an injured player still do it? If digging were offered, would the chance to find equipment ever outweigh both certain benefits?

### Does the bonus change the play?

Show [two dice with the same number](dice.md#what-a-card-can-ask-for). Only one bears a spirit. Can the player tell when the spirit is required and when either die works but spending the spirit earns a bonus? Try a target only the stronger hit would kill. Switch dice, then targets. Check the damage, kill and remaining attacks against the play. Would the player save the spirit if the plain die did enough?

If discussing [matching pairs](dice.md#a-matching-pair-idea), try 2 and 4, then 2 and 2. Can the player explain why two evens would accept both payments and a matching pair would accept only the second? With three 2s, does it matter which die they leave out?

### What carries into the next fight?

Start with a [dice pool](../DESIGN.md#dice-pools-decided) of four, one carved. Add a fifth die in combat. Save and resume while it’s available. Check for five in the combat dice pool, the same unspent results and the same four owned dice. End the fight while the extra die is still there. With nothing else changed, start the next fight with the original four and the same carving.

Repeat with an immediate victory, defeat and any other way combat can end. Even if there’s no next fight, the temporary die must never enter the dice pool.

### Three ways out of a bad turn

[Keep all three choices](../DESIGN.md#managing-bad-luck-decided). Give a player an unhelpful hand, a useful card with the wrong roll, then enough cards and the right numbers but one die too few. Ask what they want to change each time. When they redraw, what do they keep?

Ask the player to track a [carved die](dice.md#when-two-dice-show-the-same-number) across turns. What did they spend, what will they roll again and where did the carving go? Compare paying for a card with borrowing that die.

Pay particular attention to borrowing. It’s the least convincing of the three so far. When does the player choose a harder next turn to prevent harm now? If they only borrow to end fights, do they ever experience the cost?

Try [adding one to a die](dice.md#adding-one-to-a-die) on paper. Does the chance to play another card make a six the obvious target every time, or would the player fix a lower roll? Repeat with an enchanted die and ask which effects they expect to trigger.

## Which details matter?

These are discussion prompts in suggested order. The [settled choices](../DESIGN.md) stand. The questions concern how best to serve them.

| Today’s rule | What it may give the player | What to ask | What could be lost |
|---|---|---|---|
| [Small point costs](threat.md#what-raises-threat) | Control over how much danger to accept | Which [whole-step bargain](../DESIGN.md#threat-direction) would change your tactics? When would you turn down the alternative price? | A hidden condition could make a saved offer feel like a broken promise. |
| [Elites](dungeon.md#what-each-card-offers) still offer a fragment and slot | A reason to seek a harder fight | When would you risk an elite fight for upgrade currency? Would a chance at [uncommon equipment](../DESIGN.md#equipment-from-elites-idea) change your mind? | A missed drop could make the fight feel wasted. Too much reliable value could make it compulsory. |
| [Independent orders](content.md#the-board) can produce two opening shops | A varied set of choices throughout a level | Which repeats should a designer rule out, and which should simply be less likely? Should a shop the player kept count? | Strict limits can make every deal feel alike. A good opening can still lead to repetitive play. |
| [Merchants](dungeon.md#merchants) offer cards, gear and services together | A reason to hold a pile open | Would [specialist shops](dungeon.md#shops-worth-saving) change which one you save? | A narrow shop might be useless for this deck. An easy removal could make the Camp choice obvious. |
| [Lantern and Hook](board.md#look-or-swap) each get one charge per level | A choice between information and acting blind | When would a peek be worth a single-use item? What should it promise about a card that has never been on top? | Free information can make the answer obvious. Too little can make it a guess. |
| [Gear can be drawn or put in a slot](items.md#finding-and-wearing-a-piece) | A choice about how gear supports a plan | With [every owned piece active](items.md#what-a-find-changes), what makes two effects worth combining? When do duplicate benefits change a decision? | Too many effects can be hard to follow. Keeping every benefit could make combining automatic. |
| [Six wins end a level](board.md#when-the-table-closes) | A reason to weigh one last opportunity | With the [portal exposed](#when-do-players-move-on), what would make you stay? | If leaving is always best, the rest of the table stops mattering. |
| [Borrowing](combat.md#dice) also blocks borrowing again next turn in this build | A visible cost for doing more now | Beyond rolling one fewer die, how much does the extra restriction matter? | Too little cost makes borrowing automatic. Too much can erase the next decision. |
