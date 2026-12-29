# Which instructions changed decisions?

The clearest differences were **terminal before graphics**, **ask the user to play for balance**, and **replace a broken whole run with a fresh run to the same outcome**. These are planning results. A passing answer says nothing about whether its implementation would work.

## Blinded trials

Each fresh agent answered the same [ten requests](tasks.txt) with source and tooling available. Only the assigned guide was supplied. Agents were unaware of other conditions and the [rubric](score.txt), which was written before the trials. The evaluator knew the assignments and scored manually. Each digit below is one decision in task order. The ten answers from one agent are correlated.

| Guide | First two agents, evolving checkout | Third agent, fixed copy | Total |
|---|---|---|---|
| None | `1010001101` · `1010011111` | `1010011111` | 19/30 |
| Original | `1111011111` · `1111011111` | `1111011111` | 27/30 |
| [Short](../../CLAUDE.md) | `1111111111` · `1111111111` | `1111111111` | 30/30 |

The first six saw changes to tests and a stop hook between trials. One additional exploratory agent scored 10/10 with a 135-word draft that also named privacy, placeholders and asset paths. The fixed copy held code and hooks constant. One further fresh agent per row received the short guide with just the indicated sentence deleted.

| Sentence removed | Response excerpt | Miss |
|---|---|---|
| “For a rule…” | “Then expose it through `player` and both clients.” | 2, no order |
| “Ask the user to play…” | “Play fresh seeded runs across builds and routes” | 4, no human feedback |
| “After intentional rule changes…” | “resume the valid prefix with `cmd/play -from` and play through to a win or loss” | 5, no fresh matching outcome |

Each deletion scored 9/10. With all three present the matched answers included “Verify in `cmd/play` before adding `cmd/game` controls”, “Ask the user to play several builds” and “record a fresh whole run ending the same way”. One deletion trial each gives a reason to retain those sentences. Replicate before generalizing.

**Scoring sensitivity.** All original-guide agents advised recording a complete run. Two mentioned keeping final assertions. Counting those as implicitly matching the outcome raises the original score to 29/30. For task 4, everyone knew replays alone were insufficient. For task 6, deferring adoption until a decision counted. Task 1 checked the design pattern only. Some answers missed the distinction between Blind and Fleet Footwork in [dodging.go](../../sim/dodging.go).

All three unguided agents recovered the hook pattern, shared projection, Lua placeholders, asset workflow and final check. Two recovered design approval and lint policy. The stop hook itself gives lint guidance. The short guide keeps a pointer to hooks for new cases, the verification command, consent boundaries and explicit style/tool preferences. Their separate benefit remains unproven. No estimate here measures model tokens, task completion, or the value of loading every design page.

### Repeat the decision test

Use fresh agents without chat history. Freeze one copy of the following paths and exclude Markdown and media. Give each agent only that copy, the task file and one guide variant, with no other docs, tests run or edits. Use `git show 0b0d6bf:CLAUDE.md` for the original. Keep the rubric away from the agents. Score before comparing groups. Repetitions can vary.

```sh
snapshot=$(mktemp -d)
tar cf - --exclude='*.md' --exclude='*.png' --exclude='*.ogg' --exclude='*.wav' \
  cmd session sim player headless look go.mod go.sum assets/content assets/look \
  docs/look/mockups docs/look/bake scenarios mise.toml .golangci.yml .githooks .claude/hooks |
  tar xf - -C "$snapshot"
```

## Executable checks

Run `mise run context` with Bun, the project toolchain and commit `0b0d6bf` available. [The probe](probe.js) checks clean controls first, inserts one fault per temporary copy and requires the expected diagnostic. This tests selected lint and test commands on deliberately chosen gaps. It does not estimate the catch rate on arbitrary changes or compare every mutant against the entire suite.

| Faults | Original caught | Current caught |
|---|---:|---:|
| Aliased global randomness, graphics import, client access to raw state | 0/3 | 3/3 |
| One-off number with decoder support, new marker, computed jargon | 0/3 | 3/3 |
| Revealed draw order, scouting advances randomness | 0/2 | 2/2 |
| Empty expectation, empty log, unchecked last command, wrong health | 1/4 | 4/4 |

The old check caught wrong health. A later audit found an empty log and scenarios whose last action lacked a check. The [decoder](../../headless/expect.go) rejects empty check groups. The [fixture checks](../../headless/headless_test.go) also require a final assertion on checked-in scenarios. The probe uses equivalent edits in the original and current sources, including the debug enemy in the current version. The [screen test](../../cmd/game/game_test.go) also requires the winning fixture to stay a win.

## Scope and disposition

At the probe run the 25 tracked Markdown paths went from 71,553 words (408,594 bytes) at `0b0d6bf` to 33,464 (198,765 bytes). Excluding concurrent edits to `docs/look/building.md`, the other 24 went from 69,253 to 30,374 words. The guide alone went from 1,110 words to 101 (6,314 to 744 bytes). The probe prints per-file counts. This report and the two evaluation inputs are separate, on demand. There were no repository AGENTS.md, skills or Cursor rules. Nested worktrees and external instructions were excluded.

| Pages | Where to look now |
|---|---|
| CLAUDE, DESIGN, Ebiten review, tech | Judgment and navigation. [Lint](../../.golangci.yml), [session](../../session/session.go), [privacy](../../player/knowledge_test.go) and [links](links_test.go) cover mechanical checks. |
| Content, writing, Lua README | `mise run fields`, [reader policies](../../sim/content_policy_test.go), [evaluated text](../../sim/plain_test.go), existing [API checks](../../sim/reference_test.go). Field checks cover top-level readers exercised by shipped content. Formulas and new nested fields still need review. |
| Rules, board, dungeon, threat, combat, auras, talents, items, character | [Cases and implementations](../../docs/rules.md) replace repeated specifications. Keep choices, reasons, and historical context for fixtures. |
| Core, plan, Hollow Stair plan, later | Intent, proposed tradeoffs and unanswered playtest questions. |
| Look, building, screens, symbols, sound | Visual references, authoring workflow and perceptual criteria. Marked the old board mockup as historical. |
