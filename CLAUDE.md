# Knifedrop

Propose major design changes before editing. Only the user settles [Decided]. Label specific numbers and content [Example]. Check the principles in [DESIGN.md](DESIGN.md) when designing.

For a rule, start with a [scenario](docs/tech.md#runs-as-files) assertion, then the terminal, then graphics. Use [hooks and auras](docs/content.md) for behavior. Add general hooks when needed.

Never rely on the game's own content in a test, such as a card, talent or anything else in `assets/content/`. It changes all the time. Use [debug content](docs/tech.md#runs-as-files), which doesn't ship with the game, and add more if you need it. Only checks on the content itself, such as whether a card's text fits, should use the real thing.

Ask the user to play for balance. After intentional rule changes, [replace broken whole runs](docs/tech.md#recorded-runs) with fresh recordings ending the same way.

Run `mise run check`. Fix even pre-existing lint warnings in code. Ask before suppressing one. Use Bun for JavaScript. Use plain language (ISO 24495-1:2023) in game text and replies.
