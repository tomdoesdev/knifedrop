# Rebuild the engine: merged plan [Idea]

This is the original implementation plan. The “what we have” sections describe the starting point. See the [playable rebuild](rebuild-progress.md) and [verification record](rebuild-checks.md) for the current branch. Switching the default is still a separate release decision.

[DESIGN.md](../DESIGN.md) is the source of design intent. The [decision table](#decisions-for-you) separates settled choices from proposals for the engine and migration. This roadmap proposes how to build and verify those choices.

- [In short](#in-short)
- [What the design requires](#what-the-design-requires)
- [What’s tangled, and how we know](#whats-tangled-and-how-we-know)
- [Six rules for the new engine](#six-rules-for-the-new-engine)
- [What we have, and how I’d do it](#what-we-have-and-how-id-do-it)
- [What to keep](#what-to-keep)
- [Decisions for you](#decisions-for-you)
- [What could go wrong](#what-could-go-wrong)
- [Roadmap](#roadmap)
- [What came from the second report](#what-came-from-the-second-report)

## In short

**The problem.** The rules work, but everything in a fight can read and change everything else. One type, `Fight`, has 451 methods. Effects depend on hidden notes about what’s happening right now, and the screen has to guess what the rules did.

**The idea.** Keep one plain record of what’s true. Allow only one way to change it. Write down every change as a fact. The screen, the log, forecasts, card text and Studio then all read the same facts.

**Keep the tactical choices.** Combat can change. Which card do you play first? Do you spend a die with a useful carving, change a roll with your class ability or borrow against next turn? Can you break a move in time, or is it better to get past a guard first? The player needs enough information to make a plan and a reason to reconsider it when the hand or the timing changes.

**Test each rule on its own terms.** In fights and on the journey, compare deliberately retained rules precisely with the old engine. Give changed rules a reason and their own scenarios. Retired rules carry no obligation to match.

**The way to do it.** Build the new engine beside the old one, in this repository. Keep the current game playable while we test the replacement.

**My recommendation.** Start with the [committed design](#what-the-design-requires), then try stages 1 and 2 of the [roadmap](#roadmap) and stop to look. Play a small fight. Can you see the stakes and explain why you chose one sequence over another?

## What the design requires

The design guides landed on `main` in `4b93db8`. Use their decisions to set expectations for new scenarios. The current build gives us examples to compare where the rules still agree. Directions guide design, and ideas remain optional.

| Design | Current build | What the engine needs |
|---|---|---|
| A **chapter** has a flexible number of phases. Uncover a portal, or the boss card in the final phase | 2 levels, and Camp after 6 wins | Separate revealing a card from choosing it. A portal continues the run on a fresh deal |
| Start fresh in any unlocked chapter from the title screen | You choose a dungeon and its Keeper | Keep chapter access apart from run state. Announce each new unlock |
| **The game determines the boss.** Its identity may be a surprise | The Keeper is named on the door | Keep the location of the boss card separate from which boss it represents and what the player knows |
| **Threat is a visible bargain.** At maximum you can keep exploring | Full threat brings the Keeper | Preview changes to future encounters and show the alternative price that applies at maximum |
| **Threat leaves every former top card as shown** | Revealing a team fixes it | Preserve the encounter and the terms of a held offer through swaps and saves |
| **All three stacks are dealt together,** and the best of several deals is used | Each stack is dealt by itself | [A dealer](#11-the-dungeon) that can compare whole tables |
| You can always reach a normal Camp before committing to the boss | Full threat can skip it | Check the opportunity across phases, including early exits and swaps |
| **Nearly every class card has one upgrade per copy.** Fights and events can award the currency | Up to 3 stars, and fragments from elites | Outside combat, save the unit or spend it immediately on one of that card’s two branches. Record the choice on that copy |
| **Equipment works as soon as you find it** and stays outside the deck | Pieces are cards, with slots, spares and stars | Support ongoing and triggered benefits. Replace two owned pieces with one stronger piece at a blacksmith |
| **Your starting class sets your class-card pool and abilities** | Fragments add other classes to shops | Enforce class boundaries for offers, grants and scripted effects. Keep neutral content available |
| **Preventing a move and ending its active effect are independent** | Depends on the move | Let authors [specify both](#10-enemies) and show the consequences |

### What that means for the old engine

I searched the scenarios for references to mechanics such as stars, fragments, slots, spares, item charges and the old threat meter. These estimates help locate examples to review. They set no pass target.

| Scenarios | How many | Likely mention a retired rule | No obvious match in that search |
|---|---:|---:|---:|
| A single fight | 445 | About 35 | About 410 |
| A run | 83 | About 58 | About 25 |

A fight can mix a useful guard test with an obsolete way to equip an item. Keep the guard example where the rule still applies. Write a fresh scenario for the effect of finding the piece. Four files, about 740 lines in all, mostly concern the old [stars](../sim/card_growth.go), [fragments](../sim/card_fragments.go), [slots](../sim/card_loadout.go) and [spares](../sim/dungeon_copies.go).

**Judge a rule by the choice it creates.** Keep the reason to weigh a die’s value against its other uses, for example. Individual card costs, class details and balance can wait.

## What’s tangled, and how we know

I measured the code at commit `8b6142d`, in a throwaway copy, across all 528 scenarios.

| What I looked at | Result | What it means |
|---|---|---|
| Methods on [`Fight`](../sim/fight.go) | 451 | Cards, dice, auras, enemies and text all live on one object |
| Names that other packages use from `sim` | 332 | There’s no small way in, so any change to the rules can reach everywhere |
| Files changed to remove exertion | 358, and 164 were scenarios | One mechanic was spread across rules, text, both clients, Studio and tests |
| Files changed to remove the staircase | 283, and 128 were scenarios | The same |
| Commands that put cards in your hand without an event saying which | 468 of 497 | Drawing a card is silent |
| Commands that change an enemy’s plan or countdown without any event about that enemy | 138 of 667 | The screen can’t show these changes as they happen |
| Commands that change an aura without an event about it | 149 of 545 | The same |
| Shipped effects that Studio can’t edit | 20 of 59 | For 19 of them, it’s because their behaviour is written as code |

Most of the bugs we’ve fixed lately came from the same few causes. The second report lists eight, and seven of them are already fixed.

| Bug | Cause | What would prevent it |
|---|---|---|
| Recordings named the wrong die | Live dice, events and forecasts shared the same data | [Plain values](#1-the-state-of-a-fight) |
| Enemies killed as a fight opened were missing on screen, and numbers started wrong | The client works out the past from the final state | [Steps](#16-the-graphics-client) |
| The turn preview ignored your next roll | Rules check “is this a forecast?” flags in several files | [Unknown luck, in one place](#8-luck-hidden-information-and-forecasts) |
| Threat passed 100, and its effects came late | Something has to remember to check afterwards | [One way to change things](#2-changing-the-state) |
| A merchant showed +0 and charged +3 | The words and the rule worked it out separately | [One sum](#7-numbers-and-costs) |
| Discounts from drawing did nothing for dice costs | There were two cost systems | [One sum](#7-numbers-and-costs) |
| Lua settings were dropped without an error | Each kind of content has its own reader | [One reader](#14-content-and-lua) |

The initial review reproduced two problems in a throwaway copy. Both now have [fixes and regression tests](rebuild-checks.md#safety) in the original game on this branch.

| Original fault | What happened |
|---|---|
| **A good save can be set aside by mistake** | One window can’t load a save. Before it tidies up, a second window starts a new run. The first window then sets aside the new run. A copy is kept, but Continue disappears and the second window can’t save. See [recovery](#13-recording-saving-and-recovery) |
| **Studio can undo someone else’s edit** | If saving several files fails partway, [undoing it](../cmd/studio/transaction.go) restores the old text without checking whether another editor has changed the file since |

### Two ideas I tested and dropped

**A queue of effects.** I expected to recommend replacing nested calls with a queue. But in all our scenarios, effects never set each other off more than 3 deep. A queue would make every effect harder to read, to solve a problem we don’t have.

**Doing it for speed.** A simple forecast takes about 0.013 milliseconds, and a full frame of the player’s view about 0.3. The rules are already fast enough.

### One idea I tested and kept

I wrote a small prototype of the first five [rules](#six-rules-for-the-new-engine) and played 240,000 random cards through it. Every time, the facts alone rebuilt the exact state, and the forecast matched what then happened. I also tried a killing blow that sets off three reactions, and they came out in the same order as in the real engine.

The prototype is about 220 lines and has no cards, dice or Lua. It shows that the idea holds together. It doesn’t show that all our rules fit.

## Six rules for the new engine

1. **Keep state as plain values.** Store IDs, decisions and random state. Keep code, interpreters and live random generators outside the snapshot. [Isolate every working copy](#1-the-state-of-a-fight).
2. **There’s one way to change it.** Every change goes through one function, which also records it as a fact.
3. **Say why, out loud.** Whatever causes something is passed along as an argument. Nothing looks it up in a shared place.
4. **Define a thing once.** One row says what an action does, how to say it, how to draw it and how Studio labels it. It can also identify a scoring rule for the balance tools.
5. **Each part has its own package.** The compiler then stops one part from reaching into another.
6. **Wait for one numbered decision at a time.** Resolve the answer until the next choice or the end. [A pick during a card play](#12-the-run-and-its-decisions) is a proposed way to exercise that boundary.

### How a move works

This order holds for every move, in every client.

1. **Check it** against the decision the game is waiting for. A refused move changes nothing and uses no luck.
2. **Work it out on a copy.** Stop at the next decision or the end. If a rule breaks, discard the copy and keep the prior decision intact.
3. **Record the exact answer and its decision number.** If that fails, stop here.
4. **Swap the copy in, and show what happened.**
5. **Save.** If that fails, say so, and try the save again without playing the move again.

A forecast is steps 1 and 2, on a copy that [only knows what the player knows](#8-luck-hidden-information-and-forecasts).

### The layers

Each one can only use the ones below it.

```text
cmd/game   cmd/play   cmd/studio   tools       programs
        session        headless                recording, saving, scenarios
                 engine                        the only way in: start, look, forecast, play, save
     player      words      run                what you may know │ how to say it │ what’s next
              fight    dungeon                 one fight │ one chapter. Neither knows the other
                 content                       what the game is made of. Only data
```

## What we have, and how I’d do it

The code below is a sketch. Names and lists are all [Example].

### 1. The state of a fight

**What we have.** [`fightState`](../sim/fight.go) has about 35 fields. It includes a pointer to your `Person`, which the run uses at the same time, and two live random generators. Things that only last a turn, such as `wasHurt`, `once` and `UsedItem`, sit beside things that last the whole fight. `startTurn` resets them by hand, so a new one is easy to forget. To copy a fight, `fork` has to name every list.

**How I’d do it.** Keep a plain record in its own package, with private fields. Other packages can read it, and only [changes](#2-changing-the-state) can write to it.

```go
package state

type Fight struct {
    round   int
    turn    Turn     // everything that starts again each turn, so resetting it is one line
    bodies  []Body   // you, then the enemies. The same type for both
    cards   []Card   // every card once, with the pile it’s in
    dice    []Die
    auras   []Aura   // who has it, what gave it, how many, and how long for
    line    []Placed
    luck    Luck     // the random state, stored as numbers
    outcome Outcome
}
```

**Isolate every working copy.** In Go, copying this struct still shares the slices’ backing arrays. Give each working copy independent writable storage, including nested lists and maps. Share only immutable data. A forecast, a rejected move or a failed reaction must leave the original state, prior facts and next random draw untouched.

- **You and enemies share a body type.** Health, damage and protection can follow the same rules whichever side takes the hit.
- **Each card is in exactly one pile,** because the pile is a fact about the card. Today a card moves by being cut from one list and added to another.
- **You have one owner at a time.** The run hands the adventurer to the fight and gets them back at the end. Check that ownership and lasting changes transfer exactly once. Keep the run’s dice pool separate from combat-only dice and this turn’s spendable rolls. Remove every die introduced in combat when that fight ends.

**Give everything its own number, and never reuse one.** Three things are easy to mix up:

| | A card | A die | Equipment |
|---|---|---|---|
| **What it is,** in Lua | An attack | A spirit die | A piece of gear |
| **The one you own** | Your second copy | Your third die | The piece you found first |
| **What’s in front of you now** | Its current pile | This roll | Its active benefit |

At turn start draw a hand and reroll the available dice in your combat dice pool. Spending a result leaves the die, its carvings and lasting enchantments intact. Two dice can show the same value while only one earns a bonus. Give the die and its roll separate numbers. A name, position or resemblance cannot identify a copy.

I checked that Go’s random generator can be stored as a value without changing the sequence. The same setup, rules, seed and exact choices must reproduce a fight. A redesigned rule may legitimately change which draws it needs.

### 2. Changing the state

**What we have.** Any method can write to any field. Nine files change someone’s health, for example. Some changes also send an event, and some don’t. Winning or losing is checked by calling `settle()` by hand in 19 places. A new effect that forgets one of these still compiles and mostly works.

**How I’d do it.** Make a short, closed list of changes. Each knows what was true before and after.

```go
type HealthChanged struct { Who ID; From, To int; Type DamageType }
type CardMoved     struct { Card ID; From, To Pile }
type AuraChanged   struct { Who ID; Aura AuraID; From, To int }
type PlanChanged   struct { Who ID; From, To Plan }

// Do is the only way to change a fight.
func (g *Game) Do(why Cause, c Change) {
    c.Apply(&g.state)
    g.facts = append(g.facts, Fact{c, why})
}
```

Facts are private. They can say which card you’ll draw next, so [the player’s view](#15-what-the-player-knows) removes anything hidden before a client sees them.

I’d expect about 20 kinds of change. A few facts change nothing but are worth showing, such as a miss.

**A test keeps it honest.** After each command in the new engine, apply its facts to the state just before the command. The result must equal the state just after it, including any pending decision. If anyone changes something quietly, the test fails and names the command.

### 3. Why something is happening

**What we have.** `Fight` has a second set of 28 fields, called `resolver`. It holds temporary notes, such as which card you’re using, what bonus applies, who’s reacting, and whether this is a direct hit. Helpers such as `as`, `enter`, `enterReaction` and `withBonus` swap those notes in and put them back afterwards. To understand one effect, you have to know what every caller left there.

**How I’d do it.** Pass one small value along.

```go
type Cause struct {
    Source Source // the card, item, aura, enemy or rule
    Effect string
    Holder ID
    Target ID
    Amount int
    Direct bool   // one of your own hits
    From   int    // which fact set this off
}

func (g *Game) hit(why Cause, target ID, n int)
```

Each reaction gets its own copy, so nothing needs putting back. The combat log, Studio’s trace and the hit animations all read the same `Cause`, instead of three separate records.

### 4. Hooks: when things can react

**What we have.** There are about 70 hooks. To add one, you have to fit it into several lists that must agree: `moments`, `dieMoments`, `asked`, `stoppable` and `usable`, across [three](../sim/aura_moments.go) [Go](../sim/aura_stopping.go) [files](../sim/card_growth.go), and more lists of names and labels in [Studio’s pages](../cmd/studio/web/rule-text.js). Every hook receives the same `moment`, which has about 30 fields. Most are empty for any one hook, and comments say which ones count.

What reacts also depends on what it is. Auras, dice, held cards, played cards, enemies and enemy moves each have their own path to a reaction.

**How I’d do it.** One row for each hook, and one path for everything that can listen.

```go
var HitLanded = Hook{
    Name:   "on_hit",
    Kind:   After,                     // or Changes a number, or Can stop it
    About:  AnEnemy,
    Values: []Value{{"size", "how hard you hit"}},
    Label:  "Any hit",                 // in Studio
    Says:   "When you hit an enemy",   // in generated text
}

// Auras, owned equipment, dice, cards and enemies all become listeners.
type Listener struct { Holder ID; Source Source; Count int; Effect *content.Effect }
func (g *Game) listening(at Hook, about Cause) []Listener
```

The order they react in would be written in one function, with a scenario for each part of it:

- **Who hears it is fixed when it starts.** Something that appears halfway waits for the next one. Something that has gone is skipped.
- **Finish one reaction before starting the next.** If a choice intervenes, keep the [remaining work](#12-the-run-and-its-decisions) in order until the answer arrives.
- **When an aura ends,** it reacts before it goes, then as its time runs out, then once it’s gone, then to why it went.
- **Test renewal separately from removal.** In [today’s code](../sim/aura_grants.go) a cure can also take a grant made during removal. If the intended result is unclear, isolate that interaction for [decision 7](#decisions-for-you) before treating it as a rule.

An owned piece can modify a rule continuously or react to a [hook](../DESIGN.md#equipment-decided). Identify each contribution by the piece that supplies it. Restoring a save applies each benefit once. A blacksmith combination removes both inputs’ contributions and makes the result ready in the same transition. Keep ownership independent of any [optional use of spare dice](items.md#spending-a-spare-die).

Keep the limit that stops effects setting each other off forever, and keep its message, which names the whole chain.

### 5. Actions: what effects can do

**What we have.** This is the best part of the current design. [`deed_kinds.go`](../sim/deed_kinds.go) has one table of 57 actions, such as `damage` and `block`. Each row says what the action does, how to say it and which signs to show. Three things weaken it:

- The board has [a second table](../sim/dungeon_deeds.go), where some of the same names are written again.
- Lua scripts have [a third](../sim/lua_scripts_fight.go), with their own way of reading each value.
- Studio’s labels and the balance prices are elsewhere, so a new action can be left out of them.

**How I’d do it.** Keep the table and finish the job. One row has everything, and a script calls the same row.

```go
var Block = Action{
    Name:  "block",
    Takes: []Arg{Number("block").Scales()},
    Do:    func(g *Game, why Cause, use Use) { g.gainBlock(why, use.N) },
    Says:  "{n} block",
    Signs: Amount(sign.Block),
    Label: "Gain block",   // in Studio
    Price: "block",        // the line in the price file
}
```

Check that each action has words, signs and a Studio label where applicable. The action table can link to a price rule without requiring a tuned score to try a mechanic.

**Proposed extension.** An action could reveal options and ask the player to keep one. It would return a [pending decision](#12-the-run-and-its-decisions) to Go. The answer would start a new move that continues the effect.

### 6. Turn order

**What we have.** The order of a turn is spread across `resolve`, `playCommand`, `enemiesAct`, `resolveEnemyMoves`, `startTurn`, `rollAndDraw` and `advanceAurasAndCards`. Each one has to stop early if the fight has ended.

**How I’d do it.** Write the order as a list, and run it in one place.

For example, handle end-of-turn effects, unused dice and the hand. Then resolve enemy moves and begin the next turn. Stop at a win, loss or pending choice. On an answer, resume at the recorded step before advancing the turn. Test the order with a case where a reaction could end the fight before the next enemy acts.

### 7. Numbers and costs

**What we have.** Damage is a `Sum`, which keeps each part and its name, such as “3, plus 2 from Strength”. That’s why the log can explain a hit. Other numbers don’t all work this way, so what’s shown and what’s used can differ.

**How I’d do it.** Use a `Sum` for numeric amounts such as damage, block, healing, prices and draws. The card, log and rule read the same calculation.

**Validate the [actual payment](dice.md#what-a-card-can-ask-for).** Today [the client](../cmd/game/dice.go) repeats part of the check while you drag. Let suggestions, validation, forecasts and play share one rule. A card can be free, take any one die or ask for distinct dice that meet value, range, parity or enchantment requirements. Match rolls to sockets in any order and explain what’s missing. A charge instead accumulates payments on that copy across turns. Keep the contributions that matter to its effects.

**Check [bonuses](combat.md#conditional-bonuses) separately.** A rank can be legal without earning a bonus. Two dice showing the same number can both pay while only one earns a spirit bonus. Use the dice actually committed and update the forecast when the player changes payment or target. [Matching arbitrary doubles](dice.md#a-matching-pair-idea) remains an idea.

### 8. Luck, hidden information and forecasts

**What we have.** The right idea: a forecast plays the real command on a copy. But the copy has `forecasting` and `uncertain` flags, and rules in three files check them. The draw pile’s order is hidden in separate steps, which depend on the kind of forecast.

**How I’d do it.** Keep the idea. Before a forecast, make a copy of what the player knows, where luck and the draw order are marked as unknown. Then run the ordinary rules.

```go
known := fight.AsYouSeeIt()   // no draw order, and no future rolls
after := known.Play(command)
```

**[Show the stakes](../DESIGN.md#combat-forecasts-decided).** If I end the turn now, how much damage will I take and will I survive? If I play this card first, will it kill the target? Recalculate incoming damage and survival after that play, including any changes to guards, delays or breaks.

When a hidden draw, roll or offer could change an answer, mark just that answer uncertain. A known lethal hit can coexist with an uncertain outcome for the player. Keep hidden draws behind one interface so rules don’t need to ask whether they’re forecasting.

**If we try [mid-play choices](#12-the-run-and-its-decisions), stop at the choice.** Before a reveal, show the known cost, effects and upcoming pick. Keep hidden options private and leave consequences that depend on the answer open. After the reveal, preview each proposed pick from the pending state. Never choose for the player or advance live luck.

Check that each definite answer matches play. Vary only the secrets and compare the public view and forecasts **before disclosure**. A legitimate reveal can of course change what the player sees.

Keep a private trace of each random draw, its purpose, bounds and result. Use it to check replay and compare shared rules.

### 9. Words and signs

**What we have.** Text and signs are inside `sim`, in about 1,500 lines. A good part is that both come from the same Lua. The hard part is live numbers on cards. A [probe](../sim/text_caption_values.go) sits inside the rules during a forecast, watching for the hook that has the number it wants.

**How I’d do it.** Move it to a `words` package that reads content and facts, and never the rules. For live numbers, make the forecast first, then read the number from its facts. The rules no longer know that text exists.

### 10. Enemies

**What we have.** `Enemy` mixes what it is, where it is in its plan, a countdown and six flags, such as `swapped`, `idle` and `unsure`. About 1 in 5 of the commands that change a plan send no event about that enemy.

**How I’d do it.** An enemy is a `Body`, like you, with a `Plan` value.

```go
type Plan struct {
    Move   MoveID
    Lands  int  // turns from now
    Taken  int  // damage that counts towards breaking it
    Delays int
    State  PlanState // preparing, reeling or choosing
}
```

**Let the author decide what can be broken.** Breaking a prepared attack or ability cancels that cast. Delaying it changes when it lands. A targeted interrupt can have its own effect independently of a damage break.

For a taunt, ask two questions. Can you prevent the guard by stopping the taunt? Once the guard is active, can you end it? Allow either, both or neither. Breaking a later swing only ends protection if that consequence is authored. Show which links would remain.

Record plan changes as facts so the screen moves the countdown at the right time. Flags that only last a turn go in `Turn`.

### 11. The dungeon

**What we have.** This is in better shape. [`delver`](../sim/dungeon_delver.go) never sees a fight, `Delve` is plain data, and random rolls can already be saved. A card you’ve seen keeps its team. There are three weak points:

- It shares your `Person` with the fight.
- A [saved level](../sim/dungeon_stacks_save.go) needs about 300 lines of checks. Many are there because the same thing is stored twice, such as a shop’s stock.
- [Each stack is dealt by itself](../sim/dungeon_stacks_deal.go), so nothing looks at the whole table. An event can turn out to be a shop. In 5 of the 300 starts I tried, two of the three cards you first see are shops.

**How I’d do it.** Keep the dungeon in its own package. Give it the same plain state, controlled changes and facts as a fight.

**[Play Three Stacks](board.md#finding-the-way-forward).** Each pile advances independently. You can leave a shop open or pass it. Browsing leaves stock intact. A fight can wait, but you can’t pass it. Keep scouting, swapping and using a card distinct. An independent chest stays the same prize even if a swap brings it ahead of an elite.

**Separate discovery from commitment.** A chapter can have any number of phases. In each nonfinal phase, hide a portal in a pile. Choosing the exposed portal carries the same build into a fresh deal with a different mix. In the final phase, uncover a boss card instead. Finding it leaves time to prepare.

**[Compare complete deals](content.md#checking-a-whole-level) for each phase.** Lua specifies the mix, requirements and preferences across the three piles. Go generates several candidates, checks them and selects the best valid deal before showing the table.

1. **Generate candidates.** Use repeatable draws from the seed, separate from live play. Count what each mystery will actually offer, including an event that becomes a shop. Keep the results private. Placing the boss card needn’t settle [who the boss is](dungeon.md#who-did-you-wake).
2. **Check every requirement.** Every legal sequence in an ongoing phase must leave a way to reach the portal or boss. Check across phases that every approach offers a normal Camp before the player commits to the boss. A player can decline. A Camp buried in an untouched pile can’t fulfil the promise.
3. **Sample for preferences.** Simulate choices such as holding a shop, passing a service or swapping a card. For this comparison, assume the player wins fights. Designers could favour a familiar encounter after a gap so the player gets to try a different answer. Keep the scoring adjustable.
4. **Keep the chosen order.** Player actions can move cards. The dealer never rerolls a table in response to a choice. Bound the search. Tell authors which checks failed and distinguish conflicting rules from running out of attempts.

**Check what the player can still do.** Identical pile positions can hide different orders after swaps, spent tools, depleted stock, revealed events or a prior chance to use Camp. Include the history that affects future choices, including relevant inventory, threat and progress. A guarantee needs a construction that preserves it or a check covering every relevant reachable state. Sampled paths alone can miss a lost exit.

**Keep promises on each copy.** Apply threat to newly revealed encounters. Once a card has been on top, preserve its moves, stats, team, rewards and offer terms through threat changes, covering and reloading. Purchases still deplete stock. [A peek below the top](../DESIGN.md#open-questions-for-the-owner) is a separate open question.

**[Show the bargain](threat.md#the-sword-in-the-stone) before accepting it.** Let Lua describe how a whole step of threat changes future monsters, including new abilities. Show the reward, the actual consequence and both price conditions from first sight. When the player returns, show which price applies now. At maximum they can pay the alternative or decline. Paying leaves threat at maximum. Filling the meter never closes the stacks or triggers the boss, even after rewards.

### 12. The run and its decisions

**What we have.** Commands are strong. One [registry](../sim/run_command.go) checks and does each one, for live play, forecasts and replays. Three things are awkward:

- **You have to work out what the game is waiting for.** It depends on the fight’s outcome, the dungeon’s phase and a place to return to. Before the first fight, [`Run`](../sim/run.go) holds a stand-in fight that counts as won.
- **`Command` is a bag of 16 optional fields,** with code to reject the ones that don’t belong.
- **Only some moves can tell they’re late.** A move on a stack names the card it expects. Others don’t.

**How I’d do it.** Store the one decision the game is waiting for, and number it.

```go
type Decision struct {
    Number int  // goes up by 1 with each move
    Kind   Kind // for example, a fight, a pending pick or a reward
}

type PlayCard struct { Card ID; Target ID; Dice []ID; Choice Choice }
type EndTurn  struct{}
```

A command names its decision and the exact things the player chose. The choice on `PlayCard` covers what’s known up front. A later pick has its own command. Validate the number, command kind and IDs before changing anything. A double click or a click on an old screen is refused. Keep the registry, with a type for each command. An opening that wins a fight and reaches a reward without needing input is still one move.

**Proposed test of a choice during play.** [Decision 4](#decisions-for-you) suggests trying this in the first small fight. Here’s how it could work.

1. **Play.** Check the card, payment and target. Pay once, apply the effects up to the choice and reveal three options once. Publish a new numbered decision. Hold the remaining effect until a valid pick arrives.
2. **Wait.** Store the ordered offers with distinct IDs and exact copy references. Keep the source, targets, next effect step and any remaining reactions in order. Bound the number of offers and steps and reject unsupported continuations. Go owns these values. No suspended Lua function, interpreter or live call stack belongs in a save.
3. **Pick.** Check the decision number and offer ID against the stored list. Apply that option, consume the decision and resume the remaining work once. Never replay the payment, reveal or earlier reactions. A stale or invalid pick changes nothing. If resolution fails, the same paid choice is still pending.

The run keeps its chapter and current decision during a fight. Only the fight owns the adventurer until settlement. Each client reads the same decision and offers.

### 13. Recording, saving and recovery

**What we have.** Most of this is careful work. A move is [recorded before it happens](../session/session.go), a failed save is reported and can be tried again, and [two windows can’t overwrite each other](../internal/checkpoint/checkpoint.go).

A save made during a fight can’t store the fight. It stores how things stood before it, plus every move since, and plays them again. So if any rule in the Lua changes, you can’t resume that fight. There’s also [the mistake described above](#whats-tangled-and-how-we-know), where a good save is set aside.

**How I’d do it.** Save plain values at each decision. Validate the rules and content revisions, identities, ownership and legal next action before resuming. Preserve the chosen deal, revealed facts, service state and whether Camp has been offered. Resume without dealing again.

**If we try [mid-play choices](#12-the-run-and-its-decisions),** save the ordered offers, remaining steps and random state. Check that the steps belong to the effect and are within bounds. Restore the prompt directly. Record play and pick separately. Exact replay must reproduce the offers in order and choose the same ID, even when two look alike.

Support for older versions is a [separate decision](#decisions-for-you).

| If this fails | Do this |
|---|---|
| Recording a move | The move doesn’t happen. Nothing is shown |
| Saving after a move | The move stands. Say it isn’t saved, and try the save again |
| Loading a save | Remember exactly what we failed to read. Only set that aside, and only if it’s still there |
| Reading the disk for a moment | Leave the save alone |
| A rule, during a move | Go back to before the move. Keep a note of what broke |
| A rule, during a forecast | Show that one answer as unknown |

**Keep unlocked chapters apart from the run.** An old save can’t take one away. A win and its unlock finish together, and only once, even if the game closes halfway. Replays, trials and forecasts never unlock anything.

**While we have two engines, give each its own folder** for saves and recordings. Neither can then damage the other’s.

### 14. Content and Lua

**What we have.** Most content is already data. The shipped files have about 50 functions written in Lua, and everything else is lists of actions. The loader is strict and gives good errors, but each kind of content has its own reader, so strictness depends on each one. Studio has to understand Lua source text to edit it, which is why it can’t edit an effect with a function in it.

**[Agreed boundary](../DESIGN.md#go-and-lua-decided).** Go owns state, resolves each move deterministically, validates inputs and enforces the Lua sandbox. It supplies randomness, operations and hooks. Authors define chapters, phase and deal rules, classes, cards, equipment, events, encounters, enemies, bosses and effects in Lua. Use data where sufficient and restricted hooks for behaviour. A new primitive requires an explicit Go capability.

**Proposed authoring format.** [Decision 5](#decisions-for-you) suggests keeping functions separate and referring to each by name.

```lua
effect {
  id = "bear_returns", name = "Bear returns",
  text = "{n} block when the Bear comes home",
  on_turn = script "bear_returns",
}
```

- **One description of each kind of content** lists its fields, what each can be and what it’s called. The loader, Studio’s forms and the [Lua reference](../assets/content/README.md) all use it.
- **One reader** turns Lua into Go data, and refuses anything it doesn’t know. It also stops a file that never ends. The [reader for prices and movement](../internal/luafile/luafile.go) doesn’t do that today.
- **Scripts request the same operations as actions.** Go controls what a hook can read, validates each request and records the result. Limit work during loading and execution. A query can’t change state or consume live randomness. If mid-play choices are supported, Go stores the remaining steps when a script returns a pick.

**Core is always enabled.** This is the working name for the required built-in Lua pack. It uses the same constrained API a future mod could use. Check that authors can [add a chapter and a class](content.md#authoring-with-existing-mechanics) using existing mechanics entirely in Lua, without changing Go. Loading third-party mods is outside this plan. Today’s [script limits](tech.md#who-owns-the-rules) establish no guarantee about running untrusted code.

**Keep the replacement’s Lua in its own folder until the switch.** The current game still needs its stars, fragments and slots. Share definitions only where both engines support the same meaning.

This would let Studio edit a definition while keeping any named script in its Lua editor.

### 15. What the player knows

**What we have.** [`player`](../player/view.go) is a good boundary. It turns the rules into a `View`, and keeps hidden things hidden. But clients go around it. The graphics client uses 226 names from `sim`, mostly events and signs, and events are cleaned of secrets inside the rules.

**How I’d do it.** Make `player` the only way to see the game. It gives a client three things: the current `View`, the commands you could give, and what just happened, as steps.

```go
type Step struct {
    What Fact // with anything hidden removed
    Then View // exactly how things look just after it
}
```

Filter secrets here, including the identity of an undisclosed boss, hidden cards and unrevealed offers. Show each copy the player can choose by its own ID.

**Make the team readable.** Show who protects whom, what each enemy is preparing and when it will land. If I end my turn now, how much damage gets through and will I die? If I play this card first, will it kill the target, break or delay a move, or change a guard? Show the resulting danger when known. Leave the solution to the player.

**The first step of a fight shows everyone who was there,** even an enemy who dies before you can act.

[Folders](#21-folders) would let the compiler stop clients from using the rules directly.

### 16. The graphics client

**What we have.** The client gets the events, and the view as it is at the very end. To animate the middle, it changes its own copy of the view in more than 20 places, and copies from the final one in 12. For a fight’s opening, [`rewound`](../cmd/game/events.go) runs the events backwards to work out the starting numbers. If an event is missing or out of order, the screen is wrong until the end.

**How I’d do it.** Play the steps. When an animation lands, show the view that came with it. The client never works out a number.

```go
for _, step := range steps {
    p.show(step.What)                       // the same table of animations and sounds
    p.then(func() { a.view = step.Then })
}
```

That removes `rewound`, `withTheDead`, `setHealth` and the special case for openings. It’s cheap enough: in the scenarios, a command usually makes about 3 events, and never more than 14. There’ll be more facts than that, but in-between views can leave out the forecasts, which cost the most.

I’d also split the client’s one large `app` into three parts:

- **The stage** has actors, cards, dice and effects, and knows how they move.
- **The screens** draw a `View`, and turn clicks into commands.
- **The app** opens windows, switches screens, and talks to the session.

Keep the [animation timeline](../cmd/game/timeline.go), the sound and animation mappings, [sound mixer](../cmd/game/effect_mixer.go) and [look](../look/movements.go) package.

Above each enemy, keep the visible turn markers. Move the announced action down towards resolution as turns pass. Show the consequences of disrupting it without inventing later enemy choices. Bind each click to the current decision and the exact copy chosen.

### 17. The terminal client

**What we have.** It’s small, and mostly reads the same view as the graphics.

**How I’d do it.** Keep it, and print the steps. It’s the first client to move over, because it shows mistakes without any animation in the way.

### 18. Studio

**What we have.** Studio has about 8,000 lines of Go and 7,400 of JavaScript. Each kind of content has its own page, its own way to read Lua text and its own way to write it. The pages repeat what the rules know. Eight of the JavaScript files name hooks, and two of those have their own words for most of them. A new hook or action isn’t properly in Studio until someone adds it there too.

**How I’d do it.** Build the forms from the [descriptions of content](#14-content-and-lua), [hooks](#4-hooks-when-things-can-react) and [actions](#5-actions-what-effects-can-do). A new action appears in Studio because it exists.

- **Shared reading and writing** for the data fields of each definition. Preserve scripts when editing other fields.
- **Special pages only where they help,** such as the card face, dice and prices.
- **Scripts open in the Lua editor** it already has. The rest of the effect stays editable.
- **Before undoing a failed save,** check that each file is still what Studio wrote. If it isn’t, leave it and say so.
- **Otherwise keep** the safe way it saves several files at once, recovery of unsaved work, and trying things out with the real rules.

### 19. Balance tools

**What we have.** [Prices](../internal/budget/prices.go) score a card, and [trial fights](../internal/trial/trial.go) play a deck by itself. Both use the real rules, which is right. The prices don’t count how hard a cost is to roll.

**How I’d do it.** Keep the trial and scoring tools connected to the same rules as play. Allow an effect to be exercised before it has a score. Leave tuning and estimates of how hard a cost is to roll for later.

### 20. Tests

**What we have.** The 528 [scenarios](tech.md#runs-as-files) describe player-visible examples. They cover 445 single fights and 83 runs. About 7,400 lines of Go tests inside `sim` can also inspect private state. Review what they establish before translating them.

**Choose the evidence per rule.** One recording can cover several rules. Split it at the point where the intended behaviour changes.

| Rule | How to check it |
|---|---|
| Retained | Give both engines equivalent fixtures, the same seed and exact inputs, including refused moves. Compare each shared decision precisely. |
| Changed or new | State which choice this supports and why. Write scenarios with expected outcomes from the design. Test the new engine against those expectations and its own deterministic replay. |
| Retired | Keep the example as history. No migration or matching result is required. |

**Compare more than the screen.** For shared rules, match acceptance, costs, forecasts, public state and legal options. Privately compare ownership, hidden piles, timers, prepared moves, random draws and future draw state. Compare the meaning and order of shared events even when the new engine reports more detail. Map equivalent IDs once at creation and follow each copy. Stop at the first unexplained difference and report the move, values and draws. Once a deliberate change affects the state, start another shared check from a fresh equivalent setup.

**Test the new engine independently.** Facts must reconstruct each transition, definite forecasts must match play, and hidden details must stay private until revealed. Replay exact commands and compare decisions, hidden state and next draws. Specify the second matching die, card or offer by hand. The [list of legal moves](../sim/fight_legal.go) can omit lookalikes.

When a bug affects a retained rule, test the correction and record why it differs. If intent is genuinely unclear, isolate the smallest example for [review](#decisions-for-you). Never make the old result binding by default.

### 21. Folders

**What we have.** `sim` is one package with 118 files. File names say which topic they belong to, but nothing stops one topic from using another’s insides.

**How I’d do it.** Turn the topics into packages, and put them inside `engine/internal`. Go only lets code inside `engine` use those, so a client can’t reach the rules even by accident.

| New | What it’s for | Mostly replaces |
|---|---|---|
| `content` | Loading and validating Lua definitions, from chapters to individual effects | `sim/lua_*` |
| `engine` | The only way in. Start, look, forecast, play and save | The ways into `Run` and `Fight` |
| `engine/player` | What you’re allowed to know | `player` |
| `engine/internal/fight/state` | What’s true now, and every way it can change | `fightState`, `Person` in a fight |
| `engine/internal/fight` | Hooks, actions, turn order, forecasts | `sim/fight_* card_* dice_* deed_* aura_* enemy_*` |
| `engine/internal/dungeon` | Phases, deals, piles, visits, threat and access to Camp | `sim/dungeon_*` |
| `engine/internal/run` | The current build, chapter progress, decisions and commands | `sim/run_* person*` |
| `engine/internal/luck` | Random draws, and the list of them | Random generators in 7 files |
| `engine/internal/words` | Text and signs | `sim/text_*` |

**Keep the whole fight in one package.** Cards, dice, auras and enemies set each other off all the time. Splitting them would need a web of interfaces that’s harder to read than one big package.

`session`, `headless`, `look`, `cmd`, `tools` and `internal` keep their names. Make a package when the first thing needs it, not before.

## What to keep

A new code base doesn’t mean throwing away what works. These come across, adapted to fit:

- shipped and debug definitions that still fit the agreed mechanics
- useful scenario examples, split by [what each rule needs to prove](#20-tests)
- the table of actions, and `Sum`
- one path for playing, forecasting and replaying
- the command registry
- separate luck for cards and dice, so rolling never changes what you draw
- a shared, unchanging catalog of content
- how you reveal, peek at, swap, hold and pass cards on the stacks
- recording a move before it happens, and the lock that protects saves
- the privacy rules, and their tests
- the timeline, sounds, artwork and movement
- Studio’s safe saving and its trials

These would be new: the state, how it changes, decisions, hooks, forecasts, dealing, how the client plays things back, and Studio’s forms.

## Decisions for you

The design and the approach to comparing combat rules are settled. The remaining rows are recommendations. In particular, the example of a pick during play tests an architectural option. It doesn’t commit the game to that mechanic.

| # | Question | Direction or recommendation | Why |
|---|---|---|---|
| 1 | Which design governs the rebuild? | **Decided.** Use [the committed design](../DESIGN.md) and its distinction between decisions, directions and ideas. | The [comparison](#what-the-design-requires) identifies where the playable build differs. |
| 2 | Must combat work exactly as it does today? | **Decided.** No. Keep the tactical choices, readable threats and trustworthy previews. | A deliberate change can improve a fight. Compare retained rules precisely and test changes on their own terms. |
| 3 | How should we handle additional mechanics during the rebuild? | **Proposal.** Defer additions beyond the agreed scope. Keep the current game playable. | Avoid building the same new mechanic twice. |
| 4 | Should a card be able to reveal options and wait for a pick? | **Proposal.** Try a [numbered pending choice](#12-the-run-and-its-decisions) in stage 2. | It exercises forecasts, saving and replay across a pause. |
| 5 | Should definitions refer to separate named functions? | **Proposal.** Try that format with existing Lua examples. | Studio could edit data fields while preserving the script. |
| 6 | Which saves, recordings, content and authoring workflows need to carry forward? | **Open.** One option is to preserve incompatible files and explain why they need the old build. | Test the agreed compatibility and recovery policy before switching. |
| 7 | How should we handle an ambiguous interaction? | **Proposal.** Review the smallest example and the competing outcomes. | A historical result alone can’t decide the intended rule. |

Use decisions 1 and 2 when sorting scenarios. The steps below about pausing and resuming a card apply if we adopt proposal 4. They cover [actions](#5-actions-what-effects-can-do), [forecasts](#8-luck-hidden-information-and-forecasts) and [saving](#13-recording-saving-and-recovery).

### Questions that can wait

These questions concern how to express the design. Use small fixtures and leave balance for later.

| Question | Needed by |
|---|---|
| How do we keep upgrades available outside combat and the deck read-only during a fight? | [Stage 5](#5-cards-class-and-equipment) |
| Do upgrades use the same currency as ordinary purchases? | Stage 5 |
| Which combinations and inherited effects must the blacksmith support? How should duplicate benefits interact? | Stage 5 |
| Can threat fall, and which effects remain if it changes again? | [Stage 6](#6-a-whole-run) |
| When does the game determine the boss, and when does the player learn its identity? | Stage 6 |
| Does peeking under a card fix its details, as being on top does? | Stage 6 |

## What could go wrong

| Risk | What I’d do about it |
|---|---|
| **We end up with two engines, both half finished** | The game stays on the old one until the new one is ready. There are two [points to stop](#roadmap), and stopping at either leaves the game untouched |
| **Rules nobody wrote down get lost** | Capture public and private state for retained rules. Compare exact inputs and seeded variations. Review unclear behaviour separately. |
| **We build a design that nobody has played** | You can play a whole run in the terminal at the end of stage 6, before any new screens are drawn. Play it, and change it while it’s cheap |
| **The design needs a lot of new content** | Exercise each capability with a small fixture. Leave individual class content and balance for later. |
| **We mistake a regression for a design change** | Record the rationale and expected player choice before changing a rule. Check both outcomes of a close decision, including what the player could predict. |
| **The design keeps moving** | Review changes against [design decisions](../DESIGN.md). Keep the replacement separate while the current game stays playable. |
| **The new engine grows its own giant object** | Packages with private state, folders that the compiler guards, and a check on how many methods one type can have |
| **It’s bigger than it looks** | Stage 2 is a small, complete slice. How long it takes is the first honest measure of the rest |
| **Nothing visible changes for a while** | The terminal can play the new engine from stage 2 |

**One alternative would be to postpone combat changes until after the switch.** That spends time rebuilding discarded mechanics and delays finding out whether the new choices work.

**Another is to untangle the old engine bit by bit.** Stage 1 helps with that too. The state, hidden notes and silent changes are difficult to separate individually, so I’d try the small fight first. If it disappoints, I’d return to this option.

## Roadmap

Each stage ends with something you can check. Don’t start the next until its test passes. The exception is stage 0, which can overlap with stage 1.

| Stage | What you get | Checked against |
|---|---|---|
| [0. Settle it](#0-settle-it) | Early architecture choices and examples | [Design decisions](../DESIGN.md) and review |
| [1. Choose the evidence](#1-choose-the-evidence) | Shared fixtures and examples for changed rules | Retained behaviour and design intent |
| [2. One small fight](#2-one-small-fight) | A playable terminal fight with isolated forecasts | Shared checks, new scenarios, replay and playtesting |
| **Stop and look** | Can you understand the code and make a meaningful choice? | You |
| [3. Content, hooks, actions and words](#3-content-hooks-actions-and-words) | Supported definitions load and explain themselves | Content checks and shared examples |
| [4. The whole fight](#4-the-whole-fight) | Combat decisions, forecasts and enemy teams | Retained rules, new cases and seeded checks |
| **Stop and look** | Can you read a team and adapt your plan? | You |
| [5. Cards, class and equipment](#5-cards-class-and-equipment) | Upgrades, gear that just works, and the Blacksmith | New scenarios |
| [6. A whole run](#6-a-whole-run) | A chapter from start to boss, in the terminal | New scenarios, and you |
| **Stop and play** | Change the design while it’s cheap | |
| [7. Saving and recovery](#7-saving-and-recovery) | Runs you can leave and come back to | Saving after every move |
| [8. The graphics](#8-the-graphics) | A playable graphical run | Visible choices, outcomes and timing |
| [9. Studio and design tools](#9-studio-and-design-tools) | Edit, validate and try definitions | Studio tests |
| [10. Switch](#10-switch) | A tested change of default | Rule checks, playtests and rollback |

Stages 3 and 4 cover about 15,600 lines of today’s code. That’s most of the rules.

### 0. Settle it

- Use [the design in main](../DESIGN.md) to classify existing behaviour. Keep legacy rules only where the design or an agreed compatibility need calls for them.
- Review the [open proposals](#decisions-for-you) that affect the first fight, including whether to try a mid-play pick.
- Fix [the two recovery problems](#whats-tangled-and-how-we-know) in the current game. They don’t depend on any of this.

**Done when** we’ve chosen the first examples and their expected outcomes, and each independent fix has a test.

### 1. Choose the evidence

Start with the current game. The resulting fixtures are useful even if we stop here.

- Review scenarios by [rule](#20-tests). Mark retained behaviour, deliberate changes and retired rules. Flag ambiguous examples for review.
- Give [`headless`](../headless/headless.go) a small interface: start, do a command, show the view, say what happened. Put the current engine behind it.
- For retained behaviour, capture what the player sees and what’s hidden after each command, including exact identities, draw order, timers and draws.
- Build the comparison tool. Check it against two identical runs before introducing a difference.
- Review what the Go tests in `sim` cover. Turn useful player-facing cases into scenarios. Keep focused tests for private invariants.
- Fill gaps in reaction order and manual choices between lookalikes. Write down the reason and expected result for each changed behaviour in the small fight.

**Done when** we know which examples to compare and which need new expectations. The current engine runs through the interface. Deliberately swapping two matching dice stops the comparison at the right move.

### 2. One small fight

Build enough to choose between attacking and defending against an announced move. Include a reacting aura, one hook of each kind, drawing, shuffling, rolling, exact payment, causes, facts, a forecast and a small terminal view. Use simple test content.

**Follow one die.** Pay for a card with one die, then use it to enchant the second of two dice showing 4. Spend that exact die. Compare the preview, owner, payment, effects and replay.

**Optional experiment under proposal 4.** Try a card that reveals several offers, two of which look alike. Before disclosure, a forecast must keep the offers private. Restore the pending choice in memory, pick the second lookalike by ID and compare with uninterrupted play and exact replay. Production files and recovery come in [stage 7](#7-saving-and-recovery).

**Done when**

- retained examples agree, facts rebuild state, definite forecasts match play and hidden inputs stay private
- changing nested data on a working copy leaves the original and earlier facts intact. Repeat after a forecast, a rejected payment and a failure partway through a reaction. Check the next draw too
- stale or duplicate clicks and invalid IDs leave state and luck untouched
- if testing the pick, the offers survive restore in order. Payment, reveal and the selected effect happen once. A failed continuation leaves the same choice pending
- you can play the fight in the terminal

**Stop and look.** Before committing, explain what you can stop, what you’ll take and what spending that die gives up. Change the roll or timing. Is there a reason to choose a different sequence? If the answer is obscure or the choice is automatic, revisit the fight before expanding it.

Follow the selected die through replay. Can you find where each change came from and why the forecast agrees? How much work did one effect take? Decide whether to continue or untangle the current engine instead.

### 3. Content, hooks, actions and words

- Write the one description for each kind of content, and the one reader.
- Register the hooks and actions the design needs. Describe them once for play, previews, text and Studio.
- Move text and signs to `words`.
- Check the [Go and Lua boundary](#14-content-and-lua) with small definitions. Try named functions separately if we adopt proposal 5. Keep the current game’s inputs working independently.

**Done when**

- Core is required, always enabled and subject to the same limits as other definitions
- a restricted hook can request an allowed operation. Forbidden reads, direct writes and excess work fail predictably. A failed command leaves state and luck intact
- with identical content, seed and choices, scripted and declarative effects reproduce their results. Preview queries never change live state
- shared definitions retain their agreed meaning. A sample action has a scenario, appears in the reference and supplies the applicable words, signs and labels

### 4. The whole fight

Add one part at a time. Use [the evidence for each rule](#20-tests).

1. Cards, piles and a once-per-combat redraw of the whole hand or selected cards
2. Auras, stacking, renewal and removal
3. [Dice pool, combat dice pool and spendable rolls](dice.md#your-dice-and-this-turns-roll), exact payments, enchantments and borrowing a die at the cost of one next turn
4. Enemy teams, plans, countdowns, delays, breaks and guard links
5. Legal target ranks, conditional bonuses and any retained placed cards or strikes
6. Class abilities that manipulate selected dice and benefits from owned equipment

**Done when**

- retained rules agree on equivalent fixtures. New scenarios show why each changed rule matters
- [payment examples](dice.md#what-a-card-can-ask-for) cover free, unrestricted and restricted costs. Each socket needs a distinct die. Try two odd dice and two exact fives. A charge keeps the contributions to that copy across turns
- change the target or swap two equal-valued dice, only one marked. Legal choices, bonuses, target death and incoming danger agree in preview and play
- [resume with a temporary die](plan.md#what-carries-into-the-next-fight). After any combat exit, including an immediate win or loss, no combat addition or copy enters the owned pool. Check that lasting carvings survive into the next fight
- try [each response to bad luck](plan.md#three-ways-out-of-a-bad-turn). Redraw all or part of a hand once, change a selected die and verify the extra roll now and the debt next turn when borrowing
- break an attack and a non-attack such as a heal. Check that delaying either leaves the move pending
- in one fixture you can prevent a guard but cannot end it once active. Reverse those permissions in another. Check which links survive, whether the target dies and what happens if you end the turn. Compare incoming damage and survival with the forecast
- randomized comparisons use identical setups and commands only through shared rules. For redesigned fights, replay seeded legal choices in the new engine, compare hidden state and next draws, and check facts, forecasts and privacy. Save the seed and shortest failing prefix for any discrepancy

Leave out chains if they’re going away. No shipped content starts one, though one shipped card still [breaks them](../assets/content/cards/in_your_way.lua).

**Stop and look.** Can a player explain who protects whom, when a move will land and which danger their play leaves? Return to the team with a different hand or class ability. Look for a reason to change the order of play without teaching one prescribed answer.

### 5. Cards, class and equipment

- Your class sets your starting deck, abilities, exactly four starting dice (which may come with enchantments) and class-card pool for the run.
- Fights and exploration events can award upgrade currency. Outside combat, spend one unit immediately to choose one of the card’s two branches on an eligible copy, or save it. No service or location is required.
- Ownership makes ongoing and triggered equipment benefits available. A Blacksmith combines two pieces into one stronger piece without stars or a level prerequisite.

**Done when** small Lua examples show that

- neither offers nor grants, including scripted effects, can give you another class’s cards or abilities. Neutral equipment, utility cards and conditions still work
- earning currency from either source permits the same choice. Either branch spends one unit and leaves the other copy untouched. A second upgrade on the chosen copy is refused. Text, forecasts and play use the chosen branch
- finding or combining gear leaves deck contents, card upgrades and draw odds intact. Both inputs stop contributing and the result starts once. Reloading never doubles a benefit

### 6. A whole run

- Extend numbered decisions to chapter starts, phases, portal choices, visits, threat bargains, Camp and the boss.
- Build [the dealer](#11-the-dungeon) and move the terminal across.

**Done when** retained exploration checks pass and the following examples work.

| Try this | What must hold |
|---|---|
| [Take an early portal](board.md#finding-the-way-forward) or use another pile first | Revealing it leaves you free to explore. Choosing it continues the same build in a fresh phase. No win quota or empty table is needed. |
| [Pull a chest past an elite](board.md#the-chest-behind-an-elite) | Claiming it leaves the elite undefeated and grants no fight reward. A later victory can’t restore the chest. No legal sequence loses the last exit. |
| Take the earliest portals and bring the final boss card forward with a swap | Discovery never starts the fight. Every approach offers a normal [Camp](../DESIGN.md#camp-decided) before commitment. Choose the displayed heal or remove a card for free. Declining grants no heal. |
| Compare candidates under a Lua rule limiting opening shops | Count a mystery that becomes a shop. Choose the best valid deal reproducibly. A player keeping a shop open later doesn’t cause a redeal. |
| [Raise threat](plan.md#which-opportunities-are-worth-saving) with a monster already showing | Preview the authored change before acceptance. Only newly revealed encounters can gain it. A former top card keeps its facts through a swap and reload. |
| Keep an offer and a merchant open while reaching [maximum threat](../DESIGN.md#maximum-threat-decided) elsewhere | Both terms stay fixed. Pay the alternative at maximum or walk away. Threat stays full. Shopping, rewards and exploration continue without a forced boss. |
| [Add a chapter and a class entirely in Lua](content.md#authoring-with-existing-mechanics) | Play to the boss without adding Go cases. Keep any undisclosed boss identity out of views, logs and forecasts. |

**Stop and play.** Try several runs. Do spaced encounters give you a chance to recognise a problem and try a different answer? When a portal appears, what makes you stay?

### 7. Saving and recovery

- Connect the decision snapshots to production storage and move `session` across.
- Keep unlocked chapters apart from the run.
- Handle each row of [the table of failures](#13-recording-saving-and-recovery).

**Done when**

- saving and loading after each decision preserves the next legal actions, roll and draw
- if the mid-play experiment is retained, restarting restores the same pending offers. Retry a failed save and verify that picking and replaying neither repeat the cost nor reroll the options
- each failure in the table has a test that causes it on purpose
- beating a boss unlocks the next chapter once if it exists and was locked, even if the game closes halfway. Replaying a recording, forecasting or losing never changes prior unlocks
- after a restart, [start fresh in the newly unlocked chapter](plan.md#what-did-the-win-unlock) without carrying over the previous build. Earlier chapters remain available after a loss

### 8. The graphics

- Play steps instead of events.
- Split `app` into the stage, the screens and the app.
- Compare pictures of shared moments only where the presentation is meant to carry over. For redesigned interactions, compare the screen to the public steps and forecast.
- Draw the chapter, portal, upgrade, Blacksmith and event choices. Include mid-play picks if retained.

**Done when**

- `rewound`, `withTheDead` and `setHealth` are gone, and nothing changes a view
- `mise run perf` shows no metric more than 25% worse, which is the limit it already uses
- you’ve played a whole run. Before committing, you can follow the countdown above each enemy, see guard links and predict the consequences of changing a target, die or timing. Check known outcomes against play and mark uncertain ones honestly
- [announce a new chapter](look.md#the-ending) only when it opens. The title screen offers a fresh run in any unlocked chapter and keeps that choice separate from continuing a save. There’s no boss picker
- if mid-play picks are retained, a restored pick shows the same offers and accepts the intended copy once, even on a double click
- the run demonstrates card upgrades, combining gear and a threat offer with both prices visible before commitment

### 9. Studio and design tools

- Build the forms from the tables.
- Move the trial and scoring tools across without rebalancing content.
- Let designers try a chapter’s deals, and see which rule rejected one.

**Done when**

- `mise run cards-ui` passes
- no page has its own list of hooks or actions
- every shipped effect can be edited, apart from the inside of a script

### 10. Switch

- Offer the new engine as a choice first, with its own folder for saves. Keep the old one as the usual one.
- Review the retained comparisons, the reasons and scenarios for changed rules, replay checks and playtest results. Resolve unexplained differences in shared behaviour.
- Record a fresh whole run. Verify the agreed save policy and rehearse switching back for new runs without disturbing existing saves.
- Change the default once players can read the stakes, weigh credible alternatives and trust the results. Retire obsolete code and comparison tools only when compatibility and rollback allow it. Update [tech.md](tech.md) and the guides.

**Done when** `mise run check` passes, both apps build and the above checks hold on the default engine.

### After the switch

Review deferred work separately. That includes tuning prices and the difficulty of filling dice costs. [Earlier sketches](later.md) remain ideas until a design decision calls for them.

## What came from the second report

It describes commit `8783a3c`, from before we fixed eight bugs, removed the staircase and exertion, and tidied the folders. I checked its claims against today’s code before using them.

**Both reports agree** on most of the shape: plain state, exact numbers for everything, one path for playing and forecasting, content in Lua, building beside the old engine, and stopping after one small fight. We got there separately, which makes me more confident in it.

| What I took | Where it went |
|---|---|
| Judge each rule by what the game should keep or change | [Design requirements](#what-the-design-requires) and [tests](#20-tests) |
| The game waits for one numbered decision | [Decisions](#12-the-run-and-its-decisions) |
| Work a move out on a copy, and swap it in at the end | [How a move works](#how-a-move-works) |
| Separate numbers for a die and a roll of it | [State](#1-the-state-of-a-fight) |
| Deal the whole table, and check it can’t trap you | [The dungeon](#11-the-dungeon) |
| What to do when recording, saving or loading fails | [Recovery](#13-recording-saving-and-recovery) |
| One answer for how a card is paid for | [Costs](#7-numbers-and-costs) |
| Forecast each answer by itself, and test that secrets don’t leak | [Forecasts](#8-luck-hidden-information-and-forecasts) |
| Compare hidden things too, and stop at the first difference | [Tests](#20-tests) |
| Add a chapter and class with only Lua, as a test | [Content](#14-content-and-lua) |
| Let the compiler guard the rules | [Folders](#21-folders) |

| What I left out | Why |
|---|---|
| Starting with the recording that names the wrong die | It’s fixed, and has a test. I kept the example for stage 2 |
| Plans for stairs, exertion and overexertion | They’re gone from the code |
| Events that only describe what happened | I still want facts that can rebuild the state. The report worries that this would expose secrets, so facts stay private and the player’s view filters them |
| A separate package for the public types | Putting `player` inside `engine` does the same job with less copying between types |
| Most of its 40 or so test cases | They’re worth reading at stages 5 to 7. Copying them here would bury the plan |
