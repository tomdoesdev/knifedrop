# Moving player progress to SQLite

**Implementation and release checklist.** Knifedrop uses schema 1 with the existing engine format. For players, see [saving, exporting and recovering progress](tech.md#saves-and-recordings). The [release results](#release-results) cover the first import, recovery, upgrades and performance.

The standalone editor and its Wails dependency have been removed. The layout preview, KDH, shared scene loader and Lua reference generator remain. The [session](../session/slot.go) owns player progress, with [legacy import](../session/legacy.go), [transactional writes](../session/store.go), [schema upgrades](../session/schema.go) and [read-only export](../session/database.go).

## What success looks like

After a crash during a winning move, the next launch sees either the previous decision or the victory with its recording and chapter unlock together. The player never pays twice. A second window cannot replace newer progress. A database upgrade alone never costs a player a run.

The former session wrote a full pending move, published several files and removed the journal. In a reproduced failure, a second session finished the save. The first saw a missing journal, reported a conflict and stayed in Retry even though the snapshots were identical. A single database transaction removes that intermediate state. SQLite provides [atomic transactions](https://www.sqlite.org/transactional.html). The application still has to recognize a stale choice.

## Where state belongs

| State | Owner and reason |
| --- | --- |
| Active or finished checkpoint, last completed recording, chapter access, abandoned runs and recovery copies | One SQLite database per existing save directory. These records must agree after every decision. |
| Current pending move | Resolve it once during import. SQLite takes over journaling after that. |
| Rules, hidden state, random streams, exact commands and checksums | Keep the [engine's JSON envelope](../engine/internal/run/record.go) as exact bytes in a BLOB. Continue calls Restore directly. Verification can independently replay the recording. |
| KDH logs, test cases and copied saves | Keep portable JSON and JSONL. [KDH](../internal/play/log.go) plays a copy and must never open a player's live profile. |
| Studio and authored content | Retire the standalone editor in phase 0. Leave its last-project preference and tab drafts alone. Keep editable Lua files on disk and retain file conflict checks for KDH. |
| Input, animation, screenshots, build assets, metrics and window coordination | Keep transient state in memory and generated files in their existing locations. |

Keep [session.Home](../session/places.go), the packaged Mac location and isolated `-dir` profiles. Place `progress.sqlite3` in the selected directory. Target local filesystems and keep profile permissions private. Keep the existing per-format directories. Neither the database name nor the folder changes for a schema upgrade.

## Storage design

Keep SQL, the driver and migration logic private to `session`. Use one concrete store with methods for reading a consistent profile, starting over, saving a decision and exporting a copy. Keep [the engine](../engine/internal/run/run.go) and the UI free of SQL. Avoid a second production backend, an ORM and a table for every game object.

| First schema | Invariant |
| --- | --- |
| `slot(id, revision, checkpoint, last_run)` | One row with a fixed key. A new profile can have no checkpoint. Advance the revision on every progress change, including a restart with the same seed. Keep the last recording when starting again. |
| `chapters(key)` | One row per earned chapter. Insert once. Defeat and restart preserve access. |
| `archive(id, kind, source, payload)` | Preserve exact prior runs, rejected imports and damaged data, including names and empty files. Give each entry a stable export ID. |
| `recent(revision, checkpoint)` | Bound automatic recovery copies separately from permanent archives. Keep two previous validated decisions from the active run. Clear these on restart or completion so recovery cannot undo a loss. |

Keep the existing full command history inside each checkpoint. Only add the separate last-run payload on completion. Measure long histories before considering incremental command storage. A recovery copy in the same database helps with a bad payload. It cannot recover a damaged database file. Keep a separate verified backup before schema upgrades and support explicit exports.

### Starting, playing and recovering

1. **Open.** Check database identity and schema before reading progress. Load the slot and chapters together in a short read transaction. Restore and validate the checkpoint in the engine. Only an unfinished compatible run offers Continue. Close database handles on exit, failed initialization and profile replacement, including in tests.
2. **Prepare.** Adapt the existing `Run.PlayRecorded` callback to deliver the candidate's serialized checkpoint and, on completion, the recording and unlock key. Compute these from the private candidate before publishing the move. The original callback exposed only bytes while the live run was still one decision behind. Reuse the existing commit path and avoid a second simulation or an extra restore on every move.
3. **Commit.** In one short write transaction, check the schema and conditionally update the slot where the revision matches the one read. Require exactly one affected row. Rotate recovery copies, update the last recording and insert an earned unlock as appropriate. On Start, archive the exact inspected checkpoint and install the new one together. Every write, including imported win completion and recovery, uses the same revision guard. Commit before updating the visible run, showing playback or announcing an unlock. A normal reopen of a finished run changes nothing.
4. **Handle errors.** A definite rollback leaves the live run, controls, history and random streams unchanged. Bound lock waits and give the player a retry for temporary contention. For a stale revision, offer reload. Never overwrite the newer save. For an uncertain commit, read back through a fresh connection before allowing another action. If the next revision and expected persisted outcome match, reconcile with that result. If the old revision remains, retry safely. Otherwise reload or report an unreadable save. Never repeat a confirmed move.
5. **Separate failure types.** Distinguish a locked database, disk or permission failure, incompatible rules, invalid checkpoint and damaged database. Preserve unreadable data. Offer recovery from a validated compatible copy explicitly. Never silently initialize an empty profile after a read error. Keep `-verify` available for diagnosis.

## First launch with existing JSON

This is a one-time data import, separate from upgrading an existing SQLite schema. Run it in the profile directory only. Read sources under the existing session lock to coordinate with legacy writers. Require old game windows to be closed for cutover. Their binaries cannot recognize a new storage format.

| Legacy input | Import rule |
| --- | --- |
| `current.json` | Preserve the bytes. Use engine validation to distinguish resumable, finished, incompatible and damaged snapshots. Missing and empty are distinct. |
| `pending.json` | Apply [the legacy recovery rules](../session/legacy.go) in memory. A valid next snapshot wins when its base matches or current already equals next. It may rescue missing or damaged current data. Keep displaced bytes. Archive a malformed or unrelated pending move and retain a good current save. Never replay the command. |
| `last-run.json` and `chapters.json` | Retain the recording and earned keys. Complete any interrupted compatible win once. Preserve an incompatible final checkpoint until its matching content returns, then finish outstanding effects idempotently. Do not grant unlocks by guessing from unknown content. |
| `previous-*.json` | Import every archive as opaque bytes with its source name, including malformed files. Ignore locks and temporary staging files. |
| Earlier format directories | Only a fresh default profile inherits the newest available earlier chapter profile, down to the currently supported oldest version. Check earlier SQLite profiles read-only before legacy JSON in that directory. Never import older runs or read the normal profile from a custom trial directory. |

Separate malformed data from filesystem read failures. Stop on unreadable sources or an invalid chapter profile without replacing progress. Preserve invalid recording bytes with a diagnostic. Parse legacy candidates without calling the old mutating recovery functions.

For a missing database, build a new database in a unique staging file in the same folder while holding the bootstrap lock. Create the schema, import records, verify archive counts, chapter keys and exact checkpoint bytes, and set the schema version in one transaction. Close cleanly in rollback journal mode and verify by reopening before installing the file. Recheck the destination under that lock and never overwrite an existing database. Concurrent launchers must use the winner. A crash before installation leaves only a disposable staging file. Original inputs stay intact. A recognized initialized database is authoritative even if the old files change. Never dual-write or silently fall back to stale files. Preserve the originals for rollback and support.

## How future database migrations work

Give three independent questions separate checks.

| Question | Authority | What a change means |
| --- | --- | --- |
| Can this binary read these tables? | SQLite `application_id` and `user_version` | Reject a foreign file. Upgrade older known schemas. A newer schema needs a newer binary. |
| Can this engine read the saved rules and state? | `engine.Format` | Keep today's versioned directories and chapter inheritance. No format bump for this storage move. |
| Does the run belong to this content? | Saved Core revision and engine validation | Preserve an incompatible save and explain why it cannot continue. A schema upgrade must never relabel old content. |

**One migration runner.** Use a small ordered list of numbered Go functions executing SQL on a supplied transaction. Put the SQL next to its tests. No external migration executable or embedded asset loader is needed. Use [SQLite's application-owned version field](https://www.sqlite.org/pragma.html#pragma_user_version). Do not edit SQLite's internal schema counter. Ship every supported step with the game. Once released, leave each step immutable and add the next number. Reject gaps or duplicates in tests.

**On open**

1. Inspect identity, version and expected tables before making changes. A new profile runs the same ordered migrations from zero, plus the one-time import, before its first commit. Only bootstrap a missing database under the session lock. Treat an unfamiliar database, an unexpectedly empty existing file, a missing required row or a newer version as a diagnostic. Preserve it. Never attempt a downgrade.
2. Before upgrading an existing profile, take a uniquely named, consistent [SQLite backup](https://www.sqlite.org/backup.html). Verify that it reopens and passes integrity checks. Stop if this fails or there is insufficient space. Record the source schema and revision. Never copy an open database with a plain file copy.
3. Begin an immediate transaction and compare the live identity, version and revision with the backup. If anything changed, roll back and retry from a fresh backup or use the already upgraded schema. Otherwise run all missing steps under that lock. Advance `user_version` after each successful step inside the transaction. Check table constraints, row counts, checkpoint bytes, archives and unlocks before committing. On any failure roll back the entire upgrade. After commit, reopen and verify. Every writer must reject a schema it no longer understands, including an older window left open during an upgrade.
4. Keep a verified pre-upgrade copy. To roll back after release, close all writers, preserve the new database, and restore the backup to a separate profile with the matching build. A backup predates later moves. Never silently discard them. For rollback to the JSON build, export a coherent snapshot to a fresh directory and verify it first. Untouched legacy files only contain progress from before cutover.

**Readers and upgrades.** Pair each migration with the queries that read its resulting layout. An index-only change can reuse the previous queries. A structural change needs queries that return the same logical fields in the same order. Retain the old readers for verified backups, skipped releases and read-only chapter inheritance. Update the current writer in the same release. New installations seed the original schema and run the numbered transformations before publication. Test both the fresh and upgrade paths with populated data.

**Example change.** To add an archive index in schema 2, append migration 2 and a test using a populated schema 1 database. Check that all payloads and the slot revision are unchanged, the index exists and the version is 2. Interrupt the upgrade before commit and verify version 1 reopens. Run again and verify a second open does no work. Exercise fresh install, skipped releases, unsupported future files, two upgraders and a failed backup. Use a test-only later migration for this exercise until a real second schema is needed.

## Delivery order

### Phase 0 · Retire the standalone Studio separately

Studio rejected split packs, including the game's own Core. Remove it in an isolated, reversible change before adding the database dependency. Git history keeps the editor available if it becomes useful later. No Studio preference migration is needed.

- Remove the standalone `cmd/studio` application, its web bundle, prices, app packaging and tests, `tools/lua-editor` and `tools/studio-ui.js`. Leave the player's local files, drafts, installed apps, authored Lua and art alone.
- Remove Studio tasks, its launch entry, hook path and lint exceptions. Review the Wails-specific macOS flags against the game build. Run `go mod tidy` and verify Wails and unused transitive dependencies disappear. Update current authoring, feature, gap, roadmap and development instructions. Preserve historical reports as history.
- Keep the game's independent `-ui-preview` and its tests. Its former `studio` field is the dialogue layout preview. Keep `engine/design.Open` for KDH and game tests, the schema generator for `tools/coreref`, and file locks for KDH. Check callers before removing trial-only helpers in `engine/design/study.go` or pricing metadata. Never drop similarly named gameplay prices.
- Verify a clean build of game and KDH, the generated reference, layout preview, test scenes and release targets. Record a fresh dependency and size baseline before adding SQLite. This phase can be reverted independently of the save change.

### Phase 1 · Protect behavior and prove the driver

Preserve [session tests](../session/slot_test.go), [paid picks](../session/pick_test.go) and [window behavior](../cmd/game/profile_test.go) as outcome tests. Turn legacy disk layouts into import fixtures using `testdata/core`. Pin the two-window retry reproduction and a genuinely newer competing move. Baseline save latency and size for short and long runs.

Prototype `database/sql` with [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite). Check its matching libc dependency, licences and the [actual release builds](../cmd/game/build.sh), especially Windows amd64 with cgo disabled and both Mac architectures. Use one connection per slot, a short busy timeout and explicit immediate write transactions. Start with rollback journaling in DELETE mode and [synchronous EXTRA](https://www.sqlite.org/pragma.html#pragma_synchronous). Verify the settings on every new connection. Use the transaction handle for all queries within a transaction so a second connection is never required. Benchmark actual disk commits before considering WAL. Check busy errors cannot freeze a frame indefinitely.

### Phase 2 · Build the store and migration runner

Implement the first schema, read-only exports, transaction operations, backups and migration tests. Keep the new store isolated from live profiles until the switch. Simulate two independent connections and separate processes on real temporary files. Test an interrupted initial creation, a failed schema step and a future version. Prove ordinary opens do not rewrite the slot.

### Phase 3 · Import and check parity

Implement the read-only legacy decoder. Exercise every row in the import table, including an interrupted unlock with changed Core, a damaged pending move, an empty profile, isolated trial folders and an unreadable file. Import twice and compare counts, bytes and warnings. Kill a test helper before and after commit and reopen. Verify that no input file changed.

### Phase 4 · Switch play and tools together

Connect the candidate callback and update [game initialization](../cmd/game/main.go), [input](../cmd/game/input.go) and [recovery](../cmd/game/recovery.go). Replace journal-specific Dirty and Retry handling with rollback, reload or reconciliation. Remove the production JSON writer and per-file publishing steps. Retain legacy reading only for import.

Add a headless export operation to the game command. Export current, last recording, chapter profile and requested archives from one consistent read into a new directory. It must not create, migrate or finish a profile. Keep existing JSON inputs for `game -verify` and `kdh -save`. Teach [playthrough](../tools/playthrough.js) and [performance checks](../tools/perf.js) to use those exports, including chapter-only transfers. Update [technical documentation](tech.md#saves-and-recordings), CLI examples and project guidance. Preview, KDH, trials and verification must never initialize player storage.

### Phase 5 · Release checks

Run `mise run check` and `mise exec -- go test -count=1 ./...` after each phase. At the switch and before release, also run `mise exec -- go test -race -count=1 ./...`, `mise exec -- go run ./cmd/kdh testdata/kdh/*.jsonl`, `mise run playthrough`, `mise run perf` and `mise run build`. Use disposable test profiles. Never use a developer's live saves.

- Crash before, during and after a decision, restart and winning commit. Prove each reopen yields exactly the old or new state, with no duplicate spending, lost unlock or repeated announcement.
- Test busy, disk full, denied access, lost acknowledgement, a damaged BLOB, damaged database, a stale reader, two distinct moves and a restart with the same seed. Verify a genuine conflict leaves the newer save unchanged.
- Compare exported bytes, replay results, hidden luck, borrowed dice, pending choices and archived runs against the original fixtures. Test a complete backup restore and a rollback rehearsal.
- Compare commit latency, frame stalls, file growth, process memory and binary size with phase 1. Ship only after reviewing regressions and confirming that no normal game action writes legacy JSON. Remove obsolete journal tests once their behavioral coverage has a new home.

## Release results

All six phases passed vet, lint and the full Go test suite, including an uncached run after each phase. The generated Lua reference matched, the module graph verified and all 25 KDH scenarios passed. Tests and playthroughs used disposable profiles. No live profile was opened for migration.

- **Failure boundaries.** [Process tests](../session/crash_test.go) exited before, during and after writing a decision, restart and win, between staging and publishing an import, and midway through a schema upgrade. Reopened profiles matched complete revisions, including archives and recovery rows. [Storage tests](../session/failure_test.go) induced a full SQLite database, read-only access, blocked commit, missing tables, foreign files and unreadable confirmation.
- **Two windows.** The first race run exposed a timeout between competing schema upgrades. Acquiring the upgrade lock now allows up to ten 50 ms waits. Ordinary moves retain one wait. The parallel upgrade and blocked commit tests passed 25 repetitions under the race detector. The full race suite passed at cutover and again on the final code.
- **Compatibility.** The graphical playthrough verified Continue, defeat, victory and chapter transfer. A build from before the switch produced byte-identical checkpoints for borrowed dice, a paid pick both before and after choosing, the new run after a restart and the second chapter. The archived victory, recording and chapter list also matched. Legacy files stayed unchanged and normal play wrote no new JSON.
- **Rollback.** The old build resumed a separately exported run. Both builds verified its replay and KDH read the copy. Checksums of the live test databases stayed unchanged across export. A test-only index migration also produced a backup that reopened in a fresh profile and accepted another decision.
- **Release targets.** Both ZIP files passed integrity checks and included matching SQLite notices. The ad hoc signed macOS app passed signature verification and launched on Apple silicon with an isolated profile. The Intel Mac slice and cgo-free Windows x64 executable were built and inspected only. Native runs on those two targets remain unverified.

### Local cost comparison

These observations are from one Apple M3 Mac. The baseline was the same game after Studio retirement, before adding SQLite. Decision times are medians of three 350 ms runs of [BenchmarkDecision](../session/decision_test.go) including simulation, serialization and disk commit. The two checkpoint sizes were unchanged at 3,904 and 65,810 bytes. Memory figures are medians of three process peaks per build with the same opening script.

| Measurement | Legacy JSON | SQLite |
|---|---:|---:|
| Decision at the start of a fight | 7.95 ms | 0.48 ms |
| Decision after 500 turns | 9.79 ms | 0.96 ms |
| Peak resident memory | 281.64 MiB | 285.89 MiB |
| Profile after opening script | 3,704 bytes | 32,768 bytes |
| Profile after victory and restart | 7,246 bytes | 45,056 bytes |
| Unstripped local game binary | 22.03 MiB | 28.08 MiB |
| Universal macOS ZIP | 95.23 MiB | 98.74 MiB |
| Windows x64 ZIP | 89.35 MiB | 91.13 MiB |

SQLite adds fixed file and binary overhead. The larger profile includes indexes and space for recovery. Only two prior decisions are retained and permanent archives still grow with restarts. The measurements support keeping full snapshots and rollback journaling. Storage figures exclude the untouched originals retained on migrated profiles, explicit exports and future upgrade backups.

### Frame measurements

The first cutover comparison passed. One final Vault run flagged 95th-percentile CPU work at 3.56 ms against a 2.43 ms baseline and a 3.43 ms limit. In that sample, 47 of the 54 frames at or above the cutoff spent more time drawing than updating. The 99th-percentile update time fell from 9.69 ms to 1.87 ms. Repeating the full check without changing the builds or thresholds passed. Peak texture and GPU memory were identical for each scene.

| Script | Baseline 99th-percentile frame | Final repeat | Baseline 95th-percentile CPU | Final repeat |
|---|---:|---:|---:|---:|
| Opening | 31.00 ms | 22.19 ms | 1.82 ms | 1.78 ms |
| Escape | 25.56 ms | 20.21 ms | 3.04 ms | 3.43 ms |
| Vault | 27.93 ms | 19.55 ms | 2.43 ms | 2.44 ms |

A follow-up alternated the original and final builds on the same Vault inputs. With three samples per build, median 95th-percentile CPU work rose from 2.10 to 2.44 ms, within the existing tolerance. Draw time varied across runs. Median 99th-percentile update time fell from 9.12 to 1.87 ms and median 99th-percentile frame time fell from 27.93 to 19.55 ms. The checkpoints were byte-identical. These samples show faster updates on this machine and leave some uncertainty about drawing cost.
