# Playable rebuild

Branch `codex/core-rebuild` starts at local main `f8000bb` after fetching origin (`8b6142d`). Both local design commits are included. Use [design](../DESIGN.md) for intent and [the roadmap](rebuild-merged.md) for context. This branch delivers a tiny graphical run. Leave the default game, packaging, existing scenarios, Studio and legacy saves alone.

## Reference and decisions

- Built and ran the original graphics with `-dir runs/reference` in this checkout. Reference frames live in `dist/reference` at 1280×720. Use `scenarios/stacks-start.jsonl`, key 2, drag the second die (173,893) onto Jab (1190,915), point at (700,510) then click. Positions are on the original 1920×1080 stage. The last die starts aiming immediately. Use `scenarios/whole-run-three-stacks.jsonl` for the ending.
- Retain independent piles and exact copy selection, visible plans, damage previews, drag or click payment, rolling and hand timing. Compare against reference frames and equivalent cases in the old scenarios.
- Use new expectations for portals, a reachable normal Camp, run-owned dice versus rolls, automatic equipment and individual upgrades. Retire stars, fragments, manual gear, the win quota and a forced boss at full threat.
- Keep experimental saves and captures under ignored `runs/` and `dist/` here. Reuse the art, puppets, fonts and drawing techniques. Keep the new command free of dependencies on sim, player, session and headless from the existing game.

## Progress


- Core pack loader and validation in place. Lua has no libraries or globals, capture-free named hooks run in fresh bounded VMs and return checked requests. The loader tests exercise unknown fields, list holes, captures and runaway hooks.

### First fight review

Seed 7, Wake up, key 2, drag (345,893) onto (580,910), point at and click (700,500). The marked die on Jab killed the first warrior and reduced the forecast from 14 to 7. Captured the aim, hit and result in `dist/new`. Fixed overlapping lethal text and a spurious zero during playback. Verified the first hit through the graphical controls. The rest of the run is still in progress.

Follow the action from `cmd/rebuild/input.go` to `engine/choices.go`, `run.go` and `combat.go`. Only the transaction pays, hits and processes reactions. `view.go` projects ordered snapshots for `cmd/rebuild/playback.go`. This is six files across two packages for the ordinary attack. Forecast uses the same transaction on an isolated copy and stops before another roll. A hook can request an existing operation, a new operation needs a validated Go handler. Kept one combat owner and removed a client assumption about choice order. The UI caches forecasts by exact command for one decision. Source and target IDs travel with each step. Next, prove replay of accepted commands and restore at the decision boundary.

- Added `engine/record.go` for exact replay and direct checkpoint restore and `continuation.go` for a paid reveal. With a Lua-only fixture, the second of two identical rolls pays, one temporary die is introduced and three choices appear. Restoring and choosing the second identical offer grants the correct copy and remaining block exactly once. Replayed state and next choices match. Engine tests and lint pass. Saves are private versioned local data, with a checksum for accidental damage.

- Implemented the full decision loop. A deterministic test player finishes and replays 32 seeds using legal choices and public forecasts. Also checked defeat, borrowed dice, immediate gear reactions, upgrades, table continuity and Camp. Sample assumptions include one Lantern and Hook per deal, one flip and one loan per turn, and a guaranteed Camp visible at the start of the final phase. Seed 7 opens with Event / Fight / Chest. The portal is behind the centre fight. The boss is under the right-hand fight after the portal. These are test observations, not authored paths.

- Completed the graphical loop with the actual keyboard and mouse controls. On seed 7, saved mid-fight, resumed after relaunch, flipped a die and finished with Haymaker. Collected the spark, took the portal, visited Camp, swapped the third stack, beat the King and restarted. The victory summary showed 42 health and two wins. Verified a separate defeat and restart by ending turns. Captures and records in `dist/new`, `runs/early` and `runs/loss`. Next, refine presentation and verify the final build at both sizes.

- Reviewed the six reference pairs. Corrected clipped card corners, attacks, the damage callout and the timing of intent changes. Added per-face carvings, deck pages, a legible Camp at full health and a clearer distinction between the preview and playback. The same seed 7 GUI route at 960×540 with audio enabled and 1280×720 produced identical recordings and checkpoints. Also exercised the left upgrade on the fourth deck copy, chest, gear, redraw and borrow.
- Ran one identical binary against a separate copy of Core in `dist/variant`. Changed the class, chapter, encounter, die faces and attack in Lua. Selected the second matching die, quit while three identical Guards were offered, relaunched, then kept the middle one. One card in discard, one temporary die, three block and four damage. No special command or interpreter state was needed. Next, expand regression checks and review state ownership.

### Second review

The hand used to duplicate the current branch on each deck entry. Storing it once per owned card means upgrades, play and preview always see the same choice. The combat roll now records a physical die and a face. Both the printed number and the displayed markings use the definition of that die. This changed the development checkpoint format. Older slots are preserved separately on a fresh start. New tests cover late hook failures, hidden futures, the immediate end of a fight, both Camp options, temporary dice, redraw and mid-fight upgrades. Coverage is above 92% in both rules packages.
