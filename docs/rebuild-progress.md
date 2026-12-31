# Playable engine rebuild

Launch the rebuild from the repository root with the [project toolchain](../mise.toml).

```sh
mise run rebuild -- -seed 7
```

Click **New run** to cycle through pairs of classes and unlocked chapters. **Wake up** starts a fresh run with the displayed pair. **Continue** restores the exact decision you left, including a fight or an outstanding choice. The default game remains `go run ./cmd/game`. See [design intent](../DESIGN.md) and the [broader roadmap](rebuild-merged.md) for the longer-term direction.

For a terminal game, run `mise run terminal -- -seed 7`. Choose an offered start or **0** to continue. Enter the number of a choice, **?** followed by its number for a combat forecast, or **q** to stop. The two clients share a profile. Use one at a time or give each a different `-dir`.

## Play a short run

- Pick a stack with a click or **1–3**. Passing a service discards it. To hold it, advance another pile. Hover over a belt icon for a short description. Select an item, press **Use** and choose a stack. Only a valid target spends a charge. **Esc** cancels. **L** then a stack lifts the card underneath for a closer look. Click anywhere to put it back. **Below** shows it again for free. **H** then a stack pulls the second card to the top, leaving the old top beneath it. After you collect a fight reward the defeated card burns away. Used chests and services lift away intact. Click or press **Space** to finish the animation. Finding the portal or boss leaves the decision to enter with you.
- Hover a square card in the fan to lift it and read the full effect. The coloured band shows its main effect. The sockets along its top edge show the required dice.
- Click an ordinary card to use the lowest legal total. Ties favour fewer dice, then fewer enchantments. An attack waits for a target. Point to preview and click to commit. Block resolves as soon as it’s paid. Choose each contribution to a charge card yourself.
- To pay by hand, pick a die first or drag it onto a card. Each socket needs a separate die. You can fill the remaining sockets by clicking the card, replace a die by dropping another on it, or click a seated die to take it back before targeting. **Right click** cancels.
- Hover a socket for its cost, a badge for the enchantment or a highlighted name such as **Ember** for its bonus. A badge follows the die onto the card. Hover an enemy to inspect its move, timing and break requirement. The red line marks this turn.
- Stripes show the health at risk. A skull in an enemy bar predicts a kill. A skull beside the incoming damage above your character warns that you’ll die if the turn plays out as shown.
- Drag a die to your class ability. Marta flips a die once per turn. Pip can advance a die one face four times per fight. The blue pips show the remaining uses.
- **Borrow** opens a view of your owned dice and their markings, including spent dice. Choosing one rolls it in the Borrow slot. The header shows how many dice you’ll get next turn. It sits out next turn and you cannot borrow again until the following turn. **Redraw** can replace specific cards or your whole hand once a fight. Rejected copies wait until you have drawn all available alternatives. **E** ends a turn. **Space** skips playback.
- Collect the prize after a fight. During combat your deck is read-only. Outside combat, press **D** or click **Upgrade** to spend one unit on one of two changes to one deck copy. You may save it for later. Equipment takes effect on acquisition. Inspect it with **E** at the table.
- The portal brings your build to the next phase. Camp lets you rest or forget a card. You can also return to the table and leave Camp available. Beat the boss to escape. Both endings offer another run. **Esc** cancels, closes a panel or opens the menu, including **Save & title**.

Run `mise run ui-preview` for a profile-free preview. The [Lua dialogue guide](dialogues.md) covers reloading layouts and themes, rewards, paid card choices, Camp, shops, bargains, Equipment, the deck and Blacksmith comparisons. Use **Tab** or the arrow keys to focus a button and **Enter** to activate it. You can move the mouse to switch back to pointing.

### Verified route on seed 7

Use `go run ./cmd/rebuild -seed 7` and choose **Wake up**. Other seeds can put the rooms and cards elsewhere.

1. Choose stack 2. Use the orange **Ember** die on **Jab** and aim at the first warrior. The forecast drops from 14 to 7 incoming. Click to defeat him. This is a good point to try **Save & title**, quit, relaunch and **Continue**.
2. Flip the leftmost 1 to 6. Spend it on **Haymaker** against the remaining warrior. Collect the upgrade and leave it unspent for this route.
3. Enter the portal on stack 2. Visit Camp on stack 1 and rest. The sample allows resting at full health. Use **L, 3** to find the King, **H, 3** to bring him forward, then **3** to enter.
4. Pay the leftmost 4 for Haymaker, target the King, then use the marked 1 on Guard. End the turn. The King deals 8 after block. On turn two, spend the 4 on Haymaker to win with **42 health**. Select **Wake up again** to start over.

### A second chapter

After defeating the King, return to the title screen. Select **Shaman · The Vault** and start fresh. On seed 7 open the middle bargain first. Take the ring, spend the coin with the trader on the left and inspect the other bargain at full threat. It now costs maximum health. At the Blacksmith, select **Compare** to see both ingredients and the result. Choose **Combine** to spend the displayed pair. Use the deck panel to upgrade one copy before facing the two defenders and archer. End a turn to see the shields form. Try changing the target or the pair of dice before committing.

## Follow one decision

The first graphical milestone was the paid Jab above. Its path is still short enough to trace across the client and engine.

1. [Input](../cmd/rebuild/input.go) looks up a command by its exact card, roll and target in the [legal choices](../engine/internal/run/choices.go). A roll has a different identity from its die. Equal numbers and repeated copies are safe to select independently.
2. [Run.PlayRecorded](../engine/internal/run/run.go) checks the decision number and complete command against the available choices. A [typed answer](../engine/internal/run/command.go) resolves on a draft. [Private facts](../engine/internal/run/facts.go) rebuild the accepted state, which must match the draft before publication. The session can refuse the recording before anything becomes visible. A rejection or failing hook discards all speculative work. Deal, draw, roll and offer randomness have separate saved streams.
3. [Combat](../engine/internal/fight/combat.go) pays once, applies the actual payment bonus and processes equipment in acquisition order. Only direct hits start a hit reaction. A reaction can deal damage without recursively triggering the same listener. [Forecast](../engine/internal/run/view.go) uses the same rules to answer what happens if you play and then end the turn. It stops at a new decision, hides future draws and leaves live randomness alone.
4. [Playback](../cmd/rebuild/playback.go) consumes ordered public steps with source, target and public frames. It can place a hit on the contact frame without reconstructing the game from the final health total. The engine has no window, disk or clock dependency.

The second review removed duplicated upgrade state. A branch lives once on the owned card ID. Combat piles reference copies. A roll carries a die reference and face index, so both the display and the rules read the same carvings. Dropping combat at any exit drops temporary dice and grants with it. The run keeps the hero and [three piles](../engine/internal/dungeon/table.go) throughout.

### Saving, continuing and replaying

The [shared session](../session/core/slot.go) records the next complete decision before publishing it and atomically replaces `runs/core-v6/current.json` after each accepted decision. A failed recording cancels the move. A failed checkpoint keeps the recorded decision available for retry or recovery, including a pending pick. Chapter access lives in a separate profile. Both clients share the new folder. With no new chapter profile yet, the default slot reads unlocked chapters from `runs/core-v5/chapters.json`, falling back to the version 4 profile if needed. The older checkpoint and recordings stay in their original folder and require the matching game version. Starting over archives the previous slot as `previous-*.json`. The last completed command recording is `last-run.json`. Use `-dir` for a separate slot. Save files contain private state. They are local files with corruption checks, and require a matching rules version and Core fingerprint.

[Restore](../engine/internal/run/record.go) reads a checkpoint directly. [A paid reveal](../engine/internal/fight/continuation.go) stores three distinct options and the work left to do. No suspended interpreter is needed. To independently check a checkpoint, including one waiting on a choice, run `go run ./cmd/rebuild -verify runs/core-v6/current.json`. This replays the embedded recording through ordinary validation and compares the full serialized result without writing anything.

### Authoring Core

The required [pack](../assets/core/core.lua) loads from disk on launch. Studio’s **Core** page (`mise run cards`) can edit fields or the Lua source, validate a draft, try an encounter and compare deals. Start by varying a card’s effect, then check the forecast, trial and ordered effects. Inspect a rejected deal and the selected one’s sample paths. Saving a change updates the pack fingerprint. Test it in a separate folder. A previous save still needs its original pack and rules.

- [Fields, hooks and operations](core-reference.md) come from the same Go descriptions as the editor. Regenerate with `go run ./tools/coreref > docs/core-reference.md`. [Validation](../content/pack.go) checks references, costs, owners and legal chapter transitions.
- Put up to six [exploration items](../content/tool.go) in `belt` in display order. Each entry names a definition in `tools`. Set `name`, `text`, `art` (an icon under `assets/look/stacks/gear` without the extension), `charges` per phase and `action`. Use `peek` to inspect an unknown second card or `swap` to exchange the top two. Each copy spends independently. The [Lua example](../engine/internal/run/tool_test.go) reuses both effects with new items. Equipment in `gear` remains separate.
- A [class ability](../content/ability.go) specifies its name, text, optional hint, action (`flip` or `rotate`), number of `charges` and when they `refresh` (`turn` or `fight`). Its `cost` is one uncharged socket using the same rules as a card. It selects an eligible roll. The action returns the changed die and spends one charge. See the [Lua variation test](../engine/internal/run/ability_test.go).
- A cost can be `free`, `any`, `high`, `odd`, `even`, a face like `5`, a range like `2-4` or a mark such as `mark:ember`. Join up to three sockets with ` and `. Each needs a distinct roll. `charge:8` stores contributions on the chosen copy. `mark` with `bonus` rewards a particular payment. `ranks` restricts targets while `bonusranks` and `rankbonus` reward a legal target.
- Prefer a data effect such as `{when="played", op="block", amount=2}`. A named function receives one amount and requests an allowed operation. Use `aim=true` for a card whose script alone needs a target. The [reader](../content/read.go) denies globals, standard libraries and captured variables and limits instructions. Only trusted project content is in scope. There is no third-party mod loader or guarantee of safe execution of untrusted Lua.
- A phase supplies `cards` and three `opening` kinds. `limits` checks the resolved opening, including mystery outcomes. `variety` and `swaps` weight short sequences. Optional `spacing` rewards seeing an encounter again after a different fight on sampled paths to the exit. These are preferences. Access to the exit and a normal Camp before the boss follow from construction and legal commands.
- See the [extension test](../engine/internal/run/extension_test.go) for adding a class and a new chapter using existing rules. New engine operations require Go support. Studio’s partial scores omit unpriced effects and cost difficulty.

## Verification record

The branch started at local main `f8000bb`. Core uses the existing artwork, puppets and audio. Its commands depend on [engine](../engine/engine.go) and [content](../content/), independently of the original simulation. The [evidence guide](rebuild-checks.md) separates matched rules, new scenarios and retired behaviour.

```sh
mise run check
go test -race ./content ./engine/... ./session/core ./cmd/rebuild ./cmd/terminal ./headless
go test ./headless -run TestRetained -count=1
go run ./tools/compare scenarios/*.jsonl
mise run cards-ui
```

### Reproduce the graphical checks

With a display, run `mise run core-playthrough`. The [runner](../tools/core-playthrough.js) builds both graphical apps and the Core terminal in a new folder under `dist`. [Scripted controls](../cmd/rebuild/testdata/) drive real buttons, key presses and drag gestures. The check verifies these seed 7 checkpoints against exact replay.

| Sample | Expected result |
|---|---|
| Save the first fight, reopen and escape | 2 commands before Continue, 15 at victory, 42 health |
| End four turns without playing | Defeat after 5 commands |
| Select and borrow the fourth die | 3 rolls on the repayment turn |
| Start in the unlocked Vault | A fresh Shaman, two prices, shop, merge, branch, guard and two-die payment |
| Pay for a reveal in a disposable Lua variant | Save three lookalike offers and a fifth combat die, quit, switch from a centered row to a right-aligned column in Lua, reopen and double-click the middle offer. Verify that only its ID is kept, payment stands and the remaining block resolves once. |
| Change clients | Terminal Continue opens the same fight. Starting the original game separately leaves the Core save unchanged. Both active and winning checkpoints replay. |

Run `mise run perf` for the original game and `mise run perf -- --core` for Core. Repeat with the matching previous report as the final argument, on the same hardware. The fixtures differ. Compare each suite with its own earlier results. Screenshot readback is excluded from the timing runs. Core prepares saved combat art on the title screen. On the development Mac, drawing the first resumed fight frame fell from about 109 ms to 4–10 ms across repeated captures. Other frames varied enough to miss limits on some runs. Repeat measurements before a release decision.

## Scope and next steps

This is a small playable pack with two classes, two chapters and a shared boss. Sample choices include a normal Camp in the final opening, one Hook and Lantern per phase, one stock lot per shop, fixed recipes and a known sequence of threat effects. The solver compares twelve deals. It assumes fights can be won. Those choices demonstrate the rules without settling balance. The paid three-offer continuation supports keeping one card followed by block. It is exercised with test content. The deck stays read-only throughout combat, including pending choices. Outside combat you can use earned upgrades immediately. The sample tracks purchases and upgrades separately.

The original applications, save locations and release tasks remain available. Use `mise run game` to switch back. The rebuild has no automatic save conversion, no promise of parity for every old card and no platform release sign-off. Review the [comparison limits](rebuild-checks.md), play the sample and decide whether to switch the default separately. Leave content expansion and tuning for later.
