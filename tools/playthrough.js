// Run from the project root with a display. Each invocation owns a new
// directory. No client may open its normal player folder during this check.
import { $ } from "bun";
import { cp, mkdir, mkdtemp, readdir, copyFile, symlink } from "node:fs/promises";
import { resolve } from "node:path";
import assert from "node:assert/strict";

await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/run-");
console.log("Screens and disposable profiles", out);
const game = out + "/game";
await $`go build -o ${game} ./cmd/game`;
await $`go build -o ${out}/terminal ./cmd/terminal`;
// Both programs look beside themselves first, so they play the test pack
// with the game's own art. New content can't break these scripts.
await cp("testdata/core", out + "/assets/core", { recursive: true });

// Scripts go through the same buttons as a person. Check the recorded
// decision too so a missed click cannot count as a successful launch.
async function play(name, folder, decision, count, archived = false) {
  const dir = out + "/" + folder;
  const input = out + "/" + name + ".input";
  const script = await Bun.file("cmd/game/testdata/" + name + ".input").text();
  await Bun.write(input, script.replaceAll("dist/new/", out + "/"));
  await $`${game} -seed 7 -dir ${dir} -script ${input}`;
  const files = (await readdir(dir)).filter(file => file.startsWith("previous-"));
  if (archived) assert.equal(files.length, 1, "expected restart");
  const path = dir + "/" + (archived ? files[0] : "current.json");
  await $`${game} -verify ${path}`;
  const run = (await Bun.file(path).json()).Data;
  assert.equal(run.State.Decision, decision, name);
  assert.equal(run.Commands.length, count, name);
  if (archived) {
    const record = await Bun.file(dir + "/last-run.json").json();
    assert.deepEqual(record.Commands, run.Commands);
    assert.deepEqual(record.Start, run.Start);
  }
  return { path, run };
}

// These don't share a profile with the long run, so play them next to it.
async function borrowed() {
  const loan = await play("borrow", "loan", "fight", 3);
  const { Resting, Pool, Rolled } = loan.run.State.Combat;
  assert.ok(Pool.some((die) => die.ID === Resting));
  assert.ok(Rolled.length === 3 && Rolled.every((roll) => roll.Die.ID !== Resting));
}
const others = Promise.all([play("defeat", "loss", "defeat", 5, true).then(borrowed), paidPick()]);
others.catch(() => {}); // it's reported below, once the long run has stopped

await play("start", "win", "fight", 2);
const won = await play("escape", "win", "victory", 15, true);

// Only copy the earned profile. Exercise a new start and the shared
// Continue from the other client without replaying a player's save.
const dir = out + "/fresh";
await mkdir(dir);
await copyFile(out + "/win/chapters.json", dir + "/chapters.json");
const next = await play("vault", "fresh", "fight", 14);
assert.equal(next.run.Start.Chapter, "vault");
assert.equal(next.run.Start.Class, "shaman");
// The two rings and three identical Wolf cards are different copies.
// Leaving each comparison and reopening it must preserve the selection.
const hero = next.run.State.Hero;
const merged = next.run.Commands.filter(c => c.Action === "combine");
assert.equal(merged.length, 1);
assert.deepEqual(hero.Gear.map(g => g.Key), ["ring", "gauntlet"]);
assert(hero.Gear[0].ID > merged[0].Source && hero.Gear[0].ID > merged[0].Target);
assert.deepEqual(hero.Branches, { [hero.Deck[0].ID]: 1 });
// Turn the Wheel spends one charge. Inspecting the deck and cancelling
// Redraw afterwards must preserve the hand for the two-die play.
assert.equal(next.run.State.Combat.AbilityUses, 1);
assert.equal(next.run.State.Combat.Redrawn, false);
for (const action of ["buy", "combine", "upgrade", "ability", "play"]) {
  assert(next.run.Commands.some(c => c.Action === action), "missing " + action);
}
// The Vault script fills both sockets before aiming. A missed drop must
// not pass as a one-die attack on another card.
const pair = next.run.Commands.at(-1);
assert.equal(pair.Action, "play");
assert(pair.Roll && pair.Extra[0] && pair.Roll !== pair.Extra[0]);
assert.equal(pair.Extra[1], 0);
const before = await Bun.file(next.path).text();
const keys = out + "/continue.input";
await Bun.write(keys, "0\nq\n");
const terminal = await $`${out}/terminal -dir ${dir} < ${keys}`.quiet();
assert(terminal.text().includes("The Vault · Phase"));

// Load an isolated Lua variation with a copy of this executable. The
// paid pick and roll references must survive closing the window entirely.
async function paidPick() {
  const trial = out + "/pick";
  await mkdir(trial + "/assets/core", { recursive: true });
  // Only the skin is mutable in this trial. Leave the shipped art and
  // the other clients' layouts untouched while changing a saved choice.
  const looks = trial + "/assets/look";
  await mkdir(looks + "/ui", { recursive: true });
  for (const entry of await readdir("assets/look", { withFileTypes: true })) {
    if (entry.name === "ui") continue;
    await symlink(resolve("assets/look", entry.name), looks + "/" + entry.name, entry.isDirectory() ? "dir" : "file");
  }
  for (const file of await readdir("assets/look/ui")) {
    if (file !== "dialogues.lua") await copyFile("assets/look/ui/" + file, looks + "/ui/" + file);
  }
  const skin = await Bun.file("assets/look/ui/dialogues.lua").text();
  const draft = looks + "/ui/dialogues.lua";
  await Bun.write(draft, skin);
  const source = (await Bun.file("testdata/core/core.lua").text())
    .replace("damage=12", 'damage=4, reveal={"guard"}, thenblock=3, extradice=1')
    .replace("faces={1,2,3,4,5,6}", "faces={2,2,2,2,2,2}");
  await Bun.write(trial + "/assets/core/core.lua", source);
  await copyFile(game, trial + "/game");
  const binary = resolve(trial, "game");
  async function launch(name) {
    const keys = resolve("cmd/game/testdata/" + name + ".input");
    await $`${binary} -seed 7 -dir slot -script ${keys}`.cwd(trial);
    await $`${binary} -verify slot/current.json`.cwd(trial);
    return (await Bun.file(trial + "/slot/current.json").json()).Data;
  }
  const paid = await launch("pick");
  const offers = paid.State.Combat.Pending.Cards;
  assert.deepEqual(offers.map(x => x.Key), ["guard", "guard", "guard"]);
  assert.equal(new Set(offers.map(x => x.ID)).size, 3);
  assert.equal(paid.State.Combat.Pool.length, 5);
  // Resume into a different arrangement without touching the rules or
  // rebuilding. Picking the middle vertical option must keep its identity.
  await copyFile("cmd/game/testdata/dialogues.lua", draft);
  const kept = await launch("keep");
  assert.equal(kept.Commands.length, paid.Commands.length + 1);
  assert.equal(kept.Commands.at(-1).Action, "keep");
  assert.equal(kept.Commands.at(-1).Source, offers[1].ID);
  assert.equal(kept.State.Combat.Block, 3);
  assert.deepEqual(kept.State.Combat.Rolled, paid.State.Combat.Rolled);
}
await others;

// Nothing after a save may change it, and a finished run still replays.
assert.equal(await Bun.file(next.path).text(), before);
await $`${game} -verify ${next.path}`;
await $`${game} -verify ${won.path}`;
console.log("Playthrough and Continue passed.");
