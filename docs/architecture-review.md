# Architecture review: what to fix, and what to build differently

This is a proposal, and nothing here is [Decided]. It describes `main` at `14e2a53`, on 29 December 2026.

An [earlier proposal](engine-proposal.md) led to a round of engine work, and an [audit](engine-audit.md) lists what was done. This review covers what that work left open or didn’t look at.

## The short answer

**Don’t start over.** The core is right: commands go in, events come out, and the same seed always gives the same run. A rewrite would spend months getting back to that.

**Fix two things now.** A mistake in a rule can crash the game and leave a save that crashes it again. And any change to the Lua content makes every run in progress unusable.

**Then change one idea at the centre.** An action is a Go function that nothing else can read. So wording, symbols, prices, enemy plans and the card builder each need their own description of it. Making actions plain data would remove more code than any other change.

**Hold back on new engine features.** The engine already does far more than the game asks of it. The biggest unknown is whether a run is fun, and only playing can answer that.

| | Fix | Why | Size |
|---|---|---|---|
| 1 | [Catch rule errors during previews](#1-a-rule-error-in-a-preview-crashes-the-game) | A crash that repeats when you choose Continue | Small |
| 2 | [Let saves survive content changes](#2-any-content-change-strands-every-run) | Every balance patch ends players’ runs | Small, then medium |
| 3 | [Stop scenarios depending on shipped content](#3-many-scenarios-use-the-games-own-content) | Tuning breaks tests that aren’t about tuning | Medium |
| 4 | [List events with no playback](#4-some-events-have-no-playback-and-nothing-says-why) | Missing feedback looks the same as deliberate silence | Small |
| 5 | [Test that copies are complete](#5-copies-of-a-fight-are-written-by-hand) | A new field can leak a preview into the real fight | Small |
| 6 | [Move large art sources out of git](#6-the-repository-carries-its-art-sources) | Every clone downloads all of it | Medium |

## What to keep

These are good, and a new version should copy them.

- **One set of rules for playing and predicting.** The forecast runs the real move on a copy, so it can’t drift from the rules.
- **Hidden information stays hidden.** Previews sort the draw pile before using it, so they can’t give away its order.
- **The rules can’t reach the outside world.** Lint stops `sim` from importing files, clocks or the network.
- **Scenarios as tests.** 441 short files each say what a rule does. Most design questions can start there.
- **Helpful content errors.** A mistake in Lua names the file, the line and what to do.
- **Safe saving.** The game writes a new file and swaps it in. I measured about 0.2 ms for each save, so it doesn’t need a background thread.
- **Speed.** A full hand of previews takes about 1.1 ms on an M3. Speed isn’t a reason to restructure anything.

## Fix now

### 1. A rule error in a preview crashes the game

**The first step is done.** Previews now show an unknown result. The rest of this section describes how it was before.

**Confirmed with a test.** Rules report mistakes by panicking. That covers a Lua hook that returns the wrong thing, auras that trigger each other forever, and too many delayed effects.

[`Session.Do`](../session/session.go) catches those panics (line 229). But `Frame`, `View`, `Scout`, `Can` and `Resolve` run the same rules without catching anything. The game calls `Frame` straight after every move, at [app.go:202](../cmd/game/app.go), to predict each card in your hand.

I gave a test character an effect that only goes wrong once you have block:

1. You play a harmless block card. It works, and the game saves.
2. The game works out the next frame. The preview of an attack panics.
3. You restart and choose Continue. The save loads, and the first frame panics again.

I tested this through `session`. The game has no `recover` of its own, so the panic would close it. I don’t know of any shipped content that triggers this. New content could, because the error only appears in the right situation.

**Fix it in two steps.**

- **Now:** put one guard around every way into the rules from `session`. If a preview fails, show the card with an unknown result and log the error.
- **Later:** return errors from the rules and keep panics for bugs in Go. A broken effect could then do nothing for the rest of the fight, and the run would go on.

### 2. Any content change strands every run

**The first step is done.** Saves made between fights now survive content changes. The rest of this section describes how it was before.

**Confirmed with a test.** I saved a new run, added one unused line to a Lua file, and chose Continue. The game refused the save.

[`Save.bind`](../sim/save.go) (line 119) needs the exact content revision and the exact rules version. The game then renames the save and sends you back to the title.

The check makes sense during a fight. A fight is saved as its list of moves, and those moves could play out differently. Between fights there’s nothing to replay. The save already holds your cards, equipment and dungeon, and the lines after that check already make sure they still exist.

**Fix it in two steps.**

- **Now:** between fights, only check that everything in the save still exists.
- **Next:** if the content changed during a fight, restart that fight from its beginning. The save knows how you entered it. You lose a few turns and keep the run.

Recordings do need an exact match, because replaying is their whole purpose. Keep the strict check there.

### 3. Many scenarios use the game’s own content

[The project rule](../CLAUDE.md) says tests must never rely on shipped content. About 168 of the 441 scenarios name a shipped card, enemy, item or stop that the engine itself doesn’t need. This is a text search, so a few may be false matches.

It matters because balance is still changing. Each number you tune can break a test about something else.

**Fix:** add a check that fails when a scenario names shipped content. Start it with a list of today’s exceptions, and only let that list shrink. Keep whole-run recordings in a separate folder, because they do test the real game.

### 4. Some events have no playback, and nothing says why

The rules can report 95 kinds of event. [The playback table](../cmd/game/events.go) covers 65. The other 30 pass without a sound or a movement.

Some of those are right to be silent, such as the end of a round. Others look like missing feedback: a chain breaking, a placed card acting, an enemy that’s stuck, your deck reshuffling, or becoming exhausted.

**Fix:** list the silent ones by name, with a test that every event is in one list or the other. Then a new event can’t be forgotten.

### 5. Copies of a fight are written by hand

[`Fight.fork`](../sim/forecast.go) copies each list one line at a time. Forgetting a line would let a preview change the real fight.

I filled every field, made a copy and compared them. Two lists are still shared: `left` and `allEnemies`. Both are harmless today, because the rules replace them whole. Nothing would catch the next one if it weren’t.

**Fix:** keep that comparison as a permanent test, with those two as named exceptions.

### 6. The repository carries its art sources

`docs/look` holds 76 MB of mockups and source pictures. That’s more than all the art the game ships. The history is about 220 MB, nearly all of it pictures and sound.

**Fix:** move source art to Git LFS or a separate store before it grows. Rewriting the history is a separate choice, because it affects every existing clone.

There’s also a test setup called `most.jsonl` at the top of the repository. Nothing refers to it. It probably belongs in `scenarios` or can go.

## What I’d build differently

If I started again, I’d keep the shape and change these parts. You can also reach most of them step by step.

### 1. Actions as data

This is the change I’d make first.

**Done for fights.** A [`Deed`](../sim/deed.go) is now plain data. Running it, saying it, drawing its symbols and pricing it all read the same value, and a test saves and reloads every kind. [Actions on the board](../sim/content_delve_deeds.go) are still functions. The rest of this section describes how it was before.

`deed` is a Go function plus more than 20 hand-set facts about it: whether it’s a blow, guards, draws, sweeps, makes noise, and so on. Code can run a function, but it can’t ask what the function does. So other parts of the game find out indirectly:

- [Pricing](../budget/score.go) works out what a card does by reading the **symbols drawn on it**.
- `ActionName` turns a symbol back into the action that drew it.
- The card builder keeps its own forms, and a test checks that they cover the actions.

A display choice can therefore change a card’s price. That’s the wrong way round.

I’d make each action a small value:

```go
type Action struct {
    Op     Op       // damage, block, push, give…
    To     Target   // you, the target, everyone in reach…
    Amount Amount   // a number, or a formula such as "exertion you've spent"
    When   []Test   // what must be true
}
```

Then each job is one function over the same data: run it, describe it, draw its symbols, price it, or show it in the builder. Adding an action means adding one `Op`, and a missing case can fail a test.

It also makes actions easy to save, compare and check before a fight starts.

### 2. One way to write behaviour

Content can use a list of actions, a formula or a Lua function. Lua functions have their own smaller set of commands, in [scripts_game.go](../sim/scripts_game.go). So many things can be written two ways, and the tools only understand one of them.

I’d use action lists for everything and let them have conditions and formulas. Shipped content has 33 Lua functions, and only 12 of them run during a fight. Most of the 12 are a short condition or formula. They’re the list of what action lists still need. Once that list is empty, a fight would never need to run Lua. I’d keep it for reading content files, and for the dungeon’s prices and offers. That would also remove the largest source of errors in [fix 1](#1-a-rule-error-in-a-preview-crashes-the-game).

### 3. Several small packages in place of one large one

`sim` is one package with 18,600 lines and about 1,440 functions. Around 355 are methods on `Fight`. A fight contains its state, which contains the person, who contains the catalog. So any function can reach everything, and Go can’t enforce a boundary.

I’d split it so that each package can only see the ones above it:

| Package | What it knows |
|---|---|
| `content` | What exists. Loads and checks Lua. |
| `combat` | One fight. Knows nothing about the dungeon. |
| `climb` | The stair, threat, stops and rewards. Starts fights and reads their results. |
| `words` | Turns actions and events into text and symbols. |
| `run` | Ties a climb and a fight together, and saves them. |

Start with `words`, since no rule should depend on it. Today text is built in at least five files in `sim`, and more in `player`. Moving it would also make translation possible.

The lint limit on complexity adds to the problem. It keeps functions short, but 38% of those in `sim` are 3 lines or fewer, and about a third of the private ones are used once. Following one rule means jumping between many of them. I’d raise the limit a little and join helpers that only make sense together.

### 4. A type for each kind of thing

Three central types hold every possible field, and only some mean anything at a time.

- [`Event`](../sim/event.go) says “which fields are set depends on the kind”. `Amount` and `Text` mean something different for each one.
- [`moment`](../sim/moments.go) has 30 fields, for every kind of trigger.
- `Row` uses the same list for the slots you’re filling and for the route you’ve chosen. Loading a save needs many checks to tell which it is.

I’d give each its own type: a `Hit` event with damage and health, a `Drafting` stair and a `Walking` stair. The compiler would then catch the mistakes that tests look for today.

### 5. Context passed in, not set and restored

While a move resolves, the fight keeps temporary facts such as the source, the bonus and the current swing. Helpers such as `withBonus`, `as` and `imbuing` set them and put them back. The [audit](engine-audit.md) improved this by clearing them after each command. But a rule can still read a fact left by whatever called it.

I’d pass a small `Context` value to every action. A nested action gets a changed copy, so there’s nothing to restore.

### 6. A client that doesn’t repeat the rules

The game shows each step before the final result arrives. To do that, it changes its own copy of the view: it adds exertion, removes enemies and lowers health. There are about 15 of these edits, mostly in [presentation.go](../cmd/game/presentation.go). At the end it swaps in the true result, which hides any mistake as a small jump.

Health and block already arrive as totals in the event. I’d do that for exertion, threat and the hand as well, so the client only ever copies values.

I’d also split `cmd/game`. It’s 12,300 lines in one package, with drawing tools, screens and animation together. The drawing tools don’t need to know about cards or enemies, and could move out first. Screen positions are numbers in the code, so moving something means rebuilding. A few named layout areas would help more than a full layout system.

### 7. Unsure numbers in Lua

The hand size, exertion bar, locked exertion, starting health, full threat and exhaustion limit are constants in Go. These are the numbers most likely to change after a playtest. I’d put them in one Lua file with the dungeon settings.

## The game itself

These are my opinions. Playing should decide them.

**The engine is far ahead of the game.** Shipped content is about 1,600 lines of Lua, and `sim` is over 11 times that. Test content is almost as long as the real content.

| Part of the engine | Total | In shipped content | Only in test content | In no Lua at all |
|---|---:|---:|---:|---:|
| Actions | 53 | 36 | 11 | 6 |
| Fight triggers | 58 | 29 | 19 | 10 |
| Card keywords | 7 | 2 | 5 | 0 |

These counts come from a text search. Chains have a whole system and no cards. Some of this may be planned, and unused doesn’t mean wrong. But each part has to be kept working through every change. I’d ask of each: *is there a card I want to make with this soon?* If not, remove it. Git keeps it.

**Choices are thinner than systems.** A player meets exertion, ranks, enemy clocks, breaking moves, threat, a hand of monsters, fragments, stars, memories and equipment. Two of the four classes have no cards of their own yet. I’d add choices inside the systems you have before adding a system.

**The best idea deserves the most attention.** Holding back cards to recover, while enemy clocks count down, makes each turn a question about time. Building your own fights from a hand of trouble asks the same question across the whole climb. Those two belong to this game. I’d judge everything else by whether it makes one of them more interesting.

**Three things share one name.** Memories, memory fragments and unknown memories are different. [The note on fragments](talent-redesign.md) already asks about this. It’s cheap to fix now, and harder once players learn the words.

**Much of the work goes into tools.** The card builder and the picture composer come to about 7,800 lines of Go, against 38 cards. The builder will pay off if you’re about to make many cards. If not, let it rest.

**Finished plans sit beside live rules.** The docs hold about 33,000 words. Plans, proposals and audits look the same as current rules. I’d move finished ones to `docs/history`, including this review once you’ve acted on it.

## The order I’d do it in

1. **Make it safe to play.** Fixes 1 and 2, then the small tests in 4 and 5.
2. **Play it.** Time full runs and try two mixes of classes, as [the plan](plan.md) says. Write down which choices were interesting.
3. **Cut.** Remove whatever the playtests and your next cards don’t need. Every later step gets smaller.
4. **Turn actions into data.** Done for fights, before step 3.
5. **Split `sim`,** starting with the words.

Do step 3 before step 4. Otherwise you’d convert actions that you’re about to remove.

**When would a rewrite make sense?** Only if playtests change the core turn: how exertion, clocks or ranks work. Even then, I’d keep `session`, the scenario format and the content loader.

## What I checked

- I read most of `sim`, all of `session`, and the main parts of `player`, `cmd/game`, `budget` and `trial`. I only skimmed the card builder, the terminal client and the picture composer.
- I ran temporary tests for the preview crash, the refused save, the shared lists and the cost of saving. None are in the repository.
- The full Go test suite passed on this commit.
- I didn’t play the game for this review, test on a slow computer, or measure how players respond.
