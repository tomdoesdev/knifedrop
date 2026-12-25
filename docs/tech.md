# Tech

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers the code's structure, testing, and the choice of engine.*

## Architecture [Direction]

Build the game in two parts, like a client and server, but inside **one program with no networking**.

| Part | Job | Knows about graphics? |
|---|---|---|
| **Simulation** (Go) | All the rules: the board, enemies, combat, and cards | No |
| **Client** | Draws the game, plays sound, takes input | Yes |

How they talk:

1. The client sends a **command**, such as "walk to the next card" or "play card 3 on this enemy".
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
- Play the whole game yourself in the terminal: `mise run play`.
- Play the same whole runs again after every change, to catch rules that stop working together.

This only works if the simulation always gives the same result for the same seed and commands. All randomness has to come from that seed, and nothing in the rules can depend on real time. Threat is safe, because it only changes when you do something.

#### Playing in the terminal

`mise run play` is the whole game as text. The screen shows each thing you can do the way you'd type it, and `help` lists the rest. `inspect r2` looks closely at one enemy, and `inspect` at all of them, the same as [on the page](rules.md#the-page). Only looking is never recorded.

```
mise run play -- -seed 7 -as pip
mise run play -- -delve forge
mise run play -- -from scenarios/delve-resting.jsonl
```

- **Commands can be piped in,** one on each line, so a script can play too.
- **`-from` carries on from where a file ends,** such as a recording or a scenario. That includes the middle of a fight. If the file goes wrong, it shows how things stood just before that.
- **`-continue` carries on with your last run.** It saves in `runs/terminal`, away from the page's run, so they can't replace each other.
- **It's recorded like any other run,** so anything you find can become a scenario.

#### What the player knows

The `player` package turns a run into everything the player can see and do, and nothing they can't. The page, the terminal, and the checks in scenarios all start from it. **A new client only has to draw it and send commands.**

#### Runs as files

A run is a **JSON Lines** file: one JSON object on each line, played from top to bottom. The same format is used for tests and for recordings of real runs, so **a recording becomes a test once you add what you expected to happen**.

```json
{"note":"A Fumble can't be played, and stays in your hand until you clear it."}
{"setup":{"seed":1,"hand":["fumble","punch"],"draw":["brace","brace","brace","brace"],"enemies":[{"id":"skeleton","at":"r1","step":1}]}}
{"play":"fumble","fails":"can't be played"}
{"play":"punch","at":"r1","expect":{"enemies":[{"at":"r1","health":12}]}}
{"end":true,"expect":{"health":42,"hand":["fumble","brace","brace"]}}
```

| Line | What it does |
|---|---|
| `setup` | Starts one fight by itself, set up exactly. Only files can do this. Comes first, and only once |
| `run` | Starts a run on [the board](rules.md#the-board), set up exactly. Comes first, and only once |
| `start` | Starts what you'd play on the page, by name. It takes a `seed`, `delve`, and `adventurer`, and uses the first of anything left out. Comes first, and only once. It changes along with the content, so only check things that won't |
| `play` | Plays a card from your hand by name. If you have two the same, that means the first that isn't a [bonus card](rules.md#bonus-cards). For another, add the number: `"slip#79"`. A recording adds it whenever the name alone would mean a different copy. `clear` and `drop` work the same way. `at` aims it, and can be left out if there's only one enemy. To put something [in the line](rules.md#cards-you-put-in-the-line), `at` is a rank. `choose` picks what a card like Well Rested does: `"find"` or `"heal"`. With `"find"`, list the cards too, such as `"find":["punch","lunge"]`. `"choose":"absorb"` takes in a strike yourself |
| `move` | Moves something you've put in the line, with `at` for where to. If you have two the same, add the number |
| `belt` | In a fight, uses something from your belt, with `at` to aim it. If you have two the same, add the number: `"bomb#46"` |
| `ability` | Uses your adventurer's ability |
| `clear` | Clears a negative card, with `discard` listing the cards you give up |
| `drop` | Discards cards when your hand is too full, all at once, such as `{"drop":["punch","brace"]}` |
| `end` | Ends your turn |
| `rest` | At a camp, rests |
| `remember` | Takes a [talent](rules.md#remembering), such as `{"remember":"worked_up"}`. A run needs a keystone before it can go anywhere |
| `open_tree` | Opens another tree, such as `{"open_tree":"shaman"}` |
| `put` | Puts a card `in` a place from 1 to 9, such as `{"put":"rope","in":3}`. The top floor is 1 to 3, and the bottom is 7 to 9. Tools and matching monsters go on top of what's there, Another Prisoner takes whatever you put on them, and anything else swaps with it. If you have several the same, add the card's number: `"rope#12"` |
| `back`, `buckle` | Takes a card back into your hand, or puts a tool on your belt |
| `walk` | Goes on to the next card on the board |
| `pick` | Takes a card from [an unknown memory](rules.md#unknown-memories), by name, or `"none"` for the rest of it |
| `go` | Takes a path on [the map](rules.md#the-map) to another stop, by its number. The way in is 0 |
| `open` | Opens the stop you're at, such as a vault, or what's in front of you on the board, such as a Sealed Coffin |
| `load` | Carries on from a save. Comes first, instead of `setup` or `run`. The game writes these, so you won't need to |
| `reload` | Saves, stops, and carries on, as if you'd quit and come back. Not in a `setup` |
| `expect` | Checks what's true now. It can be on its own line, or added to any line above to check straight after it |
| `fails` | Added to a command that should be refused, with part of the reason |
| `note` | Says what the file is for |

- **Setup** can have a `seed`, `adventurer`, `health`, `max_health`, and `enemies`, plus either a `deck` to shuffle, or a `hand` and `draw` pile to choose exactly what you get. `talents` are ones you already have. With a `hand`, you only get what they do, and not their cards. It can also set your `exertion`, how many pips are `locked`, `auras`, and `threat`, and a `belt` of items. Items can't be in your hand or deck. An enemy can have its own `health`, `auras`, and the `step` of its plan to start from. With a `step`, it can also have `in`, for how many turns until that lands. `auras` is a list of stacks, such as `{"burning":1}`.
- **Expect** can check `outcome`, `round`, `health`, `loses` and `dies` (what would happen to your health if you ended your turn now), `dodges` (what [Fleet Footwork](rules.md#fleet-footwork) would do, as `damage` and `cost`), `block`, `exertion`, `locked` (how many pips you can't use), `strains` (how many Strain cards you haven't cleared), `winded`, `chains` (the ones you've started, with how many of their cards you've played), `drop` (how many cards you have to discard before you can do anything else), `auras`, `threat`, `quick` (whether you still have your quick action), `belt` (what you could use from it in this fight), `hand`, `draw`, `discard`, `graveyard`, `coming` (the total damage on each of the next 4 turns, with your block taken off the first), `placed` (everything you've put in the line, by its rank, such as `{"r3":"spike_pit"}`. Two in one rank are joined with `+`), and `enemies`. Anything you leave out isn't checked. `enemies` has to list every living one, and can check each one's `id`, `health`, `auras`, part of its `plan`, such as `"moves to the front"`, and its [clock](rules.md#clocks): the `damage` it does if you end your turn now, `in` (turns until it lands), `hits` (how hard, whenever that is), and `breaks` (how much more damage breaks it, or 0 if nothing can).
- **A run** has a `seed`, `adventurer`, and a `delve`. Your cards come from `talents`, a `deck` of any others, or both. Leave `bare_hands` out of `talents` if you only want what's in `deck`. `trees` are any others you've opened, `memories` and `keepsakes` are what you have to spend, and `experience` is what you have towards the next memory. It can also start with some `health`, `threat`, `added` cards that last from fight to fight, such as `["strain"]`, and `auras` that outlast a fight, such as `{"exhausted":2}`.
- **A `delve`** has the `id` of a dungeon. Any of these set it up exactly: `level`, `row`, `hand`, `belt`, `deck`, `path`, and `asks`. `asks` is what each floor [asks for](rules.md#what-each-floor-asks-for), from the top, such as `["full","gap","terrain"]`. Without it, they ask for nothing until the next board. `row` is every place in the order you walk them, with `""` for an empty one. A `path` is a map with only one way to go, such as `["camp","stairs"]`, and you've already set off for the first stop. The stairs are added if you leave them out. Cards are written with their level, an `x` and the size of the group for monsters, and a `!` if they're fixed, such as `"rats:2x3!"`, or a `^` if the dungeon added them, so you can't leave them out or move them to another floor. Monsters you set up are size 1 if you don't say, and the first band in the file. To choose exactly who's there, list them, such as `"skeletons[skeleton_warrior+archer]:2"`. When you check a card, you don't get told who's in it, so check the fight instead. Your belt is here, because it belongs to the board.

  ```json
  {"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","row":["skeletons"],"hand":["skeletons","rope"]}}}
  ```

- **Checking a run:** put `run` inside `expect` to check what carries over: `outcome`, `fight` (its number), `between`, `health`, `max_health`, `strains`, `added` (cards that stay in your deck until you deal with them, such as Strain), `cards` (all of your own), `memories`, `experience`, `keepsakes`, `threat`, and `auras`.
- **Checking the board:** `delve` inside `run` can check its `level`, `round`, `phase`, `row`, `hand`, `belt`, `offer` (how many cards are in an unknown memory), `picks` (how many you can still take), `facing` (each challenge this fight counts towards, and whether you're keeping to it), `deck` (how many cards are left in it), `at` (the stop you last reached), `to` (the one you're heading for), `threat_level`, `collars`, `keeper`, `asks` (what each floor asks for), `met` (whether each has it, such as `[true,false,true]`), `following` (who will be in your next fight), `kept` (the cards you gave away, which come back next round), and what's `ahead`: the `health`, `threat`, `strain`, `items`, `left` (items you'd have no room for), `fights`, and more, which are below. In a `row`, `"rats*3"` is three merged, `"skeletons:3+rope"` has a tool on it, `"prisoner+rats"` is looking after a card, and `"healing_flask(2)"` has two uses left.
- **Checking what's ahead.** These can be inside `ahead`, for everything you're shown before you walk:
  - `danger`, `tired`, and `rested`: lists in order of the fights still to come
  - `experience` and `memories`: what winning them all would bring
  - `prizes`: what each would give you, in the order you walk them, such as `"choose 1 of 3 cards"`, or `""` for nothing
  - `rests`: the empty places that would let you start a fight rested
  - `odds`: of each [gamble](rules.md#events) you haven't passed, such as `"3 of 4"`
  - `judged`: the places with a challenge you'd be judged on
  - `links` and `above`: how each place is joined to the one before it, and the one above it
- **Checking what the player is told:** `said` has part of each message from the last command, in order, and `"quiet":true` means there weren't any. Inside `run`, there's also:
  - part of the `ending`
  - `choices`: everything you can do between fights except move cards, with part of what it says it costs, such as `{"Rest":"Adds 3 threat"}`
  - `hides`: words that mustn't be anywhere in what the player is shown
- **Where enemies stand** is a [rank](rules.md#ranks): `r1` is closest to you, `r6` is furthest away, and `r7` to `r9` are waiting for room.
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

**The game saves by itself after everything you do on the board, and as each fight starts.** If you quit in the middle of a fight, you start that fight again.

**We don't try to stop players from replaying fights.** Each has a fixed seed, so quitting doesn't get you a better hand. But this is a single-player game, and players who want to try a fight again are playing the way they enjoy. It isn't worth adding rules to police it.

This is how it works:

- **A save is what you were when the fight began,** plus the run's seed. It isn't a copy of the fight. The seed deals the same fight again, so nothing in the middle of one ever needs saving.
- **It's one JSON file,** `runs/save.json`. It's written to a temporary file first, so quitting halfway through can't spoil it.
- **Between fights, everything you do is saved.** The save has the whole board, your hand, and the deck.
- **There's one save for the page, and one for the terminal.** Starting a new run replaces it. Runs from files are never saved.
- **It has a version number.** A save from a different version, or one that needs a card that's gone, is refused with a reason. The page then renames it, so nothing's lost, and starts a new run. If only the content's numbers have changed, it carries on with the new ones.
- **If the rules crash, the game stops there.** The turn is only half finished, so nothing more is allowed, and the save isn't touched. You can go back to the last thing that was saved.

### Content in Lua [Decided]

Cards, talents, items, abilities, and enemies are Lua files, run inside the Go program with gopher-lua. **Lua describes the content, and Go owns the rules.**

**Starting Lua is slow, so interpreters are kept and shared.** Each can only run one script at a time. When one is needed, `sim` takes a spare, and only starts another if there isn't one. It matters most for the tests, which play thousands of fights at once.

[Content in Lua](content.md) has the format, the limits on scripts, and what's still in Go.

### Shipping the game [Decided]

**The game is one program, with an `assets` folder next to it.** Nothing is built into the program, so changing the content never means building it again.

| Folder | What's in it |
|---|---|
| `assets/content/` | The Lua files |
| `assets/page/` | The prototype's web page |

- **It looks next to the program first,** then in the folder you're running it from, which is how `mise run` finds it.
- **The Lua is read once, as the game starts.** If a file is missing or has a mistake in it, the game says what's wrong and stops.
- **`sim/` never looks for files.** A program finds the folder, and gives it to `sim.Load` before anything else.

## Tools [Decided]

The project uses **mise** to pin the versions of Go and the linter, and to run everyday tasks, such as playing and testing. The linter is **golangci-lint**, and `.golangci.yml` is its setup. If we ever need JavaScript tooling, use **Bun** instead of Node.js. The prototype's web page is plain HTML and JavaScript, so it needs neither. The setup is in `mise.toml`.

### Checking the code

`mise run check` is every check there is: vet, lint, and the tests. They also run by themselves:

| When | What runs |
|---|---|
| You commit | `mise run quick`, which is everything but the tests |
| You push | `mise run check` |
| Claude Code finishes a turn | `mise run check`, if the code has changed since it last passed. If something fails, Claude has to deal with it |

- **Turn on the first two with `mise run hooks`,** once for each copy of the project. They're in `.githooks/`. They check the files as they are now, even if you're only committing some of them.
- **The last one is in `.claude/`,** and needs nothing turned on.
- **The linter knows some of our rules too:** `sim/` can't print, read input, look for files, use the time, or roll anything without a seed, and nothing can embed the assets.
- **`mise run fix` fixes the formatting.**

## Tech stack options [Open]

**Goals:** ship the game as [one program and its assets](#shipping-the-game-decided), preferably written in Go. C# is acceptable.

*Researched 2026-12-22 from project docs. None of these have been tested yet.*

**This is close to the front of the queue.** The prototype uses a simple web page, and [the plan](plan.md#building-the-real-game) says what should be settled before we leave it. Everything the player sees and does already comes from `player`, so a new client only has to draw it.

The game is fully 2D, so 3D support doesn't matter.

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
- It has to draw [cards made of layers, and people on a skeleton](look/building.md).
- Only build what the prototype needs. It's easy to end up making an engine instead of a game.

**Test before committing [Idea]:** build one tiny scene with a skeleton and a hand of five cards you can hover over and play, once in Ebitengine and once in raylib-go. The cards are the real test, since both leave most of that work to you.

## Open questions [Open]

1. **Which engine?** *Suggestion: Ebitengine or raylib-go, after a small test of each.* See "Tech stack options" above.
