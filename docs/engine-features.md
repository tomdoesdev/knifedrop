# What the Knifedrop engine supports

**A complete run works today.** A player can choose a class and chapter, explore three stacks, fight, change their build, save mid-decision, beat a boss and unlock the next chapter. The main limits are in how enemies move, what rooms can offer and what a player can acquire during a run.

This inventory covers the working tree at [save format 16](../engine/internal/run/record.go), including KDH and its window. It counts rules the code can run with valid Lua, even when [Core](../assets/core/core.lua) has no example. Core currently supplies one class and one chapter. The [test pack](../testdata/core/core.lua) exercises multiple classes and chapters.

See [gaps and priorities](engine-gaps.md) for reproduced issues, proposed additions and the work already planned. [Design](../DESIGN.md) records decisions. [Writing content](content.md) and the [Lua reference](core-reference.md) cover syntax.

## What the player can do

The [command registry](../engine/internal/run/command.go) has **26 actions** across [nine decision states](../engine/engine.go). The game, KDH and replay use the same rules.

| Decision | Actions | What they do |
|---|---|---|
| Table | `enter`, `pass`, `peek`, `swap` | Enter a room, discard a passable room, look below it or exchange the top two rooms. |
| Fight | `play`, `charge`, `ability`, `hold`, `release`, `borrow`, `redraw`, `end` | Play or partly pay for a card, change a roll, hold a die for the next turn or let it go, borrow a die, replace cards or end the turn. |
| Pick | `keep` | Finish a paid card by choosing one revealed card. |
| Reward | `claim` | Take guaranteed rewards and choose one offered card or skip the cards. |
| Visit | `buy`, `accept`, `combine`, `leave` | Buy from a shop, take a bargain, combine two items or leave a service available. |
| Carve | `carve`, `bind`, `decline` | Put a mark or an enchant on one face of an owned die, give one die a binding, or turn it down. |
| Camp | `rest`, `forget`, `leave` | Heal, remove a deck copy or return to the stacks. |
| Table, Reward, Visit, Carve and Camp | `upgrade`, `stow`, `unequip` | Spend an upgrade or rearrange equipment outside combat. |
| Victory and Defeat | None | Finish the run. The session handles progress and the next start. |

For a client, [`Run.Choices()`](../engine/internal/run/choices.go) supplies the legal moves except equipment placement and removal. Ask [`Run.Moves(itemID)`](../engine/internal/run/bag.go) for those. Each command names a decision number and exact copies, so identical cards, dice and rolls remain distinguishable.

## Exploration and progression

| Feature | Current behavior |
|---|---|
| [Classes and chapters](../content/ownership.go) | Chapters form one chain. Start fresh in any unlocked chapter with any class. A class defines health, deck, four owned dice, one ability and optional gear and containers. Class restrictions apply to starting cards, offers, reveals, abilities and upgrade branches. Neutral cards can be shared. |
| [Three stacks](../engine/internal/dungeon/table.go) | Only the chosen stack advances. Fights and exits cannot be passed. A portal deals the next phase immediately and preserves the build and threat. There is no win quota. Each phase starts with one hidden exit. The final phase opens with Camp available and has a boss instead of a portal. |
| [Deal generation](../engine/internal/dungeon/compare.go) | Shuffle a phase's room list, fill three required opening kinds, resolve mysteries and check opening limits. Compare complete deals by variety, spacing along sampled routes and opportunities after swaps. Keep the winning order. Route scoring assumes fights can be won. |
| [Exploration tools](../content/tool.go) | A shared belt holds up to six tool copies. Each has its own charges, renewed on a new deal. Peek remembers the underlying card and prevents paying to reveal it again. Swap leaves the former top known underneath. |
| [Threat](../engine/internal/run/danger.go) | A step can replace the opening move and give starting auras to several enemy types, including summons. Each step replaces the previous changes. First exposure locks a room's danger, even after covering it again. A peek shows current danger without locking it. Bargains always use the current price. |
| [Winning and losing](../engine/internal/run/start.go) | Ordinary fights lead to rewards. Boss victory can unlock the next chapter. Loss ends the build and preserves unlocked chapters. A fresh start has its own seed and inventory. |

The [ten room kinds](../content/room.go) are `fight`, `boss`, `chest`, `event`, `shop`, `bargain`, `smith`, `camp`, `mystery` and `portal`. A mystery becomes another room at deal time. It cannot become Camp, a portal or a boss.

### Rewards, services and equipment

- **[Rewards](../engine/internal/run/journey.go)** can grant coins, upgrade currency, a piece of equipment, up to three card options per class and one mark, enchant or binding for a die. That last part is a [choice of its own](../engine/internal/run/carve.go) after everything else has arrived, and the room stays until it’s made. Chests and events use the same claim rule. Skipping the cards keeps the guaranteed part.
- **[Shops and bargains](../engine/internal/run/service.go)** each sell one lot. A card sale is a single card for the class. Shops charge coins. Bargains add one threat step, or reduce maximum health at the cap and clamp current health. A purchase must leave positive maximum health. Full threat never forces an exit.
- **Camp** restores 40% of maximum health, rounded down with a minimum of one and capped at missing health, or removes one selected card while leaving at least one. Either use consumes Camp. Browsing and leaving preserves it.
- **Upgrades** cost one upgrade point per eligible owned copy. Choose one of two full replacement definitions once. Other copies keep their own branches. Coins are separate.
- **[Equipment](../engine/internal/run/bag.go)** supports typed slots, irregular grids, rotatable shapes, automatic placement, manual movement, displacement of one item and unequipping. Unplaced gear stays inactive in an unlimited backpack. With no containers, all gear works. Rewards and recipe results can warn about fit in advance.
- **[Active gear](../engine/internal/run/item.go)** can trigger effects and add neutral cards to each fight without changing the permanent deck. Duplicate items work independently. Each distinct edge-touching neighbor in the same grid can increase an effect's amount, optionally filtered by item kind.
- **Smithing** consumes two exact items for a recipe result, including matching copies if defined. Ingredient order is irrelevant. The result can feed another recipe. Combining is free and leaves the smith available.

## Combat

| Feature | Current behavior |
|---|---|
| [Hand and piles](../engine/internal/fight/combat.go) | Shuffle, draw, discard and reshuffle. Cards can start in hand, stay between turns or leave play for the fight. Draw effects respect hand capacity. A once-per-fight mulligan replaces any nonempty subset and uses other copies first. |
| [Reveals](../engine/internal/fight/continuation.go) | A paid card can generate offers from a list with replacement. Keep one, then optionally gain block. A full hand sends the kept copy to discard. Saving during the pick preserves the exact offers and payment. |
| [Dice and marks](../engine/internal/fight/state/state.go) | Each owned die has six physical faces, including repeated numbers. Each die owns the mark and the enchant on each face and one binding, copied from its kind when it’s made. An enchant works when the die pays with that face up. It can also let the player hold the die for the next turn and make its number grow. Past 6, the rest becomes a temporary die. A card can cover the mark until the die is spent or rolled again. Extra dice can last a few turns or the fight. Spending rolls leaves ownership intact. |
| [Payments](../content/cost.go) | Free, any, exact value, range, high, odd, even, marked, matching pairs or triples, and up to three combined sockets. Partial charges follow a card copy through redraw and discard for that fight. Cover a different unspent roll with a mark. [Automatic payment](../engine/payment.go) leaves held dice until last, then favors low totals, then fewer dice, fewer marks, fewer enchants and tray order. Manual selection is available. |
| [Luck management](../engine/internal/fight/dice.go) | One class ability flips or rotates an eligible die by physical face. Uses refresh per turn or fight. Borrow rolls one owned die again now. It sits out next turn and borrowing is unavailable during repayment. |
| [Attacks and defense](../engine/internal/fight/harm.go) | Single targets, sweeps, rank restrictions, separate rank and payment bonuses, and [up to ten hits per attack](../content/move.go). Fixed modifiers apply before percentages. Hits can be stopped. Damage meets the strongest relevant guard, then ordinary block, then lasting block. Direct health loss and drain bypass those defenses. Healing respects maximum health. |
| [Enemy turns](../engine/internal/fight/move.go) | Up to six ranks. Enemies act front to back and count down visible moves in a cycle. [Plans](content.md#plans) replace that cycle while a check on health, rank, auras or tags passes. Ordered move parts can attack, guard, summon or run effects such as healing. Summons fill the first vacancy or append if space remains. A summon during the enemy response waits until the next round. |
| [Moving enemies](../engine/internal/fight/line.go) | Push or pull one enemy step by step, or swap two at once. Everything about an enemy goes with it. A fixed enemy holds its place. Each change of places fires `crossed` for both. A card counts ranks as they were when it was played. Enemies act once each, in the order they stood in when they began. |
| [Enemy warnings](../engine/internal/fight/rehearse.go) | The engine simulates attacks due this turn, including changes from enemies that act earlier. Warnings show hit sizes before block. They also say if something will stop the move before it lands. Later attacks show their strength under current conditions. Unannounced moves stay hidden. |
| [Disruption](../engine/internal/fight/formation.go) | Accumulate damage toward a move's break threshold, interrupt a preventable move, delay a non-steady move or dispel a removable guard. Cancellation can release a guard and add recovery turns. Both kinds of stop fire `broken`. An enemy [chooses again](../engine/internal/fight/plan.go) once the whole action is over, so one card stops at most one move per enemy. |

### What Lua can express

The [loader](../content/read.go) accepts a standalone pack or a `core.lua` index with listed files. It checks definitions, references, ownership, costs, valid effect combinations, placements and chapter structure. [Global rules](content.md#numbers-for-the-whole-game) control draw size, hand capacity up to 8, combat pool capacity from 4 to 10 dice, 2–5 revealed cards, 1–100 deal candidates and 0–9 recovery turns.

Cards, dice, equipment, enemies and auras can reuse named effects. The [registry](../content/effects.go) defines **21 hooks and 22 operations**. Each holder has its own allowed subset. A move part can also invoke an effect directly.

| When an effect can run | Hook names |
|---|---|
| Hit calculation | `power`, `incoming` |
| Cards, hits, injury and death | `played`, `hit`, `struck`, `hurt`, `broken`, `fallen`, `died` |
| Rolls and turns | `rolled`, `held`, `turn`, `turn_end` |
| Changing places | `crossed` |
| Aura gain, removal and expiry | `gained`, `grown`, `ending`, `timeout`, `ended`, `cured`, `expire` |

| What it can change | Operation names |
|---|---|
| Hit size | `add`, `reduce`, `boost`, `weaken`, `stop` |
| Health and defenses | `damage`, `lose`, `drain`, `block`, `lasting`, `heal` |
| Conditions, resources and moves | `aura`, `cleanse`, `draw`, `roll`, `grow`, `delay`, `interrupt`, `dispel` |
| The enemy line | `push`, `pull`, `swap` |

- **[Conditions](../content/only.go)** can require a rank, mark, aura or tag, including absence and stack bounds. Effects can reach self, target, player, others, enemies, everyone, a rank or whoever was passed. Per-copy counters support every Nth occurrence and limits per card, turn or fight.
- **[Auras](content.md#auras)** can affect either side. They can be visible or hidden, harmful, removable or protected. Authors control stack caps, duration, reapplication, independent timers, fading and expiration after an attack, a hit or the giver's death. Auras end with the fight.
- **[Scripts](content.md#rules-for-scripts)** read a number and a [restricted snapshot](../content/sight.go) including hidden aura state, visible cards, dice, active items and combatants. They return one checked operation or nothing. Go owns mutation and randomness. [Reaction handling](../engine/internal/fight/hooks.go) bounds chains at 256 responses and can skip failing effects to keep forced play moving. It [reports each one](tech.md#effects-that-break) to tests and to whoever plays by text, and never to players.

## What clients and authors can rely on

| Area | Support |
|---|---|
| [Deterministic play](../engine/internal/run/run.go) | Separate random streams for layouts, draws, rolls and offers. Commands resolve on a copy. A stale command, refused play or failed recording callback leaves the live state and future luck unchanged. |
| [Player information](../engine/player/view.go) | Detached views omit the seed, draw order and undisclosed rooms. Ordered events include sources, targets, causes, numerical breakdowns and snapshots after each step. Shared descriptions cover cards, costs, intents, conditions and outcomes. |
| [Forecasts](../engine/internal/run/forecast.go) | Preview combat decisions and the following response on a copy with private inputs removed. Track each existing foe's immediate and later health changes, kills, breaks, interruptions, delays, released guards and rank, now and by the next turn. Enemies never choose a move in a forecast, so it can’t give one away. Report net player health loss, lethal outcomes and uncertainty. Buy, accept, rest, carve, bind and decline preview resulting coins, health, maximum health and threat. |
| [Saving and replay](../engine/internal/run/record.go) | Restore a checksummed snapshot without repeating hooks. Replay exact commands from a seed and compare state fingerprints. Both require the same engine format and pack revision. [Session storage](../session/slot.go) handles autosave, pending writes, recovery, stale writers, backups, the last completed recording and chapter unlocks across versioned folders. |
| [Game](tech.md#controls) | Mouse and keyboard interaction, manual dice placement, equipment rotation, enemy timelines, previews, tooltips, animation playback and skipping. Lua configures bindings, dialogue layouts and [visual presentation](../look/look.go). The client adds audio, layout preview, scripted runs and profiling. |
| [KDH](tech.md#play-by-text) | Headless JSON lines, exact legal choices, forecasts, isolated Lua scenes with temporary definitions, assertions, logs, replay and copies of saves. A log can drive the [game window](tech.md#watch-it-in-the-window), accept mouse input and capture settled screenshots. Window mode is supported on macOS, unverified on Linux and unavailable on Windows. |
| [Studio](content.md#studio) | Single-file Lua editing, forms for existing definitions, validation, conflict checks, rough card valuations, deal comparison and bounded encounter trials. The engine reads split packs. Studio cannot yet edit the split Core pack. |
| [Testing and builds](tech.md#check-a-change) | Go rule and journey tests, KDH scenarios, scripted graphical playthroughs, Studio browser tests, generated Lua reference checks, art and audio builds, performance reports and game packaging. See [project tasks](../mise.toml) for the separate commands. |

### How the rules are checked

The [journey tests](../engine/internal/run/journeys_test.go) sample eight seeds per class and chapter for up to 90 decisions each. They compare original and restored play, forecast effects and replay. [Randomized aura tests](../engine/internal/run/soak_test.go) check interactions and hidden information. [Session tests](../session/pick_test.go) cover saving during a paid choice. These checks sample behavior. A passing suite cannot establish that every valid Lua pack can finish every phase.
