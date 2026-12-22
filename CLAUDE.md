# Knifedrop

A 2D roguelite dungeon crawler where your gear is your deck. The design comes first. The only code is a combat prototype, on the `combat-prototype` branch.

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

## Working on the prototype

- Follow `docs/combat-prototype.md`. It has the exact rules, content, and build order. **All seven steps are built.**
- Keep prototype code on the `combat-prototype` branch, not `main`.
- `sim/` holds all the rules, and never prints, reads input, or uses unseeded randomness. `cmd/web/` is the page you play on (`mise run web`), and works out no rules of its own. It's only sent what the player knows, so never add anything hidden to its view. "Where the rules are" in `docs/combat-prototype.md` says which file does what.
- `sim/content/` has the cards, gear, items, adventurers, enemies, effects, auras, and the test dungeon, as Lua. Read `docs/content.md` before changing it. It also has the plan for moving the fights there. **Steps 1 to 4 are built.**
- When something depends on a condition or a carried item, look for an aura's effect with `Has`, not the item. Doors work this way too. `docs/auras.md` explains why.
- `bot/` plays runs by itself. After changing a number, run `mise run bot` before and after, and compare. It only imagines what a player could know, so never let it see hidden cards.
- **Headless first:** give every new rule a fight in `scenarios/` that plays it and checks it. The format is in `docs/tech.md`. Run them with `mise run headless`.
- Run `mise run check` before calling anything done.
- Use Bun instead of Node.js if JavaScript tooling is ever needed.
