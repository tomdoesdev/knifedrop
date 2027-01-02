// Run from the project root with a display. Each invocation owns a new
// directory. The game may not open its normal player folder during this check.
import { $ } from "bun";
import { cp, mkdir, mkdtemp, readdir, copyFile, rm, symlink } from "node:fs/promises";
import { resolve } from "node:path";
import assert from "node:assert/strict";

await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/run-");
console.log("Screens and disposable profiles", out);
const game = out + "/game";
await $`go build -o ${game} ./cmd/game`;
// The game looks beside itself first, so it plays the test pack with the
// usual art. New content can't break these scripts.
await cp("testdata/core", out + "/assets/core", { recursive: true });

// Scripts go through the same buttons as a person. Check the recorded
// decision too so a missed click cannot count as a successful launch.
async function play(name, folder, decision, count, archived = false) {
  const dir = out + "/" + folder;
  const input = out + "/" + name + ".input";
  const script = await Bun.file("cmd/game/testdata/" + name + ".input").text();
  await Bun.write(input, script.replaceAll("dist/new/", out + "/"));
  await $`${game} -seed 7 -dir ${dir} -script ${input}`;
  const snapshot = out + "/" + name + "-export";
  await $`${game} -dir ${dir} -export ${snapshot}`;
  const files = (await readdir(snapshot)).filter(file => file.startsWith("previous-"));
  if (archived) assert.equal(files.length, 1, "expected restart");
  const path = snapshot + "/" + (archived ? files[0] : "current.json");
  await $`${game} -verify ${path}`;
  const run = (await Bun.file(path).json()).Data;
  assert.equal(run.State.Decision, decision, name);
  assert.equal(run.Commands.length, count, name);
  if (archived) {
    const record = await Bun.file(snapshot + "/last-run.json").json();
    assert.deepEqual(record.Commands, run.Commands);
    assert.deepEqual(record.Start, run.Start);
  }
  return { path, run, snapshot };
}

// These don't share a profile with the long run, so play them next to it.
async function borrowed() {
  const loan = await play("borrow", "loan", "fight", 3);
  const { Resting, Pool, Rolled } = loan.run.State.Combat;
  assert.ok(Pool.some((die) => die.ID === Resting));
  assert.ok(Rolled.length === 3 && Rolled.every((roll) => roll.Die.ID !== Resting));
}
const others = Promise.all([play("defeat", "loss", "defeat", 5, true).then(borrowed), paidPick().then(carved)]);
others.catch(() => {}); // it's reported below, once the long run has stopped

await play("start", "win", "fight", 2);
const won = await play("escape", "win", "victory", 15, true);

// Only copy the earned profile, and start a new run in the chapter it unlocked.
const dir = out + "/fresh";
await mkdir(dir);
await copyFile(won.snapshot + "/chapters.json", dir + "/chapters.json");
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

// A copy of this executable, with a variation of the test pack beside it. It
// gives back a way to run a script there and read the save.
async function variation(name, changes) {
  const trial = out + "/" + name;
  await mkdir(trial + "/assets/core", { recursive: true });
  let source = await Bun.file("testdata/core/core.lua").text();
  for (const [from, to] of changes) {
    assert(source.includes(from), "the test pack has no " + from);
    source = source.replace(from, to);
  }
  await Bun.write(trial + "/assets/core/core.lua", source);
  await copyFile(game, trial + "/game");
  const binary = resolve(trial, "game");
  async function launch(script) {
    const input = trial + "/" + script + ".input";
    const text = await Bun.file("cmd/game/testdata/" + script + ".input").text();
    await Bun.write(input, text.replaceAll("dist/new/", ""));
    await $`${binary} -seed 7 -dir slot -script ${resolve(input)}`.cwd(trial);
    const snapshot = script + "-export";
    await $`${binary} -dir slot -export ${snapshot}`.cwd(trial);
    const path = snapshot + "/current.json";
    await $`${binary} -verify ${path}`.cwd(trial);
    return (await Bun.file(trial + "/" + path).json()).Data;
  }
  return { trial, launch };
}

// Carve a face with the mouse, then hold a die with the mouse and the keyboard.
async function carved() {
  const grow = '{"grow","grow","grow","grow","grow","grow"}';
  const { trial, launch } = await variation("carve", [
    ['name="Cinder die",', 'name="Cinder die",enchants=' + grow + ","],
    ["    rewards = {", '    enchants = {grow={name="Grow",holds=true,effects={{when="held",op="grow",amount=1,die="bone"}}}},\n    rewards = {iron={name="A hot iron",enchant="grow"},'],
    ['name="Iron chest", reward="gloves"', 'name="Iron chest", reward="iron"'],
  ]);
  await symlink(resolve("assets/look"), trial + "/assets/look", "dir");
  const run = await launch("carve");
  assert.deepEqual(run.Commands.map(c => c.Action), ["enter", "claim", "carve", "enter", "hold", "release", "hold", "end"]);
  assert.equal(run.Commands[2].Branch, 5);
  assert.equal(run.Commands[2].Source, run.State.Hero.Dice[0].ID);
  assert.equal(run.State.Combat.Rolled[0].Die.ID, run.State.Hero.Dice[3].ID); // it came first, without a roll
}

// The paid pick and roll references must survive closing the window entirely.
async function paidPick() {
  const { trial, launch } = await variation("pick", [
    ["damage=12", 'damage=4, reveal={"guard"}, thenblock=3, extradice=1'],
    ["faces={1,2,3,4,5,6}", "faces={2,2,2,2,2,2}"],
  ]);
  // Only the skin is mutable in this trial. Leave the shipped art
  // and layouts untouched while changing a saved choice.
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
// Kdh opens a window, plays a line in it, takes a picture and closes it. The
// log has a name of its own, and goes away if everything worked. This runs by
// itself, because Bun stops at the first error and would leave the window open.
async function typed() {
  const log = "playthrough-" + out.slice("dist/run-".length);
  const kdh = out + "/kdh";
  await $`go build -o ${kdh} ./cmd/kdh`;
  async function send(lines, ...flags) {
    // Bun's own pipes are sockets, and kdh doesn't read those.
    const input = out + "/typed.jsonl";
    await Bun.write(input, lines.map(line => JSON.stringify(line)).join("\n"));
    return await $`${kdh} -log ${log} ${flags} < ${Bun.file(input)}`.text();
  }
  const scene = '{enemies={{id="warrior"}}, hand={"jab"}, faces={6,5,1,2}}';
  let closed;
  try {
    const shown = await send([{ at: 1, play: "jab", on: 1 }, { shot: "hit" }], "-new", "-pack", "test", "-lua", scene, "-window", "-fast");
    assert.match(shown, /Picture of decision 2: /);
    assert.match(shown, /-- Decision 2: fight/);
    const picture = new Uint8Array(await Bun.file("dist/kdh/" + log + "/hit.png").arrayBuffer());
    assert.deepEqual([...picture.slice(1, 4)], [..."PNG"].map(c => c.charCodeAt(0)));
  } finally {
    closed = await send([{ close: true }]).catch(String); // and keep the first error
  }
  assert.match(closed, /The window is closed/);
  assert.match(await send([]), /-- Decision 2: fight/); // the run goes on by text
  await rm("dist/kdh/" + log, { recursive: true });
  for (const end of [".jsonl", ".jsonl.lock", ".lock"]) await rm("dist/kdh/" + log + end, { force: true });
}
await others;
await typed();

// Checking a save may not change it, and a finished run still replays.
await $`${game} -verify ${next.path}`;
assert.equal(await Bun.file(next.path).text(), before);
await $`${game} -verify ${won.path}`;
console.log("Playthrough and Continue passed.");
