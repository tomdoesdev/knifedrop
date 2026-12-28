// Run with mise run cards-ui. Each run owns its project and its draft storage,
// so even a save or a reload cannot affect the designer's work.
import { chromium } from "playwright-core@1.65.2";
import { $ } from "bun";
import assert from "node:assert/strict";
import { cp, mkdir, mkdtemp, readFile, rm, appendFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

// The builder only lists the game's own cards, and those change all the time. Add a test card to
// the disposable copy, so that changing a real card can't break these checks. The game refuses
// a debug_ ID in this folder, so it can't have one.
const testCard = `card {
  id = "test_slip", class = "pugilist", name = "Test slip", cost = 1,
  description = "Swap the target with the front enemy. Gain Protection {protection}.",
  on_use = { step_past(), gain("protection", 2, 1) },
  stars = {
    { on_use = { step_past(), gain("protection", 4, 1) } },
    { description = "Swap the target with the front enemy. Gain Protection {protection}. Draw {draw}.",
      on_use = { step_past(), gain("protection", 4, 1), draw(1) } },
  },
}
`;

const dir = await mkdtemp(join(tmpdir(), "knifedrop-ui-"));
let server, browser;
try {
  for (const folder of ["assets/content", "assets/look", "cmd/budget", "scenarios/content"]) {
    await cp(folder, join(dir, folder), { recursive: true });
  }
  await writeFile(join(dir, "assets/content/cards/test_slip.lua"), testCard);
  await mkdir(join(dir, "home"));
  const bin = join(dir, "builder");
  await $`go build -tags server -o ${bin} ./cmd/cards`;
  const socket = Bun.listen({ hostname: "127.0.0.1", port: 0, socket: { data() {} } });
  const port = String(socket.port);
  socket.stop();
  server = Bun.spawn([bin], { cwd: dir, env: { ...process.env, HOME: join(dir, "home"), XDG_CONFIG_HOME: join(dir, "home"), WAILS_SERVER_PORT: port } });
  browser = await chromium.launch({ executablePath: process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" });
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
  const errors = [];
  page.on("pageerror", e => {console.error(e);errors.push(e);});
  page.setDefaultTimeout(6000);
  const url = "http://127.0.0.1:" + port;
  for (let i = 0; i < 100; i++) {
    if (await fetch(url).then(r => r.ok, () => false)) break;
    await Bun.sleep(50);
  }
  await page.goto(url);
  try { await exercise(page); } catch (error) { console.error(await page.locator("#result").innerText()); throw error; }
  assert.deepEqual(errors, []);
  console.log("Card builder browser checks passed.");
} finally {
  await browser?.close();
  server?.kill();
  await server?.exited;
  await rm(dir, { recursive: true, force: true });
}

async function exercise(page) {
  const tab = id => page.locator("#" + id + "-tab").click();
  const button = name => page.getByRole("button", { name, exact: true });
  const field = name => page.getByLabel(name, { exact: true }).first();
  const pick = async (label, search, root = page) => {
    await root.locator(".picker:visible").filter({ has: page.getByText(label, { exact: true }) }).first().locator("button").click();
    const input = page.getByRole("combobox", { name: "Search: " + label, exact: true });
    await page.locator('.panel:visible [aria-expanded="true"]').waitFor();
    await input.fill(search);
    await page.getByRole("option", { selected: true }).waitFor();
    await input.press("Enter");
  };
  // Poll the editor's own draft store so the reload tests a complete write.
  async function savedWork(matches) {
    for (let i = 0; i < 50; i++) {
      if (matches(await page.evaluate(async () => (await fetch("/work")).json()))) return;
      await page.waitForTimeout(100);
    }
    assert.fail("The draft did not reach the recovery file");
  }
  const savedDraft = matches => savedWork(work => matches(work?.effects));
  // A look has its own file and its own save. It must survive a reload before that, must never
  // mark the card as changed, and can only offer effects that fit.
  async function checkLooks() {
    const looks = page.locator(".look").first();
    const file = async () => readFile(join(dir, "assets/look/moves/cards.lua"), "utf8");
    const before = await file();
    await tab("cards");
    await page.locator("#find").fill("Test slip");
    await page.locator("#list button").filter({ hasText: "Test slip" }).click();
    await pick("Movement", "bonk", looks);
    await looks.locator("canvas[aria-label*=Bonk]").waitFor();
    await looks.getByRole("button", { name: "Add a different blow" }).click();
    await pick("Movement for blow 2", "uppercut", looks);
    await pick("On whoever it reaches", "crush", looks);
    await looks.locator("[data-part=between] button").click();
    assert.equal(await page.locator(".panel:visible").getByRole("option", { name: "Crush" }).count(), 0);
    await page.keyboard.press("Escape");
    assert.equal(await page.locator("#actions").isVisible(), false);
    await savedWork(work => work?.looks?.[0]?.[1].now.target === "crush");
    await page.reload();
    await looks.getByRole("button", { name: "Save how it looks" }).click();
    await looks.getByText(/^Saved\./).waitFor();
    assert.equal(await file(), before.trimEnd() + '\ncard { id = "test_slip", moves = { "bonk", "uppercut" }, target = "crush" }\n');
    const drawn = await looks.locator("canvas").evaluate(c => c.getContext("2d").getImageData(0, 0, c.width, c.height).data.some(Boolean));
    assert.ok(drawn, "nobody was drawn");
    if (process.env.SHOTS) await looks.screenshot({ path: join(process.env.SHOTS, "look-card.png") });
    await tab("effects");
    await button("Discard draft").click(); // it's from the checks above, before the files changed
    await choose("Workspace", "Game content");
    await page.locator("#effect-list button").filter({ hasText: /^Bleeding/ }).first().click();
    await looks.getByText("On whoever has it").waitFor();
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "look-aura.png") });
  }
  const name = page.locator("#effect-name");
  const checked = () => page.locator("#trial-result:not([aria-busy]) h3").first().waitFor();
  await tab("effects");
  // A status and its duration belong to the action. A different action
  // must remove both controls without losing the amount picker.
  const outcome = page.getByRole("group", { name: "Action details" });
  const status = outcome.getByRole("button", { name: "Status Protection" });
  const duration = outcome.getByLabel("Turns · 0 uses default");
  await checked();
  assert.equal(await duration.inputValue(), "1");
  const action = outcome.getByRole("button", { name: "Action Gain a status" });
  const basis = page.getByRole("button", { name: /^Amount based on / });
  assert.equal((await action.boundingBox()).y, (await status.boundingBox()).y);
  assert.ok((await basis.boundingBox()).y > (await status.boundingBox()).y);
  await page.setViewportSize({ width: 700, height: 480 });
  assert.ok(await page.locator("#form").evaluate(form => form.scrollWidth <= form.clientWidth));
  assert.ok((await button("Save in debug").boundingBox()).y < 480);
  await page.setViewportSize({ width: 1280, height: 800 });
  page.once("dialog", d => d.accept());
  await pick("Action", "Gain block");
  assert.equal(await duration.count(), 0);
  assert.equal(await status.count(), 0);
  assert.ok(await basis.isVisible());
  assert.equal(await page.locator("#effects-tab").getAttribute("aria-description"), "Unsaved changes");
  await button("Undo").click();
  await status.waitFor();
  assert.equal(await page.locator("#effects-tab").getAttribute("aria-description"), null);
  await button("Use an action list").click();
  await checked();
  await page.getByRole("region",{name:"Trigger 1"}).getByText("Protection",{exact:true}).first().waitFor();
  await button("Undo").click();
  await status.waitFor();
  // An aura check is a yes/no condition, independent of stack totals.
  await button("Add condition").click();
  await pick("Check","Has aura");
  await pick("Who","Every enemy");
  await pick("Aura","immobilised");
  await checked();
  await page.locator("#effect-summary").getByText(/every enemy has Immobilized/).waitFor();
  await pick("Check","Has defensive aura");
  await pick("Who","Any enemy");
  await checked();
  await page.locator("#effect-summary").getByText(/at least one enemy has a defensive aura/).waitFor();
  await pick("Check","Is defensive");
  await checked();
  await page.locator("#effect-summary").getByText(/the action is defensive/).waitFor();
  await button("Reset").click();
  // Create native reactions and aimed actions in this disposable
  // workspace, then reopen them through the ordinary editor navigation.
  await pick("Start from", "Action list");
  await name.fill("Test action list");
  await pick("Add action", "Draw cards");
  await button("Add trigger").click();
  const second = page.getByRole("region", { name:"Trigger 2" });
  await pick("Add action","Gain block",second);
  await button("Add trigger").click();
  const third = page.getByRole("region", { name:"Trigger 3" });
  await pick("Trigger","Calculate attack damage",third);
  await pick("Amount based on","Strength per group of exertion",third);
  await third.getByLabel("For every").fill("3");
  await third.getByLabel("For every").blur();
  // A hit supplies an amount, so it can leech health. The allowed
  // operations and fields here come from the compiled trigger.
  await button("Add trigger").click();
  const fourth = page.getByRole("region", { name:"Trigger 4" });
  await pick("Trigger", "Any hit", fourth);
  await pick("Add action", "Leech health", fourth);
  await fourth.getByLabel("Health", { exact:true }).fill("3");
  await pick("Play negative cards as","Debug Toss");
  await checked();
  await button("Save in debug").click();
  await page.getByText("Saved and reopened Test action list").waitFor();
  await second.getByLabel("Block",{exact:true}).waitFor();
  assert.equal(await third.getByLabel("For every").inputValue(), "3");
  assert.equal(await fourth.getByLabel("Health", { exact:true }).inputValue(), "3");
  await page.getByRole("button", {name:"Play negative cards as Debug Toss"}).waitFor();
  await pick("Edit an item or ability","Test focus");
  const role = name => page.getByRole("group", {name: "Combat role"}).getByRole("radio", {name, exact:true});
  await field("Uses per fight").fill("2");
  await role("Both").check();
  await field("Movement action").check();
  await pick("Add action","Deal damage");
  await pick("Damage type","Fire");
  await field("Times").fill("2");
  await checked();
  await button("Save in debug").click();
  await page.getByText(/Saved and reopened .*Test focus/).waitFor();
  assert.equal(await field("Uses per fight").inputValue(),"2");
  assert.ok(await role("Both").isChecked());
  assert.ok(await field("Movement action").isChecked());
  assert.equal(await field("Times").inputValue(),"2");
  await page.locator(".rules button").filter({hasText: "Debug Striker"}).first().click();
  await role("Defensive").check();
  await checked();
  await button("Save in debug").click();
  await page.getByText("Saved and reopened Debug Striker").waitFor();
  assert.ok(await role("Defensive").isChecked());
  await button("New").click();
  await checked();
  await pick("Start from", "Next-turn protection");
  await name.fill("Test recovery");
  await page.getByText("Starting conditions", { exact: true }).click();
  await field("Health").fill("37");
  await pick("Starting status", "adds 1 to your exertion");
  await page.waitForFunction(() => document.querySelector("#trial-result")?.textContent.includes("37 health"));
  await savedDraft(s => s?.trial?.Status === "harrying");
  await page.reload();
  assert.equal(await name.inputValue(), "Test recovery");
  await checked();
  assert.match(await page.locator("#trial-result").innerText(), /37 health/);
  await page.locator("#trial-setup summary").click();
  assert.equal(await page.locator("#trial-setup .picker").filter({ hasText: "Starting status" }).locator("button").innerText(), "Harrying");
  await button("Reset").click();
  assert.equal(await name.inputValue(), "Next-turn protection");

  // Only save debug content. Reopen it to verify the generated wording and
  // original rule survive a round trip without producing a second diff.
  await name.fill("Recovery check");
  await button("Save in debug").click();
  await page.getByText("Saved and reopened Recovery check").waitFor();
  await page.getByText("No file changes.", { exact: true }).waitFor();
  assert.equal(await name.inputValue(), "Recovery check");
  assert.match(await page.locator("#effect-summary").innerText(), /Protection/);

  // Switch before the typing delay expires. A late callback used to replace
  // the card preview and save controls with a half-mounted test fight.
  await name.fill("Leave quickly");
  await tab("cards");
  await page.waitForTimeout(450);
  assert.equal(await page.locator("#result .card").count(), 1);
  assert.equal(await page.locator("#trial-setup").count(), 0);
  page.once("dialog", d => d.accept());
  await button("Add triggered effect").click();
  await checked();
  page.once("dialog", d => d.accept());
  await pick("Trigger", "Each attack resolution");
  await pick("Action", "Gain a status");
  await button("Add condition").click();
  await pick("Check", "same_copy");
  const turns = field("Turns · 0 uses default");
  await turns.fill("0");
  let warning;
  page.once("dialog", d => { warning = d.message(); return d.dismiss(); });
  await pick("Trigger", "Player ends turn");
  assert.match(warning, /card/i);
  assert.match(warning, /exact copy/i);
  assert.equal(await turns.inputValue(), "0");
  assert.match(await page.locator("#effect-summary").innerText(), /exact copy/i);
  page.once("dialog", d => d.accept());
  await pick("Trigger", "Player ends turn");
  assert.equal(await turns.inputValue(), "0");
  assert.doesNotMatch(await page.locator("#effect-summary").innerText(), /exact copy/i);
  await button("Undo").click();
  assert.match(await page.locator("#effect-summary").innerText(), /exact copy/i);
  assert.equal(await turns.inputValue(), "0");
  await button("Reset").click();
  assert.equal(await name.inputValue(), "Consecutive damage");
  await checked();
  const info = page.locator("#trial-info");
  const destination = await info.innerText();
  assert.match(destination, /Saving to .+ · Testing on Test tap/);
  await pick("Use existing rule", "Hard to hurt");
  await checked();
  assert.equal(await info.innerText(), destination);
  assert.equal(await name.inputValue(), "Hard to hurt");
  assert.ok((await button("Save to game").boundingBox()).y < 760);
  await page.getByRole("radio", { name: "Editable", exact: true }).check();
  assert.equal(await page.locator(".rules button").filter({ hasText: "Lua only" }).count(), 0);
  await page.getByRole("radio", { name: "Lua only", exact: true }).check();
  await page.locator(".rules button").first().waitFor();
  await savedDraft(s => s?.id === "hard_to_hurt" && s.owner.Kind === "card");
  await page.reload();
  await checked();
  assert.equal(await info.innerText(), destination);

  // Simulate an external edit. Recovery may only write a new definition.
  await appendFile(join(dir, "assets/content/adventurers.lua"), "\n-- changed outside the editor\n");
  await page.reload();
  await button("Recover a copy").click();
  await checked();
  assert.equal(await name.inputValue(), "Hard to hurt copy");
  assert.match(await info.innerText(), /Definition only/);
  assert.notEqual(await page.locator("#effect-id").inputValue(), "hard_to_hurt");
  await tab("cards");
  let previews = 0;
  page.on("request", request => {
    if (request.url().endsWith("/ask") && request.postDataJSON().do === "try") previews++;
  });
  await field("Name").pressSequentially("testword", { delay: 12 });
  await page.waitForFunction(() => document.querySelector("#actions .main:enabled"));
  assert.equal(previews, 1);
  await button("Undo changes").click();
  await pick("Add action", "Gain block");
  const checkAmount = async () => {
    await field("Block").fill("17");
    assert.equal(await field("Block").inputValue(), "17");
    await button("Block presets").first().click();
    await page.locator(".amount-presets:visible").getByText("5", { exact: true }).click();
    assert.equal(await field("Block").inputValue(), "5");
  };
  await checkAmount();
  await button("Undo changes").click();

  // Work in the disposable project only. Read back both kinds of swap and
  // check the option stays attached to the right action across a save.
  const choose = (group, value) => page.getByRole("group", { name: group, exact: true })
    .getByRole("radio", { name: value, exact: true }).check();
  const allowed = page.getByLabel("Allow moving Immobilized enemies", { exact: true });
  await button("New card").click();
  await field("Name").fill("Test movement");
  const keywords = page.getByRole("combobox",{name:"Keywords"});
  await keywords.fill("movement");
  await keywords.press("Enter");
  await pick("Add action", "Move the target");
  await choose("Direction", "Forward");
  await choose("Ranks", "3");
  await page.locator("#result .card").getByText("Pull it forward 3 ranks.").waitFor();
  await choose("Movement", "Swap");
  await choose("With rank", "4");
  await allowed.check();
  await page.locator("#result .card").getByText("Swap the target with the enemy in rank 4 even if Immobilized.").waitFor();
  await choose("Swap", "1");
  await choose("With rank", "3");
  await page.locator("#result .card").getByText("Swap the enemies in ranks 1 and 3 even if Immobilized.").waitFor();
  assert.match(await page.locator("#result .changes").textContent(), /swap\(1, 3, "allow_immobilized"\)/);
  await button("Save to the game").click();
  await page.locator("#form h2").getByText("Test movement").waitFor();
  assert.ok(await allowed.isChecked());
  await page.locator("#find").fill("Test slip");
  await page.locator("#list button").filter({ hasText: "Test slip" }).click();
  assert.ok(await field("Requires player movement").isChecked());
  assert.equal(await allowed.isChecked(), false);
  assert.equal(await page.locator("#actions").isVisible(), false);

  // Reproduce the original save failure on a disposable copy of the
  // three-star card, then check the hit follows its target to rank one.
  await pick("Add action","Give an aura");
  await pick("Aura","immobilise",page.locator(".deed").last());
  await page.waitForFunction(() => document.querySelector("#result .changes")?.textContent.includes('apply("immobilized"'));
  await button("Save to the game").click();
  await page.locator("#actions").waitFor({state:"hidden"});
  await pick("Add action","Deal damage");
  await field("Damage").fill("4");
  await role("Both").check();
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await page.locator(".sample").getByText(/Rank 1 · 4 physical damage/).waitFor();
  await button("Save to the game").click();
  await page.locator("#actions").waitFor({state:"hidden"});
  assert.ok(await role("Both").isChecked());
  await page.locator("#star-2").click();
  assert.equal(await page.locator("#form .deed").count(), 2);
  assert.doesNotMatch(await field("Wording").inputValue(), /Immobilized|damage/);
  await page.locator("#find").fill("Test movement");
  await page.locator("#list button").filter({ hasText: "Test movement" }).click();
  assert.ok(await allowed.isChecked());
  assert.equal(await page.locator(".movement input:checked").count(), 4);
  await page.locator(".keywords button").filter({hasText:"Movement"}).waitFor();
  await button("New card").click();
  await field("Name").fill("Test flexible sweep");
  await pick("Add action", "Deal damage");
  await pick("Who to", "Target and neighbours");
  await pick("Damage type", "Fire");
  await field("Times").fill("2");
  await pick("Add action", "Give an aura");
  await page.getByText("Use a calculated amount", {exact:true}).last().click();
  await pick("Amount based on", "Status stacks");
  await field("Divide by").fill("2");
  await pick("Rounding", "Up");
  await page.getByText("Add a condition", {exact:true}).last().click();
  await pick("Check", "Current block");
  await field("Threshold").fill("3");
  await pick("Add action", "Delay a move");
  await field("Turns").fill("2");
  await page.waitForFunction(() => document.querySelector("#result .changes")?.textContent.includes('turns = 2'));
  const source = await page.locator("#result .changes").textContent();
  assert.match(source,/sweep\(1, 2, "fire"\)/);
  assert.match(source,/target = "selected"/);
  assert.match(source,/value = "stacks:target:bleeding"/);
  assert.match(source,/check = "block"/);
  assert.match(source,/threshold = 3/);
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await page.locator(".sample").getByText(/countdown/).waitFor();
  assert.equal(await page.locator(".sample").getByText(/fire damage/).count(),6);
  await page.locator(".sample").getByText(/delay .* by 2 turns/).waitFor();
  await button("Save to the game").click();
  await page.locator("#form h2").getByText("Test flexible sweep").waitFor();
  assert.equal(await field("Divide by").inputValue(),"2");
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await page.locator(".sample").getByText(/countdown/).waitFor();
  assert.equal(await page.locator(".sample").getByText(/fire damage/).count(),6);
  await page.locator(".sample").getByText(/delay .* by 2 turns/).waitFor();
  await button("New card").click();
  await field("Name").fill("Test ember");
  await pick("Add action", "Deal damage");
  await field("Damage").fill("3");
  await page.getByText("Add a condition", {exact:true}).first().click();
  await pick("Check","Has aura");
  await choose("When true","Change amount");
  await field("Damage instead").fill("8");
  await pick("Add action","Give an aura");
  await pick("Aura","immobilise",page.locator(".deed").last());
  await page.waitForFunction(() => document.querySelector("#result .changes")?.textContent.includes('apply("immobilized"'));
  await page.getByText("Try against three enemies").click();
  const sample = page.locator(".sample");
  await button("Test this card").click();
  await sample.getByText(/Rank 2 · 3 physical damage/).waitFor();
  await pick("Starting aura","Burning");
  await button("Test this card").click();
  await sample.getByText(/Rank 2 · 8 physical damage/).waitFor();
  assert.equal(await sample.getByText(/physical damage/).count(),1);
  await button("Save to the game").click();
  await page.locator("#form h2").getByText("Test ember").waitFor();
  assert.equal(await field("Damage instead").inputValue(),"8");
  await tab("classes");
  await button("New fragment").click();
  await pick("Add action", "Gain block");
  await checkAmount();
  await pick("Add action", "Move or swap");
  await choose("Movement", "Swap");
  await page.getByText(/This trigger has no target/).waitFor();
  await choose("Swap", "3");
  await page.getByText("No target needed. Both ranks must be occupied.").waitFor();
  await checkLooks();
  await tab("prices");
  await field("Find a price").fill("damage");
  const price = page.locator(".price:visible input").first();
  await price.fill("1.25");
  await page.locator("#price-list button").filter({ hasText: "Needs a price" }).click();
  assert.equal(await page.locator(".price:visible:not([data-missing])").count(), 0);
  await page.locator("#price-list button").filter({ hasText: "All prices" }).click();
  assert.equal(await price.inputValue(), "1.25");
  await button("Undo changes").click();
  await tab("decks");
  await page.getByRole("button", { name: /^1 more / }).first().click();
  await button("Save as my deck").waitFor();
  await button("Undo changes").click();
}
