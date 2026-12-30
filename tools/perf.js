// Run from the project root. Keep every profile and recording in a new
// directory, so successive runs can be compared without touching real saves.
import { $ } from "bun";
import assert from "node:assert/strict";
import { cp, mkdir, mkdtemp, readdir } from "node:fs/promises";

const core = Bun.argv[2] === "--core";
const previous = Bun.argv[core ? 3 : 2];
const baseline = previous && await Bun.file(previous).json();
await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/perf-");
console.log("Capturing", out);
const results = {};
if (core) {
  await captureCore();
} else {
  await captureOriginal();
}

async function captureOriginal() {
  await cp("assets/content", out + "/assets/content", { recursive: true });
  await $`go run ./tools/prepare ${out}/assets/look`;
  await $`go build -o ${out}/game ./cmd/game`;

  // Give the debug fixtures representative rigs without changing the game
  // or the authored test content. Unmapped IDs keep the regular fallback.
  for (const id of ["ogre", "marta", "rat", "giant_rat"]) {
    const path = out + "/assets/look/people/";
    await cp(path + id, path + "debug_" + id, { recursive: true });
  }

  await checkOriginal();
}

// Track work as well as elapsed frame times. Vsync and catch-up updates
// can hide extra CPU cost, and the initial frame has no predecessor.
async function profile(name, start, moves) {
  const dir = out + "/" + name;
  await mkdir(dir);
  const replay = dir + "/start.jsonl", script = dir + "/moves";
  await Bun.write(replay, JSON.stringify(start) + "\n");
  await Bun.write(script, ["wait 1200", ...moves, "wait 800"].join("\n"));
  const prefix = dir + "/frames";
  await $`${out}/game -seed 1 -mute -dir ${dir} -replay ${replay} -script ${script} -probe ${prefix} -dots 1280`;
  return samples(name, prefix);
}

async function samples(name, prefix) {
  const [header, ...lines] = (await Bun.file(prefix + ".csv").text()).trim().split("\n");
  const names = header.split(",");
  const rows = lines.slice(1).map(line => {
    const cells = line.split(",");
    return Object.fromEntries(names.map((key, i) => [key, cells[i]]));
  });
  assert(rows.length > 10 && (core ? rows.some(r => +r.art > 0) : rows[0].art), "missing samples or prepared artwork");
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

// Exercise the same public inputs as the playthrough without screenshot
// readbacks. Keep the workloads separate from the legacy debug fixtures.
async function captureCore() {
  await $`go build -o ${out}/core ./cmd/rebuild`;
  const dir = out + "/run";
  for (const key of ["start", "escape", "vault"]) {
    const name = "core-" + key;
    const prefix = out + "/" + name;
    let inputs = (await Bun.file("cmd/rebuild/testdata/" + key + ".input").text())
      .replace(/^shot .*$/gm, "");
    let folder = dir;
    if (key === "start") {
      inputs = inputs.replace("wait 1840", "wait 1840; key D; wait 1100; key Escape; wait 500");
    } else if (key === "vault") {
      folder = out + "/second";
      await mkdir(folder);
      await cp(dir + "/chapters.json", folder + "/chapters.json");
    }
    await Bun.write(prefix + ".input", inputs);
    await $`${out}/core -seed 7 -script ${prefix}.input -dir ${folder} -probe ${prefix}`;
    const rows = await samples(name, prefix);
    assert(rows.some(r => r.scene === "fight"), name + " did not reach combat");
    if (key === "escape") assert(rows.some(r => r.scene === "victory"), "missing win");
    if (key === "vault") assert(rows.some(r => +r.enemies === 3), "missing team");
    if (key === "start") {
      const opened = rows.findIndex(r => +r.panels);
      assert(opened >= 0, "missing deck");
      results[name].openFrame = +rows[opened + 1].frame;
    }
  }
}

async function checkOriginal() {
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

  const lines = (await Bun.file("scenarios/whole-run-three-stacks.jsonl").text())
    .trim().split("\n").map(line => JSON.parse(line));
  const commands = lines.filter(l => !l.run && !l.note && !l.expect);
  const dungeon = await profile("dungeon", lines.find(l => l.run), commands.map(l => "line " + JSON.stringify(l) + "; dismiss"));
  assert(dungeon.at(-1).scene === "end" && +dungeon.at(-1).panels === 0, "the dungeon did not finish");
  assert(+dungeon.at(-1).cards === 0, "card faces survived the last flying card");
  // The deck groups duplicates. Exercise the cache with distinct faces and
  // actual textures, all confined to the temporary copy of the artwork.
  const deck = [
    "hit", "far_hit", "loud_hit", "dear_hit", "three_hits", "sweep", "small_sweep", "delay_hit",
    "stun_hit", "small_stun_hit", "weaken_hit", "push_hit", "near_push_hit", "push_block",
    "pull_hit", "chain_hit", "finisher", "delay", "blind", "weaken", "swap", "block", "big_block",
    "huge_block", "protect", "stop_hit", "retain", "expend", "draw", "set_up", "heal", "stand",
  ].map(id => "debug_" + id);
  const path = out + "/assets/look/cards/";
  const art = (await readdir(path)).filter(name => name.endsWith(".rgba")).sort();
  for (const [i, id] of deck.entries()) await cp(path + art[i % art.length], path + id + ".rgba");
  const grid = await profile("deck", { setup: { ...setup, draw: deck } }, [
    "key D", "wait 1100", "key D", "wait 500", "key D", "wait 800", "key D",
  ]);
  // A single slow opening can disappear below p99. The frame interval
  // following the first draw includes the GPU work for that draw.
  const opened = grid.findIndex(r => +r.panels);
  assert(opened >= 0 && +grid[opened].cards >= deck.length, "not all distinct faces were drawn");
  results.deck.openFrame = +grid[opened + 1].frame;
}
console.table(results);
await Bun.write(out + "/report.json", JSON.stringify(results, null, 2));

// Compare on the same hardware. Allow noise on very short frames and
// small textures, while flagging sustained increases and bigger stalls.
if (baseline) {
  for (const [name, metrics] of Object.entries(results)) {
    if (!baseline[name]) {
      if (core) throw new Error("Expected a Core baseline for " + name);
      console.warn("Missing baseline for", name);
      continue;
    }
    for (const [key, value] of Object.entries(metrics)) {
      const before = baseline[name][key];
      const margin = key === "frame99" || key === "openFrame" ? 5 : key === "work95" ? 1 : 8;
      if (!(value <= before + Math.max(before * 0.25, margin))) {
        console.error(name, key, "regressed from", before, "to", value);
        process.exitCode = 1;
      }
    }
  }
}
