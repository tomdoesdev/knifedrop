# Knifedrop

A 2D roguelite dungeon crawler where your gear is your deck. The design comes first. The code is one set of rules with two ways to play it: the real game, and a terminal. You build your own fights on a board of cards, walk it, and fight what's there.

## Finding your way around

- Read `DESIGN.md` first. It's a short index with the pitch, the spirit of the game, the status tags, and a summary of each system.
- Then open only the documents in `docs/` that the topic needs. Don't read them all by default.
- Before changing a system, check the documents listed for it under "Often affects" in the index.

## Working on the design

- Focus on systems, ideas, and the spirit of the game, not final details. Specific items, cards, enemies, and numbers are only examples, so label them **[Example]**.
- Check new ideas against "The spirit of the game" in `DESIGN.md`.
- Propose bigger changes before writing them into the documents.

## Keeping the documents tidy

- Write each rule in full in one place, and link to it from anywhere else.
- Use the status tags. Don't mark something **[Decided]** unless the user has decided it.
- When a rule changes, update every document that mentions it, and the index summary if it's affected.
- When an open question is answered, remove it from that document's list.
- Delete replaced designs instead of keeping them for reference.

## Hooks and auras, never flags

**This is the most important rule for content, and the user has had to ask for it more than once.** Nothing on a card, item, talent, enemy, or terrain may be a flag or a special number that Go has to know the meaning of, such as `bloodied = true`, `per_blow = 1`, or `first_miss = 3`.

- **If someone has it for a while, it's an aura.** Give it with `auras`, `effects`, `gain`, or `apply`. Use one of the shared words, such as Fierce, before writing a new one.
- **If something happens, it's a hook:** a moment, such as `on_turn` or `on_wait`, with a list of deeds, or a function when it has to work something out.
- **If there's no hook for it, add a general one** that any content could use. Never add a field, a `marker`, or a number to `adds` that only one thing needs, and never write a formula for one effect in Go.
- **Plain facts are fine,** such as `cost`, `hands`, `range`, and `health`.
- **There are no old flags to copy.** "What still isn't a hook" in `docs/plan.md` lists the few things left on purpose. Don't add to them. Before you finish, check your change for new flags.

```lua
-- Wrong: Go has to know what per_blow means.
item { id = "burning_gauntlet", per_blow = 1, grants = "flamethrower" }

-- Right: it gives you auras, and what they do is written in Lua.
item { id = "burning_gauntlet", auras = { fierce = 1, kindled = 1 } }
effect { id = "kindling", on_turn = { add_to_hand("flamethrower", n) } }
```

## Working on the prototype

- Follow `docs/rules.md`. It has the exact rules, content, and numbers, and `docs/board.md`, `docs/dungeon.md`, and `docs/threat.md` explain the ones outside a fight. `docs/plan.md` says what's next, and what's only half built.
- `sim/` holds all the rules, and never prints, reads input, or uses unseeded randomness. `cmd/game/` is the real game (`mise run game`), and `cmd/play/` is the terminal (`mise run play`). Neither works out any rules of its own. They only get what the player knows, so never add anything hidden to the view. "Where the rules are" in `docs/rules.md` says which file does what.
- `assets/` ships next to the program, and is read when it starts. Never embed it.
- `assets/content/` has the cards, talents, items, adventurers, enemies, effects, auras, and dungeons, as Lua. Each file has one group of related things, with everything it needs, such as a talent with its cards and effects. Read `docs/content.md` before changing it, and "Where everything goes" in it before adding a file.
- `assets/look/` has the art. Most of it is made from the drawings in `docs/look/mockups/` by `mise run art`, so change those instead of the pictures. Cards' symbols and numbers are worked out from their Lua, never drawn or typed. Read `docs/look/building.md` before changing how anything looks.
- `assets/sound/` has the sounds and music, all made by `cmd/compose/` with `mise run sound`, so change that instead of the files. `docs/sound.md` explains it. A new monster needs a voice in `cmd/compose/voices.go`.
- The board only changes a fight by who's in it, and by giving out auras. Keep it that way, so combat never has to know about the board.
- When something depends on a condition, look for an aura's effect with `Has`, not where it came from. `docs/auras.md` explains why.
- `scenarios/whole-run-*.jsonl` are recorded runs. If one breaks and you meant to change the rules, replace it. "Recorded runs" in `docs/tech.md` says how. They don't measure balance, so ask the user to play instead of simulating it.
- **Headless first:** give every new rule a file in `scenarios/` that plays it and checks it. The format is in `docs/tech.md`. Run them with `mise run headless`.
- **The terminal comes first.** Anything you can do or see has to work in `mise run play` first. What the player knows belongs in `player/`, never in `cmd/game/` or `cmd/play/`. To look at something yourself, pipe commands in: `printf 'walk\nlook\n' | mise run play -- -seed 7`.
- **The same seed and commands always give the same run,** whichever client sent them.
- Run `mise run check` before calling anything done. It vets, lints, and tests. A hook also runs it when you finish. `mise run fix` fixes the formatting.
- **Keep the Go code clean:** fix every lint warning the check finds, whatever it's about, and even if it was there before your change. Fix the code instead of hiding the warning with `//nolint` or a change to `.golangci.yml`. If you think a warning is wrong, ask first. `mise run lint` runs only the linter.
- **Keep Go functions simple:** the linter allows a cognitive complexity of 7 or less, tests included. Bring it down by giving a nested block or a separate job its own well-named function. Don't change the order of checks, events, or random rolls to do it.
- Use Bun instead of Node.js if JavaScript tooling is ever needed.

Write game text in ISO 24495-1:2023 plain language

Respond in ISO 24495-1:2023 plain language
