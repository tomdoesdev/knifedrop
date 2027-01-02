# Knifedrop: design

**Start here for design intent.** Decisions on this page supersede earlier plans and what the [game does now](#guides). Directions describe the experience we’re aiming for. Ideas and examples illustrate choices still open.

## The escape

**How much risk will I take before I face the boss?** A powerful find might carry you through the last fight. Would you still take it if it gave the next monsters you uncover a new way to hurt you?

Knifedrop is a turn-based, 2D roguelite about one prisoner’s escape. The escape begins at the bottom of a strange dungeon. You wake in chains in a dark, lantern-lit cell. You can’t remember who you were. A hooded stranger lets you out. By the time you beat the boss, how you fought and what you chose should tell the story of who you became.

## Chapters and bosses [Decided]

**Start a fresh run in any unlocked chapter from the title screen.** You can go straight to the chapter you want to tackle, including any you’ve already beaten. Your chosen class gives you a fresh start there. You don’t need an earlier run’s build. We plan one exception: you’ll be able to leave an item for a later run. How that works is open.

**Defeat a chapter’s boss to unlock the next chapter** if it exists and is still locked. Clearly announce the [new unlock](docs/dungeon.md#climbing-into-a-new-chapter). A loss costs you that character. You keep access to every chapter you’ve unlocked.

**You choose the chapter. The game determines its boss.** There’s no boss picker, including doors named for individual bosses. A late surprise could be fun. How much you learn in advance is open.

**[Ideas]** [Relighting a forge](docs/dungeon.md#who-did-you-wake) might determine which boss wakes. Separately, [optional difficulty settings](docs/dungeon.md#replaying-a-chapter-for-a-challenge) could give players another reason to revisit a chapter.

## What makes a choice matter

- **Let me make a plan and change it.** Give me enough information to pursue a way of fighting. A surprise should give me a reason to reconsider. If every find is worth taking, there’s little room to shape a run.
- **Make growth change how I play.** An improvement matters when it changes which threat I tackle first, what I save for later or which opportunity I take next. Let me recognize my choices in the way I win a fight that used to scare me.
- **Let me push my luck on purpose.** In a fight, doing more now can leave me short next turn. On the climb, a reward can change what enemies can do. Make both the gain and the sacrifice clear. Give me time to think without penalty.
- **Make room for a hard decision even after bad luck.** Show me what’s coming and when. I might stop a dangerous attack, accept a smaller hit or risk everything to end the fight. A poor hand should still leave me something worth deciding.
- **Keep promises.** Show costs and certain consequences before I commit. Mark what I can’t know yet. Looking ahead should leave the outcome alone. If I pay to learn something, I should be able to rely on it.
- **Make a loss worth learning from.** Losing costs me the character I built. Let me see what went wrong, how far I got and what I might try on another climb.

The dungeon should feel oppressive and strange. The danger should be easy to read, even in silence or with less motion. Use plain words and show what caused the result where the player is looking.

**Currency** lets the player pass up a benefit now for more choice later. Can they say what they’re saving for and what they’re giving up? The story of lost identity is separate from what the currency buys.

## Learning to read a fight

**Make each encounter a small tactical puzzle.** The team poses the problem. Show what each enemy intends, when the move will land, who protects whom and what will happen if the player lets it through. The most dangerous enemy may be a poor first target.

Let players meet a familiar problem a few times, especially early, with other encounters in between. On seeing [the Skeletons](docs/enemy-plan.md#two-warriors-and-an-archer) again, a player might spot a way to open up the Archer. A different hand, class or attack timing should give them a reason to reconsider the order.

### Breaking a move [Decided]

Designers choose which individual moves can be broken, including attacks, healing and summoning. **A break cancels the move being prepared. A delay puts it off.** An interrupt stops a whole move without the damage, if that move allows it. Each move also decides whether it can be delayed.

For each move that leaves an effect behind, decide separately whether players can prevent it and whether they can end it once active. Show both consequences before the player acts. [A taunt and the guard it creates](docs/enemy-plan.md#stopping-a-taunt-or-ending-a-guard) illustrate why timing matters.

### Combat forecasts [Decided]

Keep a **timeline above each enemy**. Small turn markers let you look a few turns ahead. As time passes, the enemy’s announced move comes down towards the turn when it lands. Leave later decisions hidden until the enemy makes them.

**What if I stop here?** Show how much damage will get through and whether I’ll die. **What if I play this card first?** Show whether it will kill the target and what I’ll face if I end my turn afterwards. Account for guard, kills, delays and breaks. Let me decide which danger is worth stopping.

Keep [what I can know](docs/combat.md#reading-the-forecast) visible. If a hidden draw or a random effect could change an answer, mark that part as uncertain without giving away the outcome.

### Conditional bonuses [Decided]

Let an author give a card a flexible cost, restrict which dice can pay or reward a particular payment. Make the same distinction between ranks a card can reach and ranks where it earns a bonus. [Which plays are legal? What extra benefit can I earn?](docs/dice.md#what-a-card-can-ask-for)

[Example] Two dice show the same number. Either pays, but only spending the die with the right spirit makes the hit stronger. Do I need that damage to stop the attack, or can I save that die?

Update the [forecast](#combat-forecasts-decided) as the player changes the target or the actual dice used. The result should match the play. Earning a bonus on this play is separate from [upgrading the copy](#card-upgrades-decided).

## Three Stacks [Decided]

Choose among three exposed cards, one on each stack. Each stack advances independently. You can keep a useful service in sight while you fight elsewhere, but it blocks whatever lies beneath. Give it up to see more, or spend a scarce chance to look or swap. A fight can wait. You can’t simply pass it.

The question is **what do I want to keep available, and for how long?** While you keep a shop open, you might earn enough to buy something or run out of chances to visit. [How the table works](docs/board.md) explains each choice, with examples.

Keep chests as independent prizes. Let players use tools to outsmart the order of a stack, as when they [pull a chest past an elite](docs/board.md#the-chest-behind-an-elite).

**Once a card has been face up on top, later threat changes can’t alter it.** What you saw stays true, even if you cover the card, reveal it again or resume a save. An enemy keeps its moves, stats, encounter details and rewards. Only newly revealed encounters can gain the effects of changed threat. A bargain is the one exception. Its warning always shows what accepting it would do **now**, even if threat has risen since you first saw it. Your own actions still count. A purchase uses up stock.

### Moving through a chapter [Decided]

**Find the way forward, then decide when to take it.** A chapter has a flexible number of phases. In each phase before the last, look for a [portal](docs/board.md#finding-the-way-forward) hidden in one of the three stacks. Select it when you’re ready for a fresh deal with a different mix of cards. You keep your build and continue the same run. There’s no win quota or need to clear the stacks.

In the final phase, look for the boss card instead. Finding it leaves you free to prepare. You must have a [chance to use Camp](#camp-before-the-boss-decided) before you commit to the fight, however early you find the boss.

### Designing the whole table [Decided]

Give designers a simple way to vary and constrain the **three stacks together**. Three different room names can still give the player the same decision twice. Count the opportunities the player actually sees, including a random event that turns into a shop. [Opening examples](docs/board.md#what-makes-a-good-deal) show why this matters.

**Before showing the stacks, generate several complete deals.** Simulate different choices through each. Discard deals that break required rules and choose the best valid deal by the designer’s preferences. Keep the chosen order unless the player changes it. The player still decides which opportunities to take.

Authors define the deal rules in [Lua](#go-and-lua-decided). [How to compare deals](docs/content.md#checking-a-whole-level) leaves the exact syntax, opening mix, scoring and sample count open.

### Ideas for exploration

The [engine will support](docs/engine-plan.md) all three. What they hold is for later.

- [Single-use exploration items](docs/board.md#other-ways-to-explore) could let you learn about a stack or change which card you can reach. Is this the moment to spend one or would it help more later?
- **One distinct exploration action per starting class** could make two classes approach the same table differently. It could affect the stacks alone or help prepare for a fight. It would be separate from the class’s combat dice ability.
- [Specialist shops](docs/dungeon.md#shops-worth-saving) could give you different reasons to hold a stack open. You might save a card shop until you have money or a blacksmith until you have a pair worth combining.

## Threat [Direction]

Make risk a deliberate bargain at important events. When the price is a **whole step of threat**, show the reward and **exactly how dungeon monsters will change** before the player accepts. A player who knows the price might take the deal with one deck and walk away with another.

Give enemies new ways to challenge a plan. More enemies or bigger numbers alone miss that goal. A step can give enemies any kind of effect, such as hitting back, and not only a different first move. Move away from charging a little threat for routine actions.

[The sword in the stone](docs/threat.md#the-sword-in-the-stone) illustrates that choice. [Five steps, possible reductions and different effects each run](docs/threat.md#one-possible-model) are ideas.

### Maximum threat [Decided]

**At maximum threat, keep exploring at that danger level.** Filling the meter alone never advances the chapter or starts the boss fight, even after you collect your rewards. [Three Stacks stays open](docs/board.md#when-the-table-closes), including any service you kept available. You still get the usual rewards and a chance to use Camp.

**Already at maximum? Pay the event’s alternative cost or leave the reward.** There’s no room for another step. Paying the alternative leaves threat at maximum. Show [both terms of the bargain](docs/threat.md#the-sword-in-the-stone) from first sight. Make clear which applies now and what accepting it would change.

## Starting class [Decided]

Your class sets your initial play style, starting deck, abilities (including how you manipulate dice) and **exactly four starting dice**. Some classes start with themed dice, such as [spirit marks](docs/shaman.md#spirit-dice) on some of them. Card costs are choices for the author. The widespread any-die cost was a temporary shortcut when moving cards to dice. It says nothing about class identity. A class can have several abilities, and you might gain another during a run.

Your class also sets your **class-card pool for the entire run**. Every class card you gain must belong to that class. No enemy, reward or merchant can grant another class’s strengths or abilities.

Variety comes from choices **within** that class. Two players who start alike can value different cards and give the same card different jobs. This sets no new restrictions on neutral equipment, non-class utility cards or conditions.

## Dice pools [Decided]

- **Dice pool** means all the dice you own for the run. Each has its own faces. A face can have a mark and an enchant, and the whole die can have a binding. [What these are](docs/dice.md#marks-enchants-and-bindings).
- **Combat dice pool** means the dice available for this encounter. It draws on your dice pool and includes any dice introduced during the fight.
- **This turn’s roll** gives you results to spend on cards. Draw a new hand and reroll the dice available to roll. Spending a result, keeping it or borrowing from next turn leaves your dice pool unchanged. An unspent result is lost at the end of the turn unless an effect lets you keep it.

**Every die introduced in combat belongs only to that combat.** It can expire sooner. When the encounter ends, however it ends, remove all such dice. None can enter your dice pool, even as a copy. You keep your own dice and everything carved or bound to them. Between fights, a reward can change or replace a die you own. [An example across two fights](docs/dice.md#your-dice-and-this-turns-roll).

## Managing bad luck [Decided]

Three different problems deserve three different choices.

- **Wrong cards?** You have one mulligan per combat. Redraw your whole hand or just the cards you choose. Keep the part of a plan that still works.
- **Right cards, wrong numbers?** Choose which die to change with your class ability. Which play would that unlock, and what else could you have done with the roll?
- **One die short?** Borrow a die from next turn. You get one extra die now and one fewer next turn. You can’t borrow again on the turn you pay it back. Is stopping this hit worth having fewer options against the next?

[How these work](docs/combat.md#when-a-turn-looks-bad) · [An idea for changing a six](docs/dice.md#adding-one-to-a-die) · [What to test](docs/plan.md#three-ways-out-of-a-bad-turn)

## Card upgrades [Decided]

**Intent.** Let the player decide what a particular card is for in this run. A good pair of upgrades gives two players with different plans a reason to choose differently.

**Target rule.** Across all starting classes, nearly every class card can be upgraded once per individual copy. Fights and exploration events can award card-upgrade currency. Outside combat you can spend it immediately or save it. During a fight you can inspect your deck, but upgrades wait until the fight is over. **Spend one unit on an eligible copy and choose exactly one of two upgrades specific to that card.** You don’t need a camp, shop or other service. That completes its upgrade. There’s no further tier and the two options can’t be combined. Another copy has its own choice.

**An upgrade is final for now.** We’re keeping room for a way to choose again, such as an event. Coins and upgrades stay separate.

**[Example]** One upgrade for an attack might change which dice can pay for it. The other might make it stronger when it’s your third attack in a turn. Do I want an easier play on a poor roll, or a reason to attack more often? Neither effect is settled.

## Equipment [Decided]

**An item works once it has a place, and takes a free one by itself.** Its ongoing benefit then applies, or its effect is ready to trigger. Most items need no activating or paying for. Some can ask you to [spend a die](docs/items.md#spending-a-spare-die) in a fight. You can rearrange your items any time outside a fight.

**Anything that doesn’t fit goes in your backpack.** You can always take a reward, because the backpack has no limit. Items there do nothing until you give them a place. You see whether an item would fit before you choose its card or start its fight. Later, we may make you lose what’s in the backpack when you die. Equipment is the working name for one category that also covers what we called relics.

**Each class has its own places.** A place can be a slot for one kind of item or a grid where shapes must fit together. A class can have either, both or neither. With neither, everything you own works. Which layouts suit which classes is open. Two of the same item both work. Where you put an item in a grid can change what it or its neighbours do.

**You never draw or play an item itself.** Most finds leave your deck alone, so they can make your favourite card more useful without making it harder to draw. Some items can add cards to each fight while they have a place. Show which cards before the player accepts.

At a blacksmith, combine **two pieces of equipment into one more powerful item**. The result follows the same rule about places. Is it worth giving up what you could do with the two pieces separately? There are no equipment stars or level prerequisites. Smithing is separate from [upgrading a class card](#card-upgrades-decided).

A crafted item can be an ingredient in another combination.

## Consumables [Idea]

Do you use a potion to get through this fight or save it for the boss? Potions for fights and tools for the stacks will share [one system](docs/items.md#single-use-items). You find them and use them up.

## Camp [Decided]

At Camp, choose between healing and forgetting a card. Forgetting costs no currency. Healing gives you room to survive a bad fight. Removing a card makes it easier to draw the ones your plan depends on.

**[Idea]** Digging for a chance to find equipment could tempt you away from either benefit. That third option is still a proposal. The engine will let authors write Camp’s choices, so it can be tried.

### Camp before the boss [Decided]

**You can always reach a normal campfire before committing to the boss fight.** Show what resting would restore. You can pass up Camp entirely. You only heal if you choose to rest.

[When Camp becomes available](docs/dungeon.md#reaching-camp-before-the-boss) can change how much health you’re willing to risk on the way to the boss. Its exact placement is open.

## Equipment from elites [Idea]

An elite should tempt you to risk a harder fight. Beating one can earn you [card-upgrade currency](#card-upgrades-decided). A chance to find uncommon equipment is another possibility. Whether the two rewards could appear together is open. Elites will be their own kind of card, and a reward will be able to depend on chance.

## Auras and effects [Decided]

**An effect says what happens. Whatever has the effect says when it happens.** A bleed is one effect, such as losing some health. One aura can set it off every turn and another every few turns, and both use the same bleed. An author never copies an effect to change its timing.

**You and enemies can both have auras.** An aura also decides how long it lasts, what getting it again does and whether it can be removed. Cards, items, enemies and scripts can check who has one.

**An aura can be hidden.** An author can use one to remember something for another rule. Players never see the aura itself. If it changes what happens, the card, item or move says so in its own words, and the [forecast](#combat-forecasts-decided) includes it. A hidden aura must never feel like a trick.

[How to write one](docs/content.md#auras)

## Go and Lua [Decided]

**[Go owns game state and every transition](docs/tech.md#who-owns-the-rules).** It provides reusable operations and hooks, validates content and commands, enforces the Lua sandbox and resolves play deterministically.

**Lua defines the game content.** Authors describe chapters, phases, stack and deal rules, classes, cards, equipment and other items, events, enemies, encounters, bosses and effects. Use data where it’s enough. For more complex rules, scripts run through restricted hooks and can change state only through engine operations.

The game’s own content ships as a required built-in Lua pack, provisionally called **Core**. It can’t be disabled. It uses the same constrained API a future mod could use.

**[Test the boundary](docs/content.md#authoring-with-existing-mechanics).** Authors must be able to add a chapter or class using existing mechanics entirely in Lua, without changing Go. If a mechanic needs a new operation or hook, define it in Go and expose it to Lua.

## Open questions for the owner

- [How should threat change](docs/threat.md#one-possible-model) during a run?
- Which class cards can’t be upgraded?
- [Which equipment benefits](docs/items.md#what-a-find-changes) make players rethink a turn? Should the backpack have a limit, and do you lose what’s in it when you die?
- How does the blacksmith fit into Three Stacks? Which pieces can combine, including identical ones? What effects carry over, and are there costs or visit limits?
- Does each chapter have a fixed boss or a pool? What clues help the player prepare? Could an event determine the boss, and when would that decision become final?
- Who freed the prisoner, and why? How do you leave an item for a later run? Should anything else last, beyond that and unlocked chapters?
- Which saves, recordings and content packs should carry forward when the rules or content change?

## Guides

These guides explain how each part should feel and what the engine does so far. Names, values and formats can change.

| To understand… | Read |
|---|---|
| Exploring and escaping | [Three Stacks](docs/board.md), [chapters](docs/dungeon.md), [threat and the boss](docs/threat.md) |
| Building a character | [Classes and upgrades](docs/classes.md), [the Shaman](docs/shaman.md) (not now), [equipment](docs/items.md) |
| Taking a turn | [Combat](docs/combat.md), [dice](docs/dice.md) |
| What players see and hear | [Look](docs/look.md), [art and animation](docs/look/building.md), [dialogues](docs/dialogues.md), [sound](docs/sound.md), [writing](docs/writing.md) |
| Working on the game | [Add content](docs/content.md), [Lua reference](docs/core-reference.md), [run and test](docs/tech.md) |

**We’re finishing the engine first.** Pages marked “Not now” are about content for later. [Playtest questions](docs/plan.md) describe what to investigate then. [Enemy ideas](docs/enemy-plan.md#ideas-for-abilities) and [ideas for later](docs/later.md) can wait too. The [engine plan](docs/engine-plan.md) says what we’re building.
