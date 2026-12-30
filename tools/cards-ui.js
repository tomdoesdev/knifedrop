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
const testCard = `-- An author’s notes should stay here.
local times = 2

card {
  id = "test_slip", class = "pugilist", name = "Test slip", cost = "1-6",
  description = "Swap the target with the front enemy. Gain Protection {protection}.",
  on_use = { step_past(), gain("protection", 2, 1) },
  stars = {
    { on_use = { step_past(), gain("protection", 4, 1) } },
    { description = "Swap the target with the front enemy. Gain Protection {protection}. Draw {draw}.",
      on_use = { step_past(), gain("protection", 4, 1), draw(1) } },
  },
}
`;

// Write two abilities straight into their classes, which the form can change too.
const inline = {
  pugilist: ["double_up", `{ name = "Deep breath", description = "Gain {block}.", on_use = { block(4) } }`],
  shaman: ["other_side", `{ name = "Light fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } }`],
};
const classFile = id => join(dir, "assets/content/classes", id, "class.lua");

const dir = await mkdtemp(join(tmpdir(), "knifedrop-ui-"));
let server, browser;
try {
  for (const folder of ["assets/core","assets/content", "assets/look", "internal/budget", "scenarios/content"]) {
    await cp(folder, join(dir, folder), { recursive: true });
  }
  await writeFile(join(dir, "assets/content/cards/test_slip.lua"), testCard);
  for (const [id, [was, ability]] of Object.entries(inline)) {
    const before = await readFile(classFile(id), "utf8");
    const after = before.replace(`ability = "${was}"`, "ability = " + ability);
    assert.notEqual(after, before, id + " has another ability now");
    await writeFile(classFile(id), after);
  }
  await writeFile(join(dir,"scenarios/content/test_tags.lua"),`effect {
  id = "debug_briar_mantle", name = "Briar mantle", text = "Gain 1 block.",
  -- keep this hook
  on_turn = function(game) game:gain_block(1) end,
}
`);
  await mkdir(join(dir, "home"));
  const bin = join(dir, "builder");
  await $`go build -tags server -o ${bin} ./cmd/studio`;
  const socket = Bun.listen({ hostname: "127.0.0.1", port: 0, socket: { data() {} } });
  const port = String(socket.port);
  socket.stop();
  server = Bun.spawn([bin], { cwd: dir, env: { ...process.env, HOME: join(dir, "home"), XDG_CONFIG_HOME: join(dir, "home"), WAILS_SERVER_PORT: port } });
  browser = await chromium.launch({ executablePath: process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" });
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
  const errors = [];
  page.on("pageerror", e => {console.error(e);errors.push(e);});
  page.setDefaultTimeout(6000);
  // The Mac window shows no alert or confirm, and answers "no" to every
  // confirm. Chrome shows both, so act like the window and report any use.
  await page.addInitScript(() => {
    const missing = name => { setTimeout(() => { throw new Error(name + " does nothing in the Mac window. Use question.js"); }); return false; };
    window.confirm = () => missing("confirm");
    window.alert = () => { missing("alert"); };
  });
  const url = "http://127.0.0.1:" + port;
  for (let i = 0; i < 100; i++) {
    if (await fetch(url).then(r => r.ok, () => false)) break;
    await Bun.sleep(50);
  }
  // The desktop build serves exactly these assets from Go. No editor
  // script, stylesheet or font may depend on a public CDN.
  page.on("request", req => {
    if (!["script", "stylesheet", "font"].includes(req.resourceType())) return;
    const location = new URL(req.url());
    if (location.protocol !== "data:" && location.origin !== url) errors.push(location.origin);
  });
  await page.goto(url);
  try { await exercise(page); await tryCore(page); } catch (error) { console.error((await page.locator("body").innerText()).slice(0,1100)); throw error; }
  assert.deepEqual(errors, []);
  console.log("Card builder browser checks passed.");
} finally {
  await browser?.close();
  server?.kill();
  await server?.exited;
  await rm(dir, { recursive: true, force: true });
}

// Answer the question that's open. The page acts on it as the question goes
// away, so wait for that.
async function agree(page, button = "button.main") {
  const question = page.locator("dialog.question");
  await question.locator(button).click();
  await question.waitFor({ state: "detached" });
}
function cancel(page) {
  return agree(page, "button:not(.main)");
}

async function exercise(page) {
  async function tab(id) {
    await page.locator("#browse").click();
    await page.locator("#" + id + "-tab").click();
    if (id==="decks" || id==="classes") await page.locator("#list button").first().click();
  }
  async function fresh(kind) {
    await page.locator('[aria-controls="create-menu"]').click();
    await page.getByRole("menuitem", {name:"New "+kind,exact:true}).click();
  }
  async function find(type,text) {
    await tab(type);
    await page.locator("#find").fill(text);
    await page.locator("#list button").filter({hasText:text}).first().click();
  }
  async function jump(text) {
    await page.keyboard.press("Meta+k");
    await page.locator("#query").fill(text);
    await page.locator("#query").press("Enter");
  }
  const button = name => page.getByRole("button", { name, exact: true });
  const field = name => page.getByLabel(name, { exact: true }).first();
  const pick = async (label, search, root = page) => {
    await root.locator(".picker:visible").filter({ has: page.getByText(label, { exact: true }) }).first().locator("button").click();
    const input = page.getByRole("combobox", { name: "Search: " + label, exact: true });
    await page.locator('.panel:visible [aria-expanded="true"]').waitFor();
    await input.fill(search);
    await page.locator(".panel:visible").getByRole("option", { selected: true }).waitFor();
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
  const savedDraft = matches => savedWork(work => matches(work?.rules?.find(([key])=>key===work.studio.active)?.[1]));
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
    await focused(looks.locator("[data-part=move-1] button"));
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
    // Saving replaces the canvas. Its first frame waits for the movement
    // and images, so the save confirmation alone doesn't mean it has painted.
    await page.waitForFunction(() => {
      const canvas = document.querySelector(".look canvas");
      return canvas?.getContext("2d").getImageData(0, 0, canvas.width, canvas.height).data.some(Boolean);
    }, null, { polling: 100 });
    if (process.env.SHOTS) await looks.screenshot({ path: join(process.env.SHOTS, "look-card.png") });
    await tab("auras");
    await choose("Workspace", "Game content");
    await find("auras","Bleeding");
    await looks.getByText("On whoever has it").waitFor();
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "look-aura.png") });
  }
  const name = page.locator("#effect-name");
  const checked = () => page.locator("#trial-result:not([aria-busy]) h3").first().waitFor();
  await page.locator("#list .painting img").first().waitFor();
  if (process.env.SHOTS) {
    // Use real saved documents for the reference captures. The checks
    // below will create and modify their own isolated test definitions.
    await page.setViewportSize({width:1440,height:900});
    for (const term of ["Flurry of Blows","aura:bleeding","Hard to hurt","Pugilist deck"]) await jump(term);
    await page.locator("#browse").click();
    await page.screenshot({path:join(process.env.SHOTS,"browse.png")});
    await jump("Flurry of Blows");
    await page.screenshot({path:join(process.env.SHOTS,"editor.png")});
    await page.setViewportSize({width:1280,height:800});
  }
  await checkLua(page,{jump,field,savedWork});
  await checkPlaceholders(page,{jump,button,pick,field,fresh,savedWork});
  await checkDice(page,{jump,button,pick,field,fresh,find,tab,savedWork});
  await checkNewClass(page,{jump,button,pick,field,fresh,savedWork});
  await checkAuraEffects(page,{jump,button,pick,field,fresh,checked,savedWork});
  await tab("effects");
  await fresh("effect");
  // Save an independent marker in the disposable overlay. Verify the
  // author-only diagnostics alongside the actual wording that ships.
  async function checkHiddenAura() {
    await fresh("aura");
    await name.fill("Trial flag");
    assert.equal(await field("Lua ID").inputValue(), "debug_trial_flag");
    assert.ok(await field("Hidden from players").isChecked());
    assert.equal(await field("Max stacks").inputValue(), "1");
    assert.equal(await field("Turns · 0 lasts all fight").inputValue(), "1");
    await page.getByRole("button", { name: "When gained again Refresh all stacks" }).waitFor();
    await checked();
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "hidden-aura.png") });
    await button("Save in debug").click();
    await page.getByText("Saved and reopened Trial flag").waitFor();
    await page.getByText("No file changes.", { exact: true }).waitFor();
    assert.ok(await field("Lua ID").isDisabled());
    await name.fill("Trial signal");
    await field("Turns · 0 lasts all fight").fill("2");
    await button("Save in debug").click();
    await page.getByText("Saved and reopened Trial signal").waitFor();
    assert.equal(await field("Lua ID").inputValue(), "debug_trial_flag");
    assert.equal(await field("Turns · 0 lasts all fight").inputValue(), "2");
    const turn = page.locator("#trial-result .turn");
    await turn.getByText(/You · Trial signal × 1 · for 2 turns/).waitFor();
    await page.locator("#trial-setup summary").click();
    await field("Test this status on the enemy").check();
    await turn.getByText(/Rank 1 · Trial signal/).waitFor();
    await button("End turn").click();
    await turn.getByText(/Rank 1 · Trial signal × 1 · for 1 turn/).waitFor();
    await focused(button("End turn"));
    await button("End turn").click();
    await page.locator("#trial-result").getByText(/Trial signal ended/).waitFor();
    assert.doesNotMatch(await turn.innerText(), /Trial signal/);

    await fresh("effect");
    await name.fill("Trial grant");
    await pick("Status", "Trial signal");
    assert.equal(await field("Turns · 0 uses default").inputValue(), "0");
    await checked();
    assert.match(await page.locator("#effect-summary").innerText(), /Gain Trial signal/);
    assert.equal(await page.locator("#effect-text").inputValue(), "");
    await button("Save in debug").click();
    await page.getByText("Saved and reopened Trial grant").waitFor();
    await page.getByRole("button", { name: "Status Trial signal · Hidden" }).waitFor();
    await page.locator(".rule-move button").filter({ hasText: "Test tap" }).first().click();
    await turn.getByText(/Trial signal × 1 · for 2 turns/).waitFor();

    await fresh("effect");
    await name.fill("Trial check");
    await button("Add condition").click();
    await pick("Check", "Has aura");
    await pick("Who", "You");
    await pick("Aura", "Trial signal");
    await page.getByRole("radio", { name: "No", exact: true }).check();
    await button("Add condition").click();
    await focused(page.locator(".condition").nth(1).locator(".picker > button").first());
    await region("Given").getByRole("radio", { name: "Any condition" }).check();
    await checked();
    assert.doesNotMatch(await page.locator("#effect-text").inputValue(), /signal|flag|debug/i);
    await button("Save in debug").click();
    await page.getByText("Saved and reopened Trial check").waitFor();
    assert.ok(await region("Given").getByRole("radio", { name: "Any condition" }).isChecked());
    assert.ok(await region("Given").getByRole("radio", { name: "No", exact: true }).isChecked());
    await region("Given").getByRole("button", { name: "Aura Trial signal · Hidden" }).waitFor();
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "hidden-rule.png") });

    // Switch the saved rule to a modifier. Its surviving condition
    // should affect all three blows in both preview and play.
    await region("Given").getByRole("button", { name: "Remove" }).last().click();
    await region("Given").getByRole("radio", { name: "Yes", exact: true }).check();
    await pick("Trigger", "Calculate attack damage");
    await agree(page);
    await region("Then").getByText("Add damage to each blow", { exact: true }).waitFor();
    await pick("Amount based on", "Constant 1");
    await region("Then").getByText("Adjust amount and limits").click();
    await field("Multiply by").fill("2");
    await checked();
    const volley = page.locator(".rule-move").filter({ hasText: "Test volley" });
    await volley.getByText("3 damage", { exact: true }).waitFor();
    await page.locator("#trial-setup summary").click();
    await pick("Starting status", "Trial signal");
    await volley.getByText("9 damage", { exact: true }).waitFor();
    await volley.getByRole("button").click();
    await turn.getByText("91 enemy health").waitFor();
    await button("Reset").click();
    await checked();
  }

  // A status and its duration belong to the action. A different action
  // must remove both controls without losing the amount picker.
  const outcome = page.getByRole("group", { name: "Action details" });
  const status = outcome.getByRole("button", { name: "Status Protection" });
  const duration = outcome.getByLabel("Turns · 0 uses default");
  await checked();
  const region = name => page.getByRole("region", { name, exact: true });
  assert.deepEqual(await page.locator("#form .form-section h3").allTextContents(), ["Given", "When", "Then", "Attach"]);
  await region("Given").getByRole("button", { name: "Add condition" }).waitFor();
  await region("When").getByText("Trigger", { exact: true }).waitFor();
  await region("When").getByLabel("Once per turn").waitFor();
  for (const label of ["Action", "Amount based on", "Deliver"]) {
    await region("Then").getByText(label, { exact: true }).waitFor();
  }
  assert.equal(await duration.inputValue(), "1");
  const action = outcome.getByRole("button", { name: "Action Gain a status" });
  const basis = page.getByRole("button", { name: /^Amount based on / });
  assert.equal((await action.boundingBox()).y, (await status.boundingBox()).y);
  assert.ok((await basis.boundingBox()).y > (await status.boundingBox()).y);
  await page.setViewportSize({ width: 700, height: 480 });
  assert.ok(await page.locator("#form").evaluate(form => form.scrollWidth <= form.clientWidth));
  assert.ok((await button("Save in debug").boundingBox()).y < 480);
  await page.setViewportSize({ width: 1280, height: 800 });
  await pick("Action", "Gain block");
  await agree(page);
  assert.equal(await duration.count(), 0);
  assert.equal(await status.count(), 0);
  assert.ok(await basis.isVisible());
  assert.equal(await page.locator("#documents [aria-selected=true]").getAttribute("aria-description"), "Unsaved changes");
  await button("Undo").click();
  await status.waitFor();
  assert.ok(await button("Undo").isDisabled()); // the new document itself remains unsaved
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
  await focused(second.locator(".deed input[type=number]").first());
  await button("Add trigger").click();
  const third = page.getByRole("region", { name:"Trigger 3" });
  await pick("Trigger","Calculate attack damage",third);
  await pick("Amount based on","Strength per group of dice",third);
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
  await find("abilities","Test focus");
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
  await find("auras","Debug Striker");
  await role("Defensive").check();
  await checked();
  await button("Save in debug").click();
  await page.getByText("Saved and reopened Debug Striker").waitFor();
  assert.ok(await role("Defensive").isChecked());
  await checkHiddenAura();
  await fresh("effect");
  await checked();
  await pick("Start from", "Next-turn protection");
  await name.fill("Test recovery");
  await page.getByText("Starting conditions", { exact: true }).click();
  await field("Health").fill("37");
  await pick("Starting status", "Harrying");
  await page.waitForFunction(() => document.querySelector("#trial-result")?.textContent.includes("37 health"));
  await savedDraft(s => s?.trial?.Status === "debug_harrying");
  await page.reload();
  assert.equal(await name.inputValue(), "Test recovery");
  await checked();
  assert.match(await page.locator("#trial-result").innerText(), /37 health/);
  assert.ok(await page.locator("#trial-setup").evaluate(el=>el.open));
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
  await find("cards","Test slip");
  await page.waitForTimeout(450);
  assert.equal(await page.locator("#result .card").count(), 1);
  assert.equal(await page.locator("#trial-setup").count(), 0);
  await button("Add triggered effect").click();
  await checked();
  await pick("Trigger", "Each attack resolution");
  await agree(page);
  await pick("Action", "Gain a status");
  await button("Add condition").click();
  await pick("Check", "same_copy");
  const turns = field("Turns · 0 uses default");
  await turns.fill("0");
  await pick("Trigger", "Player ends turn");
  const warning = await page.locator("dialog.question[open]").innerText();
  await cancel(page);
  assert.match(warning, /card/i);
  assert.match(warning, /exact copy/i);
  assert.equal(await turns.inputValue(), "0");
  assert.match(await page.locator("#effect-summary").innerText(), /exact copy/i);
  await pick("Trigger", "Player ends turn");
  await agree(page);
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
  await page.locator("#crumb").click();
  await page.locator("#find").fill("");
  await page.locator("#criteria select[aria-label=Editing]").selectOption("editable");
  assert.equal(await page.locator("#list button").filter({ hasText: "Lua only" }).count(), 0);
  await page.locator("#criteria select[aria-label=Editing]").selectOption("lua");
  await page.locator("#list button").first().waitFor();
  await jump("Hard to hurt");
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
  await find("cards","Test slip");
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
  await tab("cards");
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
  await tab("cards");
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
  assert.match(source,/check = \{ value = "block", op = "[^"]+", number = 3 \}/);
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await page.locator(".sample").getByText(/countdown/).waitFor();
  assert.equal(await page.locator(".sample").getByText(/fire damage/).count(),6);
  await page.locator(".sample").getByText(/delay .* by 2 turns/).waitFor();
  await button("Save to the game").click();
  await page.locator("#form h2").getByText("Test flexible sweep").waitFor();
  assert.equal(await field("Divide by").inputValue(),"2");
  assert.ok(await page.locator("#card-sample").evaluate(el=>el.open));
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
  await focused(button("Test this card"));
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
  // This is the disposable game's workspace. A newly saved aura should
  // immediately appear in the card builder without reloading the page.
  await fresh("aura");
  await name.fill("Quiet signal");
  await checked();
  await button("Save to game").click();
  await agree(page);
  await page.getByText("Saved and reopened Quiet signal").waitFor();
  assert.equal(await page.locator("#form .look").count(), 0);
  await tab("cards");
  await button("New card").click();
  await field("Name").fill("Test signal");
  await pick("Add action", "Deal damage");
  await pick("Add action", "Give an aura");
  await pick("Aura", "Quiet signal", page.locator(".deed").last());
  await page.waitForFunction(() => document.querySelector("#result .changes")?.textContent.includes('apply("quiet_signal"'));
  assert.doesNotMatch(await page.locator("#wording-description textarea").inputValue(), /signal/i);
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await sample.getByText(/Rank 2 · Quiet signal × 1 · for 1 turn/).waitFor();
  await sample.getByText(/Rank 2 · Quiet signal gained/).waitFor();
  await tab("prices");
  await field("Find a price").fill("damage");
  const price = page.locator(".price:visible input").first();
  await price.fill("1.25");
  await page.locator("#price-list button").filter({ hasText: "Needs a price" }).click();
  await focused(page.locator("#price-list button").filter({hasText:"Needs a price"}));
  assert.equal(await page.locator(".price:visible:not([data-missing])").count(), 0);
  await page.locator("#price-list button").filter({ hasText: "All prices" }).click();
  assert.equal(await price.inputValue(), "1.25");
  await button("Undo changes").click();
  await tab("decks");
  await page.getByRole("button", { name: /^1 more / }).first().click();
  await button("Save as my deck").waitFor();
  await button("Undo changes").click();
  await checkStudio(page,{field,button,tab,fresh,jump,pick,savedWork,checked});
  await checkEditorPosition(page,{fresh,pick,field,jump,button});
  await checkTags(page,{tab,jump,fresh,pick,field,button,checked,savedWork});
  // The conflict test rewrites the Shaman's bonus draw. Exercise the shipped
  // ability first, then let the conflict test change the same source.
  await checkAbilities(page,{tab,button,field,fresh,jump,pick,checked,savedWork});
  await checkParkedChanges(page,{tab,jump,fresh,field,button,savedWork});
  await checkPriceRecovery(page,{tab,button,field,savedWork});
  await checkDeckRecovery(page,{button,savedWork});
}

// Test the shell against the same server as the editors. These checks make
// several real writes to the temporary project and simulate one outside edit.
async function checkStudio(page, {field, button, tab, fresh, jump, pick, savedWork, checked}) {
  const $ = selector => page.locator(selector);
  const active = $("#documents [aria-selected=true]");
  const documents = $("#documents [role=tab]");
  const draft = name => page.getByRole("tab",{name:new RegExp("^"+name+" · ")});
  const more = $('[aria-controls="create-menu"]');
  const menu = $("#create-menu");
  const gallery = $("#list");
  const screen = async (name) => {
    if (process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,name+".png")});
  };
  // Check each scrolling panel as well as the window. Overflow on a
  // hidden parent can otherwise conceal a truncated toolbar.
  async function fits() {
    await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(()=>resolve()))));
    const overflow = await page.evaluate(() => {
      const blocks = [document.body,...document.querySelectorAll(".app-bar,#strip,#documents,#library,#types,#filters,#criteria,#workspace,#toolbar,#actions,#form,#result")];
      return blocks.filter(el=>el.clientWidth && el.scrollWidth>el.clientWidth+1).map(el=>[el.id,el.clientWidth,el.scrollWidth]);
    });
    assert.deepEqual(overflow,[]);
    assert.equal((await $("#strip").boundingBox()).height,44);
  }
  await tab("cards");
  await $("#find").fill("");
  await $("#theme").click();
  assert.equal(await $("html").getAttribute("data-theme"),"light");
  await $("#theme").click();
  await $("#find").fill("a");
  await gallery.evaluate(el=>el.scrollTop=145);
  const y = await gallery.evaluate(el=>el.scrollTop);
  assert.ok(y>0);
  await more.click();
  const trigger = await more.boundingBox(), panel = await menu.boundingBox();
  assert.ok(panel.y>=trigger.y+trigger.height && panel.y<trigger.y+trigger.height+12);
  assert.equal(await $("dialog[open]").count(),0);
  await $("#find").click();
  assert.ok(await menu.isHidden());
  await more.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  assert.equal(await $("#create-menu :focus").getAttribute("aria-label"),"New effect");
  await page.keyboard.press("Escape");
  assert.ok(await menu.isHidden());
  await page.keyboard.press("Control+k");
  await $("#query").fill("card");
  await $("#query").press("ArrowDown");
  assert.equal(await $("#query").getAttribute("aria-activedescendant"),"match-1");
  await $("#query").press("Escape");
  await jump("Flurry of Blows");
  assert.equal(await field("Name").inputValue(),"Flurry of Blows");
  await $("#browse").click();
  assert.equal(await $("#find").inputValue(),"a");
  assert.equal(await gallery.evaluate(el=>el.scrollTop),y);
  await $("#find").fill("");
  await $("#list button").filter({hasText:"Flurry of Blows"}).first().click();
  assert.equal(await documents.filter({hasText:"Flurry of Blows"}).count(),1);
  await fits();
  await screen("overflow");

  await button("New card").click();
  await field("Name").fill("Studio first");
  await pick("Add action","Gain block");
  await field("Block").fill("7");
  await fresh("aura");
  await field("Name").fill("Studio marker");
  assert.ok(await field("Hidden from players").isChecked());
  await field("Turns · 0 lasts all fight").fill("2");
  await checked();
  await $("#trial-setup summary").click();
  await field("Health").fill("41");
  await checked();
  await fresh("card");
  await field("Name").fill("Studio second");
  await pick("Add action","Deal damage");
  await draft("Studio first").click();
  assert.equal(await field("Block").inputValue(),"7");
  await button("Save to the game").click();
  await $("#form h2").getByText("Studio first").waitFor();
  assert.equal(await active.getAttribute("aria-description"),null);
  await jump("Studio marker");
  await checked();
  assert.equal(await field("Health").inputValue(),"41");
  assert.equal(await field("Turns · 0 lasts all fight").inputValue(),"2");
  await button("Save to game").click();
  await agree(page);
  await page.getByText("Saved and reopened Studio marker").waitFor();
  await jump("Studio second");
  assert.equal(await active.getAttribute("aria-description"),"Unsaved changes");
  await button("Close Studio second").click();
  await button("Cancel").click();
  assert.equal(await field("Name").inputValue(),"Studio second");
  await button("Close Studio second").click();
  await button("Keep draft & close").click();
  await draft("Studio second").waitFor({state:"detached"});
  await jump("Studio second");
  assert.equal(await field("Name").inputValue(),"Studio second");

  await fresh("deck");
  await $("#deck-name").fill("Studio deck");
  await button("New deck").click();
  await $("#deck-name").fill("Studio rival");
  await savedWork(work=>work.decks.drafts.some(d=>d.draft.name==="Studio rival") && work.studio.active.startsWith("decks:"));
  await page.reload();
  await $("#deck-name").waitFor();
  assert.equal(await $("#deck-name").inputValue(),"Studio rival");
  await jump("Studio deck");
  assert.equal(await $("#deck-name").inputValue(),"Studio deck");
  await jump("Studio first");
  assert.equal(await field("Block").inputValue(),"7");
  await jump("Studio second");
  await page.locator("#actions .main:enabled").waitFor();
  await jump("Studio marker");
  await checked();
  for(const width of [1140,980,920,700]) {
    await page.setViewportSize({width,height:540});
    await fits();
  }
  await button("Preview").click();
  assert.ok(await $("#result").isVisible());
  await button("Edit").click();
  await more.click();
  assert.ok((await menu.boundingBox()).x+panel.width<=700);
  await page.keyboard.press("Escape");
  await screen("compact");
  await $("#all-tabs>button").click();
  assert.equal(await $("#tab-menu button").count(),await documents.count());
  await $("#tab-menu button").filter({hasText:"Studio second"}).click();
  await fits();
  await tab("cards");
  await fits();
  assert.ok(await $("#list .tile-info div small").evaluateAll(scores =>
    scores.length>0 && scores.every(el=>el.clientHeight <= Math.ceil(parseFloat(getComputedStyle(el).lineHeight)))));
  await tab("effects");
  await fits();
  await fresh("effect");
  await fits();
  await button("Preview").click();
  await checked();
  await fits();
  await page.setViewportSize({width:1280,height:800});

  // A stale card must still be stale after an unrelated tab saves and
  // refreshes the catalog. Keep its recovery entry through a second reload.
  await jump("Test slip");
  await field("Name").fill("Local slip");
  const file = join(dir,"assets/content/cards/test_slip.lua");
  const previous = await readFile(file,"utf8");
  assert.match(previous,/Test slip/);
  await writeFile(file,previous.replace("Test slip","Outside slip"));
  await jump("Studio second");
  await button("Save to the game").click();
  await $("#form h2").getByText("Studio second").waitFor();
  await jump("Local slip");
  await $("#form h2").getByText("Recover Local slip").waitFor();
  assert.equal(await button("Save to the game").count(),0);
  await savedWork(work=>work.studio.active==="cards:test_slip" && work.drafts.some(d=>d.draft.name==="Local slip" && d.lua.includes("Test slip")));
  await page.reload();
  await $("#form h2").getByText("Recover Local slip").waitFor();
  assert.match(await readFile(file,"utf8"),/Outside slip/);
  assert.equal(await button("Review on latest version").count(),0);
  // Keeping the name on disk but changing an independent field allows
  // an explicit merge. Review still requires a separate validated save.
  await writeFile(file,previous.replace(/cost = "[^"]+"/, `cost = "odd"`));
  await page.reload();
  await button("Review on latest version").click();
  assert.equal(await field("Name").inputValue(),"Local slip");
  assert.equal(await field("Cost in dice").inputValue(),"odd");
  assert.doesNotMatch(await readFile(file,"utf8"),/Local slip/);
}

// Exercise the shared Barbs source and the Barbed aura independently.
// Read the disposable file back to catch accidental edits to a definition.
async function checkAuraEffects(page,{jump,button,pick,field,fresh,checked,savedWork}) {
  const file = join(dir,"assets/content/items/spiked_knuckles.lua");
  const read = () => readFile(file,"utf8");
  const before = await read();
  const rows = page.locator(".aura-link");
  const amount = index => rows.nth(index).getByLabel("Strength",{exact:true});
  const summary = page.locator("#effect-summary");
  const save = async name => {
    await button("Save to game").click();
    await agree(page);
    await page.getByText("Saved and reopened "+name).waitFor();
    await checked();
  };
  await jump("aura:barbed");
  await checked();
  await button("Open Barbs").click();
  await page.locator("#form h2").getByText("Barbs",{exact:true}).waitFor();
  await button("Open aura · Barbed").waitFor();
  assert.equal(await page.locator("#form .look").count(),0);
  await jump("aura:barbed");
  await checked();
  assert.equal(await amount(0).inputValue(),"1");
  assert.match(await summary.innerText(),/Barbs ×1.*Bleeding 1/);
  if(process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,"barbed.png")});
  await amount(0).fill("2");
  await pick("Add effect","fierce");
  await focused(amount(1));
  await amount(1).fill("3");
  assert.match(await summary.innerText(),/Barbs ×2.*Bleeding 2\nFierce ×3.*3 more damage/);
  await checked();
  const tap=page.locator(".rule-move").filter({hasText:"Test tap"}).first();
  await tap.getByText("6 damage",{exact:true}).waitFor();
  await button("Open Barbs").click();
  await page.locator('[data-key="effect:game:aura:barbed"][role=tab]').click();
  assert.equal(await page.locator('[data-key="effect:game:barbs"][role=tab]').count(),1);
  assert.equal(await amount(1).inputValue(),"3");
  await savedWork(work=>work.studio.active==="effect:game:aura:barbed" &&
    work.rules.some(([key,s])=>key===work.studio.active && s.draft.Status.Effects?.[1]?.n===3));
  await page.reload();
  await checked();
  assert.equal(await amount(1).inputValue(),"3");
  await button("Undo").click();
  assert.equal(await amount(1).inputValue(),"1");
  await button("Reset").click();
  assert.equal(await rows.count(),1);
  assert.equal(await amount(0).inputValue(),"1");
  await button("Undo").click();
  await amount(1).fill("3");
  await checked();
  await save("Barbed");
  assert.equal(await read(),before.replace("barbs = 1","barbs = 2, fierce = 3"));
  await tap.getByText("6 damage",{exact:true}).waitFor();
  if(process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,"multiple-effects.png")});
  await page.setViewportSize({width:700,height:480});
  assert.ok(await rows.evaluateAll(elements=>elements.every(e=>e.scrollWidth<=e.clientWidth)));
  await page.setViewportSize({width:1280,height:800});
  await pick("Effect","Mending",rows.nth(1));
  await focused(rows.nth(1).locator(".picker > button"));
  await button("Open Mending").waitFor();
  assert.equal(await amount(1).inputValue(),"3");
  await button("Remove Mending").click();
  await button("Remove Barbs").click();
  await page.locator("#trial-result .problem").waitFor();
  assert.ok(await button("Save to game").isDisabled());
  await button("Undo").click();
  await amount(0).fill("1");
  await save("Barbed");
  assert.equal(await read(),before);

  await fresh("aura");
  await field("Name").fill("Test linked marker");
  await pick("Add effect","barbs");
  await pick("Add effect","fierce");
  await amount(1).fill("2");
  await save("Test linked marker");
  await tap.getByText("5 damage",{exact:true}).waitFor();
  await button("Remove Barbs").click();
  await button("Remove Fierce").click();
  await save("Test linked marker");
  assert.equal(await rows.count(),0);
  assert.match(await summary.innerText(),/Marker only/);
  await tap.getByText("3 damage",{exact:true}).waitFor();

  // Simulate the previous editor's snapshot: the saved definition only
  // carries the stack limit edit, because links weren't editable in that version.
  await jump("aura:barbed");
  const key="effect:game:aura:barbed";
  const savedBarbed = test => savedWork(work=>work.studio.active===key &&
    test(work.rules.find(([id])=>id===key)?.[1]));
  await field("Max stacks").fill("3");
  await savedBarbed(s=>s?.draft.Status.Max===3);
  const old = await page.evaluate(async ()=>(await fetch("/work")).json());
  const snapshot=old.rules.find(([id])=>id===key)[1];
  for(const item of [snapshot,snapshot.baseline,snapshot.undo]) {
    if(item) delete item.draft.Status.Effects;
  }
  await page.route("**/work", async route=>{
    if(route.request().method()!=="GET") return route.continue();
    const current = await (await route.fetch()).json();
    await route.fulfill({json:{...current,work:old}});
  });
  await page.reload();
  await checked();
  await page.unroute("**/work");
  assert.equal(await amount(0).inputValue(),"1");
  assert.equal(await field("Max stacks").inputValue(),"3");

  // Independent edits can be reviewed together. Clashing strengths must
  // never overwrite each other or be automatically rebased on the next save.
  await amount(0).fill("4");
  await savedBarbed(s=>s?.draft.Status.Effects?.[0].n===4);
  await writeFile(file,before.replace("barbs = 1","barbs = 1, fierce = 2"));
  await page.reload();
  await button("Review on latest version").click();
  await checked();
  assert.equal(await amount(0).inputValue(),"4");
  assert.equal(await amount(1).inputValue(),"2");
  await savedBarbed(s=>s?.draft.Status.Effects?.length===2);
  const outside = before.replace("barbs = 1","barbs = 7, fierce = 2");
  await writeFile(file,outside);
  await page.reload();
  await page.locator("#form").getByText(/Both versions changed/).waitFor();
  assert.equal(await button("Review on latest version").count(),0);
  assert.equal(await read(),outside);
  await button("Discard draft").click();
  await checked();
  assert.equal(await amount(0).inputValue(),"7");
  await amount(0).fill("1");
  await button("Remove Fierce").click();
  await save("Barbed");
  assert.equal(await read(),before);
}

// Exercise both creation routes with two independent unsaved classes.
// All saves below use the disposable content and recovery folder.
async function checkNewClass(page,{jump,button,pick,field,fresh,savedWork}) {
  const $ = selector => page.locator(selector);
  const name = $("#class-name"), id = $("#class-id"), about = $("#class-text");
  const save = button("Save to the game");
  const ready = () => $("#actions button.main:enabled").waitFor();
  const issue = async text => {
    await $("#class-issue").filter({hasText:text}).waitFor();
    assert.ok(await save.isDisabled());
  };
  const file = join(dir,"assets/content/classes/trail_warden/class.lua");
  const source = join(dir,"assets/content/classes/pugilist/class.lua");
  const before = await readFile(source,"utf8");
  await $("#browse").click();
  await $("#classes-tab").click();
  await button("New class").click();
  await name.fill("Trail Warden");
  assert.equal(await id.inputValue(),"trail_warden");
  await about.fill("Hold the line and turn defence into momentum.");
  await id.fill("../unsafe");
  await issue("lowercase");
  await id.fill("pugilist");
  await issue("already");
  await id.fill("trail_warden");
  await ready();
  await button("Delete Trail Warden Insight").click();
  await issue("at least 3");
  await button("Undo").click();
  await button("Change Trail Warden Insight").click();
  await page.locator('[id="fragment-name-starter draw"]').fill("Trail Warden Instinct");
  await button("Finish changing Trail Warden Instinct").click();
  await pick("Copy a saved deck","Pugilist");
  await pick("Add an effect that’s in the game","Hard to hurt");
  await ready();
  assert.ok((await $("#result .changes").textContent()).includes("trail_warden_instinct"));
  await assert.rejects(readFile(file),{code:"ENOENT"});
  if (process.env.SHOTS) {
    await page.setViewportSize({width:1440,height:960});
    await $("#form").evaluate(el=>el.scrollTop=0);
    await page.screenshot({path:join(process.env.SHOTS,"new-class.png")});
    await page.setViewportSize({width:1280,height:800});
  }
  await pick("Add a card","Test slip");
  await button("1 more Test slip").click();
  await focused(button("1 more Test slip"));
  await button("1 fewer Test slip").click();
  await fresh("class");
  await name.fill("Second Warden");
  await about.fill("Keep this draft separate.");
  await id.fill("reserve_custom");
  await name.fill("Reserve Warden");
  assert.equal(await id.inputValue(),"reserve_custom");
  await savedWork(w=>w.classes?.drafts.filter(e=>e.draft.new).length===2 &&
    w.classes.drafts.some(e=>e.draft.name==="Reserve Warden"));
  await page.reload();
  await name.waitFor();
  assert.equal(await name.inputValue(),"Reserve Warden");
  await jump("trail_warden");
  await ready();
  assert.equal(await name.inputValue(),"Trail Warden");
  assert.equal(await $("#form .deck-card").filter({hasText:"Test slip"}).count(),1);
  await page.setViewportSize({width:700,height:480});
  assert.ok(await $("#toolbar").evaluate(el=>el.scrollWidth<=el.clientWidth));
  await button("Preview").click();
  await $("#result .starter-gallery").waitFor();
  await button("Edit").click();
  await page.setViewportSize({width:1280,height:800});
  // An external edit after preview must not be silently accepted.
  await appendFile(source,"\n-- revised after preview\n");
  await save.click();
  await issue("changed since");
  await assert.rejects(readFile(file),{code:"ENOENT"});
  await writeFile(source,before);
  await jump("Reserve Warden");
  await jump("Trail Warden");
  await ready();
  await save.click();
  await button("Open it in Decks").waitFor();
  assert.equal(await $("#documents [data-key='classes:trail_warden']").count(),1);
  assert.ok(await id.evaluate(el=>el.readOnly));
  assert.match(await readFile(file,"utf8"),/test_slip/);
  assert.equal(await readFile(source,"utf8"),before);
  await jump("Reserve Warden");
  assert.equal(await about.inputValue(),"Keep this draft separate.");
  await id.fill("trail_warden");
  await issue("already");
  await button("Discard draft").click();
  await agree(page);
  await $("#browse").click();
  await $("#classes-tab").click();
  await $("#list [data-key='classes:trail_warden']").click();
  await about.fill("Guard the path.");
  await ready();
  await save.click();
  await $("#result").getByText(/Saved\./).first().waitFor();
  await savedWork(w=>w.studio.active==="classes:trail_warden"&&!w.classes.drafts.some(e=>e.draft.id==="trail_warden"));
  await page.reload();
  await about.waitFor();
  assert.equal(await about.inputValue(),"Guard the path.");
  await button("New card for this class").click();
  assert.equal(await $(".origin .picker button").innerText(),"Trail Warden");
  await $("#browse").click();
  await $("#classes-tab").click();
  await $("#list [data-key='classes:trail_warden']").click();
  await button("Open it in Decks").click();
  assert.equal(await $("#deck-name").inputValue(),"Trail Warden");
  await fresh("card");
  await pick("From","Trail Warden");
  assert.equal(await field("How many you start with").inputValue(),"0");
}

// The test authors both kinds, recovers an unsaved import and follows
// the same cursor, preview and save paths as a normal card edit.
async function checkPlaceholders(page,{jump,button,pick,field,fresh,savedWork}) {
  const $=s=>page.locator(s);
  const title=text=>$("#form h2").filter({hasText:text}).waitFor();
  const save=async name=>{await button("Save placeholder").click();await title(name);};
  const shot=async file=>{
    if (process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,file)});
  };
  await fresh("placeholder");
  await field("Name").fill("Ember glyph");
  await field("Text alternative").fill("ember");
  await field("Find icon").fill("burning");
  await button("coins/burning").click();
  await shot("icon-library.png");
  await save("Ember glyph");
  await $("input[type=file]").setInputFiles(join(dir,"assets/look/coins/burning.png"));
  await $("#result").getByText(/Local PNG/).waitFor();
  await savedWork(w=>w.placeholders?.some(([,v])=>v.png));
  await page.reload();
  await $("#result").getByText(/Local PNG/).waitFor();
  await button("Save placeholder").click();
  await $("#result").getByText(/^Imported PNG/).waitFor();
  await fresh("placeholder");
  await field("Name").fill("First impact");
  await page.getByText("Combat value",{exact:true}).first().click();
  await pick("Read at","Each direct blow");
  await focused(page.getByRole("button",{name:/^Read at Each direct blow/}));
  await pick("Combat value","Event amount");
  await field("Then add").fill("1");
  await save("First impact");
  await field("Then add").fill("2");
  await button("Undo").click();
  assert.equal(await field("Then add").inputValue(),"1");
  await field("Fallback text").fill("?");
  await button("Save placeholder").click();
  await $("#actions").getByText("Saved",{exact:true}).waitFor();
  await $("#form").evaluate(el=>el.scrollTop=0);
  await shot("combat-value.png");
  await fresh("card");
  await field("Name").fill("Spark strike");
  await pick("Add action","Deal damage");
  await field("Damage").fill("4");
  const wording=field("Wording");
  await wording.fill("Deal .");
  await $("#actions button.main:enabled").waitFor();
  const insert=async (key,pos)=>{
    await wording.evaluate((el,pos)=>el.setSelectionRange(pos,pos),pos);
    await pick("Insert placeholder",key);
  };
  await insert("{damage}",5);
  assert.equal(await wording.inputValue(),"Deal {damage}.");
  await wording.fill("Deal {damage}.\n Impact + 1 = .");
  await insert("Ember glyph",15);
  await insert("First impact",(await wording.inputValue()).length-1);
  assert.equal(await wording.inputValue(),"Deal {damage}.\n{ember_glyph} Impact + 1 = {first_impact}.");
  await $("#result .card img.word-art").waitFor();
  await page.getByText("Try against three enemies").click();
  await button("Test this card").click();
  await $(".sample-caption").getByText(/Impact .*5\./).waitFor();
  await shot("inline-card.png");
  await button("Save to the game").click();
  await title("Spark strike");
  await savedWork(w=>w.studio.active==="cards:spark_strike");
  await page.reload();
  await $("#result .card img.word-art").waitFor();
  assert.match(await wording.inputValue(),/\{first_impact\}/);
  await wording.fill((await wording.inputValue())+" Target: ");
  await $("#wording-description button").filter({hasText:"New placeholder"}).click();
  await field("Name").fill("Target life");
  await page.getByText("Combat value",{exact:true}).first().click();
  await pick("Combat value","Target health");
  await button("Save & insert").click();
  await title("Spark strike");
  assert.match(await wording.inputValue(),/Target: \{target_life\}$/);
  await $("#actions button.main:enabled").waitFor();
  if(!await $("#card-sample").evaluate(s=>s.open)) await $("#card-sample summary").click();
  await button("Test this card").click();
  await $(".sample-caption").getByText(/Target: 100/).waitFor();
  await button("Save to the game").click();
  await $("#result").getByText(/Saved/).first().waitFor();
  await jump("Ember glyph");
  await button("Remove placeholder").click();
  await $("#form").getByText(/Remove the token from its cards/).waitFor();
  await $("#browse").click();
  await $("#placeholders-tab").click();
  await $("#list [data-key='placeholders:first_impact']").click();
  assert.equal(await field("Fallback text").inputValue(),"?");
  await page.setViewportSize({width:700,height:680});
  await $("#browse").click();
  assert.ok(await $("#types").evaluate(el=>el.scrollWidth<=el.clientWidth+1));
  await $("#list [data-key='placeholders:first_impact']").click();
  assert.ok(await $("#toolbar").evaluate(el=>el.scrollWidth<=el.clientWidth+1));
  await page.setViewportSize({width:1280,height:800});
}
// Check the real scrolling pane and its focused field, not just whether
// the new control exists. WebKit used to reset the pane to zero while
// Chrome left the scroll offset alone but lost focus to the body.
async function checkEditorPosition(page, { fresh, pick, field, jump, button }) {
  const form = page.locator("#form");
  const rows = form.locator(".deed");
  const last = rows.last();
  const top = () => form.evaluate((el) => el.scrollTop);
  const settled = () => page.waitForFunction(() => document.querySelector("#actions").textContent.includes("Unsaved"));
  const frames = () =>
    page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
  async function position(element, offset) {
    await element.evaluate((node, offset) => {
      const port = document.getElementById("form");
      port.scrollTop += node.getBoundingClientRect().top - port.getBoundingClientRect().top - offset;
    }, offset);
    await frames();
    const y = await top();
    assert.ok(y > 200, "a long card should be scrolled before the edit");
    return y;
  }
  async function stayed(row, selector, y) {
    await focused(row.locator(selector));
    await settled();
    await frames();
    await focused(row.locator(selector));
    assert.ok(Math.abs((await top()) - y) <= 1, "a visible action moved after redraw");
  }

  await page.setViewportSize({ width: 1280, height: 800 });
  await fresh("card");
  await field("Name").fill("Long scrolled card");
  for (const name of ["Deal damage", "Give an aura", "Gain block", "Deal damage"]) await pick("Add action", name);
  await settled();
  const add = form.getByRole("button", { name: /^Add action / }).first();
  let y = await position(add, 230);
  const preview = page.locator("#result");
  const before = await preview.evaluate((el) => {
    el.scrollTop = 60;
    return el.scrollTop;
  });
  await pick("Add action", "Give an aura");
  const aura = '.picker:has(> label:text-is("Aura")) > button';
  const who = '.picker:has(> label:text-is("Who to")) > button';
  await stayed(last, aura, y);
  assert.equal(await preview.evaluate((el) => el.scrollTop), before);
  await pick("Aura", "Bleeding", last);
  await stayed(last, aura, y);
  await pick("Who to", "You", last);
  await stayed(last, who, y);
  await last.locator(who).press("Enter");
  await page.locator('.panel:visible [aria-expanded="true"]').waitFor();
  await page.keyboard.press("Escape");
  await stayed(last, who, y);
  await pick("Who to", "The target", last);
  await stayed(last, who, y);
  await last.locator(who).press("ArrowDown");
  await page.locator('.panel:visible [aria-expanded="true"]').waitFor();
  await page.keyboard.press("Tab");
  await stayed(last, aura, y);

  // Both the calculation and condition contain the same status picker.
  // Opening and changing one must preserve the other and its expansion.
  await last.locator("summary").first().click();
  await pick("Amount based on", "Status stacks", last);
  await last.locator("summary").last().click();
  await pick("Check", "Status stacks", last);
  const condition = last.locator("details").last();
  y = await position(condition, 145);
  await pick("Count status", "Bleeding", condition);
  await stayed(condition, '.picker:has(> label:text-is("Count status")) > button', y);
  assert.equal(await last.locator("details[open]").count(), 2);

  // Hold a preview until after the designer has selected text elsewhere.
  // A late focus task would move the viewport and erase that selection.
  async function whileChecking(target, interact) {
    let release;
    const pending = new Promise((done) => {
      release = done;
    });
    const checking = (request) => request.url().endsWith("/ask") && request.postDataJSON().do === "try new";
    const delay = async (route) => {
      if (checking(route.request())) await pending;
      await route.continue();
    };
    await page.route("**/ask", delay);
    const response = page.waitForResponse((r) => checking(r.request()));
    try {
      await pick("Who to", target, last);
      await interact();
    } finally {
      release();
      await response;
      await page.unroute("**/ask", delay);
    }
    await settled();
    await frames();
  }
  const wording = field("Wording");
  await whileChecking("Every enemy", async () => {
    await wording.evaluate((el) => {
      el.scrollIntoView({ block: "center" });
      el.focus({ preventScroll: true });
      el.setSelectionRange(1, 4, "backward");
    });
    y = await top();
  });
  const selection = () => wording.evaluate((el) => [el.selectionStart, el.selectionEnd, el.selectionDirection]);
  await focused(wording);
  assert.deepEqual(await selection(), [1, 4, "backward"]);
  assert.equal(await top(), y);
  await jump("Flurry of Blows");
  await jump("Long scrolled card");
  assert.deepEqual(await selection(), [1, 4, "backward"]);
  assert.equal(await top(), y);

  // Even a picker inside the panel receiving the result must remain
  // usable until the author makes a selection.
  const starting = page.getByRole("combobox", { name: "Search: Starting aura" });
  await whileChecking("The target", async () => {
    await preview.locator(".sample summary").click();
    await preview.getByRole("button", { name: /^Starting aura / }).click();
    await preview.locator('.panel:visible [aria-expanded="true"]').waitFor();
    await starting.fill("Bleed");
  });
  await focused(starting);
  assert.equal(await starting.inputValue(), "Bleed");
  await starting.press("Enter");
  await frames();
  await focused(preview.getByRole("button", { name: /^Starting aura Bleeding/ }));

  // A row created near the bottom may need more room than the button.
  // Only bring the newly inserted row up to the viewport's lower edge.
  await page.setViewportSize({ width: 700, height: 480 });
  const height = await form.evaluate((el) => el.clientHeight);
  y = await position(add, height - 55);
  await pick("Add action", "Gain block");
  await settled();
  await frames();
  await focused(last.locator("input[type=number]").first());
  const bounds = await last.boundingBox(),
    pane = await form.boundingBox();
  assert.ok(
    (await top()) > y && Math.abs(bounds.y + bounds.height - pane.y - pane.height) < 2,
    "scroll only enough for the added row",
  );
  await last.getByRole("button", { name: /^Move up/ }).click();
  await focused(rows.nth(-2).locator("input[type=number]").first());
  assert.equal(await last.locator("details[open]").count(), 2);
  assert.equal(await rows.nth(-2).locator("details[open]").count(), 0);
  await rows
    .nth(-2)
    .getByRole("button", { name: /^Remove:/ })
    .click();
  await focused(last.locator(aura));
  await button("Preview").click();
  await button("Edit").click();
  assert.ok((await top()) > 200);
  await page.setViewportSize({ width: 1280, height: 800 });
}

async function focused(locator) {
  const elsewhere = await locator.evaluate((el) =>
    el === document.activeElement ? "" : document.activeElement.outerHTML.slice(0, 180),
  );
  assert.equal(elsewhere, "", "expected focus on " + locator + ", found " + elsewhere);
}

// Use an actual scripted definition and the same saved tags in a rule,
// a hidden aura and Browse. All files live in the disposable test project.
async function checkTags(page, { tab, jump, fresh, pick, field, button, checked, savedWork }) {
  const $ = (s) => page.locator(s);
  const tags = page.getByRole("combobox", { name: "Tags", exact: true });
  const labels = () => $(".definition-field .keywords button").allTextContents();
  const shot = async (file) => {
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, file) });
  };
  const save = async (name) => {
    await button("Save in debug").click();
    await page
      .getByText("Saved and reopened " + name)
      .first()
      .waitFor();
  };
  async function add(label) {
    await tags.fill(label);
    await page.getByRole("option", { selected: true }).waitFor();
    await tags.press("Enter");
    await focused(tags);
  }
  const workspace = async (kind) => {
    await tab(kind);
    await page.getByRole("radio", { name: "Debug only" }).check();
    await $("#find").fill("");
    await $('select[aria-label="Filter library"]').selectOption("");
    await field("Editing").selectOption("");
    if (kind === "effects") await field("Used by").selectOption("");
  };
  await page.setViewportSize({ width: 1280, height: 850 });
  await workspace("effects");
  await jump("Briar mantle");
  await add("Thorns");
  await add("Guard line");
  await button("Remove guard_line").click();
  await focused(tags);
  await button("Undo").click();
  assert.deepEqual(await labels(), ["thorns×", "guard_line×"]);
  await save("Briar mantle");
  const source = await readFile(join(dir, "scenarios/content/test_tags.lua"), "utf8");
  assert.match(source, /-- keep this hook\n  on_turn = function\(game\) game:gain_block\(1\) end/);
  await fresh("effect");
  await $("#effect-name").fill("Briar echo");
  await add("thorns");
  await add("rebound");
  await savedWork((w) => w.rules?.some(([, v]) => v.draft?.Name === "Briar echo" && v.draft.Tags?.includes("rebound")));
  await page.reload();
  await tags.waitFor();
  assert.deepEqual(await labels(), ["thorns×", "rebound×"]);
  await save("Briar echo");
  await fresh("aura");
  await $("#effect-name").fill("Briar guard");
  await field("Max stacks").fill("3");
  await add("thorn_guard");
  await add("guard_line");
  await pick("Add effect", "Briar echo");
  await field("Strength").fill("2");
  await save("Briar guard");
  assert.deepEqual(await labels(), ["thorn_guard×", "guard_line×"]);
  await fresh("effect");
  await $("#effect-name").fill("Briar riposte");
  await add("thorns");
  await add("conditional");
  await button("Add condition").click();
  await pick("Check", "Has aura tag");
  await pick("Who", "You");
  await pick("Aura tag", "thorn_guard");
  await button("Add condition").click();
  const second = $(".condition").nth(1);
  await pick("Check", "Has effect tag", second);
  await pick("Who", "You", second);
  await pick("Effect tag", "rebound", second);
  await focused(second.getByRole("button", { name: "Effect tag rebound" }));
  await pick("Amount based on", "Tagged effect strength");
  const then = page.getByRole("region", { name: "Then", exact: true });
  await pick("Whose", "You", then);
  await pick("Effect tag", "rebound", then);
  await checked();
  assert.doesNotMatch(await $("#effect-text").inputValue(), /thorn_guard|rebound/);
  await save("Briar riposte");
  await second.getByRole("button", { name: "Effect tag rebound" }).waitFor();
  await $("#trial-setup summary").click();
  await pick("Starting status", "Briar guard");
  await checked();
  await $("#trial-setup summary").click();
  const attack = $(".rule-move").filter({ hasText: "Test tap" }).first();
  await attack
    .getByText(/4 Protection/)
    .first()
    .waitFor();
  await $("#form").evaluate((el) => (el.scrollTop = 0));
  await $("#result").evaluate((el) => (el.scrollTop = 0));
  await shot("tag-rule.png");
  await workspace("effects");
  const filter = field("Filter by tag");
  await filter.selectOption("thorns");
  await $("#list-view").click();
  assert.equal(await $("#list .tile").count(), 3);
  await shot("effect-tags.png");
  await $("#find").fill("mantle");
  assert.equal(await $("#list .tile").count(), 1);
  await $("#list .tile").click();
  await button("Remove guard_line").click();
  await save("Briar mantle");
  await $("#browse").click();
  assert.equal(await filter.inputValue(), "thorns");
  assert.equal(await $("#find").inputValue(), "mantle");
  assert.equal(await $(".definition-tags").innerText(), "thorns");
  await page.setViewportSize({ width: 700, height: 480 });
  assert.ok(await $("#criteria").evaluate((el) => el.scrollWidth <= el.clientWidth + 1));
  await $("#find").fill("");
  await $("#grid-view").click();
  assert.equal(await $("#list .tile").count(), 3);
  await workspace("auras");
  await filter.selectOption("thorn_guard");
  assert.equal(await $("#list .tile").count(), 1);
  await $("#list .tile").click();
  await add("growth");
  await button("Reset").click();
  assert.deepEqual(await labels(), ["thorn_guard×", "guard_line×"]);
  await $("#browse").click();
  await page.getByRole("radio", { name: "Game content" }).check();
  assert.equal(await filter.locator("option[value=thorn_guard]").count(), 0);
  await page.setViewportSize({ width: 1280, height: 800 });
}

// Two windows share one project. A late navigation write must not replace
// a draft in the first window, even when the second client closes.
async function checkParkedChanges(page,{tab,jump,fresh,field,button,savedWork}) {
  const $ = selector => page.locator(selector);
  await tab("cards");
  await savedWork(work => work?.studio.active === "browse" || !work?.studio.active);
  const peer = await browser.newPage();
  try {
    await peer.goto(page.url());
    await peer.locator("#find").waitFor();
    await fresh("card");
    await field("Name").fill("Window A");
    await savedWork(work => work.drafts.some(d => d.draft.name === "Window A"));
    await peer.locator("#find").fill("Claw");
    await peer.locator("#recovery-copy").waitFor();
    await peer.reload();
    await peer.locator("#recovery-copy").waitFor();
    assert.equal(await peer.locator("#find").inputValue(),"Claw");
  } finally {
    await peer.close();
  }
  await page.reload();
  await page.locator("#form input").first().waitFor();
  assert.equal(await field("Name").inputValue(),"Window A");
  assert.ok(await $("#recovery-list option").count() >= 2);

  await fresh("effect");
  await $("#effect-id").fill("stable_id");
  await $("#effect-name").fill("Keep the identifier");
  assert.equal(await $("#effect-id").inputValue(),"stable_id");
  await tab("prices");
  await field("Find a price").fill("");
  await $('[data-price="effects.damage"]').fill("2");
  await button("Save prices").click();
  await $("#result").getByText(/Saved\. Prices/).waitFor();
  await savedWork(work => !work.prices.length);
  assert.match(await readFile(join(dir,"internal/budget/prices.lua"),"utf8"), /damage = 2/);

  // Same-field conflicts require an explicit decision. A reset returns
  // to the newer disk version, never the stale starting value.
  await jump("aura:barbed");
  await field("Max stacks").fill("8");
  await savedWork(work => work.rules.some(([,r]) => r?.draft.Status?.Max === 8));
  const item = join(dir,"assets/content/items/spiked_knuckles.lua");
  const source = await readFile(item,"utf8");
  await writeFile(item,source.replace("max_stacks = 99","max_stacks = 34"));
  await page.reload();
  const resolve = field("Resolve Max");
  await button("Review on latest version").click();
  await resolve.waitFor();
  assert.match(await $("#form").innerText(), /34/);
  await resolve.selectOption("draft");
  await button("Review on latest version").click();
  assert.equal(await field("Max stacks").inputValue(),"8");
  await button("Reset").click();
  assert.equal(await field("Max stacks").inputValue(),"34");

  // Preserve a one-sided edit to an ordered list as well as the wording.
  await jump("class:shaman");
  await field("Uses per fight").fill("3");
  await savedWork(work => work.rules.some(([,r]) => r?.draft.Quick?.Charges === 3));
  const path = classFile("shaman");
  const original = await readFile(path,"utf8");
  await writeFile(path,original.replace("Draw a bonus card.","Outside wording.").replace("draw_bonus(1)","draw_bonus(2)"));
  await page.reload();
  await button("Review on latest version").click();
  await $("#form textarea").first().waitFor();
  assert.equal(await $("#form textarea").first().inputValue(),"Outside wording.");
  await button("Save to game").click();
  await agree(page);
  await page.getByText(/Saved and reopened Shaman/).waitFor();
  const saved = (await readFile(path,"utf8")).split('id = "shaman"').at(-1);
  assert.match(saved,/charges = 3/);
  assert.match(saved,/Outside wording/);
  assert.match(saved,/draw_bonus\(2\)/);
}

// Reopen a genuine saved workspace with the invalid row an older build
// created. Keep the other edit and price a Lua keyword alongside it.
// A deck can change on disk while you have a draft of it. You can keep the
// draft to compare, or discard it and get the deck that's there now.
async function checkDeckRecovery(page,{button,savedWork}) {
  const $ = selector => page.locator(selector);
  const file = join(dir,"assets/content/classes/pugilist/class.lua");
  const before = await readFile(file,"utf8");
  await $("#browse").click();
  await $("#decks-tab").click();
  await $("#find").fill("Pugilist");
  await $("#list button").first().click();
  const heading = await $("#form h2").first().innerText();
  const more = $('#form button[id^="more-"]').first();
  const count = $("#form .deck-card .row .number").first();
  const start = Number(await count.innerText());
  await more.click();
  await savedWork(work => work?.decks.drafts.some(d => d.key === "game " + heading));
  const outside = before.replace(/deck = \{\s*("\w+", )/, (all,card) => all + card);
  assert.notEqual(outside,before);
  await writeFile(file,outside);
  await page.reload();
  await $("#form h2").getByText("Recover").waitFor();
  await button("Discard draft").click();
  await cancel(page);
  await $("#form h2").getByText("Recover").waitFor();
  await button("Discard draft").click();
  await agree(page);
  await $("#form h2").getByText(heading,{exact:true}).waitFor();
  assert.equal(await $("dialog").filter({visible:true}).count(),0);
  assert.equal(await $("#form .problem").count(),0);
  assert.ok(Number(await count.innerText()) >= start);
  await savedWork(work => !work.decks.drafts.some(d => d.key === "game " + heading));
  await writeFile(file,before);
}

async function checkPriceRecovery(page,{tab,button,field,savedWork}) {
  const prices = join(dir,"internal/budget/prices.lua");
  const before = await readFile(prices,"utf8");
  await tab("prices");
  const input = key => page.locator(`[data-price="effects.${key}"]`);
  await field("Find a price").fill("");
  await input("damage").fill("1.7");
  await savedWork(w => w?.studio.active === "prices" && w.prices.some(d=>d.name==="damage" && d.value===1.7));
  const url = page.url();
  await page.goto("about:blank");
  await writeFile(join(dir,"assets/content/cards/price_test.lua"),`
card { id = "test_variable_price", name = "Test variable price", cost = "1-6", suits = function() return 1 end,
  on_use = { damage(1,{value="health"}) } }
card { id = "test_choice_price", name = "Test choice price", cost = "1-6", suits = function() return 1 end,
  choose = { find = 2, heal = 8 } }
`);
  const endpoint = new URL("/recovery/shared/work",url);
  const {revision,work} = await (await fetch(endpoint)).json();
  work.prices.push({group:"effects",name:"combat-dependent effect",value:1.5,was:null});
  const stored = await fetch(endpoint,{method:"PUT",body:JSON.stringify({revision,work})});
  assert.equal((await stored.json()).copy,"shared");
  await page.goto(url);
  await button("Remove obsolete entry").waitFor();
  assert.equal(await input("combat-dependent effect").count(),0);
  await page.getByText(/Your draft value was 1\.5/).waitFor();
  await page.getByRole("region",{name:"Combat-dependent effects"}).getByText(/Test variable price/).waitFor();
  assert.equal(await input("damage").inputValue(),"1.7");
  await button("Remove obsolete entry").click();
  await savedWork(w=>w.prices.length===1 && w.prices[0].name==="damage");
  await input("or").fill("0");
  await savedWork(w=>w.prices.some(d=>d.name==="or" && d.value===0));
  await page.locator("#actions button:enabled").filter({hasText:"Save prices"}).waitFor();
  assert.equal(await readFile(prices,"utf8"),before);
  await button("Save prices").click();
  await page.locator("#result").getByText(/Saved\. Prices/).waitFor();
  await savedWork(w=>!w.prices.length);
  const saved = await readFile(prices,"utf8");
  assert.match(saved,/damage = 1\.7,/);
  assert.match(saved,/\["or"\] = 0,/);
  assert.doesNotMatch(saved,/combat-dependent effect/);
  await page.reload();
  await input("or").waitFor();
  assert.equal(await input("or").inputValue(),"0");
  assert.equal(await input("damage").inputValue(),"1.7");
  assert.equal(await page.locator("#result .problem").count(),0);
}

// Exercise the real game workspace on a disposable project. A parked draft
// is independent of the new ability and its proposed replacement.
async function checkAbilities(page,{tab,button,field,fresh,jump,pick,checked,savedWork}) {
  const $ = selector => page.locator(selector);
  const name = $("#ability-name"), id = $("#ability-id");
  const save = async label => {
    await button("Save to game").click();
    await agree(page);
    await $("#trial-info").getByText("Saved and reopened "+label,{exact:true}).waitFor({state:"attached"});
    await $("#form h2").getByText(label,{exact:true}).waitFor();
  };
  await tab("abilities");
  await $("#criteria").getByText("Game content",{exact:true}).click();
  await $("#find").fill("Shaman");
  await $("#list button").filter({hasText:/Light fingers/}).click();
  await checked();
  await button("Use ability").click();
  await $("#trial-result").getByText(/6 cards in hand · 1 bonus card/).waitFor();
  await button("Restart").click();
  await tab("abilities");
  await $("#find").fill("Pugilist");
  await $("#list button").filter({hasText:/Deep breath/}).click();
  await checked();
  assert.equal(await name.inputValue(),"Deep breath");
  await button("Duplicate").click();
  await name.fill("Second wind");
  await field("Uses per fight").fill("2");
  await fresh("ability");
  await name.fill("Brace yourself");
  assert.equal(await id.inputValue(),"brace_yourself");
  await field("Uses per fight").fill("3");
  await pick("Add action","Deal damage");
  await checked();
  assert.match(await $("#trial-info").innerText(),/Choose an enemy/);
  await field("Ability description").fill("Gain ");
  await pick("Insert placeholder","{block}");
  assert.equal(await field("Ability description").inputValue(),"Gain {block}");
  await field("Ability description").fill("");
  await checked();
  await button("Use ability").click();
  await $("#trial-info").getByText(/2 uses left/).waitFor();
  assert.equal(await button("Use ability").count(),1);
  await pick("Give to","Pugilist");
  await checked();
  assert.match(await $("#replacement").innerText(),/Deep breath/);
  await savedWork(w => w?.rules?.some(([,r])=>r?.draft.Quick?.Owner==="brace_yourself" && r.owner.ID==="pugilist"));
  await page.reload();
  await $("#replacement").filter({hasText:"Pugilist"}).waitFor();
  // An open inline draft would lose its original source identity if
  // another tab could silently replace that class's ability.
  await jump("class:pugilist");
  await field("Uses per fight").fill("8");
  await jump("Brace yourself");
  await button("Save to game").click();
  await $("dialog.question[open]").getByText(/Save or reset/).waitFor();
  await agree(page);
  await jump("class:pugilist");
  assert.equal(await field("Uses per fight").inputValue(),"8");
  await button("Reset").click();
  await jump("Brace yourself");
  await save("Brace yourself");
  const content = classFile("pugilist");
  assert.match(await readFile(content,"utf8"),/ability = "brace_yourself"/);
  await jump("Second wind");
  assert.equal(await field("Uses per fight").inputValue(),"2");
  await id.fill("brace_yourself");
  await $("#trial-result .problem").filter({hasText:/already/}).waitFor();
  assert.ok(await button("Save to game").isDisabled());
  await id.fill("second_wind");
  await save("Second wind");
  await page.reload();
  await checked();
  await jump("ability:brace_yourself");
  await checked();
  assert.equal(await field("Uses per fight").inputValue(),"3");
  assert.equal(await $("#form [id^='action-active-']").count(),2);
  assert.match(await $("#form").innerText(),/Used by Pugilist/);
  if (process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,"ability.png")});
  await field("Uses per fight").fill("5");
  await save("Brace yourself");
  const look = $("#form .look").first();
  await pick("Movement","bonk",look);
  await look.locator("canvas[aria-label*=Bonk]").waitFor();
  await look.getByRole("button",{name:"Save how it looks"}).click();
  await look.getByText(/Saved\./).waitFor();
  const visuals = await readFile(join(dir,"assets/look/moves/cards.lua"),"utf8");
  assert.match(visuals,/ability \{ id = "marta", moves = \{ "bonk" \}/);
  await page.setViewportSize({width:700,height:680});
  await tab("abilities");
  await $("#find").fill("");
  await $('#criteria select[aria-label="Filter library"]').selectOption("free");
  await $("#list button").filter({hasText:/Deep breath/}).click();
  assert.equal(await name.inputValue(),"Deep breath");
  await pick("Give to","Pugilist");
  await button("Preview").click();
  await save("Deep breath");
  assert.match(await readFile(content,"utf8"),/ability = "pugilist_original"/);
  await jump("ability:second_wind");
  await button("Remove ability").click();
  await agree(page);
  await button("Remove ability").waitFor({state:"detached"});
  assert.doesNotMatch(await readFile(join(dir,"assets/content/editor_abilities.lua"),"utf8"),/second_wind/);
  await page.setViewportSize({width:1280,height:800});
}

// Drive the real editor in the temporary checkout. A valid preview is
// still only a draft, and a later disk change must invalidate that preview.
async function checkLua(page, {jump,field,savedWork}) {
  const $ = selector => page.locator(selector);
  const file = "assets/content/cards/test_slip.lua", debug = "scenarios/content/test_tags.lua";
  const read = name => readFile(join(dir,name),"utf8");
  const editor = $("#lua-code .cm-content"), menu = $("#lua-file");
  const open = async () => {
    await $("#form .edit-lua").first().click();
    await editor.waitFor();
  };
  const replace = async text => {
    await editor.focus();
    await page.keyboard.press("ControlOrMeta+a");
    await page.keyboard.insertText(text);
    await $("#lua-dirty").waitFor();
  };
  const validate = async () => {
    await $("#lua-check").click();
    await $("#lua-message").filter({hasText:/^Valid\./}).or($("#lua-message.problem")).waitFor();
    assert.ok(await $("#lua-save").isEnabled(),await $("#lua-message").innerText());
  };
  const save = async () => {
    await $("#lua-save").click();
    await agree(page);
  };
  const close = async () => {
    await $("#lua-close").click();
    await $("#lua-dialog").waitFor({state:"hidden"});
  };
  await jump("Test slip");
  await open();
  assert.equal(await menu.inputValue(), file);
  await page.setViewportSize({width:700,height:480});
  assert.ok(await $("#lua-dialog").evaluate(el => el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight));
  if (process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,"lua-small.png")});
  await page.setViewportSize({width:1280,height:800});
  await $("#lua-position").filter({hasText:"Ln 4 "}).waitFor();
  await editor.focus();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Tab");
  assert.equal(await editor.evaluate(el=>el===document.activeElement),false);
  await $("#lua-find").click();
  await $(".cm-search input[name=search]").fill("times");
  await page.keyboard.press("Escape");
  await editor.waitFor();
  await replace("local value = }");
  await page.keyboard.press("ControlOrMeta+s");
  await $("#lua-message button").click();
  assert.ok(await $("#lua-save").isDisabled());
  assert.equal(await read(file), testCard);
  await $("#lua-undo").click();
  await $("#lua-dirty").waitFor({state:"hidden"});
  await $("#lua-redo").click();
  await $("#lua-dirty").waitFor();
  await $("#lua-reset").click();
  await agree(page);
  await $("#lua-dirty").waitFor({state:"hidden"});
  const changed = testCard.replace("Test slip","Lua slip");
  await replace(changed);
  await validate();
  await $("#lua-diff").getByText(/Lua slip/).waitFor();
  assert.equal(await read(file), testCard);
  if (process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,"lua.png")});
  await savedWork(work => work.lua?.Text === changed);
  await page.reload();
  await editor.waitFor();
  assert.ok(await $("#lua-save").isDisabled());
  await menu.selectOption(debug);
  await cancel(page);
  assert.equal(await menu.inputValue(),file);
  await validate();
  await save();
  await $("#lua-dialog").waitFor({state:"hidden"});
  assert.equal(await read(file),changed);
  assert.equal(await field("Name").inputValue(),"Lua slip");
  await open();
  assert.match(await editor.innerText(), /Lua slip/);
  await replace(testCard);
  await validate();
  await writeFile(join(dir,file),changed+"-- outside\n");
  await save();
  await $("#lua-message").filter({hasText:"changed on disk"}).waitFor();
  assert.match(await editor.innerText(), /Test slip/);
  assert.match(await $("#lua-diff").innerText(), /outside/);
  assert.equal(await read(file),changed+"-- outside\n");
  // Restore the original dependency. A reload keeps the pending edit
  // when there is no longer a conflict with the opened file.
  await writeFile(join(dir,file),changed);
  await $("#lua-reload").click();
  await validate();
  await save();
  await $("#lua-dialog").waitFor({state:"hidden"});
  assert.equal(await read(file),testCard);

  // Editing a Lua-only debug effect must leave a game form draft intact.
  await field("Name").fill("Still typing");
  await jump("Briar mantle");
  const before = await read(debug);
  await open();
  assert.equal(await menu.inputValue(),debug);
  assert.equal(await $("#lua-space").innerText(),"Debug");
  await $("#lua-notice").waitFor();
  await editor.focus();
  await page.keyboard.insertText("-- saved from Studio\n");
  await validate();
  await save();
  await $("#lua-dialog").waitFor({state:"hidden"});
  assert.equal(await read(debug),"-- saved from Studio\n"+before);
  await open();
  await $("#lua-position").filter({hasText:"Ln 2 "}).waitFor();
  await close();
  await jump("Still typing");
  assert.equal(await field("Name").inputValue(),"Still typing");
  await field("Name").fill("Test slip");
  await $("#browse").click();
  await $("#open-lua").click();
  await editor.waitFor();
  await menu.selectOption(debug);
  await $("#lua-space").filter({hasText:"Debug"}).waitFor();
  await close();

  // A broken game file on disk prevents ordinary forms from starting.
  // Fix the file through the same source editor without loading a catalog.
  await savedWork(work => !work.lua && !work.drafts.length);
  await writeFile(join(dir,file), "local incomplete = }");
  await page.reload();
  await $("#form").getByRole("button", { name:"Edit Lua" }).click();
  await editor.waitFor();
  assert.equal(await menu.inputValue(),file);
  await replace(testCard);
  await validate();
  await save();
  await $("#browse").waitFor();
  assert.equal(await read(file),testCard);
}

// Make an enchantment, put it on a new kind of die, and try both in a fight. Each has to survive a reload before you
// save it, and come back the same afterwards.
async function checkDice(page,{jump,button,pick,field,fresh,find,tab,savedWork}) {
  const $=s=>page.locator(s);
  const file=()=>readFile(join(dir,"assets/content/dice.lua"),"utf8");
  const title=text=>$("#form h2").filter({hasText:text}).waitFor();
  const shot=async name=>{ if(process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS,name)}); };
  const story=name=>$(".die-stories > div").filter({hasText:name});
  const stored=type=>work=>work?.dice?.some(([key])=>key.startsWith(type+":"));
  const before=await file();

  await fresh("enchantment");
  await field("Name").fill("Test Ember");
  assert.equal(await field("ID").inputValue(),"test_ember");
  await pick("Symbol","block");
  await button("Add trigger").click();
  assert.ok(await button("Save enchantment").isDisabled());
  await pick("Add action","Gain block");
  await field("Block").fill("3");
  await button("Suggest wording").click();
  assert.match(await field("Wording").inputValue(),/^When you spend this die, gain 3 block$/);
  await $(".die-says").getByText("When you spend this die, gain 3 block").waitFor();
  await $(".die-whole").getByText("Test Ember").waitFor();
  await pick("Card","Test slip");
  await story("With this die").getByText(/3 block/).waitFor();
  assert.equal(await story("With a plain die").getByText(/3 block/).count(),0);
  await page.getByText("Leave it",{exact:true}).click();
  await story("With this die").getByText(/Your turn ends/).waitFor();
  assert.equal(await story("With this die").getByText(/3 block/).count(),0);
  await savedWork(stored("enchantments"));
  await page.reload();
  assert.equal(await field("Block").inputValue(),"3");
  await page.getByText("Either",{exact:true}).click();
  await shot("enchantment.png");
  await button("Save enchantment").click();
  await title("Test Ember");
  assert.equal(await field("ID").getAttribute("readonly"),"");
  assert.match(await file(),/id = "test_ember",\s+name = "Test Ember", symbol = "block", goes_on = "either"/);
  await page.getByText("Nothing in the game gives you this yet.").waitFor();

  await fresh("enchantment");
  await field("Name").fill("Test Burden");
  await page.getByText("Yes",{exact:true}).click();
  await page.getByText("One side",{exact:true}).click();
  await $(".segments").filter({hasText:"That side shows"}).getByText("1",{exact:true}).click();
  const up=side=>$(".die-net button").nth([1,2,3,6,5,4].indexOf(side));
  await page.waitForFunction(()=>document.querySelector(".die-net .die-mark.curse"));
  await up(5).click();
  await page.getByRole("button",{name:"Side 5 shows 1, Test Burden",exact:true}).waitFor();
  await focused(up(5));
  await button("Save enchantment").click();
  await title("Test Burden");

  await fresh("die");
  await field("Name").fill("Test Split Die");
  await field("Side 6").fill("7");
  await $("#result").getByText(/Give each side a number from 1 to 6/).waitFor();
  assert.ok(await button("Save die").isDisabled());
  for (const [i,n] of [2,2,2,5,5,5].entries()) await field("Side "+(i+1)).fill(String(n));
  await button("Add enchantment").click();
  await pick("Enchantment","Test Ember");
  await $(".die-whole").getByText("Test Ember").waitFor();
  await up(6).click();
  await pick("Card","Test slip");
  await story("With this die").getByText("It shows 5.").waitFor();
  await story("With this die").getByText(/3 block/).waitFor();
  await savedWork(stored("dice"));
  await page.reload();
  assert.equal(await field("Side 6").inputValue(),"5");
  await field("How many you can add during a run").fill("1");
  await shot("die.png");
  await button("Save die").click();
  await title("Test Split Die");
  assert.ok((await file()).includes('die { id = "test_split_die", name = "Test Split Die", numbers = { 2, 2, 2, 5, 5, 5 }, enchantments = { "test_ember" }, holds = 1 }'));

  // Undoing everything is the same as no draft. A die that uses an enchantment keeps it from going.
  await field("Side 1").fill("3");
  await button("Undo").click();
  assert.equal(await field("Side 1").inputValue(),"2");
  await $("#actions").getByText("Saved").waitFor();
  await find("enchantments","Test Ember");
  await button("Remove enchantment").click();
  await agree(page);
  await $("#form .problem").getByText(/test_ember/).waitFor();
  await tab("dice");
  await shot("dice-library.png");
  for (const [type,name] of [["dice","Test Split Die"],["enchantments","Test Ember"],["enchantments","Test Burden"]]) {
    await find(type,name);
    await button(type==="dice"?"Remove die":"Remove enchantment").click();
    await agree(page);
    await $("#documents").getByText(name,{exact:true}).waitFor({state:"detached"});
  }
  assert.equal((await file()).replace(/\s+/g," ").trim(),before.replace(/\s+/g," ").trim());
}

// Exercise the same schema that drives Core's real form in a disposable
// project. The effect lists and scripts come from the loaded definitions.
async function tryCore(page) {
  const click = id => page.locator("#core-" + id).click();
  await click("open");
  await page.locator("#core-group").selectOption("Gear");
  await page.locator("#core-entry").selectOption("gauntlet");
  const amount = page.locator("#core-fields input[type=number]").last();
  await amount.fill("6");
  await click("validate");
  await page.locator("#core-status").getByText("Valid Core pack.").waitFor();
  await page.locator("#core-chapter").selectOption("vault");
  await page.locator("#core-phase").fill("2");
  await click("trial");
  await page.locator("#core-output").getByText("Candidate deals").waitFor();
  assert.match(await page.locator("#core-output").innerText(),/limit 1/);
  await click("mode");
  await page.locator("#core-source .cm-editor").waitFor();
  await click("mode");
  await click("save");
  await page.locator("dialog.question").getByRole("button",{name:"Save Core",exact:true}).click();
  await page.locator("#core-status").getByText("Saved Core.").waitFor();
  const saved = await readFile(join(dir,"assets/core/core.lua"),"utf8");
  assert.match(saved,/amount=6/);
  assert.match(saved,/thorns=function\(damage\)/);
  await click("close");
}
