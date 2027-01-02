// Run from the project root. Keep every profile and recording in a new
// directory, so successive runs can be compared without touching real saves.
import { $ } from "bun";
import assert from "node:assert/strict";
import { cp, mkdir, mkdtemp } from "node:fs/promises";

const previous = Bun.argv[2];
const baseline = previous && await Bun.file(previous).json();
await mkdir("dist", { recursive: true });
const out = await mkdtemp("dist/perf-");
console.log("Capturing", out);
const results = {};
await capture();

// Track work as well as elapsed frame times. Vsync and catch-up updates
// can hide extra CPU cost, and the initial frame has no predecessor.
async function samples(name, prefix) {
  const [header, ...lines] = (await Bun.file(prefix + ".csv").text()).trim().split("\n");
  const names = header.split(",");
  const rows = lines.slice(1).map(line => {
    const cells = line.split(",");
    return Object.fromEntries(names.map((key, i) => [key, cells[i]]));
  });
  assert(rows.length > 10 && rows.some(r => +r.art > 0), "missing samples or artwork");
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
// readbacks.
async function capture() {
  await $`go build -o ${out}/game ./cmd/game`;
  // Always measure the test pack, so new content can't skew a comparison.
  await cp("testdata/core", out + "/assets/core", { recursive: true });
  const dir = out + "/run";
  for (const key of ["start", "escape", "vault"]) {
    const prefix = out + "/" + key;
    let inputs = (await Bun.file("cmd/game/testdata/" + key + ".input").text())
      .replace(/^shot .*$/gm, "");
    let folder = dir;
    if (key === "start") {
      inputs = inputs.replace("wait 1840", "wait 1840; do deck; wait 1100; do back; wait 500");
    } else if (key === "vault") {
      folder = out + "/second";
      await mkdir(folder);
      const snapshot = out + "/export";
      await $`${out}/game -dir ${dir} -export ${snapshot}`;
      await cp(snapshot + "/chapters.json", folder + "/chapters.json");
    }
    await Bun.write(prefix + ".input", inputs);
    await $`${out}/game -seed 7 -script ${prefix}.input -dir ${folder} -probe ${prefix}`;
    const rows = await samples(key, prefix);
    assert(rows.some(r => r.scene === "fight"), key + " did not reach combat");
    if (key === "escape") assert(rows.some(r => r.scene === "victory"), "missing win");
    if (key === "vault") assert(rows.some(r => +r.enemies === 3), "missing team");
    if (key === "start") {
      const opened = rows.findIndex(r => +r.panels);
      assert(opened >= 0, "missing deck");
      results[key].openFrame = +rows[opened + 1].frame;
    }
  }
}

console.table(results);
await Bun.write(out + "/report.json", JSON.stringify(results, null, 2));

// Compare on the same hardware. Allow noise on very short frames and
// small textures, while flagging sustained increases and bigger stalls.
if (baseline) {
  for (const [name, metrics] of Object.entries(results)) {
    if (!baseline[name]) throw new Error("Expected a baseline for " + name);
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
