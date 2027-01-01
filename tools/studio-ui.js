// Run with mise run cards-ui. Each run owns its project and its home folder,
// so even a save cannot affect the designer's work.
import { chromium } from "playwright-core@1.65.2";
import { $ } from "bun";
import assert from "node:assert/strict";
import { cp, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

const dir = await mkdtemp(join(tmpdir(), "knifedrop-ui-"));
const pack = join(dir, "assets/core/core.lua");
let server, browser;
try {
  await cp("testdata/core", join(dir, "assets/core"), { recursive: true });
  await cp("cmd/studio/prices.lua", join(dir, "cmd/studio/prices.lua"));
  await mkdir(join(dir, "home"));
  const bin = join(dir, "studio");
  await $`go build -tags server -o ${bin} ./cmd/studio`;
  const socket = Bun.listen({ hostname: "127.0.0.1", port: 0, socket: { data() {} } });
  const port = String(socket.port);
  socket.stop();
  server = Bun.spawn([bin], { cwd: dir, env: { ...process.env, HOME: join(dir, "home"), XDG_CONFIG_HOME: join(dir, "home"), WAILS_SERVER_PORT: port } });
  browser = await chromium.launch({ executablePath: process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" });
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
  const errors = [];
  page.on("pageerror", (e) => errors.push(e));
  page.setDefaultTimeout(6000);
  // The Mac window shows no alert or confirm, and answers "no" to every
  // confirm. Chrome shows both, so act like the window and report any use.
  await page.addInitScript(() => {
    const missing = (name) => { setTimeout(() => { throw new Error(name + " does nothing in the Mac window. Use question.js"); }); return false; };
    window.confirm = () => missing("confirm");
    window.alert = () => { missing("alert"); };
  });
  const url = "http://127.0.0.1:" + port;
  for (let i = 0; i < 100; i++) {
    if (await fetch(url).then((r) => r.ok, () => false)) break;
    await Bun.sleep(50);
  }
  // The desktop build serves exactly these assets from Go. No editor
  // script, stylesheet or font may depend on a public CDN.
  page.on("request", (req) => {
    if (!["script", "stylesheet", "font"].includes(req.resourceType())) return;
    const location = new URL(req.url());
    if (location.protocol !== "data:" && location.origin !== url) errors.push(location.origin);
  });
  await page.goto(url);
  try {
    await edit(page);
    await draw(page);
    await recover(page);
    await conflict(page);
  } catch (error) {
    console.error((await page.locator("body").innerText()).slice(0, 1100));
    throw error;
  }
  assert.deepEqual(errors, []);
  console.log("Studio browser checks passed.");
} finally {
  await browser?.close();
  server?.kill();
  await server?.exited;
  await rm(dir, { recursive: true, force: true });
}

function click(page, id) {
  return page.locator("#" + id).click();
}
function status(page, text) {
  return page.locator("#status").getByText(text).waitFor();
}

// Answer the question that's open. The page acts on it as the question goes
// away, so wait for that.
async function agree(page, button = "button.main") {
  const question = page.locator("dialog.question");
  await question.locator(button).click();
  await question.waitFor({ state: "detached" });
}

// The number in the first card that has one, whatever the game's cards are.
async function changeNumber(page, value) {
  const amount = page.locator("#fields input[type=number]").first();
  await amount.fill(String(value));
  await status(page, "Draft in this window.");
}

// The form uses the loader's own schema. Its edits are added to the Lua and
// leave everything that was written by hand alone.
async function edit(page) {
  const before = await readFile(pack, "utf8");
  await status(page, "Opened assets/core/core.lua.");
  assert(await page.locator("#save").isDisabled());
  await changeNumber(page, 3);
  assert(await page.locator("#save").isDisabled(), "saved without validating");
  await click(page, "validate");
  await status(page, "The Lua is valid.");
  await click(page, "trial");
  await page.locator("#output").getByText("Candidate deals").waitFor();
  await page.locator("#output").getByText("Base points").waitFor();
  await click(page, "mode");
  await page.locator("#source .cm-editor").waitFor();
  await click(page, "mode");
  await page.locator("#edit").waitFor();
  await click(page, "save");
  await agree(page, "button:not(.main)");
  assert.equal(await readFile(pack, "utf8"), before, "Cancel saved the file");
  await click(page, "save");
  await agree(page);
  await status(page, "Saved.");
  const after = await readFile(pack, "utf8");
  const added = after.split("\n").filter((line) => line.endsWith(" -- Studio"));
  assert.equal(added.length, 1);
  assert.equal(after.replace(added[0] + "\n", ""), before, "the form changed hand-written Lua");
}

// An effect has an aura to give and another to check for. The check has a
// heading of its own, so that nobody fills in the wrong one.
async function check(page) {
  const effects = page.locator("#fields > .fields > details.group").filter({ hasText: /^Effects/ });
  await effects.evaluate((list) => { list.open = true; });
  await effects.locator(":scope > .row > button").last().click();
  await effects.locator("details.group > summary").getByText("Only", { exact: true }).last().waitFor();
}

// An item's shape is drawn as rows of text, and the loader checks it.
async function draw(page) {
  await page.locator("#group").selectOption("Gear");
  const shape = page.locator("#fields textarea.drawing");
  await check(page);
  await click(page, "reload");
  await agree(page);
  await status(page, "Opened assets/core/core.lua.");
  await page.locator("#group").selectOption("Gear");
  await shape.fill("##\n.#");
  await click(page, "validate");
  await status(page, "The Lua is valid.");
  await shape.fill("#.\n.#");
  await click(page, "validate");
  await page.getByText("draw a joined shape").first().waitFor();
  await click(page, "reload");
  await agree(page);
  await status(page, "Opened assets/core/core.lua.");
  await page.locator("#group").selectOption("Cards");
}

// Reloading the page keeps an unsaved draft of the same file.
async function recover(page) {
  await changeNumber(page, 5);
  await page.reload();
  await status(page, "Recovered the unsaved draft");
  await click(page, "reload");
  await agree(page);
  await status(page, "Opened assets/core/core.lua.");
}

// Somebody else's edit is never replaced. Reloading picks it up.
async function conflict(page) {
  await changeNumber(page, 6);
  await click(page, "validate");
  await status(page, "The Lua is valid.");
  const theirs = "-- Someone else's note\n" + await readFile(pack, "utf8");
  await writeFile(pack, theirs);
  await click(page, "save");
  await agree(page);
  await status(page, "The file has changed since you opened it");
  assert.equal(await readFile(pack, "utf8"), theirs);
  await click(page, "reload");
  await agree(page);
  await status(page, "Opened assets/core/core.lua.");
  await click(page, "mode");
  await page.locator("#source .cm-content").getByText("Someone else's note").waitFor();
}
