# Ideas for later

These ideas are still good, but they can wait until the engine is finished. The [engine plan](engine-plan.md) lists what we’re building first. If something already works but needs another look, add it to the [things to revise](revise.md).

## Rules and systems

| Idea | What it could do |
|---|---|
| Summons to a marked place | An enemy marks where help will arrive, and you might take that place first. |
| Auras that last after a fight | One could last until Camp, the next phase or the end of the run. The first version had these. |
| Auras that keep another one going | You could have as much of one aura as your enemies have of another, such as more strength the more they bleed. The first version had these, and the rest of the auras below. |
| Auras that hold someone back | An enemy could lose its next turn, or be unable to guard. |
| Auras that keep others away | While you have one, nothing could give you certain others. |
| Auras that change other numbers | Healing could do half as much, or a card could cost less. |
| Cards that need an aura | You could only play one on an enemy that has an aura, or that doesn’t. |
| Setting off an aura early | A card could make a bleed do its next turn now. |
| Auras on one die | One die could do more for a few turns. |
| Cards that get in your way | An enemy puts bad cards in your deck. |
| Cards you can’t upgrade | The engine already lets each card decide. Choose which ones when you design the cards. |
| A limit on the backpack | It holds any number of items now, and you can’t throw one away. |
| Blacksmith prices, limits and passed-on effects | Combining is free now, and the result has only its own effects. |
| Where the last Camp is | It’s always face up when the last phase starts. It [could be deeper](dungeon.md#reaching-camp-before-the-boss). |
| Threat that falls, adds up or varies | [Each step replaces the last](threat.md#one-possible-model) now, and threat never goes down. |
| More than one possible boss | A chapter could have several, or [an event could decide](dungeon.md#who-did-you-wake). You might get clues first. |

## Between runs

| Idea | What it could do |
|---|---|
| Difficulty and a record of wins | [Choose a harder setting](dungeon.md#replaying-a-chapter-for-a-challenge) and see which classes have won. |
| Things that last between runs | Winning could unlock more than the next chapter. |
| Saves that survive changes | Any change to the content file ends the run in progress. This matters once other people play. |
| Content made by other people | Scripts [aren’t proven safe](content.md#rules-for-scripts) for this yet. |

## Screens, sound and tools

- A screen where players [change their own keys](tech.md#change-the-keys).
- An explanation for any symbol you point at.
- [Studio](content.md#studio) support for packs split across files, creating content in forms and picking from lists wherever the choices are fixed.
- Sending clicks and keys to an open [`kdh` window](tech.md#watch-it-in-the-window) and using the same JSON lines for [click scripts](tech.md#scripted-play).
- Running [tests by text](tech.md#tests-by-text) in a window, comparing screenshots and closing idle windows automatically.
- The [movements and effects](look/building.md) that are ready but never play.
- [Sounds for rising threat](sound.md), and music that carries on through rewards.
- Endings that show what killed you and what to try next.

## Game content

Classes, [the Shaman](shaman.md), [enemy teams and abilities](enemy-plan.md), the prisoner’s story, balance, the art and sound style, and [playtests](plan.md). What’s in [Core](../assets/core) now is a sample to try the engine with.

## What the first version had

The first version of the game was removed on 31 December 2026, when the new engine took over. Its last commit is `5b4f94f`. To read one of its files, use `git show 5b4f94f:sim/doc.go`. Its rules were in `sim`, its content in `assets/content` and its examples in `scenarios`.

[`kdh`](tech.md#play-by-text) replaced the terminal client. Its old entry point is in `git show 76553cb:cmd/terminal/main.go`.
