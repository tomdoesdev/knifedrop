# Knifedrop

Propose major design changes before editing. Only the user settles [Decided]. Label specific numbers and content [Example]. Check the principles in [DESIGN.md](DESIGN.md) when designing.

**Engine first.** Don’t design, balance or suggest classes, cards, items, enemies or fights until the user says so. The content in Core is a sample. Pages marked “Not now” can wait. When it’s time to balance, ask the user to play.

For a rule, start with an [engine test](docs/tech.md#testing-a-rule), then the terminal, then graphics. Use [hooks and auras](docs/content.md#effects-and-hooks) for behavior. Add general hooks when needed.

Never rely on the game's own content in a test, such as a card, class or anything else in `assets/core/`. It changes all the time. Give the test [its own Lua](docs/tech.md#testing-a-rule), which doesn't ship with the game. Only checks on the content itself, such as whether a card's text fits, should use the real thing.

After intentional rule changes, fix the [scripted runs](docs/tech.md#scripted-play) so that they end the same way.

Run `mise run check`. Fix even pre-existing lint warnings in code. Ask before suppressing one. Use Bun for JavaScript. Use plain language (ISO 24495-1:2023) in game text and replies.
