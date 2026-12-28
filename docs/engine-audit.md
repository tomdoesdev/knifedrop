# Engine implementation audit

The [proposal](engine-proposal.md) describes the original problems. This review compares it with the engine at `713f7a9` on `codex/knifedrop-engine`. The proposal stays unchanged so a later review can use the same baseline.

## What changed

| Proposal | Already in place at the start of this audit | Gaps closed in this pass |
|---|---|---|
| 2. Predictions | [One resolver](../sim/forecast.go) handles play and prediction. It measures a play before a forced turn and hides unknown draws. A graphical frame defers extra targets until inspection. | [Hand previews](../player/view.go) share the ordered targets and snapshot. The resolver reserves space for impacts and end-turn events. Descriptions follow the physical card number. |
| 3. Auras and resolution | Effects have a holder, source, strength and lifetime. The resolver tracks nested triggers and reports loops. | [Modifiers, reactions and interceptors](../sim/moments.go) share eligibility and once-per-turn accounting. The winning interceptor reuses its checked condition. Trial traces identify damage stages, action, hit, effect, holder and source equipment. |
| 4. Lua | Lua authors content. Ordinary actions and modifier formulas compile at load time. Scripts handle exceptional rules. The old special card modification file is gone. | [Formula validation](../sim/action_options.go) uses the actual trigger and target context. No shipped card, enemy, Aura or animation definition changed. |
| 5. Catalog ownership | Every run and builder trial binds a catalog. Independent catalogs can define the same ID differently. | [Public lookups](../sim/catalog.go) detach nested slices and equipment. Dealt monster teams belong to their encounter. Internal simulation reads still borrow the compiled definitions. |
| 6. Fight lifetime | [Fight state](../sim/fight.go) survives turns. The resolver and its attack and reaction contexts end with the command. | Forecasts and copies start without their caller’s trace or partial play. A forced turn cannot add targets to the preceding card. |
| 7. Playback | [Flat events](../sim/event.go) carry action, parent and hit IDs. A planner schedules a [timeline](../cmd/game/timeline.go) for normal or skipped playback. | [Play results](../sim/playing.go) capture aim, direct effects and defeats per swing. Impacts carry health and block totals. Playback follows the actual card copy for fallback moves and sound. Timing stays in the client. |
| 8. Scenes and panels | [Scenes](../cmd/game/scenes.go), a [panel stack](../cmd/game/panels.go) and [widgets](../cmd/game/widgets.go) handle screens and input. | Screens receive scoped UI state and controls. A combat scene owns its hand. Cards already flying finish their animations. Run changes retire old controls, log state and dialogs. |
| 9. Rendering | The gallery retires old art and limits inactive textures. [Prepared art](../internal/picture/picture.go) includes premultiplied pixels and reduced sizes. | The artwork build records opaque backdrops. [Card grids](../cmd/game/cards.go) reuse a full-size work surface and retain reduced faces. Spare cache slots fill one face per frame. HUD, map and log layout refresh with their inputs. The benchmark exercises 32 distinct faces and measures the first opening separately. |
| 10. Commands and events | [Registered handlers](../sim/command.go) accept typed choices. Explicit command numbers preserve the recording format. Stray arguments are rejected. | Sessions validate once and freeze the accepted selection before writing it. Combat results now group move, impact and play data. The wire command and ordered event list remain simple Go values. |
| 11. Saves and recordings | Layout, simulation, compiled content and presentation have separate revisions. Format 25 upgrades to 26. | [Saved actions](../sim/save.go) and [recordings](../headless/setup.go) share the same content check. Stamped recordings fail before the opening deal if rules or gameplay differ. Only the known equivalent Aura rewrite migrates between gameplay hashes. |
| 12. Authoring | [Operation metadata](../sim/action_spec.go) connects the Lua loader, signs, descriptions and pricing. | The builder uses the same trigger, formula and argument options. [Coverage tests](../cmd/cards/action_options_test.go) require a form or an explicit exclusion. The card, fragment and Aura forms handle 48 of 53 operations. Enemy plans, effects on other monsters and end-of-fight retention remain authored in Lua. |

## Verification on this worktree

Against `713f7a9`, all 440 scenario summaries and the entire budget report matched. A temporary Go overlay exposed each replay step to the comparison tool. The serialized player view matched at all 2,464 checkpoints, including predictions. The browser suite saved and reopened authored content. The Mac builder signature and both release archives verified.

The two scripted animation sequences cover hovering, repeated hits, a finisher, a sweep, an Aura and the enemy turn. Across all 22 captures, the maximum absolute difference from the `9fb2c16` reference was one level per 8-bit channel.

These are samples on Apple M3 at 1280 pixels with display sync. Frame times are milliseconds. GPU use is the peak reported by Ebitengine in MiB.

| Workload | Frame p99 before → after | Update + draw p95 before → after | GPU before → after |
|---|---:|---:|---:|
| Six enemies and full hand | 19.53 → 22.09 | 1.68 → 1.77 | 191.2 → 185.2 |
| Accelerated dungeon | 118.17 → 40.06 | 5.04 → 5.38 | 406.6 → 349.6 |
| Deck with 32 faces | 19.48 → 19.67 | 1.22 → 1.77 | 337.6 → 275.6 |

The first deck draw took 70.00 ms before and 16.81 ms after, measured to the next frame. Preparing faces earlier adds some work to preceding frames. The final run passed the thresholds. Earlier runs flagged the deck at 25.13 ms before sharing the drawing surface and combat at 24.59 ms with prefetching. Startup and transition spikes vary enough that a single run cannot establish a sustained FPS change.

## How to verify sections 13–15

The package sketches describe responsibilities. The existing Go packages implement them directly. Go owns turns, damage and movement. Lua defines content and visual choices. Auras carry attached effects. Ebitengine owns drawing. No extra framework or simulation worker is required.

- Run `mise run check` and `go test -race ./...`. The original regressions are covered by `TestPreviewIncludesMovementReactions`, `TestRepeatSourceAndSwingIdentity` and `TestCombatReplayOwnsCommands`. [Combat results](../sim/result_test.go) and [client tests](../cmd/game/game_test.go) cover multiple enemies with the same name, block at impact and new hands between fights.
- Compare `mise run headless` and `mise run budget` against the baseline. Run `mise run cards-ui` to author, save and reopen content in a temporary project.
- The local archive `dist/animation-reference-9fb2c16.zip` holds the timed inputs and 22 reference frames. Its capture recipe fixes particle randomness and turns off shake for comparison. The shipping game keeps its normal randomness.
- Run the [profiling procedure](tech.md) on the same hardware for both builds. Use `go test -run '^$' -bench 'Benchmark(Frame|FullHandPreview|RuleForecast)' -benchmem ./player ./sim` for the idle hand, full hand and Aura forecasts.
- Run `mise run build` for the Windows x64 and universal macOS packages. Rebuild the client and prepared artwork together when the texture format changes.

The remaining release check is a real low-end machine. This worktree was exercised on Apple M3. A lower render resolution and a cross-build cannot establish frame pacing on another GPU.
