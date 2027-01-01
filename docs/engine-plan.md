# Engine plan

**Agreed on 1 January 2027. Stages 1 to 6 are built. Nothing else has started.** This plan puts the 40 ideas we kept into 12 stages. Everything else [can wait](later.md).

Each stage ends with something you can try. Inside a stage, every idea starts with an [engine test](tech.md#testing-a-rule), then the game. The tests use their own Lua, so no stage needs new classes, cards or balance.

The terminal version is gone. There’s a plan for a better way to [play without a window](kdh-plan.md). That would make the remaining stages easier to try, so the suggestion is to build it before stage 7.

## 1. Clear words and settings

**Built.** [How to use them](content.md#numbers-for-the-whole-game). Small fixes that everything later relies on.

| What | What changes |
|---|---|
| Numbers in Lua | One table sets hand size, how many cards a card lets you pick from, how many deals are compared and how long a broken move costs an enemy. |
| Text that matches the rules | Item text comes from the rules, as card text does. |
| Backpack | Items without a place are in your backpack, in every window. The card on the table warns you if an item won’t fit. |
| Warnings about threat | Looking at a hidden fight shows how threat would change it now. A test makes sure a bargain’s warning does too. |
| Moves that refuse a delay | One setting on a move. |
| Costs that need matching dice | Two or more dice showing the same number. |
| Small fixes | Cards say “Dispel guard”. A hit you fully block sounds blocked. |

**It’s done when:** A hand of six works after a save. Two fours pay for a pair, and a four and a five don’t.

## 2. Effects for both sides

**Built.** [How to use them](content.md#effects-and-hooks).

Large. Nearly everything later needs to know who an effect belongs to and who it reaches.

| What | What changes |
|---|---|
| Effects you can share | Name an effect once. It says what happens, and whatever has it says when and to whom. This comes first, because everything else builds on it. |
| Effects that work for enemies | An enemy’s effects can protect it, heal it and hurt you. You can see them. |
| More moments | A turn ends, an attack lands (even if block stops it), someone loses health, an enemy dies, a move breaks or a die is rolled. |
| Stronger and weaker hits | An effect can change the hits its owner makes or the hits its owner takes. It can make them bigger or smaller, or stop them. |
| Block that lasts | A second kind of block that stays until damage uses it up. |
| Forecasts for every enemy | See what a play does to all of them, and not only the one you aim at. Show apart what they’d lose when your next turn starts, because they act before that. |

**It’s done when:** Two items share one effect and use it at different times. An enemy’s block protects that enemy. Hitting back can end the fight without a crash. The forecast for every enemy matches what happens.

## 3. Auras and threat

**Built.** [How to use them](content.md#auras).

Large. [Auras](content.md#auras) use the shared effects from stage 2. Threat shows what they’re for. Players see an aura as a condition, unless it’s hidden.

| What | What changes |
|---|---|
| Auras on anyone | You and enemies can have them. The author decides if one can be removed. |
| Auras that set the timing | An aura says how often its effects happen, such as every turn or every four turns. |
| How long they last | Some turns, the whole fight, or until something happens, such as the next hit. Each aura says what getting it again does. |
| When someone gets one | An effect can happen at that moment, or when they get more of it. |
| Checks for an aura | Any effect or script can ask who has an aura, or any aura with the same tag, and how many stacks. |
| Hidden auras | They remember something for another rule. Players see what changes, and never the aura. |
| Threat that changes more | A step can change several enemies, with a new first move, an aura or both. |

**It’s done when:** Two auras share one bleed, one every turn and one every fourth turn, and the forecast is right for both. An aura on an enemy survives a save. A card does more against an enemy with a hidden aura, and the aura’s name never reaches the screen. A fight that has been face up on top keeps its old danger. You can play the same fight before and after a step.

## 4. Cards, draws and extra dice

**Built.** [Cards](content.md#cards), [effects](content.md#effects-and-hooks) and [items that add cards](content.md#equipment-and-recipes).

Large. These all change your hand, your piles or your dice, so the save changes once.

| What | What changes |
|---|---|
| More kinds of effect | Cards, items, dice and conditions can all draw cards, delay, interrupt, end a guard or add a die. |
| Control of extra dice | An effect chooses the die, and whether it stays for the turn or the fight. |
| Cards with special timing | A card can stay in your hand, start there or go away after one use. |
| Items that add cards | Their cards join each fight while the item has a place. You see them before you take the item. |

**It’s done when:** An item can draw a card, even when none are left. A card that goes away never comes back in that fight.

## 5. When an effect works

**Built.** [How often](content.md#how-often), [only if](content.md#only-if), [items that touch](content.md#items-that-touch) and [what scripts see](content.md#rules-for-scripts).

Medium. Stage 3 already gives auras their timing and checks. This adds the other “only if” settings, and lets everything use them.

| What | What changes |
|---|---|
| Effects that count | Cards, items, dice and enemies can use “every few times” too. Anything can limit an effect to once a card, a turn or a fight. |
| Bonuses beyond damage | A die’s mark or an enemy’s place can set off any effect. |
| Items that affect their neighbours | An item gets stronger for each item of the right kind that touches it. |
| Scripts that can see more | A script can check anything the player can see, such as health and hand, as well as any aura. |

**It’s done when:** A count survives a save. Two copies of an item count separately. A script never sees the order of your draw pile.

## 6. Stronger moves and attacks

**Built.** [Moves with several parts](content.md#moves-with-several-parts) and [attacks that hit more than once](content.md#attacks-that-hit-more-than-once).

Large. It uses conditions, effects and counting from the stages before.

| What | What changes |
|---|---|
| Moves that do several things | One move can hit, guard, heal, summon and give conditions. Stopping it stops all of it. |
| Attacks that hit more than once | Several hits, or several enemies. Each hit counts as a hit. |
| Enemies that strengthen each other | Or take from each other. |

**It’s done when:** A move with three parts does them in order. The warning lists each part, and what you can stop.

## 7. Enemies that move and change

Large. It changes who stands where and who acts, so finished moves come first. The [detailed plan](stage-7.md) has the rules and steps.

| What | What changes |
|---|---|
| Enemies that change their plan | When health is low or something happens. The move you can see finishes first. |
| Enemies that change places | They can move, and you can push or pull them. |
| Things left on the battlefield | Traps and totems stand in the line. |

**It’s done when:** Each enemy acts once, even if the line changes. A guard follows the enemy it protects. You win when only objects are left.

## 8. Abilities and dice

Large. Abilities and usable items share a cost, a number of uses and a result.

| What | What changes |
|---|---|
| Several abilities | Each has its own uses. |
| More ways to change a die | Add to it, set its number or make a new one. |
| Items you spend a die on | The item takes the die you choose. |
| Keeping an unspent die | Only when an effect lets you. |

**It’s done when:** Two abilities count their uses separately. A kept die isn’t rolled again. A preview never shows a number that hasn’t been rolled.

## 9. Elites and deals

Medium. It prepares for new rooms. It needs nothing from the fight stages, so it can move earlier.

| What | What changes |
|---|---|
| Elites as their own kind | They play like a fight, look different and can’t be passed. |
| Deal rules for a whole phase | Limits count every card, including what an Unknown turns into. |

**It’s done when:** An Unknown never breaks a limit. The game refuses limits that no deal can meet.

## 10. Rooms with choices

Large. One list of choices replaces separate rules for events, shops, bargains and Camp.

| What | What changes |
|---|---|
| Events with choices | Each choice has a price and a result. You can always leave. |
| Shops that sell several things | What you’ve bought stays sold. |
| Camp choices in Lua | The healing number too. The Camp before the boss must still offer healing. |
| Choosing an upgrade again | Possible as a result, but not offered yet. |
| New windows without Go | For events, shops and Camp. |

**It’s done when:** An event, a shop and a Camp work from test Lua alone.

## 11. More to find and own

Large. These change what you own, so the save changes once. Every room can then offer them.

| What | What changes |
|---|---|
| Single-use items | Potions and stack tools are things you own. Each can refill or be used up. |
| An exploring action for each class | A class can have its own stack tool. |
| Gaining an ability | As a reward, and never from another class. |
| Changing your own dice | A reward replaces one die. You still own four. |
| Rewards by chance | You see the odds first. Loading a save never rolls again. |

**It’s done when:** A used-up tool is gone after a save. You can see your dice, tools and abilities outside a fight.

## 12. Between runs and comfort

Large. Both save something outside the run. Less motion comes last, so it covers every new movement.

| What | What changes |
|---|---|
| Leaving an item for a later run | It starts your next run with you, once. |
| Less motion and separate volumes | The game remembers your settings. |

**It’s done when:** Closing the game at a bad moment can’t copy or lose an item. Less motion doesn’t change how a run ends.

## Questions to answer first

| Before stage | Question | Suggestion |
|---|---|---|
| 4 | When a card stays in your hand, how many new cards do you draw? | Built as the usual number, up to a limit set in Lua. Keeping a card is then a real gain. Still yours to change. |
| 7 | Who can put traps and totems on the battlefield? | You and enemies. It’s one effect that either side can use. Two more questions are in the [detailed plan](stage-7.md#still-open). |
| 12 | When can you leave an item for a later run? | During a run, as a choice in a room. You give it up now to help later. |

## Simple rules we’ll start with

These can change later without undoing work.

- An aura that does something each turn does it when your turn starts, for you and for enemies.
- At the start of your turn, auras go first: yours, then each enemy’s from front to back. The fight ends as soon as you or the last enemy falls. Then other effects happen.
- A bleed that lasts three turns hurts three times, whoever gave it. Auras count down after enemies act now, so that has to change.
- An aura from you counts down at the start of your turn, just after its effect. One from an enemy counts down after enemies act, but not in the turn it was given.
- So one turn from you ends when your next turn starts. One turn from an enemy lasts for all of your next turn.
- Getting an aura again doesn’t restart its count of “every few turns”.
- Damage an aura does each turn isn’t a hit. Block and guards don’t reduce it, and it doesn’t count towards breaking a move, unless the effect says so. Damage set off by a hit works as it does now.
- You can’t add one to a six.
- You can’t keep a borrowed die.
- To start with, an item’s neighbours only change how strong it is. Changing what it does can come later.
- A class’s own tool only changes the stacks.
- A shop sells a fixed list.
- An event can’t start a fight.
- A reward swaps a whole die, and not one face.

## Already done

Three of the decisions need no work. You can’t borrow two turns in a row, coins and upgrades are separate, and two of the same item both work.

## Watch out for

- **Saves.** Most stages end a run in progress. Unlocked chapters must always carry over.
- **Forecasts.** Say “uncertain” when a result depends on a hidden card, die or chance. Never give it away.
- **Hidden auras.** Keep their names out of messages, sounds, symbols and errors that players can see. A saved game may still hold them.
- **Endless reactions.** The engine refuses a move after 256 reactions. At the end of a turn, that would leave a player stuck, so stage 2 needs a better limit.
- **Fights that end early.** Anyone could die in the middle of a turn. Check after every moment.
- **Too many choices.** The engine lists every redraw and every way to pay. Big hands and many dice need limits.
- **Same seed, different run.** New draws and rolls change what a seed gives. Fix the [scripted runs](tech.md#scripted-play) after each stage.
- **Studio.** It waits until the engine and its Lua have settled. Then each setting with fixed choices needs a pick list.
- **Space on screen.** Show the main part, and put the rest in the details.
- **Names.** The sample class has a grid called Pack, which is easy to confuse with the backpack.
