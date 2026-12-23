# Tech

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers the code's structure, testing, and the choice of engine.*

## Architecture [Direction]

Build the game in two parts, like a client and server, but inside **one program with no networking**.

| Part | Job | Knows about graphics? |
|---|---|---|
| **Simulation** (Go) | All the rules: dungeon, enemies, combat, cards, inventory | No |
| **Client** | Draws the game, plays sound, takes input | Yes |

How they talk:

1. The client sends a **command**, such as "walk north" or "play card 3 on this enemy".
2. The simulation checks it, applies the rules, and moves the world on.
3. It sends back a list of **events**, such as "skeleton moved" or "skeleton took 6 damage".
4. The client plays those events as animation and sound.

**Every event says who it's about,** by number, and which card. Two Skeletons have different numbers, so a client that only reads events always knows which one moved or got hurt. Names are just for telling the player.

The simulation finishes a turn instantly, and the client takes as long as it likes to show it.

**Why this suits the game**

- The world only moves when you do, so one command in and a list of events out is a natural fit.
- The choice of visuals can wait, and can change later without touching the rules.

### Headless first [Decided]

**Every rule works without a screen before anyone draws it.** A rule is finished when a headless fight can play it and check it. The visuals come afterwards, and only show what the simulation already does.

- Play out whole fights automatically in tests.
- Replay a bug exactly, from a file.
- Play it yourself in the terminal, exploring included: `mise run play`.
- Play the same whole runs again after every change, to catch rules that stop working together.

This only works if the simulation always gives the same result for the same seed and commands. All randomness has to come from that seed, and nothing in the rules can depend on real time. Attention is safe, because it only changes when you do something.

**Exploring is just as predictable.** Automatic exploring uses no luck at all. It only looks at where you are, what you know of the floor, and what you're carrying. So from the same place in the same run, it always takes the same path, and it doesn't matter which client asked. Reaching that place another way can change the path, because you'd remember different things.

#### Playing in the terminal

`mise run play` is the whole game as text. The screen shows each thing you can do the way you'd type it, and `help` lists the rest.

```
mise run play -- -seed 7 -as pip -weapon hammer
mise run play -- -fight 3
mise run play -- -delve crown -seed 7
mise run play -- -from scenarios/walking-into-a-fight.jsonl
```

- **Commands can be piped in,** one on each line, so a script can play too.
- **`-from` carries on from where a file ends,** such as a recording or a scenario. That includes the middle of a fight. If the file goes wrong, it shows how things stood just before that.
- **`-continue` carries on with your last run.** It saves in `runs/terminal`, away from the page's run, so they can't replace each other.
- **It's recorded like any other run,** so anything you find can become a scenario.

#### What the player knows

The `player` package turns a run into everything the player can see, remember, and do, and nothing they can't. The page, the terminal, and the checks in scenarios all start from it. **A new client only has to draw it and send commands.**

#### Fights as files

A fight is a **JSON Lines** file: one JSON object on each line, run from top to bottom. The same format is used for tests and for recordings of real fights, so **a recording becomes a test once you add what you expected to happen**.

```json
{"note":"A Fumble can't be played, stays in your hand, and costs you a draw."}
{"setup":{"seed":1,"hand":["fumble","slash"],"draw":["brace","brace","brace","brace"],"enemies":[{"id":"skeleton","at":"a1","step":1}]}}
{"play":"fumble","fails":"can't be played"}
{"play":"slash","at":"a1","expect":{"enemies":[{"at":"a1","health":12}]}}
{"end":true,"expect":{"health":42,"hand":["fumble","brace","brace","brace","brace"]}}
```

| Line | What it does |
|---|---|
| `setup` | Starts one fight, set up exactly. Comes first, and only once |
| `run` | Starts several fights in a row instead. Comes first, and only once |
| `start` | Starts what you'd play on the page instead, by name: a `dungeon`, such as `"cellars"`, a `delve`, such as `"crown"`, or a `fight` from 1, or none of them for every fight in a row. It also takes a `seed`, `adventurer`, `weapon`, `offhand`, and `idol`. Comes first, and only once. It changes along with the content, so only check things that won't |
| `play` | Plays a card from your hand by name. `at` aims it, and can be left out if there's only one enemy. `on` says which gear to apply an item to, such as `"offhand"`, if there's a choice. `choose` picks what a card like Well Rested does: `"find"`, `"clear"`, or `"heal"`. With `"find"`, list the cards too, such as `"find":["slash","cleave"]` |
| `take` | Chooses one of the items you found by rummaging, or takes the `"idol"` between fights. In a dungeon, picks something up |
| `belt` | Uses a belt item, with `at` to aim it |
| `rummage` | Finds the next three items in your pack. Use `take` or `refuse` next, because nothing else is allowed until you do |
| `ability` | Uses your adventurer's ability |
| `drop` | Drops something you're carrying. In a dungeon, it stays on that tile |
| `clear` | Clears a negative card, with `discard` listing the cards you give up |
| `end` | Ends your turn |
| `rest` | Between fights, rests to clear a Strain |
| `eat` | Rests, and eats something, such as `"ration"` |
| `next` | Goes on to the next fight |
| `learn` | Learns a technique you're offered, with `replace` naming the card it takes the place of, such as `{"learn":"siphon","replace":"slash"}` |
| `refuse` | Turns down every technique you're offered, or everything you found by rummaging |
| `wear` | In a dungeon, swaps what you have for some gear you're standing on, such as `"longsword"` |
| `go` | In a dungeon, takes one step: `n`, `ne`, `e`, `se`, `s`, `sw`, `w`, or `nw`. Walking into someone attacks them |
| `bash` | Breaks down the locked door that way |
| `toward`, `explore` | Takes one step towards a tile, such as `{"toward":{"x":4,"y":1}}`, or towards somewhere new. Recordings say `go` instead |
| `wait`, `pray`, `stairs` | Waits a turn, prays at a shrine, or takes the stairs you're on. The first floor's stairs up lead out |
| `to_stairs` | Takes one step towards stairs you know about, `"up"` or `"down"`. Recordings say `go` instead |
| `far` | Added to `explore`, `toward`, or `to_stairs` to keep going until something happens, you get there, or there's no way on. Every client travels this way |
| `put` | In [the row](combat-prototype.md#the-row), puts a card `in` a place from 1 to 7, such as `{"put":"rope","in":3}`. Tools and matching monsters go on top of what's there. If you have several the same, add the card's number: `"rope#12"` |
| `back`, `give_up`, `buckle` | Takes a card back into your hand, turns it face down as a sacrifice, or puts a tool on your belt |
| `walk` | Goes on to the next card in the row |
| `pick` | Adds a card you're offered to the deck, or `"none"` |
| `go_down` | Goes down to the next level |
| `load` | Carries on from a save. Comes first, instead of `setup` or `run`. The game writes these, so you won't need to |
| `reload` | Saves, stops, and carries on, as if you'd quit and come back. Only in a `run` |
| `expect` | Checks what's true now. It can be on its own line, or added to any line above to check straight after it |
| `fails` | Added to a command that should be refused, with part of the reason |
| `note` | Says what the file is for |

- **Setup** can have a `seed`, `adventurer`, `health`, `max_health`, and `enemies`, plus either a `deck` to shuffle, or a `hand` and `draw` pile to choose exactly what you get. It can also set your `exertion`, `auras`, and `attention`, and what you carry: `pack`, `belt`, and `baggage`, such as rations and the idol. **Blocked pips come from the weight of all that.** With a `hand`, your pack keeps the order you list it in, so the first Rummage finds the first three. An enemy can have its own `health`, `auras`, and the `step` of its plan to start from. `auras` is a list of stacks, such as `{"burning":1}`.
- **Expect** can check `outcome`, `round`, `health`, `loses` and `dies` (what would happen to your health if you ended your turn now), `block`, `exertion`, `strains` (how many Strain cards you haven't cleared), `winded`, `auras`, `blocked`, `attention`, `quick` (whether you still have your quick action), `pack` (the combat items you could still find), `rummaged` (the ones you're choosing from), `aside` (what joins your hand next turn), `belt`, `baggage`, `dropped`, `hand`, `draw`, `discard`, `graveyard`, and `enemies`. Anything you leave out isn't checked. `enemies` has to list every living one, and can check each one's `id`, `health`, `auras`, planned `damage`, and part of its `plan`, such as `"moves to the front"`.
- **A run** has a `seed`, `adventurer`, `pack`, `belt`, and `baggage`, either a `deck` or `gear`, and a list of `fights`, each with its enemies. It can also start with some `health`, `attention`, `added` cards that last from fight to fight, such as `["strain"]`, and `auras` that outlast a fight, such as `{"exhausted":2}`, and `idol_after` says which fight you find the idol after. Each piece of `gear` has an `id`, and can have its own `cards` instead of the usual ones for your class, such as `{"id":"rusty_sword","cards":["crush","crush"]}`.
- **A run in a dungeon** has a `dungeon` instead of `fights`, with a list of `floors`. Each has a `map`, which is the floor drawn as text, and a `legend` that says what each letter on it stands for: `items`, one piece of `gear`, or `enemies`, who can be `asleep`. A pack has one letter on the map for each enemy.

  ```json
  {"run":{"seed":1,"deck":["slash"],"dungeon":{"floors":[{"map":["#######","#<k=.A#","#######"],
    "legend":{"k":{"items":["iron_key"]},"A":{"enemies":[{"id":"ogre","at":"b1"}],"asleep":true}}}]}}}
  ```

- **A run in the row** has a `delve` instead of `fights`, with the `id` of a dungeon. Any of these set it up exactly: `level`, `row`, `grounds`, `hand`, `belt`, `deck`, and `fragments`. Cards are written with their level, and a `!` if they're fixed, such as `"rats:2!"`.

  ```json
  {"run":{"seed":1,"deck":["slash"],"delve":{"id":"crown","row":["skeletons"],"hand":["skeletons","rope"]}}}
  ```

- **Maps use these characters:** `#` wall, `%` fake wall, `.` ground, `"` moss, `,` rubble, `~` shallow water, `+` door, `=` locked iron door, `/` open iron door, `*` brazier, `<` stairs up, `>` stairs down, and `_` shrine.
- **Checking a run:** put `run` inside `expect` to check what carries over: `outcome`, `fight` (its number), `between`, `health`, `max_health`, `strains`, `added` (the cards in your deck that aren't from gear), `gear` (some of what you're wearing, and its cards), `offer` (techniques you could learn), `attention`, `ambush` (extra enemies in the next fight), `idol` (whether you can take it now), `auras`, `pack`, `belt`, and `baggage`. In a dungeon, it can also check the `depth` (from 1), what's on the `ground` where you're standing, any gear you've `found` there, what each of the floor's `packs` is doing, whether you're `hunted`, and the `map`. That's everything you know of the floor: you're `@`, items are `!`, the Keeper is `K`, enemies are their first letter, and anything you haven't seen is a space.
- **Checking the row:** `delve` inside `run` can check its `level`, `round`, `phase`, `row`, `grounds`, `hand`, `belt`, `offer`, `deck`, `fragments`, `gold`, `threat_level`, `fed`, `collars`, `keeper`, and what's `ahead`: the `health`, `threat`, `strain`, `gold`, `items`, `fights`, and `links` it shows before you walk. In a row, `"rats*3"` is three merged, `"potion:2?"` is a face-down sacrifice, and `"skeletons:3+rope"` has a tool on it. Threat is `attention`.
- **Checking what the player is told:** `said` has part of each message from the last command, in order, and `"quiet":true` means there weren't any. After a journey, that's its last step. Inside `run`, there's also:
  - `at`, `weight`, `next_level` (the attention that makes things worse), and part of the `ending`
  - `choices`: everything you can do between fights except walk, with part of what it says it costs, such as `{"Wait":"","Rest":"Adds 3 attention"}`
  - `sees`: every pack you can see or remember, with `who`, and its `mood`, `notices` (how close you can get), and `memory` (you can't see it now). Leaving out `memory` means you can
  - `items`: everything you know is lying on the floor
  - `keeper`: how many `steps` and `rounds` away he is, and how many turns `behind`
  - `hides`: words that mustn't be anywhere in what the player is shown
- **Squares** are a letter for the column and a number for the row, so `a1` is the front left. In a fight from the row, they're [ranks](combat-prototype.md#ranks) instead: `r1` is closest to you, and `r7` to `r9` are waiting for room.
- **Mistakes stop the run.** A misspelled field or card name is an error, so a broken check can't pass quietly.

- **Recordings remember which content they were made with,** as `content`. If one goes differently after the Lua files change, the error says that's probably why.

New commands and new things to check are added here as each system is built.

#### Recorded runs

`scenarios/whole-run-*.jsonl` are whole runs, from the first card to how they ended. A small scenario checks one rule, and these check that hundreds of them still work together.

- **They break whenever a rule or number they use changes,** because everything after that goes differently. That's what they're for. If you didn't mean to change anything, it's a bug.
- **If you did mean to, replace it.** Play another run that ends the same way, copy its recording from `runs/`, and add a `note`. Don't try to repair the old one.
- **Keep only a few.** Every one has to be replaced after a big change, so use small scenarios for anything a small one can show.
- **They don't measure balance.** Each is only one way of playing. For that, play the game.

### Saving

[Progression](progression.md#saving-direction) says when the game saves. This is how:

- **A save is what you were when the fight began,** plus the run's seed. It isn't a copy of the fight. The seed deals the same fight again, so nothing in the middle of one ever needs saving.
- **It's one JSON file,** `runs/save.json`. It's written to a temporary file first, so quitting halfway through can't spoil it.
- **In a dungeon, every step is saved.** The save has every floor, what you remember of it, what's lying around, and where everyone is.
- **Only whole runs are saved,** including dungeons. Practice fights leave your run alone, and the page offers the way back to it.
- **It has a version number.** A save from a different version, or one that needs a card that's gone, is refused with a reason and kept. If only the content's numbers have changed, it carries on with the new ones.
- **If the rules crash, the game stops there.** The turn is only half finished, so nothing more is allowed, and the save isn't touched. You can go back to the start of the fight.

### Content in Lua [Decided]

Cards, items, abilities, and enemies are Lua files, run inside the Go program with gopher-lua. It's written in Go, so the game still ships as one file. **Lua describes the content, and Go owns the rules.**

[Content in Lua](content.md) has the format, the limits on scripts, and what's still in Go.

## Tools [Decided]

The project uses **mise** to pin the Go version and run everyday tasks, such as playing and testing. If we ever need JavaScript tooling, use **Bun** instead of Node.js. The prototype's web page is plain HTML and JavaScript, so it needs neither. The setup is in `mise.toml`.

## Tech stack options [Open]

**Goals:** ship the game as a single binary, preferably written in Go. C# is acceptable.

*Researched 2026-12-22 from project docs. None of these have been tested yet.*

**This can wait.** The [combat prototype](combat-prototype.md) uses a simple web page, so the engine only matters once we build the real game.

The game is now fully 2D, so 3D support no longer matters. That makes Ebitengine a much stronger option than before.

| Option | Language | Single binary? | Cards and menus |
|---|---|---|---|
| **raylib-go** (suggested) | Go | Yes | Build your own |
| **Ebitengine** (suggested) | Go | Yes, and the easiest to build | Build your own, or use a library such as Ebitenui |
| **Wails** (maybe) | Go and TypeScript | One file, but it needs the system's web view | HTML and CSS, the easiest option |
| **C# with raylib** (Raylib-cs) | C# | Not confirmed | Build your own |
| **Godot with C#** | C# | No, it ships with a data folder | Built in |

### raylib-go [Suggested]

- raylib is a small library, not a full engine, so it won't force a way of working on you.
- It has 2D, sound, and input built in, all from Go.
- raylib is either compiled into the program, or embedded in it if you build without a C compiler. Either way, it's one file.
- It's actively maintained: version 0.63.0 came out in November 2026.
- **The cost:** you write the card and inventory interface yourself, including text wrapping, dragging, and animation.

### Ebitengine [Suggested]

- Desktop builds have been pure Go since version 2.10, so no C compiler is needed and building for other systems is simple.
- It's a 2D engine at heart, which is now exactly what the game needs.
- **The cost:** like raylib-go, you build the card interface yourself, though libraries such as Ebitenui can help with menus.

### Wails [Maybe]

- Cards, inventory, and menus are what HTML and CSS are good at.
- It's one file, but relies on WebView2 on Windows and WebKitGTK on Linux. The game can look or perform differently on each system.
- With the simulation in Go, only the visuals would be in TypeScript. That removes the worry about the game being mostly TypeScript, but adds the work of passing commands and events between the two languages.

### C#

- Godot's C# exports need a data folder next to the program, so they aren't a single file.
- MonoGame can be published as one file, but its docs describe that file as unpacking itself to a temporary folder when it runs.
- None of the C# options is a clear improvement on Go for this goal.

### Whichever is chosen

- This choice now only affects the client. See "Architecture" above.
- Only build what the prototype needs. It's easy to end up making an engine instead of a game.

**Test before committing [Idea]:** build one tiny scene with a skeleton and a hand of five cards you can hover over and play, once in Ebitengine and once in raylib-go. The cards are the real test, since both leave most of that work to you.

## Open questions [Open]

1. **Which engine?** *Suggestion: Ebitengine or raylib-go, after a small test of each.* See "Tech stack options" above.
