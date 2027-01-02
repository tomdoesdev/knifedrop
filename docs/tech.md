# Run and test Knifedrop

Review [mise.toml](../mise.toml), then run `mise trust` and `mise install` from the project root. Use `mise tasks` to list commands.

## Play a run

| Task | Command |
|---|---|
| Play with graphics | `mise run game` |
| Play a specific seed | `mise run game -- -seed 7` |
| Use a separate save | `mise run game -- -dir runs/test` |
| Start with a smaller window | `mise run game -- -width 960` |
| [Play by text](#play-by-text), with or without a window | `mise run kdh` |

On the title screen, click **New run** to change your class and chapter, then **Wake up** to start. **Continue** takes you back to the exact decision you left.

### Controls

These are the keys the game ships with. You can [change them](#change-the-keys).

| Where | What to do |
|---|---|
| Stacks | Click a card or press **1** to **3**. **L** looks under a card and **H** swaps. **E** shows your equipment, **D** your deck and **F** your dice. |
| Equipment | Drag an item, or click it and then click a place. While you hold it, the arrows turn it left or right. With the keyboard, **Enter** picks up or puts down, the arrows move it, and **Q** and **R** turn it. **Esc** or right-click puts it back. |
| Playing a card | Click it to pay with the lowest dice that fit, then click a target if it needs one. |
| Paying by hand | Drag a die onto a card, or click the die first. Click a die in a socket to take it back. Right-click cancels. |
| Dice | Drag one onto your class ability to change it. **Borrow** and **Redraw** open a choice. Click **Hold** under a die to keep it for your next turn, and again to let it go. **F** shows all your dice. |
| Carving a die | Click a face, or a die if you’re binding it. Then click **Carve** or **Bind**. Until then, you can change your mind. |
| Anywhere in a fight | Point at something to see what it does. **E** ends your turn. **Space** skips the animation. |
| Menus | **Esc** cancels, closes a panel or opens the menu. Use **Tab** or the arrows to move and **Enter** to choose. The arrows go to the nearest control in that direction. |

### Change the keys

Each action has a name and a list of keys in [controls.lua](../assets/look/ui/controls.lua). To change one, edit its list and start the game again.

```lua
turn_right = { "ArrowRight", "ArrowDown", "R" },
```

- **Long combat tooltips.** When the panel shows a page count, keep pointing at the same move, die or status and scroll to read the remaining details. Changing targets brings the immediate outcome back to the top.
- **Names.** Use a letter or number, or a name such as `Space`, `Escape`, `ArrowLeft`, `F1`, `MouseRight` or `MouseMiddle`. A key means its place on a US keyboard. The left mouse button always points, clicks and drags.
- **Words on the screen.** They name the first key in the list that works where the player is.
- **Sharing a key.** Two actions can share a key if they’re never used in the same place. **E** opens the inventory between fights and ends your turn in a fight. Keys for moving around a window come first. If a shortcut shares one of those, it needs another key too.
- **Mistakes.** The game won’t start if an action has no key, or if two shortcuts use the same key in one place. The message says which action to fix.

The arrows both move and turn an item. The mouse already moves the item it’s holding, so there the arrows turn it. When the keyboard is holding it, the arrows move it, so turning needs another key too.

In the code, ask for an action and never for a key. [The binding package](../cmd/game/internal/binding/binding.go) lists the actions, and the places each one works. To add one, add its name there and its keys to the file. Players can’t change keys in the game yet. When they can, their choices should go through the same check.

## Play by text

`kdh` plays the game without a window, or [in one](#watch-it-in-the-window). From the project’s folder, pipe in one JSON object per line. It tells you what each move did and shows the final position. With no input it just shows the position.

```sh
echo '{"enter":2}' | mise run kdh -- -pack test -seed 7
```

`-pack test` plays the tests’ content. Without it, you play the real content. The names and numbers below are [Example] ones from the tests’ content.

| To do this | Send |
|---|---|
| Make a move | `{"enter":2}`, `{"play":"jab","on":1,"dice":[6]}`, `{"end":true}` |
| List legal moves as lines you can copy | `{"look":"choices"}`, then `{"look":"choices","page":2}` if there are more |
| See more | `{"look":"hand"}`. Also `deck`, `dice`, `foes`, `gear`, `offers` and `stacks` |
| See what a move would do | `{"try":{"end":true}}`. This works in fights, and for buying, accepting, resting and carving. |
| Hold a die for your next turn, or let it go | `{"hold":"5 with Grow"}`, `{"release":"5 with Grow (held)"}`. Only [some enchants](dice.md#marks-enchants-and-bindings) allow it. |
| Use a mark, an enchant or a binding you’ve found | `{"carve":"Bone die","face":2}`, `{"bind":"Bone die"}`, or `{"decline":true}` to turn it down |

**How to name things.** Use the name you see, its place from 1, or its number from `look`. For example, `"on":1` targets the front rank and `"on":"#12"` targets that exact enemy. If a name fits two things that differ, `kdh` lists them and asks. A `face` is its place on the die, from 1 to 6, and not the number it shows. `{"look":"dice"}` lists the faces in that order.

**How to pay.** For dice, `6` means any die that shows 6, `"6"` the plain one and `"6 Ember"` the marked one. You can also use all that `kdh` says about it, such as `"6 Ember with Grow (+2, held)"`. Leave out `dice` to [pay as a click would](dice.md#marks-enchants-and-bindings). If you specify `on` or `modify`, the game picks the cheapest payment that still allows that choice. If two interchangeable dice show 1, `"dice":[1],"modify":1` spends one and covers the other. Two matching rolls count as different if only one can be held. An exact `#` number reserves that roll, wherever you put it in the payment. If two rolls could share a binding counter or use limit, use their exact numbers to say which pair to spend. Borrowing by name skips held dice and asks which copy to use if the choice changes what you can hold. When adding to a charge, always name the die.

**If a line is wrong,** `kdh` stops there. Earlier moves stand, and it says how many lines it didn’t play. Add `"at":3` to a move to play it only if it’s decision 3.

### Keep a run going

Each command starts again from the seed, unless you keep a log. Logs are in `dist/kdh`, away from your saves. `-new` never replaces a log. To start again, use another name or delete the old file.

```sh
echo '{"enter":2}' | mise run kdh -- -pack test -new -log try
echo '{"end":true}' | mise run kdh -- -log try
mise run kdh -- -replay try
```

The log keeps the starting setup, including the Lua from `-lua-file`. Give setup flags only when you create it. Each move is saved before you see its result, with the exact choices and a fingerprint of where they led. Looking and asking for a forecast leave the log alone.

If the rules or content change, you can’t continue the log. `-replay` reads it without changing it, warns you and stops at the first move that leads somewhere else. To keep a bug as a regression test, reproduce it in a [test by text](#tests-by-text).

### Watch it in the window

Add `-window` to a log, and the real game opens and shows each move. The same lines work, and the run stays in the same log. You can play on with the mouse, or close the window and go on by text.

```sh
# Open a fight in a window
mise run kdh -- -pack test -new -log duel -window -lua '{enemies={{id="warrior"}}, hand={"jab"}}'

# Make a move and take a picture
printf '{"at":1,"play":"jab","on":1}\n{"shot":"after-hit"}\n' | mise run kdh -- -log duel

# Close the window
echo '{"close":true}' | mise run kdh -- -log duel
```

- **A move counts as soon as it’s in the log.** The window answers once it has drawn the result. If the animation gets stuck or the screenshot fails, the move still counts.
- **The first move of each command needs `at`,** the decision number. If you send a command twice, its moves can’t count twice. `{"look":"choices"}` writes `at` for you.
- **`-log duel` uses the window if it’s open.** Otherwise it plays by text. Add `-window` to open one. Send `{"close":true}` on its own to close it.
- **If someone plays with the mouse between two lines,** the rest of the command stops, and `kdh` says what they did.
- **If you change the game’s code, its look or the content,** an open window refuses more lines. Close it. After a change to the code or the look, open it again with `-window`. After a change to the content, start a new log.

`{"shot":"after-hit"}` saves `dist/kdh/duel/after-hit.png`. It never replaces a picture. The next one with that name becomes `after-hit-2.png`. A shot needs a window. Tests by text skip it.

Add `-fast` when you open the window to skip straight to the result of each typed move. Moves you make by hand still animate. Sound is off, and lamps and breathing stand still so the same lines give the same picture on the same computer at the same size.

The window opens without taking the keyboard. The first click only wakes it. It never opens your saves. Its messages are in `dist/kdh/duel/window.log`.

**If a reply gets lost,** `kdh` checks the log and stops. Check the current decision with `mise run kdh -- -log duel` before trying again.

This works on a Mac. It’s built for Linux too, but nobody has tried it there. On Windows, `-window` says that it doesn’t work, and text still does.

### Open a real run

Give `kdh` a save, or the recording of a run you finished. It copies the run and goes on from there. It only reads the file, so your game stays as it was.

```sh
mise run game -- -export dist/saved
mise run kdh -- -save dist/saved/current.json -new -log bug
```

Use this to look into a bug you met while playing. If the rules or the content have changed since, it warns you that the run can turn out differently. If a move isn’t possible any more, it opens the run just before that move and tells you. [Where saves are](#saves-and-recordings).

### Start from a scene

A scene is a Lua table with an exact place to start. Use `-lua` for its text or `-lua-file` for a file.

```sh
echo '{"play":"jab","on":1,"dice":["6 Ember"]}' | mise run kdh -- -pack test -lua '{
  enemies={{id="warrior"},{id="bow",hp=5}},
  hand={"jab","haymaker","guard"}, faces={6,5,1,6}, hp=20 }'
```

| Name | What it sets |
|---|---|
| `room` | A room to start in |
| `enemies` | Or a fight with your own line, from the front. Each has an `id`, and can have `hp` or `dead=true` |
| `deck`, `gear`, `dice` | What you own, in place of what your class starts with. `gear={}` is none |
| `hand`, `draw` | Your first hand and the cards you’d draw next. They must be in the fight’s deck. Set `hand` if you set `draw`. |
| `carved` | What you’ve put on your dice so far, such as `carved={{die=1,face=2,enchant="jagged"},{die=3,binding="warm"}}`. `die` is its place from 1. Leave out `face` for a binding. |
| `faces` | Which side each of your dice lands on first, from 1 to 6 |
| `hp`, `coins`, `upgrades`, `threat`, `phase` | Numbers for the run |
| `add` | New cards, enemies, auras and most other things with a name, written as in [Core](content.md). It can’t replace one, or add a chapter. |

The hand and dice are in place before the fight’s opening effects, so those effects can still change them. After the room, the chapter goes on as usual. Use a [log](#keep-a-run-going) to resume a scene. The game won’t load it as a normal save.

## Check a change

Run `mise run check` for vet, lint and tests. Run `mise run fix` for formatting. To run checks before each commit and push, install the optional hooks with `mise run hooks`. They check unstaged changes too.

| To check | Run |
|---|---|
| The rules | `go test ./content ./engine/...` |
| The [tests by text](#tests-by-text) | `mise run kdh -- testdata/kdh/*.jsonl` |
| Saving, and what happens when it fails | `go test ./session` |
| Real clicks and keys | `mise run playthrough` |
| Dialogue layouts, by eye | `mise run ui-preview` |
| Races between threads | `go test -race ./content ./engine/... ./session ./internal/... ./cmd/game ./cmd/kdh` |

The playthrough needs Bun and a display. It uses new folders and never opens your save.

### Testing a rule

Write the test before the rule. Start a run from Lua, make choices through `Choices` and `Play`, and check what the player would see. These tests are good ones to copy.

- [Payments](../engine/internal/run/payment_test.go) follow one marked die through a forecast, a play and a reload.
- [Enemy teams](../engine/internal/run/formation_test.go) stop, delay and break moves, then compare the danger with the forecast.
- [Hooks](../engine/internal/run/hook_test.go) check the order that effects happen in.
- [Auras](../engine/internal/run/aura_test.go) check who has one, when it acts and when it ends, through forecasts and saves.
- [Invariants](../engine/internal/run/invariants_test.go) hold whatever the content is, such as every redraw keeping the right cards.
- [Seeded journeys](../engine/internal/run/journeys_test.go) play every class in every chapter. They reload before each move and check that nothing differs.

**Never test with the game’s own content.** Tests play a [pack of their own](../testdata/core/core.lua) that never ships, so you can change anything in `assets/core` without breaking them. Many tests rely on its names, numbers and order. To try something else, [change a copy in the test](../engine/internal/run/record_test.go) instead of editing the file.

Three tests do read the game’s own content, and none names anything in it. [One](../content/read_test.go) checks that it loads, and that `core.lua` lists every Lua file. [The second](../engine/internal/run/journeys_test.go) plays random choices in every chapter with every class, and checks that saving, replaying and forecasts still work. [The third](../cmd/game/bag_test.go) checks that starting equipment has its pictures and a window that fits. If one fails after you edit Core, it has found a real problem.

The graphics have [tests without a display](../cmd/game/render_test.go) for layout, clicks and timing.

### Tests by text

Make a copy of [this test](../testdata/kdh/break-a-move.jsonl) in `testdata/kdh`. `mise run check` runs every `.jsonl` file there. The first line names the test pack, seed, class and chapter. Prefer a [scene](#start-from-a-scene) in `lua` or a file named by `luafile`, because what a seed gives can change.

Each test needs at least one `expect` or `fails`. Only tests accept checks. In a live run, undoing a move after a failed check could give away the next draw.

| Check | Example |
|---|---|
| Where things are now | `{"expect":{"foes.1.health":15}}` |
| An effect that [breaks](#effects-that-break) | `{"end":true,"expect":{"skipped.1.effect":"gear.ring effect 1"}}` |
| What a move did | `{"play":"jab","on":1,"dice":[2],"expect":{"foes.1.health":3,"did.2.kind":"hit"}}` |
| What the forecast says | `{"try":{"end":true},"expect":{"forecast.incoming":7}}` |
| A die you hold, and what you’ll already have next turn | `{"expect":{"dice.1.held":true}}`, `{"try":{"end":true},"expect":{"forecast.next.1.value":6}}`. [An example](../testdata/kdh/split-a-die.jsonl). |
| That these dice, this target or this face can’t work | `{"play":"haymaker","on":1,"dice":[2],"fails":"dice"}`, `"fails":"on"` or `"fails":"face"` |
| What’s on the dice you own, also between fights | `{"expect":{"owned.1.faces.2.enchant":"Jagged"}}`. `dice` is what you’ve rolled. |
| That you can’t do something at all now | `{"play":"haymaker","fails":"now"}`, or `{"expect":{"can.redraw":false}}` |

To find out what you can check, use a wrong name such as `{"expect":{"foes.1.x":0}}`. The error lists the right ones. When a fight is won, its enemies are gone, so check the steps in `did` instead.

`"fails":"dice"` only passes if changing just the dice would work. Likewise, `"fails":"on"` needs a different legal target for the same payment, and `"fails":"face"` another face of the same die. A misspelled name fails the test.

### Effects that break

The game sometimes [goes on without an effect](content.md#when-a-script-fails) that fails or never ends. Players aren’t told. Without a warning, you’d think the effect did nothing.

- **By text,** the reply says so: `Left out by mistake: enemies.brute effect 1 on struck: too many reactions`. If the game refuses the move instead, you see why. Both can name something hidden.
- **In a test by text,** it’s a failure unless that line checks something about it. `skipped.count` says how many there were. Each one has an `effect`, a `when` and a `why`, such as `skipped.1.why`. If it happened as the fight began, check it before the first move. [An example](../testdata/kdh/left-out.jsonl).
- **In a Go test,** [`play`](../engine/internal/run/run_test.go) fails too. Use `skips` to say which ones you expect.

### Scripted play

Use a [script](../cmd/game/script.go) to test clicks, drags and keys. Even in a window, `kdh` sends moves directly to the game. Use `do end_turn` for an action or `key E` for an exact key. The scripts in [testdata](../cmd/game/testdata/) drive the playthrough, which uses the tests’ pack. Your own scripts play the real content.

```sh
echo 'wait 800; do confirm; wait 2800; shot table.png' > dist/table.input
mise run game -- -seed 7 -dir dist/table -script dist/table.input
```

## Saves and recordings

The game saves after each decision in `runs/core-v16/progress.sqlite3`. The packaged Mac app uses `~/Library/Application Support/Knifedrop/core-v16/`. Use `-dir` for a different local folder. Each folder holds one independent profile. Use a local filesystem that supports file locks and hard links, such as APFS or NTFS. Initial installation and pre-upgrade backups use a hard link to publish the verified file without replacing another launcher's work.

The [session](../session/slot.go) commits the move, the completed recording and any chapter unlock together before showing the result. A refused move leaves the game where it was. If another window saved first, choose **Reload save** to return to the title with the latest progress. **Retry move** is for a temporary lock.

**Moving from JSON.** Close earlier copies of the game. On the first launch without a database the game imports the existing checkpoint, any recoverable pending move, chapter access, last recording and old archives. The original files stay untouched. They stop receiving updates. An existing database always takes precedence.

**Recovery.** A damaged checkpoint can offer **Recover earlier** at the title. The game checks the last two decisions from the current run. Recovering or starting over archives the damaged bytes. A completed run has no earlier decisions to recover. If the database itself is unreadable, keep it and any side files together and restore a verified backup into a separate folder. Never delete a database to force a fresh import.

If opening the profile fails, the window offers **Reload save**. Check disk space, permissions and any other open game windows first. A newer database needs a compatible build. To restore a pre-upgrade backup, close the game and copy the verified `before-upgrade-*.sqlite3` file as `progress.sqlite3` in an empty directory. Launch the matching build with `-dir` pointing there. Keep the original directory intact because it may contain newer moves.

**Export a JSON copy.** The compatibility export omits the two recent decisions used by **Recover earlier**. If the current checkpoint is damaged, importing the JSON elsewhere can leave you without a playable run even when the original still offers recovery. Keep the original database and a verified SQLite backup for full recovery.

Choose a destination that doesn't exist. The export reads the committed profile without upgrading or changing it. To export a custom profile, pass its folder with `-dir`. Use the same Core and rules to verify the snapshot by replay.

```sh
mise run game -- -export dist/check-save
mise run game -- -verify dist/check-save/current.json
```

| Exported file | Contents |
|---|---|
| `current.json` | The latest checkpoint, if a run has started |
| `chapters.json` | Earned [chapter access](../DESIGN.md#chapters-and-bosses-decided), including after a loss |
| `last-run.json` | The most recent completed recording, when available |
| `previous-*.json` | Runs left behind on restart and archived input, which may be damaged |

Exports contain hidden information such as the draw pile order. To transfer only chapter access, copy `chapters.json` into a new folder before its first launch. To try a full export, point `-dir` at a separate copy of the exported folder.

**Versions.** [SQLite schema upgrades](sqlite-migration.md#how-future-database-migrations-work) make a verified backup before changing tables. An older build refuses a newer schema. Changes to [engine.Format](../engine/internal/run/record.go) start a separate default directory and inherit only the latest earlier chapter access. A different Core revision, even a comment change, can make a checkpoint incompatible. Use a separate `-dir` when editing content.

## Where the code is

| Folder | What it’s for |
|---|---|
| [content](../content/pack.go) | Reading and checking Core |
| [engine](../engine/engine.go) | The rules. Everything else goes through this package. |
| [engine/player](../engine/player/view.go) | What you’re allowed to see |
| [engine/design](../engine/design/scene.go) | Isolated scenes for KDH and tests |
| [session](../session/slot.go) | Saving, continuing and unlocking chapters |
| [cmd](../cmd) | The game and KDH |
| [look](../look/look.go) | Reading the art, and how everyone moves |
| [testdata](../testdata/core/core.lua) | The content that tests play |
| [tools](../tools) | Programs that build or check something, such as sounds and the playthrough |
| [internal](../internal) | Small pieces that several programs share. [play](../internal/play/table.go) turns text into moves. |

Inside the engine, [run](../engine/internal/run/run.go) handles a whole run, [fight](../engine/internal/fight/combat.go) one fight, [dungeon](../engine/internal/dungeon/table.go) the stacks and [luck](../engine/internal/luck/stream.go) the randomness. [words](../engine/internal/words/card.go) writes the text that the game shows.

### Follow one decision

1. The client asks for the [legal choices](../engine/internal/run/choices.go). Each names an exact card, die and target. Two dice showing 3 are different choices. Moves for equipment come [one item at a time](../engine/internal/run/bag.go), because a grid has so many.
2. [Run](../engine/internal/run/run.go) checks the choice is still one of those, then works out what happens on a copy. In a fight, it notes a step each time something happens, with what the player can see at that point. Other choices, such as resting, have no steps.
3. If anything fails, the copy is thrown away and nothing has happened.
4. In a normal game the [session](../session/slot.go) saves the copy. In a logged run, [text and mouse moves](../internal/play/table.go) both write to the [same log](../internal/play/log.go) before the client shows the result.
5. The [game](../cmd/game/playback.go) plays the steps in order, with what each one looked like at the time.

A [forecast](../engine/internal/run/forecast.go) does the same on a copy it never keeps, with hidden cards and rolls taken out.

When adding a move, give it an [exact JSON line](../internal/play/exact.go) and teach [the reader](../internal/play/move.go) to resolve it. [This test](../internal/play/exact_test.go) checks that every offered line gives back the same command, including payment and target.

The [`kdh` window](../cmd/game/follow.go) holds the log’s lock while it’s open. [A local socket](../internal/link) carries one line at a time. [Mouse and keyboard input](../cmd/game/queue.go) goes first. The window answers after the [last animation ends and the frame is drawn](../cmd/game/settled.go).

## Who owns the rules

**[Design requirement](../DESIGN.md#go-and-lua-decided).** Go decides when a Lua hook runs and what it can ask for. It checks each request, makes the change and controls the randomness. The same content, seed and choices always give the same run. Core has no special privileges.

[Lint rules](../.golangci.yml) keep the engine and content away from graphics, files, the network, the clock and ordinary randomness. The fight can’t reach the stacks, shops or saves.

Dealing, drawing, rolling and card offers each have their own source of luck. Rolling another die never changes the card you’ll draw.

## What the player knows

The game only gets a [view](../engine/player/view.go) of the run. It has the number of cards in your draw pile but not their order, and nothing about a covered card you haven’t seen. [Tests](../engine/internal/run/invariants_test.go) check that hidden information doesn’t change it.

A [forecast](combat.md#reading-the-forecast) stops at anything you can’t know and says that it’s uncertain. Making one never uses up luck or changes the run.

The game’s window never works out a rule for itself. If it needs to show something new, add it to the view.

## Measure the graphics

Run `mise run perf` on a machine with a display. The [benchmark](../tools/perf.js) plays the scripted runs with the tests’ pack and writes frame times, memory and profiles to a new `dist/perf-*` folder. To compare with an earlier run on the same machine, pass its report.

```sh
mise run perf -- dist/perf-ABC/report.json
```

The [gallery](../cmd/game/pictures.go) loads pictures in the background before you need them, and lets go of old ones when it’s using too much memory.

## Shipping the game

Run `mise run build` on a Mac with the Xcode Command Line Tools installed. It creates two ZIP files in `dist/`. Extract the whole archive before playing.

- **Windows x64** — Open `Knifedrop.exe` from `Knifedrop-windows-amd64.zip`.
- **macOS 13 or later** — Open `Knifedrop.app` from `Knifedrop-macos-universal.zip` on Apple silicon or Intel. The build uses an ad hoc signature. It does not notarize the app.

The [artwork build](../tools/prepare/main.go) converts the PNGs to compressed textures. The development game still reads the originals.

Ship the program with `assets/` beside it. The [loader](../session/places.go) also finds it when you run from the project root. [Ebitengine](https://ebitengine.org) draws the game.
