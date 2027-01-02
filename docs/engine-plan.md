# Engine plan

**Stages 1 to 6 are built**, and so is [carving and binding dice](carving.md). Enemies can [change their plan](stage-7.md#1-changing-plans) and [change places](stage-7.md#2-changing-places). Next come the other steps for [enemies that move](stage-7.md#steps). This is the remaining work from the plan agreed on 1 January 2027. See the [Lua guide](content.md) for the rules in use and [ideas for later](later.md) for work outside this plan.

Start each change with an [engine test](tech.md#testing-a-rule) using the tests’ own Lua. Try it [by text](tech.md#play-by-text), then in the [game window](tech.md#watch-it-in-the-window). Give every new move a line in `kdh`. No stage needs new classes, cards or balance.

## 7. Enemies that move and change

Large. An enemy can change its plan after the move you see, move through the line or leave a trap or totem behind. You can push or pull enemies. See the [rules and steps](stage-7.md).

**How to check.** One card stops at most one move of each enemy. Each enemy acts once, even if the line changes. A guard follows the enemy it protects. You win when only objects are left.

## 8. Abilities and dice

Large. Abilities and usable items share a cost, a number of uses and a result.

| What | What changes |
|---|---|
| Several abilities | Each has its own uses. |
| More ways to change a die | Add to it, set its number or make a new one. For now, you can’t add one to a six. |
| Items you spend a die on | The item takes the die you choose. |
| Keeping an unspent die | An effect can let you keep a die. [Carving dice](carving.md#holding-a-die) built this early, for dice with the right enchant. |

**How to check.** Two abilities count their uses separately. A kept die isn’t rolled again. A preview never shows a number that hasn’t been rolled.

## 9. Elites and deals

Medium. It prepares for new rooms. It needs nothing from the fight stages, so it can move earlier.

| What | What changes |
|---|---|
| Elites as their own kind | They play like a fight, look different and can’t be passed. |
| Deal rules for a whole phase | Limits count every card, including what an Unknown turns into. |

**How to check.** An Unknown never breaks a limit. The game refuses limits that no deal can meet.

## 10. Rooms with choices

Large. One list of choices replaces separate rules for events, shops, bargains and Camp. Start with fixed stock in each shop and leave fights out of events.

| What | What changes |
|---|---|
| Events with choices | Each choice has a price and a result. You can always leave. |
| Shops that sell several things | What you’ve bought stays sold. |
| Camp choices in Lua | The healing number too. The Camp before the boss must still offer healing. |
| Choosing an upgrade again | Possible as a result, but not offered yet. |
| New windows without Go | For events, shops and Camp. |

**How to check.** An event, a shop and a Camp work from test Lua alone.

## 11. More to find and own

Large. Change the save once for everything a room can give you.

| What | What changes |
|---|---|
| Single-use items | Potions and stack tools are things you own. Each can refill or be used up. |
| An exploring action for each class | A class can have its own tool. At first it only changes the stacks. |
| Gaining an ability | As a reward, and never from another class. |
| Changing your own dice | Start with rewards that replace one whole die. You still own four. [Carving and binding a die](carving.md) have their own plan. |
| Rewards by chance | You see the odds first. Loading a save never rolls again. |

**How to check.** A used-up tool is gone after a save. You can see your dice, tools and abilities outside a fight.

## 12. Between runs and comfort

Large. Both save something outside the run. Less motion comes last, so it covers every new movement.

| What | What changes |
|---|---|
| Leaving an item for a later run | It starts your next run with you, once. |
| Less motion and separate volumes | The game remembers your settings. |

**How to check.** Closing the game at a bad moment can’t copy or lose an item. Less motion doesn’t change how a run ends.

**Still open.** When can you leave an item for a later run? One suggestion is a room where you can give up the item now to help on your next run.

## Checks for every stage

- **Saves.** A [format change](tech.md#saves-and-recordings) can end a run in progress. Unlocked chapters must carry over.
- **Forecasts.** Show [uncertainty](tech.md#what-the-player-knows) when a result depends on a hidden card, die or chance. Keep [hidden auras](content.md#hidden-auras) out of messages, sounds, symbols and errors.
- **Fights.** Check after each effect whether the fight is over. A [chain of reactions](content.md#when-effects-loop) must never leave the player unable to end a turn.
- **Choices.** The engine lists every redraw and every way to pay. Check the largest [hand and dice pool](content.md#numbers-for-the-whole-game) the rules allow.
- **Scripted runs.** New draws and rolls can change what a seed gives. Update the [scripts](tech.md#scripted-play) to preserve their intended outcomes.
- **Space on screen.** Show the main part first and put the rest in the details. Distinguish the sample class’s Pack grid from the backpack.
