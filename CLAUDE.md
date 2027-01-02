# Knifedrop

Propose major design changes before editing. Only the user settles [Decided]. Label specific numbers and content [Example]. Check the principles in [DESIGN.md](DESIGN.md) when designing.

**Engine first.** Don’t design, balance or suggest classes, cards, items, enemies or fights until the user says so. The content in Core is a sample. Pages marked “Not now” can wait. When it’s time to balance, ask the user to play.

**Don’t make a mess.** Never bolt new code onto old code or write spaghetti.

- **Think it through.** Read the code you’ll touch. Decide where each part belongs and what it replaces.
- **Tidy first, then add.** If the code doesn’t fit the change, reshape it first, without changing what it does. Check that, and then build on it.
- **Keep one way to do each thing.** Replace the old way, and remove its names and anything that nothing uses. Don’t leave a second copy, a special case or a switch to work around it.
- **Read the whole change before you finish.** Fix what you’d have to explain or apologize for.

For a rule, start with an [engine test](docs/tech.md#testing-a-rule), then try it [by text](#play-with-kdh), then graphics. Use [hooks and auras](docs/content.md#effects-and-hooks) for behavior. Add general hooks when needed.

Never rely on the game's own content in a test, such as a card, class or anything else in `assets/core/`. It changes all the time. Give the test [its own Lua](docs/tech.md#testing-a-rule), which doesn't ship with the game. Only checks on the content itself, such as whether a card's text fits, should use the real thing.

After intentional rule changes, fix the [scripted runs](docs/tech.md#scripted-play) so that they end the same way.

Run `mise run check`. Fix even pre-existing lint warnings in code. Ask before suppressing one. Use Bun for JavaScript. Use plain language (ISO 24495-1:2023) in game text and replies.

## Play with kdh

Use `kdh` to play the game yourself: to see how a rule behaves, reproduce a bug or check a change. It needs no window, but it can [open one](docs/tech.md#watch-it-in-the-window). Don’t write a throwaway Go program for this. [How to use it](docs/tech.md#play-by-text).

```sh
# Set up an exact fight and make a move
echo '{"play":"jab","on":1}' | mise run kdh -- -pack test -lua '{enemies={{id="warrior"}}, hand={"jab","guard"}, faces={6,5,1,2}}'

# Play a run, one command at a time
echo '{"enter":2}' | mise run kdh -- -pack test -new -log try
echo '{"look":"choices"}' | mise run kdh -- -log try
```

- **Send moves through a pipe**, one JSON object on each line. Without any, it shows where you are.
- **To see it in the real game,** add `-window` to a `-log`. Use `-fast` too if you only want the result. `{"shot":"name"}` takes a picture and gives you its path. The first move of each command needs `"at"`. Close the window when you’re done, with `{"close":true}`. [More](docs/tech.md#watch-it-in-the-window).
- **If you’re not sure what to send,** use `{"look":"choices"}`. It lists every legal move as a line you can copy.
- **To see a result without making the move,** use `{"try":{"end":true}}`.
- **To look into a bug from a real run,** export to a new folder with `mise run game -- -export dist/saved` and use `-save dist/saved/current.json -new -log bug`. Both operations leave the save alone.
- **To try new cards, enemies or auras,** put them in the scene’s `add`. Don’t edit Core or the test content.
- **When you fix a bug,** keep the scene as a [test by text](docs/tech.md#tests-by-text) in `testdata/kdh`. `mise run check` plays all of them. Order of effects, saves and hidden luck still need a Go test.
- **When you add a kind of move or something the player can see,** add it to [the package that reads moves](internal/play/table.go) too.
