# Plan for kdh

**Written on 1 January 2027. `kdh` isn’t built yet.** `kdh` is short for Knifedrop headless. It plays the game without a window, for tests and for an assistant that plays by text. It takes the place of the terminal version, which is already removed. To read that code, use `git show 76553cb:cmd/terminal/main.go`. Until `kdh` can do it, nothing plays the game without a window.

Lua sets up where you start. JSON lines play the moves, one on each line. Replies are plain text.

## What’s settled

- The tool is called `kdh`. Its code goes in `cmd/kdh`, and you run it with `mise run kdh`. Nothing gets installed unless you choose to.
- You can type the Lua and the moves in one command, without any files.
- There’s no server for now. A log file keeps a run going from one command to the next.
- We design it so that the same files can later control the real game in its window. That’s [the next task](#after-kdh).

Everything below is a proposal.

## How you’d use it

Start a run, or set up an exact fight. The names and numbers here are only examples.

```sh
echo '{"enter":2}' | kdh -seed 7

echo '{"play":"jab","on":1,"dice":["6 Ember"]}' | kdh -log try.jsonl -lua '{
  enemies={{id="warrior"},{id="bow",hp=5}},
  hand={"jab","haymaker","guard"}, dice={6,5,1}, hp=20 }'
```

The reply says what each move did. Then it shows once what matters now. A trial in a separate copy gave this one.

```text
paid by Jab; hit by Jab → 1 Skeleton Warrior 15
-- fight · turn 1 · 20/50 health · draw 5, discard 1
end now: 0 incoming
1 Skeleton Warrior · dead
2 Archer · 5/18 · Volley in 2, 16 damage · Break with 12 more damage
dice: 6, 5, 1 · Turn Over 1/1
Haymaker · 4–6 · Deal 42 damage
Guard · 1–6 · Block 10
```

To play on, name the same log. To run the file as a test, name it alone.

```sh
echo '{"end":true}' | kdh -log try.jsonl
kdh try.jsonl
```

| Line | What it does |
|---|---|
| `{"play":"jab","on":1}` | Makes a move. Every choice in the game has one. |
| `{"try":{"end":true}}` | Says what a move would do. |
| `{"look":"hand"}` | Shows more about one thing. `choices` lists everything you can do. |
| `{"expect":{"foes.1.hp":0}}` | Checks the result. It can also go with a move. |
| `{"play":"jab","fails":"can’t reach"}` | Checks that a move is refused. |

For longer Lua, or text with an apostrophe, `-lua wall.lua` reads a file. A scene can also add its own cards and enemies.

## Rules that keep it truthful

- **It plays what you said.** Name a die as it’s shown, such as 6 or `"6 Ember"`. If a name or number fits two different things, it asks which.
- **Every legal choice can be typed.** One test types them all. Without dice, a card is paid for as if you’d clicked it.
- **`on` is a place in the line.** `"#12"` always means the same card, enemy or die.
- **It stops at the first mistake** and says how many lines it didn’t play.
- **A line happens completely or not at all.** If its check is wrong, the move is undone.
- **A check can’t pass by accident.** It refuses anything that isn’t there. `fails` doesn’t accept a typing mistake, and a test file needs at least one check.
- **A log stands alone.** Its first line holds the setup, the content it used and the version of the rules. If either has changed, it says so. To keep a file as a test after content changes, take those two out.
- **It can’t touch your run.** It never opens your save folder, and the game refuses a save from a scene.
- **Tests name their own content**, and never the game’s.

Go tests stay the place to [test a rule](tech.md#testing-a-rule). Use a file for a mistake found while playing, or for one whole run.

## Ready for the window

- Reading moves, finding the exact choice and checking results go in code that both programs share.
- A move never names a place on the screen, a key or a time.
- A file can ask for a screenshot. `kdh` skips that line and says so.

## Steps

Each one leaves every check passing.

1. **Scenes.** Lua can set up a fight or any single room, with Go tests.
2. **Playing.** Moves, replies, `try` and `look`.
3. **Logs and test files.**

## After kdh

**The next task is the graphical version.** The real game opens where you can see it. Lua sets it up, and the same JSON lines control it. It replies when the animation has finished, so a screenshot can come at the right time. Text skips the mouse, so the [click scripts](tech.md#scripted-play) stay for testing clicks and dragging.
