// Run from the project root. Keep every profile and recording in a new
// directory, so successive runs can be compared without touching real saves.
import { $ } from "bun";
import assert from "node:assert/strict";
import { cp, mkdir, mkdtemp } from "node:fs/promises";

const baseline = Bun.argv[2] && await Bun.file(Bun.argv[2]).json();
await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/perf-");
console.log("Capturing", out);
await cp("assets/content", out + "/assets/content", { recursive: true });
await $`go run ./cmd/prepare ${out}/assets/look`;
await $`go build -o ${out}/game ./cmd/game`;

// Give the debug fixtures representative rigs without changing the game
// or the authored test content. Unmapped IDs keep the regular fallback.
for (const id of ["ogre", "marta", "rat", "giant_rat"]) {
  const path = out + "/assets/look/people/";
  await cp(path + id, path + "debug_" + id, { recursive: true });
}

const results = {};
// Track work as well as elapsed frame times. Vsync and catch-up updates
// can hide extra CPU cost, and the initial frame has no predecessor.
async function profile(name, start, moves) {
  const dir = out + "/" + name;
  await mkdir(dir);
  const replay = dir + "/start.jsonl", script = dir + "/moves";
  await Bun.write(replay, JSON.stringify(start) + "\n");
  await Bun.write(script, ["manual", "wait 1200", ...moves, "wait 800"].join("\n"));
  const prefix = dir + "/frames";
  await $`${out}/game -seed 1 -mute -dir ${dir} -replay ${replay} -script ${script} -probe ${prefix} -dots 1280`;
  const [header, ...lines] = (await Bun.file(prefix + ".csv").text()).trim().split("\n");
  const names = header.split(",");
  const rows = lines.slice(1).map(line => {
    const cells = line.split(",");
    return Object.fromEntries(names.map((key, i) => [key, cells[i]]));
  });
  assert(rows.length > 10 && rows[0].art, "missing samples or prepared artwork");
  const percentile = (values, p) => values.sort((a, b) => a - b)[Math.ceil(p * values.length) - 1];
  const peak = key => Math.max(...rows.map(r => +r[key]));
  results[name] = {
    frame99: percentile(rows.map(r => +r.frame), 0.99),
    work95: +percentile(rows.map(r => +r.update + +r.draw), 0.95).toFixed(2),
    peakTextures: peak("textureMB"), peakGPU: peak("gpuMB"),
    retainedTextures: +rows.at(-1).textureMB,
  };
  return rows;
}

// Force the busiest hand, simultaneous opponents, chained damage, a
// multi-hit attack, and a large collection of physical copies.
const setup = {
  seed: 1, hand: ["debug_three_hits", "debug_sweep", ...Array(6).fill("debug_hit")],
  draw: Array(30).fill(["debug_hit", "debug_block", "debug_sweep", "debug_three_hits"]).flat(),
  enemies: Array.from({ length: 6 }, (_, i) => ({ id: "debug_ogre", at: "r" + (i + 1), step: 1 })),
  always: ["debug_striker", "debug_guard", "debug_openings", "debug_follow_through"],
};
const fight = await profile("combat", { setup }, [
  "key D", "wait 1100", "key D", "wait 500",
  'play {"play":"debug_three_hits","at":"r2"}', 'play {"play":"debug_sweep","at":"r3"}',
  'play {"end":true}',
]);
assert(fight.some(r => +r.enemies === 6 && +r.panels > 0), "the deck did not open");

const lines = (await Bun.file("scenarios/whole-run-through-the-board.jsonl").text())
  .trim().split("\n").map(line => JSON.parse(line));
const commands = lines.filter(l => !l.run && !l.note && !l.expect);
const dungeon = await profile("dungeon", lines.find(l => l.run), commands.map(l => "line " + JSON.stringify(l) + "; dismiss"));
assert(dungeon.at(-1).scene === "end" && +dungeon.at(-1).panels === 0, "the dungeon did not finish");
assert(+dungeon.at(-1).cards === 0, "card faces survived the last flying card");
console.table(results);
await Bun.write(out + "/report.json", JSON.stringify(results, null, 2));

// Compare on the same hardware. Allow noise on very short frames and
// small textures, while flagging sustained increases and bigger stalls.
if (baseline) {
  for (const [name, metrics] of Object.entries(results)) {
    for (const [key, value] of Object.entries(metrics)) {
      const before = baseline[name][key];
      const margin = key === "frame99" ? 5 : key === "work95" ? 1 : 8;
      if (!(value <= before + Math.max(before * 0.25, margin))) {
        console.error(name, key, "regressed from", before, "to", value);
        process.exitCode = 1;
      }
    }
  }
}
