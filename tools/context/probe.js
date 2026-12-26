// Compare the same targeted checks on two disposable trees. No source files
// in the checkout are written. A build error is never a successful detection.
import { cpSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"

const base = "0b0d6bf7203a492831d7f697b825132426dedfbc"
const paths = ["sim", "session", "headless", "player", "cmd/play", "go.mod", "go.sum",
  ".golangci.yml", "assets/content", "scenarios"]
const lint = ["golangci-lint", "run", "./sim", "./player", "./cmd/play"]
const tests = (pkg, names) => ["go", "test", "-count=1", "./" + pkg, "-run", names]
const content = tests("sim", "^TestContent(UsesHooks|IsInPlainLanguage|Mistakes)$")
const view = tests("player", "^Test(DrawOrderIsPrivate|ScoutingDoesNotPlay|ChoicesWork)$")
const scenarios = tests("headless", "^TestScenarios$")
const item = "assets/content/items/buckler.lua"

// Use valid, compiling changes. Even the flag mutant updates the decoder,
// since the stock unknown-field check already rejects a Lua-only mistake.
const probes = [
  ["aliased global RNG", lint, "seeded source", [
    ["sim/probe.go", "", 'package sim\n\nimport dice "math/rand/v2"\n\nfunc Probe() int { return dice.Int() }\n']]],
  ["graphics import", lint, "only cmd/game", [
    ["player/probe.go", "", 'package player\n\nimport "github.com/hajimehoshi/ebiten/v2"\n\ntype Probe = ebiten.Image\n']]],
  ["raw client state", lint, "use Session.View", [
    ["cmd/play/probe.go", "", 'package main\n\nimport "knifedrop/session"\n\nfunc Probe(s *session.Session) int { return s.Run.Health }\n']]],
  ["one-off number", content, "item.per_blow", [
    [item, "charges = 2", "charges = 2, per_blow = 1"],
    ["sim/content_items.go", 'd.need("cost", "auras")', 'd.need("cost", "auras")\n\td.number("per_blow", 1)']]],
  ["new marker", content, "probe: describe the behavior", [
    [item, "item {", 'effect { id = "probe", name = "Probe", marker = true, text = "Ready" }\nitem {']]],
  ["computed jargon", content, 'uses "HP"', [
    [item, 'text = "the first', 'text = "H" .. "P the first']]],
  ["draw order leak", view, "changing only the draw order", [
    ["player/view.go", "slices.Sort(ns)", "// reveal draw order"]]],
  ["scout spends RNG", view, "scouting changed play", [
    ["player/stair.go", "return aheadOf(r.Delve", "r.Delve.Rolled++\n\treturn aheadOf(r.Delve"]]],
  ["empty assertion", scenarios, "empty expect checks nothing", [
    ["scenarios/context-probe.jsonl", "", '{"start":{"seed":1}}\n{"expect":{}}\n']]],
  ["wrong health", scenarios, "health: got", [
    ["scenarios/context-probe.jsonl", "", '{"setup":{"seed":1,"enemies":[{"id":"rat","at":"r1"}]}}\n{"expect":{"health":999}}\n']]]
]

// A failed control or an unrelated failure invalidates the experiment.
function run(cwd, cmd, diagnostic) {
  const result = Bun.spawnSync(cmd, {cwd})
  const output = result.stdout.toString() + result.stderr.toString()
  if (result.exitCode === 0) return diagnostic ? false : result.stdout
  if (diagnostic && output.includes(diagnostic)) return true
  throw Error(cmd.join(" ") + "\n" + output)
}

// Restore only the private copies so each fault starts from a clean control.
function probe(dir, [, cmd, diagnostic, edits]) {
  const originals = new Map()
  try {
    for (const [file, from, to] of edits) {
      const target = join(dir, file)
      const text = existsSync(target) ? readFileSync(target, "utf8") : null
      if (from ? !text?.includes(from) : text !== null) throw Error("Probe needs updating for " + file)
      originals.set(target, text)
      writeFileSync(target, from ? text.replace(from, to) : to)
    }
    return run(dir, cmd, diagnostic)
  } finally {
    for (const [file, text] of originals) {
      if (text === null) rmSync(file)
      else writeFileSync(file, text)
    }
  }
}

// Export just the packages, tests and fixtures needed by these probes.
function measure(revision) {
  const dir = mkdtempSync(join(tmpdir(), "knifedrop-probe-"))
  try {
    if (revision) {
      const archive = join(dir, "base.tar")
      run(".", ["git", "archive", "-o", archive, revision, "--", ...paths])
      run(dir, ["tar", "-xf", archive])
    } else {
      for (const file of paths) cpSync(file, join(dir, file), {recursive:true})
    }
    for (const cmd of new Set(probes.map(p => p[1]))) run(dir, cmd)
    return probes.map(p => probe(dir, p))
  } finally {
    rmSync(dir, {recursive:true, force:true})
  }
}

// Compare the same pages on both sides. Keep the experiment's prompts,
// rubric and report separate from guidance a contributor might load.
function inventory() {
  const pages = run(".", ["git", "ls-tree", "-rz", "--name-only", base])
    .toString().split("\0").filter(file => file.endsWith(".md"))
  const count = data => [data.toString().match(/\S+/g)?.length ?? 0, data.length]
  const metrics = pages.map(file => [
    ...count(run(".", ["git", "show", base + ":" + file])),
    ...count(existsSync(file) ? readFileSync(file) : "")
  ])
  console.log("Page\tbase words\tbase bytes\tcurrent words\tcurrent bytes")
  for (const [i, file] of pages.entries()) console.log([file, ...metrics[i]].join("\t"))
  const totals = metrics.reduce((sum, row) => sum.map((n, i) => n + row[i]))
  console.log([pages.length + " pages", ...totals].join("\t"))
}

inventory()
const before = measure(base)
const after = measure(null)
console.log("Fault\t" + base.slice(0,7) + "\tworking tree")
for (const [i, [name]] of probes.entries()) {
  console.log([name, ...[before[i], after[i]].map(ok => ok ? "caught" : "missed")].join("\t"))
}
if (after.includes(false)) process.exitCode = 1
