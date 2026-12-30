// Run from the project root with a display. Each invocation owns a new
// directory. No client may open its normal player folder during this check.
import { $ } from "bun";
import { mkdir, mkdtemp, readdir, copyFile } from "node:fs/promises";
import assert from "node:assert/strict";

await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/core-run-");
console.log("Screens and disposable profiles", out);
const game = out + "/core";
await $`go build -o ${game} ./cmd/rebuild`;
await $`go build -o ${out}/terminal ./cmd/terminal`;
await $`go build -o ${out}/original ./cmd/game`;

// Scripts go through the same buttons as a person. Check the recorded
// decision too so a missed click cannot count as a successful launch.
async function play(name, folder, decision, count, archived = false) {
  const dir = out + "/" + folder;
  const input = out + "/" + name + ".input";
  const script = await Bun.file("cmd/rebuild/testdata/" + name + ".input").text();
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

await play("start", "win", "fight", 2);
const won = await play("escape", "win", "victory", 15, true);
await play("defeat", "loss", "defeat", 5, true);
const loan = await play("borrow", "loan", "fight", 3);
assert.equal(loan.run.State.Combat.Repaying, true);
assert.equal(loan.run.State.Combat.Rolled.length, 3);

// Only copy the earned profile. Exercise a new start and the shared
// Continue from the other client without replaying a player's save.
const dir = out + "/fresh";
await mkdir(dir);
await copyFile(out + "/win/chapters.json", dir + "/chapters.json");
const next = await play("vault", "fresh", "fight", 13);
assert.equal(next.run.Start.Chapter, "vault");
assert.equal(next.run.Start.Class, "shaman");
for (const action of ["buy", "combine", "upgrade", "play"]) {
  assert(next.run.Commands.some(c => c.Action === action), "missing " + action);
}
const before = await Bun.file(next.path).text();
const keys = out + "/continue.input";
await Bun.write(keys, "0\nq\n");
const terminal = await $`${out}/terminal -dir ${dir} < ${keys}`.quiet();
assert(terminal.text().includes("The Vault · Phase"));

// Start the original engine again, with a real legacy character and a
// separate profile. Recheck both the active and finished Core decisions.
const script = out + "/original.input";
await Bun.write(script, "wait 1500\nshot " + out + "/original.png\nwait 200\n");
await $`${out}/original -seed 7 -as pip -mute -dir ${out}/legacy -script ${script}`;
assert(await Bun.file(out + "/original.png").exists());
assert.equal(await Bun.file(next.path).text(), before);
await $`${game} -verify ${next.path}`;
await $`${game} -verify ${won.path}`;
console.log("Core playthrough, Continue and return to original passed.");
