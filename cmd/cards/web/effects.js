// The simulation supplies legal combinations and evaluates every draft. This
// view owns selection and presentation only, including the trial's command list.
import { make as el } from "./make.js";
import { picker, segments } from "./picker.js";

const $ = id => document.getElementById(id);
const button = (label, run, primary = false) => el("button", { type: "button", class: primary ? "main" : "", onclick: run }, label);
const small = text => el("p", { class: "small quiet" }, text);
const box = (label, control) => el("label", { class: "rule-field" }, el("span", {}, label), control);
const row = (...children) => el("div", { class: "rule-row" }, ...children);
const check = (label, checked, update) => el("label", {}, el("input", { type: "checkbox", checked, onchange: e => update(e.target.checked) }), " " + label);
const labels = {
  on_play: "After playing a card", on_attack: "Each attack resolution", on_blow: "Each direct blow",
  on_hit: "Any hit", on_turn: "Turn starts", on_wait: "Player ends turn", on_item: "Item activated",
  on_ability: "Ability used", on_enemy_move: "Enemy move resolves", on_health_loss: "You lose health",
  on_enemy_loss: "Enemy loses health", on_fight_end: "Fight won", on_unhurt: "No attack got through",
  before_attack: "Calculate attack damage", before_blow: "Calculate a hit", before_cost: "Calculate card cost",
  from_aura: "Status or reflected damage (1 or 0)", preparation: "Preparation move (1 or 0)",
  interrupted: "Other action since last play (1 or 0)", last_action_lost: "Health lost during previous action",
  last_action_enemy_loss: "Enemy health lost during previous action", pips_locked: "Pips locked this round",
  aura_loss: "Health lost to statuses and reflection", enemy_aura_loss: "Enemy loss to statuses and reflection",
  hand: "Cards in hand excluding this play", repeat: "Automatic repeat (1 or 0)", blow_number: "Blow number in this play",
  health_before: "Health before this loss", health_after: "Health after this loss",
  same: "Prior plays of this name in a row", same_copy: "Prior plays of this exact copy in a row",
  attack_streak: "Prior attacks in a row", same_target: "Prior plays at this target in a row",
  spent: "Exertion spent this round", exertion: "Exertion on the bar", room: "Unused capacity",
  cards_paid: "Spent playing cards", dodge_paid: "Spent dodging", forced: "Forced exertion",
  lost: "Health lost this round", enemy_loss: "Health lost by all enemies", target_loss: "Health lost by this target",
  front_loss: "Health lost by enemy in rank 1", previous_end: "Bar at last turn end", previous_spent: "Spent last round",
  strength: "Effect strength × stacks", one: "Constant 1", size: "Event amount", missing: "Missing health",
  is_attack: "Attack card (1 or 0)", damage: "Add damage to each blow", first_hit: "Add damage to first blow",
  hit_damage: "Add damage against this target", discount: "Reduce cost", surcharge: "Increase cost",
  gain: "Gain a status", apply: "Give target a status", block: "Gain block", tire: "Add exertion",
  recover: "Recover exertion", next: "Next turn", playable: "Next playable turn", item: "Equipment",
};
const words = key => labels[key] ?? key.replace(/^on_/, "").replaceAll("_", " ").replace(/^./, c => c.toUpperCase());
// The simulation supplies the legal keys. Group the longer lists for browsing,
// leaving new keys visible even before they have a category.
const triggerGroups = {
  "Fight and turn": ["on_fight_start", "on_turn", "on_wait", "on_fight_end"],
  "Cards and abilities": ["on_play", "on_item", "on_ability", "on_chain", "on_finisher", "on_clear", "on_overexert"],
  "Cost and damage": ["before_cost", "before_attack", "before_blow"],
  "Attacks": ["on_attack", "on_blow", "on_hit", "on_kill", "on_break", "on_push", "on_collide", "on_strike", "on_act"],
  "Health and defence": ["on_health_loss", "on_enemy_loss", "on_hurt", "on_unhurt", "on_dodge", "on_blind", "on_blind_early"],
  "Enemy moves": ["on_landing", "on_enemy_move"],
};
const valueGroups = {
  "Effect": ["strength", "one", "size"],
  "Cards and streaks": ["same", "same_copy", "attack_streak", "same_target", "interrupted", "is_attack", "printed_cost", "repeat", "blow_number", "hand"],
  "Health and defence": ["health", "missing", "block", "target_health", "health_before", "health_after", "lost", "healed", "target_loss", "front_loss", "enemy_loss", "enemy_healed", "aura_loss", "enemy_aura_loss"],
  "Exertion": ["exertion", "spent", "room", "cards_paid", "dodge_paid", "forced", "recovered", "opening", "peak", "locked", "pips_locked", "strains"],
  "This round": ["round", "plays", "attacks", "hits", "items", "abilities", "enemies", "enemy_attacks", "preparations"],
  "Event details": ["from_aura", "physical", "fire", "poison", "true_damage", "preparation"],
  "Previous action or round": ["last_action_lost", "last_action_enemy_loss", "previous_spent", "previous_end", "previous_lost", "previous_enemy_loss"],
  "Whole fight": ["fight_plays", "fight_spent", "fight_lost", "fight_enemy_loss"],
};

const measure = key => key === "block" ? "Current block" : words(key);

function fieldPicker(label, list, value, update, groups = {}) {
  const available = new Map(list.map(pair => Array.isArray(pair) ? pair : [pair, groups === valueGroups ? measure(pair) : words(pair)]));
  const choices = [];
  for (const [group, keys] of Object.entries(groups)) {
    for (const id of keys) {
      if (available.has(id)) choices.push({ id, name: available.get(id), group });
      available.delete(id);
    }
  }
  for (const [id, name] of available) choices.push({ id, name });
  return picker(label, choices, value, update);
}

const comparisons = [
  ["<", "<", "Less than"], ["<=", "≤", "At most"], ["=", "=", "Equal to"],
  ["!=", "≠", "Different from"], [">=", "≥", "At least"], [">", ">", "Greater than"],
];

const templates = {
  streak: ["Consecutive damage", "before_attack", "damage", "same", 2],
  discount: ["Repeat discount", "before_cost", "discount", "same", 1],
  reserve: ["Next-turn protection", "on_wait", "gain", "spent", 10],
  guard: ["Protection per attack", "on_attack", "gain", "strength", 10000],
  ability: ["Ability based on enemy losses", "on_ability", "block", "front_loss", 10],
  jacket: ["Block on activation", "on_item", "block", "strength", 10],
};
const fixture = () => ({ Health: 50, TargetHealth: 100, Exertion: 0, Enemy: "debug_target", Status: "", Stacks: 1,
  Hand: ["debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_pause"], Steps: [] });
const noOwner = () => ({ Kind: "", ID: "", Strength: 1 });

export function effectTab({ state, ask, difference, loaded }) {
  let space = "debug", shelf, original, draft, owner = noOwner(), trial = fixture(), dirty = false;
  let status = {};
  let revision = 0, search = "", filter = "", timer, notice = "";
  const active = () => state.view === "effects";
  const trigger = () => shelf.Triggers.find(t => t.When === draft?.Rule.When);
  const request = () => ({ Workspace: space, Revision: shelf.Revision, Original: original?.Lua ?? "", Draft: draft, Attach: owner, Trial: trial, Status: status });
  const safe = () => !dirty || confirm("Discard the unsaved changes to this effect?");

  async function library(id, attachment = noOwner()) {
    const token = ++revision;
    clearTimeout(timer);
    $("form").replaceChildren(small("Loading effects…"));
    $("result").replaceChildren();
    const { result, error } = await ask({ do: "effects", Workshop: { Workspace: space } });
    if (!active() || token !== revision) return;
    if (error) { $("form").replaceChildren(el("p", { class: "problem" }, error), button("Reload", () => library())); return; }
    shelf = result;
    search = filter = "";
    const entry = shelf.Entries.find(e => e.ID === id);
    if (entry) choose(entry);
    else create(attachment.Kind === "item" ? "jacket" : attachment.Kind === "card" ? "streak" : "guard", attachment);
  }

  function list() {
    const ul = el("ul", { class: "list rules" });
    const paint = () => {
      const entries = shelf.Entries.filter(e => (e.Name + " " + e.ID + " " + e.Text + " " + (e.Locked ? "" : words(e.Rule.When))).toLowerCase().includes(search.toLowerCase()) &&
        (!filter || e.Uses?.some(use => use.startsWith(filter + " "))));
      ul.replaceChildren(...entries.map(e => el("li", {}, el("button", { type: "button", "aria-current": original?.ID === e.ID && "true",
        onclick: () => { if (safe()) choose(e); } }, el("span", {}, e.Name), small(e.Locked ? "Lua" : words(e.Rule.When))))));
      if (!entries.length) ul.append(small("No matching effects."));
    };
    $("effect-list").replaceChildren(el("header", {}, el("h1", {}, "Effects"), button("New", () => { if (safe()) create("guard"); })),
      segments("Workspace", [["debug", "Debug only"], ["game", "Game content"]], space, value => {
        if (!safe()) return list();
        space = value; draft = null; library();
      }), small(space === "debug" ? "Experiments stay out of release builds." : "Changes here affect the shipped game."),
      box("Find", el("input", { type: "search", value: search, oninput: e => { search = e.target.value; paint(); } })),
      fieldPicker("Used by", [["", "All effects"], ...kinds()], filter, value => { filter = value; paint(); }), ul);
    paint();
  }

  function kinds() { return [...new Set(shelf.Owners.map(o => o.Kind))]; }

  function create(key, attachment = noOwner()) {
    const [name, When, Do, Value, Cap] = templates[key];
    original = null; owner = attachment; dirty = false;
    const gain = Do === "gain";
    draft = { ID: (space === "debug" ? "debug_" : "") + key + "_effect", Name: name, Text: "", Once: false,
      Rule: { When, Do, Value, Cap, Times: 1, Divide: 1, Minimum: 0, Add: 0, RoundUp: false,
        Aura: gain ? "protection" : "", Turns: gain ? 1 : 0, Delay: key === "reserve" ? "next" : "", Conditions: [], Any: false } };
    if (!trigger().Card && ["card", "fragment"].includes(owner.Kind)) owner = noOwner();
    draft.Text = summary();
    start();
  }

  function choose(entry) {
    original = entry;
    const { ID, Name, Text, Once, Rule } = entry;
    draft = { ID, Name, Text, Once, Rule: structuredClone(Rule) };
    draft.Rule.Conditions ??= [];
    dirty = false; owner = noOwner();
    start();
  }

  function start() {
    trial = fixture();
    $("result").replaceChildren();
    $("form").replaceChildren();
    list(); draw(); $("form").scrollTop = 0;
    schedule();
  }

  function summary() {
    const r = draft.Rule;
    const action = r.Aura ? (r.Do === "gain" ? "Gain " : "Give target ") + words(r.Aura) : words(r.Do);
    const duration = r.Turns ? " for " + r.Turns + (r.Turns === 1 ? " turn" : " turns") : "";
    const conditions = r.Conditions.map(c => measure(c.Value) + " " + c.Op + " " + c.Number);
    const test = conditions.length ? " if " + conditions.join(r.Any ? " or " : " and ") : "";
    const limits = r.Cap < 10000 || r.Minimum ? " (range " + r.Minimum + "–" + r.Cap + ")" : "";
    const amount = measure(r.Value) + (r.Times !== 1 ? " × " + r.Times : "") + (r.Divide !== 1 ? " ÷ " + r.Divide + (r.RoundUp ? " rounded up" : " rounded down") : "") + (r.Add ? " + (" + r.Add + ")" : "");
    return words(r.When) + test + " → " + action + duration + " · " + amount + limits +
      (r.Delay ? " · " + words(r.Delay) : "") + (draft.Once ? " · Once per turn" : "");
  }

  function change(object, key, value, redraw = false) {
    const auto = draft.Text === summary();
    object[key] = value;
    if (object === draft && key === "Name" && !original) {
      draft.ID = (space === "debug" ? "debug_" : "") + value.toLowerCase().replace(/[^a-z0-9]+/g,"_").replace(/^_+|_+$/g,"");
      $("effect-id").value = draft.ID;
    }
    if (auto && key !== "Text") { draft.Text = summary(); $("effect-text").value = draft.Text; }
    dirty = true;
    if (redraw) draw();
    schedule();
  }

  function numeric(label, obj, key, min = 0, max = 10000) {
    return box(label, el("input", { type: "number", min, max, value: obj[key], oninput: e => {
      if (obj === trial) { trial[key] = Number(e.target.value); restart(); }
      else change(obj, key, Number(e.target.value));
    }}));
  }

  function configure(when, action) {
    const r = draft.Rule;
    const t = shelf.Triggers.find(t => t.When === when);
    const next = t.Actions.includes(action) ? action : t.Actions[0];
    const aura = ["gain", "apply"].includes(next);
    const modifier = when.startsWith("before_");
    const auto = draft.Text === summary();
    Object.assign(r, { When: when, Do: next, Value: t.Values.includes(r.Value) ? r.Value : "strength",
      Conditions: r.Conditions.filter(c => t.Values.includes(c.Value)), Delay: modifier || when === "on_fight_end" ? "" : r.Delay,
      Aura: aura ? r.Aura || "protection" : "", Turns: aura ? r.Turns || 1 : 0 });
    if (modifier) draft.Once = false;
    if (!t.Card && ["card", "fragment"].includes(owner.Kind)) owner = noOwner();
    if (auto) draft.Text = summary();
    dirty = true; draw(); schedule();
  }

  function draw() {
    const r = draft.Rule;
    const head = row(el("h2", {}, original ? original.Name : "New effect"), small(space === "debug" ? "Debug only" : "Game content"));
    if (original?.Locked) {
      $("form").replaceChildren(head, small(original.Locked), el("pre", {}, original.Lua));
      $("result").replaceChildren(el("h2", {}, "Used by"), small(original.Uses?.join(", ") || "No direct attachments found"));
      return;
    }
    const field = (label, key, id, disabled) => box(label, el("input", { id, disabled, value: draft[key], oninput: e => change(draft, key, e.target.value) }));
    const template = fieldPicker("Start from", [["", "Choose a template"], ...Object.entries(templates).map(([key, [name]]) => [key, name])], "", key => {
      if (key && safe()) create(key, owner);
    });
    const repeatable = !r.When.startsWith("before_");
    const adjusted = r.Times !== 1 || r.Divide !== 1 || r.Add !== 0 || r.Minimum !== 0 || r.Cap !== 10000;
    const actions = row(button("Reset", () => original ? choose(original) : create("guard")),
      original ? button("Duplicate", () => { original = null; draft.Name += " copy"; draft.ID += "_copy"; dirty = true; owner = noOwner(); start(); }) : null,
      button("Try", preview, true));
    $("form").replaceChildren(head, small(original?.Uses?.length ? "Shared by " + original.Uses.join(", ") : "No existing attachments"),
      row(field("Name", "Name", "effect-name"), field("Lua ID", "ID", "effect-id", !!original)), !original ? template : "",
      el("h3", {}, "When"), row(fieldPicker("Trigger", shelf.Triggers.map(t => t.When), r.When, w => configure(w, r.Do), triggerGroups),
        repeatable ? check("Once per turn", draft.Once, v => change(draft, "Once", v)) : null),
      ...conditions(r), el("h3", {}, "Result"),
      row(fieldPicker("Action", trigger().Actions, r.Do, v => configure(r.When, v)),
        fieldPicker("Amount based on", trigger().Values, r.Value, v => change(r, "Value", v), valueGroups)),
      r.Aura ? row(fieldPicker("Status", shelf.Auras, r.Aura, v => change(r, "Aura", v)), numeric("Turns · 0 uses default", r, "Turns", 0, 99)) : "",
      el("details", { class: "calculation", open: $("form").querySelector(".calculation")?.open ?? adjusted },
        el("summary", {}, "Adjust amount and limits"),
        row(numeric("Multiply by", r, "Times", 1, 1000), numeric("Divide by", r, "Divide", 1, 1000),
          check("Round up", r.RoundUp, v => change(r, "RoundUp", v))),
        row(numeric("Add", r, "Add", -10000), numeric("Minimum", r, "Minimum"), numeric("Cap", r, "Cap", 1))),
      repeatable && r.When !== "on_fight_end" ? segments("Deliver", [["", "Immediately"], ["next", "Next turn"], ["playable", "Next playable turn"]], r.Delay, v => change(r, "Delay", v)) : "",
      el("p", { id: "effect-summary", class: "rule-summary" }, summary()),
      box("In-game description", el("textarea", { id: "effect-text", rows: 2, oninput: e => change(draft, "Text", e.target.value) }, draft.Text)),
      button("Use generated wording", () => change(draft, "Text", summary(), true)),
      el("h3", {}, "Attach"), attachments(), actions, el("div", { id: "effect-source" }));
  }

  function conditions(r) {
    const items = r.Conditions.map((c, i) => row(
      fieldPicker("Check", trigger().Values, c.Value, v => change(c, "Value", v), valueGroups),
      segments("Compare", comparisons, c.Op, v => change(c, "Op", v)),
      numeric("Number", c, "Number", 0, 1000000),
      button("Remove", () => change(r, "Conditions", r.Conditions.filter((_, j) => i !== j), true))));
    items.push(row(items.length < 8 ? button("Add condition", () => change(r, "Conditions", [...r.Conditions, { Value: "health", Op: "<=", Number: 20 }], true)) : null,
      items.length > 1 ? segments("Match", [[false, "All conditions"], [true, "Any condition"]], r.Any, v => change(r, "Any", v)) : null));
    return items;
  }

  function attachments() {
    const owners = shelf.Owners.filter(o => o.Kind === owner.Kind);
    const choices = kinds().filter(k => trigger().Card || !["card", "fragment"].includes(k));
    return row(fieldPicker("Add to", [["", "Definition only"], ["new_status", "New status"], ...choices], owner.Kind, kind => {
      status = { Max: 1, Turns: 0, More: "" };
      owner = { Kind: kind, ID: shelf.Owners.find(o => o.Kind === kind)?.ID || "", Strength: 1 };
      dirty = true; draw(); schedule();
    }), owner.Kind === "new_status" ? el("div", {},
      small("Creates a status with this name and ID. Other effects can grant it after you save."),
      row(numeric("Max stacks", status, "Max", 1, 99), numeric("Turns · 0 lasts all fight", status, "Turns", 0, 99)),
      fieldPicker("When gained again", [["", "Each grant expires separately"], ["starts_again", "Refresh all stacks"], ["lasts_longer", "Extend duration"]], status.More, more => change(status, "More", more))) :
      owner.Kind ? picker(words(owner.Kind), owners.map(o => ({ id: o.ID, name: o.Name || o.ID, says: o.Name ? o.ID : "" })), owner.ID, id => change(owner, "ID", id)) : null,
    owner.Kind ? numeric("Strength", owner, "Strength", 1, 99) : null);
  }


  function restart() { trial.Steps = []; schedule(); }

  function schedule() {
    clearTimeout(timer);
    ++revision;
    if (original?.Locked) return;
    $("effect-summary").textContent = summary();
    $("effect-source").replaceChildren(small("Checking…"));
    $("trial-result")?.querySelectorAll("button").forEach(b => b.disabled = true);
    timer = setTimeout(preview, 220);
  }

  async function preview() {
    clearTimeout(timer);
    const token = ++revision;
    if (!$("trial-result")) mountTrial();
    $("trial-result").querySelectorAll("button").forEach(b => b.disabled = true);
    const { result, error } = await ask({ do: "try effect", Workshop: request() });
    if (!active() || token !== revision) return;
    if (error) {
      $("effect-source").replaceChildren();
      $("trial-result").replaceChildren(el("p", { class: "problem" }, error), button("Restart trial", restart), button("Reload", () => { if (safe()) library(original?.ID); }));
      return;
    }
    const diffs = result.Changes ?? [];
    $("effect-source").replaceChildren(el("details", {}, el("summary", {}, "Generated Lua"), el("pre", {}, result.Lua)),
      ...diffs.map(c => el("details", {}, el("summary", {}, c.file), difference(c.was, c.lua))),
      diffs.length ? button(space === "debug" ? "Save in debug" : "Save to game", save, true) : small("No file changes."),
      small("Conditional effects need playtesting. A fixed budget score may omit them."));
    showFight(result.Trial);
  }

  async function save(e) {
    if (space === "game" && !confirm("Save these changes to the game? This can affect saved fights.")) return;
    e.target.disabled = true;
    const token = ++revision;
    const { error } = await ask({ do: "save effect", Workshop: request() });
    if (error) {
      e.target.disabled = false;
      $("result").prepend(el("p", { class: "problem" }, error));
      return;
    }
    const page = await ask({ do: "cards" });
    if (page.result) loaded(page.result);
    if (!active() || token !== revision) return;
    notice = "Saved and reopened " + draft.Name;
    await library(draft.ID);
  }

  // Refresh only the results. Replacing the setup would close a search or
  // take focus away from a field when a previous trial finishes.
  function mountTrial() {
    const options = ["debug_tap", "debug_volley", "debug_pause"];
    const set = key => value => { trial[key] = value; restart(); };
    const group = el("details", { id: "trial-setup" }, el("summary", {}, "Starting conditions"),
      row(numeric("Health", trial, "Health", 1, 50), numeric("Exertion", trial, "Exertion", 0, 9)),
      fieldPicker("Opponent", ["debug_target", "debug_skeleton", "debug_ogre"], trial.Enemy, set("Enemy")),
      numeric("Enemy health · up to its maximum", trial, "TargetHealth", 1, 100),
      row(fieldPicker("Starting status", [["", "None"], ...shelf.Auras], trial.Status, set("Status")), numeric("Stacks", trial, "Stacks", 1, 99)),
      ...trial.Hand.map((v,i) => fieldPicker("Opening deck " + (i + 1), options, v, id => { trial.Hand[i] = id; restart(); })));
    $("result").replaceChildren(el("h2", {}, "Test fight"), el("div", { id: "trial-info" }),
      group, el("div", { id: "trial-result" }));
  }

  function trace(steps) {
    return (steps ?? []).map(s => small([words(s.When), s.Source === "debug_effect_trial" ? draft.Name : words(s.Source), words(s.Stage), s.Detail].filter(Boolean).join(" · ")));
  }

  function showFight(v) {
    const f = v.Facts;
    const count = (n, label) => n + " " + label + (n === 1 ? "" : "s");
    const moves = (v.Options ?? []).map(o => {
      const play = button(o.Label + (o.Cost ? " · " + o.Cost + " exertion" : ""), () => { trial.Steps.push(o.Key); preview(); });
      play.disabled = trial.Steps.length >= 50;
      return el("section", { class: "rule-move" }, play,
        small(o.Damage + " damage · " + o.Block + " block · " + o.Protection + " Protection"),
        small("Afterwards · " + o.Health + " health · " + o.Exertion + " exertion"),
        o.Trace?.length ? el("details", {}, el("summary", {}, "Why?"), ...trace(o.Trace)) : null);
    });
    const back = button("Back", () => { trial.Steps.pop(); preview(); });
    back.disabled = trial.Steps.length === 0;
    $("trial-info").replaceChildren(notice ? el("p", { class: "fine" }, notice) : "",
      small("Debug only · " + ({new_status:"New status on the test player", aura:"Selected status on the test player", card:"Test tap or selected workshop card", item:"Test jacket", adventurer:"Test ability and passive", class:"Test class"}[owner.Kind] ?? "Test player passive")),
    );
    $("trial-result").replaceChildren(row(back, button("Restart", restart)),
      el("h3", {}, "Turn " + v.Round + " · " + v.Outcome),
      el("p", {}, v.Health + " health · " + v.Block + " block · " + v.Protection + " Protection"),
      el("p", {}, v.Enemy + " enemy health"),
      el("p", {}, v.Exertion + " on bar · " + (f.CardsPaid + f.DodgePaid) + " spent"),
      small(count(f.Plays, "play") + " · " + count(f.Attacks, "attack") + " · " + count(f.Hits, "hit")),
      small(f.Lost + " health lost · " + f.Healed + " healed · " + f.EnemyLost + " enemy health lost"),
      v.Steps?.length ? el("details", {}, el("summary", {}, "History · " + v.Steps.length), small(v.Steps.join(" → "))) : "",
      v.Trace?.length ? el("details", { open: true }, el("summary", {}, "Last result"), ...trace(v.Trace)) : "",
      ...moves);
    notice = "";
  }

  function open(kind, id) {
    if (kind && !safe()) return start();
    if (kind) { space = "game"; return library(null, { Kind: kind, ID: id, Strength: 1 }); }
    if (shelf && draft) { list(); draw(); schedule(); return; }
    library();
  }
  return { open };
}
