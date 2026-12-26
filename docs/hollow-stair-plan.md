# Hollow Stair experiment

[Selection and pairing](board.md) are decided for this experiment. The original [five-row acceptance fixture](../scenarios/stair-fork.jsonl) now plays the three variations at the Chest fork, including undo and reload. [Pairing cases](../scenarios/stair-mixed-pairs.jsonl) and [journey tests](../sim/stair_test.go) cover mixed teams, interrupted payments, retained cards, guards and different board sizes.

## Still to evaluate

- Check a complete map-to-Keeper run with mouse and keyboard. On wide and tall boards, can players see the links, read the forecast and undo a pick? Try reduced motion and resize during a transition.
- [Idea] Try terrain as a visible opening aura for the next encounter. Watch whether players can still explain the forecast.
- The old placement system still supports headless regression fixtures. Retiring it would require migrating those scenarios together with room goals, adjacency, terrain challenges and their Lua hooks. Keep existing coverage until replacement cases pass.

## Playtest decisions still open

- Does the forced representative feel costly enough, especially when it buys a prize? Compare against the cost of holding it for another board.
- Do leading prizes and repeated prizes pay too much for a single easy fight? Check real gear and talent gains over a level.
- Is the warning about a Keeper interruption clear enough to justify losing the rest of a chosen line? Tune hand size, growth and threat together before widening the content pool.
