# Tech

*Part of the [Knifedrop design](../DESIGN.md), which explains the status tags. This covers the code's structure, testing, and the choice of engine.*

## Architecture [Direction]

Build the game in two parts, like a client and server, but inside **one program with no networking**.

| Part | Job | Knows about graphics? |
|---|---|---|
| **Simulation** (Go) | All the rules: the board, enemies, combat, and cards | No |
| **Client** | Draws the game, plays sound, takes input | Yes |

How they talk:

1. The client sends a **command**, such as "walk to the next fight" or "play card 3 on this enemy".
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

`mise run play` is the whole game as text. The screen shows each thing you can do the way you'd type it, and `help` lists the rest. `inspect r2` looks closely at one enemy, and `inspect` at all of them. `log` is [everything that's happened](rules.md#the-combat-log) in this fight. Only looking is never recorded.

```
mise run play -- -seed 7 -as pip
mise run play -- -delve forge
mise run play -- -from scenarios/delve-resting.jsonl
```

- **Commands can be piped in,** one on each line, so a script can play too.
- **`-from` carries on from where a file ends,** such as a recording or a scenario. That includes the middle of a fight. If the file goes wrong, it shows how things stood just before that.
- **`-continue` carries on with your last run.** It saves in `runs/terminal`, away from the real game's run, so they can't replace each other.
- **It's recorded like any other run,** so anything you find can become a scenario.

#### Playing the real game

`mise run game` opens it. It takes `-seed`, and saves in `runs/game`.

**It can also play by itself,** to check a screen or take a picture of it:

```
mise run game -- -replay scenarios/delve-resting.jsonl
echo 'wait 500; point 960 950; wait 700; shot fight.png' | mise run game -- -replay fight.jsonl -script -
```

- **`-replay` carries on from where a file ends,** the same as `-from` in the terminal. If the file goes wrong, it says where and doesn't open. Use the terminal to see how things stood.
- **`-script` moves the mouse and presses keys,** so it can only do what you could. The top of `cmd/game/script.go` lists the steps. The screen is always 1920 by 1080 to a script.
- **`-probe fight` measures how fast it runs,** into `fight.csv`, `fight.cpu`, and `fight.heap`. It draws as many dots as a big screen has, which `-dots` can change. The top of `cmd/game/probe.go` says more.

#### What the player knows

The `player` package turns a run into everything the player can see and do, and nothing they can't. The game, the terminal, and the checks in scenarios all start from it. **A client only has to draw it and send commands.**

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
| `start` | Starts what you'd choose in the real game, by name. It takes a `seed`, `delve`, and `adventurer`, and uses the first of anything left out. Comes first, and only once. It changes along with the content, so only check things that won't |
| `play` | Plays a card from your hand by name. If you have two the same, that means the first that isn't a [bonus card](rules.md#bonus-cards). For another, add the number: `"pocket_sand#79"`. A recording adds it whenever the name alone would mean a different copy. `clear` and `drop` work the same way. `at` aims it, and can be left out if there's only one enemy. To put something [in the line](rules.md#cards-you-put-in-the-line), `at` is a rank. `choose` picks what a card like Well Rested does: `"find"` or `"heal"`. With `"find"`, list the cards too, such as `"find":["punch","lunge"]`. `"choose":"absorb"` takes in a strike yourself |
| `move` | Moves something you've put in the line, with `at` for where to. If you have two the same, add the number |
| `equip`, `unequip` | During board setup, select an owned copy by name or number, such as `{"equip":"buckler#11"}` |
| `activate` | For equipment with a quick action. Spend a charge and your quick action, such as `{"activate":"hookblade","at":"r3"}` |
| `remove` | List outgoing copies on `equip` or `play`, as in `{"play":"greatsword","remove":["buckler","hookblade"]}` |
| `ability` | Uses your adventurer's ability |
| `clear` | Clears a negative card, with `discard` listing the cards you give up |
| `drop` | Discards cards when your hand is too full, all at once, such as `{"drop":["punch","brace"]}` |
| `end` | Ends your turn |
| `rest` | At a camp, rests |
| `remember` | Takes a [talent](rules.md#remembering), such as `{"remember":"monk"}`. For a trade, name the outgoing card, as in `{"remember":"toe_to_toe","replace":"flurry_of_blows#1"}` (use a card in your deck). The terminal accepts `remember toe_to_toe replace weave`. A run needs a keystone before it can go anywhere |
| `open_tree` | Opens another tree, such as `{"open_tree":"shaman"}` |
| `put` | Puts a card `in` a place from 1 to 9, such as `{"put":"rats","in":3}`. The top floor is 1 to 3, and the bottom is 7 to 9. Matching monsters go on top of what's there, Another Prisoner takes whatever you put on them, and anything else swaps with it. If you have several the same, add the card's number: `"rats#12"` |
| `back` | Take a board card back into your hand |
| `reset` | Puts every card back where it was before you moved any, until you set off |
| `walk` | Goes on to [the next thing that needs you](rules.md#a-round-on-the-board): a fight, something to open, a stop to remember, or the end of the board |
| `pick` | Takes a card from [an unknown memory](rules.md#unknown-memories), by name, or `"none"` for the rest of it |
| `go` | Takes a path on [the map](rules.md#the-map) to another stop, by its number. The way in is 0 |
| `open` | Opens the stop you're at, such as a vault, or what's in front of you on the board, such as a Sealed Coffin |
| `load` | Carries on from a save. Comes first, instead of `setup` or `run`. The game writes these, so you won't need to |
| `reload` | Saves, stops, and carries on, as if you'd quit and come back. Not in a `setup` |
| `expect` | Checks what's true now. It can be on its own line, or added to any line above to check straight after it |
| `fails` | Added to a command that should be refused, with part of the reason |
| `note` | Says what the file is for |

- **Setup** can have a `seed`, `adventurer`, `health`, `max_health`, and `enemies`, plus either a `deck` to shuffle, or a `hand` and `draw` pile to choose exactly what you get. `talents` are ones you already have. With a `hand`, you only get what they do, and not their cards. It can also set your `exertion`, how many pips are `locked`, `auras`, and `threat`, and `equipped`. In either `setup` or `run`, this adds extra owned copies to the starting loadout. Gear in `deck` or `hand` starts unequipped. An enemy can have its own `health`, `auras`, and the `step` of its plan to start from. With a `step`, it can also have `in`, for how many turns until that lands. `auras` says how much of each, such as `{"burning":2}`. To say how long it's for as well, write `{"vulnerability":{"stacks":3,"until":"hit"}}` or `{"fierce":{"stacks":2,"turns":3}}`, with [the same words](content.md#how-long-it-lasts) as the Lua. When you check one, you only have to write what you want to check.
- **Expect** can check `outcome`, `round`, `health`, `loses` and `dies` (what would happen to your health if you ended your turn now), `dodges` (what [Fleet Footwork](rules.md#fleet-footwork) would do, as `damage` and `cost`), `block`, `exertion`, `locked` (how many pips you can't use), `strains` (how many Strain cards you haven't cleared), `winded`, `chains` (the ones you've started, with how many of their cards you've played), `drop` (how many cards you have to discard before you can do anything else), `auras`, `threat`, `quick` (whether you still have your quick action), `equipped` (active cards), `charges` (remaining in slot order), `loadout` (saved cards), `hand`, `timely` (the cards in your hand that [stand out](rules.md#cards-worth-playing-now)), `draw`, `discard`, `graveyard`, `coming` (the total damage on each of the next 4 turns, where the first is only what would get through to you), `placed` (everything you've put in the line, by its rank, such as `{"r3":"spike_pit"}`. Two in one rank are joined with `+`), and `enemies`. Anything you leave out isn't checked. `enemies` has to list every living one, and can check each one's `id`, `health`, `auras`, part of its `plan`, such as `"moves to the front"`, and its [clock](rules.md#clocks): the `damage` it does if you end your turn now, `in` (turns until it lands), `hits` (how hard, whenever that is), and `breaks` (how much more damage breaks it, or 0 if nothing can).
- **A run** has a `seed`, `adventurer`, and a `delve`. Your cards come from `talents`, a `deck` of any others, or both. Leave `bare_hands` out of `talents` if you only want what's in `deck`. `trees` are any others you've opened, `memories` and `keepsakes` are what you have to spend, and `experience` is what you have towards the next memory. It can also start with some `health`, `threat`, `added` cards that last from fight to fight, such as `["strain"]`, and `auras` that outlast a fight, such as `{"exhausted":2}`.
- **A `delve`** has the `id` of a dungeon. Any of these set it up exactly: `level`, `row`, `hand`, `deck`, `path`, and `asks`. `asks` is what each floor [asks for](rules.md#what-each-floor-asks-for), from the top, such as `["full","gap","terrain"]`. Without it, they ask for nothing until the next board. `row` is every place in the order you walk them, with `""` for an empty one. A `path` is a map with only one way to go, such as `["camp","stairs"]`, and you've already set off for the first stop. The stairs are added if you leave them out. Cards are written with their level, an `x` and the size of the group for monsters, and a `!` if they're fixed, such as `"rats:2x3!"`, or a `^` if the dungeon added them, so you can't leave them out or move them to another floor. Monsters you set up are size 1 if you don't say, and the first band in the file. To choose exactly who's there, list them, such as `"skeletons[skeleton_warrior+archer]:2"`. When you check a card, you don't get told who's in it, so check the fight instead.

  ```json
  {"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","row":["skeletons"],"hand":["skeletons","chest"]}}}
  ```

- **Checking a run:** put `run` inside `expect` to check what carries over: `outcome`, `fight` (its number), `between`, `health`, `max_health`, `strains`, `added` (cards that stay in your deck until you deal with them, such as Strain), `cards` (all of your own), `memories`, `experience`, `keepsakes`, `threat`, and `auras`.
- **Checking the board:** `delve` inside `run` can check its `level`, `round`, `phase`, `paused` (whether you've [stopped before a fight](rules.md#stopping-before-a-fight)), `row`, `hand`, `offer` (how many cards are offered), `picks` (how many you can still take), `facing` (each challenge this fight counts towards, and whether you're keeping to it), `deck` (how many cards are left in it), `at` (the stop you last reached), `to` (the one you're heading for), `threat_level`, `collars`, `keeper`, `asks` (what each floor asks for), `met` (whether each has it, such as `[true,false,true]`), `following` (who will be in your next fight), `kept` (the cards you gave away, which come back next round), and what's `ahead`: the `health`, `threat`, `strain`, `items`, `keeper` (whether threat would fill up), `fights`, and more, which are below. In a `row`, `"rats*3"` is three merged, and `"prisoner+rats"` is looking after a card.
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
- **Checking [the combat log](rules.md#the-combat-log):** `log` has part of some of its lines, in order, for the whole fight so far. Each half is separate, such as `{"log":{"to_you":["Bleeding from the Cutthroat"],"by_you":["4 damage from Jab"]}}`.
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

**Normal runs save after every accepted command.** Quitting mid-fight preserves the turn, cards, pending choices, active equipment and charges.

- Save format 15 stores the run seed, the state at combat entry and the accepted combat commands. Loading replays those commands to reconstruct the random stream and per-turn effects. A combat replay requires matching content. Earlier save versions are rejected explicitly.
- **It's one JSON file,** `save.json`, in `runs/game` or `runs/terminal`. It's written to a temporary file first, so quitting halfway through can't spoil it.
- **Between fights, everything you do is saved.** The save has the whole board, your hand, and the deck.
- **There's one save for the real game, and one for the terminal.** Starting a new run replaces it. Runs from files are never saved.
- **It has a version number.** A save from a different version, or one that needs a card that's gone, is refused with a reason. The real game then renames it, so nothing's lost, and you start a new run. If only the content's numbers have changed, it carries on with the new ones.
- **If it can't be saved, you're told, and you can keep playing.** What you did still happened. `session.ErrUnsaved` is how a client tells that apart from a command that was refused.
- **If the rules crash, the game stops there.** The turn is only half finished, so nothing more is allowed, and the save isn't touched. You can go back to the last thing that was saved.

### Content in Lua [Decided]

Cards, talents, items, abilities, and enemies are Lua files, run inside the Go program with gopher-lua. **Lua describes the content, and Go owns the rules.**

**Starting Lua is slow, so interpreters are kept and shared.** Each can only run one script at a time. When one is needed, `sim` takes a spare, and only starts another if there isn't one. It matters most for the tests, which play thousands of fights at once.

[Content in Lua](content.md) has the format, the limits on scripts, and what's still in Go.

### Shipping the game [Decided]

**The game is one program, with an `assets` folder next to it.** Nothing is built into the program, so changing the content never means building it again.

| Folder | What's in it |
|---|---|
| `assets/content/` | [The Lua files](content.md#where-everything-goes) |
| `assets/look/` | [Every picture, puppet, and font](look/building.md#where-the-files-go) |

- **It looks next to the program first,** then in the folder you're running it from, which is how `mise run` finds it.
- **The Lua is read once, as the game starts.** If a file is missing or has a mistake in it, the game says what's wrong and stops.
- **`sim/` never looks for files.** A program finds the folder, and gives it to `sim.Load` before anything else.

## Tools [Decided]

The project uses **mise** to pin the versions of Go and the linter, and to run everyday tasks, such as playing and testing. The linter is **golangci-lint**, and `.golangci.yml` is its setup. If we ever need JavaScript tooling, use **Bun** instead of Node.js. Only `mise run art` uses it. The setup is in `mise.toml`.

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

## The engine [Direction]

**The real game uses [Ebitengine](https://ebitengine.org).** It's a 2D engine, and the game is fully 2D.

- **It's all Go,** so it needs no C compiler, and builds for other systems are simple. That suits [one program and its assets](#shipping-the-game-decided).
- **The cost:** we draw the cards, menus, and dragging ourselves. That's all in `cmd/game/` now, and nothing in it was a fight.
- **Only `cmd/game/` knows about it.** Changing engine would mean drawing it all again, but no rules, content, or art would change.
