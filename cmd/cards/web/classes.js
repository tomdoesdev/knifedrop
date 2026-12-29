// The Classes tab. It changes what a class is about, what's always true of it, and the memory
// fragments that its elites teach you. The Go half says what the game makes of it.
import { actionBar, formSection, previewQueue } from "./editor.js";
import { fragmentForms } from "./fragments.js";
import { newClass, nameClass, starterDeck, classPreview } from "./new-class.js";
import { repaint, changeRows } from "./focus.js";
import { make } from "./make.js";
import { picker } from "./picker.js";
import { sure } from "./question.js";

const $ = (id) => document.getElementById(id);
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

export function classTab({ editLua, looks, startCard, replaced, openEffects, state, ask, percent, toneOf, sentence, plainly, openCard, openDeck, openPrices, difference, forms }) {
  const drafts = new Map(); // each class you've changed, with the Lua it started from
  const trials = new Map(); // what the game makes of them
  const past = new Map(); // how each draft was before every change, so you can go back
  let open = "";
  let message = "";
  let last = ""; // what you changed last, so that typing a word is only 1 change

  const find = (id) => state.classes.find((one) => one.draft.id === id);
  // A temporary tab key never changes while typing a class ID. Only
  // a successful save promotes that tab to its permanent catalog key.
  const fresh = () => !!drafts.get(open)?.draft.new;
  const saved = () => fresh() ? { fragments: [], always: "" } : find(open);
  // whole is a class with every fragment that the form can change.
  const whole = ({ draft, fragments }) => ({ ...draft, fragments: fragments.filter((one) => !one.locked).map(({ id, name, fits, text, when, does, answer, extra, lua }) => ({ id, name, fits, text, when, does, answer, extra, was: lua })) });
  const now = (id = open) => drafts.get(id)?.draft ?? whole(find(id));

  // question only sends the fragments that you've changed.
  function question(what) {
    const { draft, was } = drafts.get(open);
    if (draft.new) return { do: what, class: draft, was: trials.get(open)?.revision ?? "" };
    const before = whole(saved()).fragments;
    return { do: what, class: { ...draft, fragments: draft.fragments.filter((one) => !before.some((old) => same(old, one))) }, was };
  }

  // change edits a copy. Changes with the same name, 1 after another, count as 1.
  function change(edit, { name = "", redraw = true } = {}) {
    const before = now();
    const draft = structuredClone(before);
    edit(draft);
    if (!same(before, draft)) {
      if (!name || name !== last) past.set(open, [...(past.get(open) ?? []), before]);
      last = name;
      use(draft, !!name);
    }
    if (redraw) form();
  }

  const queue = previewQueue();
  function use(draft, typing = false) {
    if (!draft.new && same(draft, whole(saved()))) forget(open);
    else drafts.set(open, { draft, was: drafts.get(open)?.was ?? saved().was });
    message = "";
    trials.delete(open);
    result();
    queue.run(attempt, typing);
  }

  function forget(id) {
    drafts.delete(id);
    trials.delete(id);
  }

  function goBack() {
    const before = past.get(open)?.pop();
    if (!before) return;
    last = "";
    use(before);
    form();
  }

  async function attempt(current = () => true) {
    const entry = drafts.get(open);
    if (entry?.draft.new && !entry.draft.name && !entry.draft.id) {
      trials.set(open, { hint: "Enter a name and description to check the class." });
    } else if (entry) {
      const id = open;
      const { result: trial, error } = await ask(question("try class"));
      if (!current() || drafts.get(id) !== entry) return; // you've changed it since
      trials.set(id, trial ?? { problem: error });
    }
    if (!current() || state.view !== "classes") return;
    result();
  }

  function show(id = open) {
    queue.cancel();
    open = id;
    if (fresh()) trials.delete(open); // recheck paths and references when returning to a draft
    message = "";
    last = "";
    form();
    result();
    if (drafts.has(open) && !trials.has(open)) queue.run(attempt);
  }

  // The form

  const button = (text, act, props = {}) => make("button", { type: "button", onclick: act, ...props }, text);

  function textBox(id, text, value, set, rows) {
    const control = make(rows ? "textarea" : "input", { id, rows, type: rows ? undefined : "text", autocomplete: "off" });
    control.value = value;
    control.addEventListener("input", () => set(control.value));
    return make("div", { class: "box" }, make("label", { for: id }, text), control);
  }

  function form() {
    const draft = now();
    const set = (key) => (value) => change((d) => { d[key] = value; }, { name: key, redraw: false });
    const name = draft.new ? value => {
      change(d => nameClass(d, value), { name: "name", redraw: false });
      $("class-id").value = now().id;
      fragments.rename(now().fragments);
    } : set("name");
    const title = make("div", {class:"effect-heading"}, make("h2", {}, draft.new ? "New class" : saved().draft.name));
    const identity = make("div", {class:"class-pair"}, textBox("class-name", "Name", draft.name, name),
      textBox("class-id", "Class ID", draft.id, set("id")));
    identity.querySelector("#class-id").readOnly = !draft.new;
    repaint($("form"), title,
      make("p", { class: "quiet small", id:"class-path" }, draft.new ? "" : `assets/content/${saved().file} `, draft.new ? "" : editLua(saved())),
      formSection("Class details", identity, textBox("class-text", "What it’s about", draft.text, set("text"), 2),
        make("p", {class:"problem small",id:"class-issue",role:"alert"})),
      formSection("Starting deck", ...(draft.new ? starterDeck(state,draft.deck,change,openCard) : [deck()])),
      formSection("Passive effects", ...always(draft), draft.new ? "" : button("Create a passive", () => openEffects("class", draft.id), {class:"plain"})),
      formSection("Memory fragments", make("p", { class: "quiet small" }, draft.new
        ? "Every class needs at least 3. Change these suggestions or replace them with your own." : taught()), ...fragments.rows(draft,open)),
      draft.new ? "" : formSection(`Cards it can offer you (${saved().cards.length})`, cards()));
    feedback(trials.get(open));
  }

  // The preview is hidden in compact windows. Show validation in the
  // editor too, without moving the field the author is typing in.
  function feedback(trial) {
    if (fresh()) {
      const id = now().id;
      $("class-path").textContent = /^[a-z][a-z0-9_]*$/.test(id) ? `assets/content/classes/${id}/` : "The class ID sets the folder and stays fixed after saving.";
    }
    $("class-issue").textContent = trial?.problem ? sentence(plainly(trial.problem)) : "";
  }

  function taught() {
    const { elites } = saved();
    const list = new Intl.ListFormat("en", { type: "conjunction" });
    return elites.length > 0 ? `You choose 1 of 3 when you beat ${list.format(elites)}. Every class needs at least 3.` : "No elite teaches these yet. Every class needs at least 3.";
  }

  function deck() {
    const mine = state.decks.game.find((one) => one.class === open);
    if (!mine) return make("p", { class: "quiet" }, "It has no deck, so you can’t start as one. You can only find its fragments.");
    return make("p", { class: "row" }, make("span", {}, `${mine.cards.length} cards, `, make("span", { class: toneOf(mine) }, percent(mine.percent)), "."), button("Open it in Decks", () => openDeck(`game ${mine.name}`)));
  }

  function cards() {
    return make("div", { class: "row" },
      ...saved().cards.map(id => button(state.decks.names[id] ?? id, () => openCard(id))),
      button("New card for this class", () => startCard(open), { class: "plain" }));
  }

  function always(draft) {
    if (saved().locked) return [make("p", {}, saved().always), make("p", { class: "quiet small" }, sentence(saved().locked))];
    const effectOf = (id) => state.effects.find((effect) => effect.id === id) ?? { id, name: id, says: "" };
    const words = (effect, n) => sentence((effect.says || "nothing yet").replaceAll("{n}", n));
    const row = ({ id, n }, at) => {
      const effect = effectOf(id);
      const strength = make("input", { id: `strength-${id}`, type: "number", min: 1, step: 1 });
      strength.value = n || 1;
      const text = make("p", { class: "says" }, words(effect, n || 1));
      strength.addEventListener("input", () => {
        text.textContent = words(effect, strength.value);
        change((d) => { d.always[at].n = strength.valueAsNumber > 0 ? strength.valueAsNumber : -1; }, { name: `strength ${id}`, redraw: false });
      });
      return make("div", { class: "fragment passive", "data-row": "passive-" + id }, make("div", { class: "row" }, make("b", { class: "title" }, effect.name),
        effect.says.includes("{n}") ? make("div", { class: "row" }, make("label", { for: strength.id, class: "quiet small" }, "Strength"), strength) : "",
        button("Remove", () => changeRows(() => change((d) => { d.always.splice(at, 1); }), ".passive", at, "input,button", ".add-passive button"), { "aria-label": `Remove ${effect.name}` })), text);
    };
    const left = state.effects.filter(({ id, consumesOwnStacks }) => !consumesOwnStacks && !draft.always.some((has) => has.id === id));
    const choices = [{ id: "", name: "Choose an effect", says: "" }, ...left.map((effect) => ({ id: effect.id, name: effect.name, says: words(effect, "some") }))];
    return [...(draft.always.length > 0 ? draft.always.map(row) : [make("p", { class: "quiet" }, "Nothing yet.")]),
      left.length > 0 ? make("div", { class: "row adders add-passive" }, picker("Add an effect that’s in the game", choices, "", (id) => {
        if (id) changeRows(() => change((d) => { d.always.push({ id, n: effectOf(id).says.includes("{n}") ? 1 : 0 }); }),
          ".passive", draft.always.length, "input", ".add-passive button");
      })) : ""];
  }

  const fragments = fragmentForms({ editLua, looks, state, saved, change, button, textBox, sentence, forms, openPrices });

  // What the game says

  function result() {
    const trial = trials.get(open);
    const parts = [];
    feedback(trial);
    if (fresh()) parts.push(make("h3", {class:"preview-title"}, "Class preview"));
    if (message) parts.push(make("p", {class:"fine"}, message));
    if (trial?.hint) parts.push(make("p",{class:"quiet"},trial.hint));
    if (now().name) parts.push(make("h2", {}, now().name));
    if (now().text) parts.push(make("p", {}, sentence(now().text)));
    const helps = trial?.always ?? saved().always;
    if (helps) parts.push(make("h3", {}, "Always"), make("p", {}, helps));
    const says = Object.values(trial?.says ?? {}).filter(Boolean);
    if (fresh()) parts.push(...classPreview(now(),trial,state,sentence));
    else if (says.length > 0) parts.push(make("h3", {}, "Fragments you’ve changed"), ...says.map((text) => make("p", { class: "says" }, sentence(text))));
    if (drafts.has(open) && trial?.problem) parts.unshift(make("p", { class: "problem" }, sentence(plainly(trial.problem))));
    repaint($("result"), make("div", { role: "status" }, ...parts), ...saving(trial));
  }

  function saving(trial) {
    if (!drafts.has(open)) { actionBar(); return []; }
    const ready = trial && !trial.problem && trial.changes?.length > 0;
    actionBar("Game class · " + (trial ? "Unsaved" : "Checking…"),
      past.get(open)?.length > 0 ? button(fresh() ? "Undo" : "Undo last change", goBack) : "",
      fresh() ? button("Discard draft", discardNew) : button("Undo all changes", () => { discard(open); show(); }),
      button("Save to the game", save, { class: "main", disabled: !ready }));
    return ready ? [make("details", { class: "changes" }, make("summary", {}, "What will change in the game"),
      ...trial.changes.flatMap(({ file, was, lua }) => [make("p", { class: "quiet small" }, `assets/content/${file}`), difference(was, lua)]))] : [];
  }

  function discard(id) {
    forget(id);
    past.delete(id);
    fragments.clear(id);
  }

  async function discardNew() {
    if (!(await sure("Discard this new class?", "You’ll lose its fragments too.", "Discard draft"))) return;
    queue.cancel();
    discard(open);
    replaced("");
  }

  async function save() {
    const created = fresh() && now().id;
    const { error } = await ask(question("save class"));
    if (error) {
      trials.set(open, { problem: error });
      result();
      return;
    }
    discard(open);
    if (created) replaced(created);
    else show(open);
    message = created
      ? "Saved. Adventurers and elite rewards are unchanged. Run mise run check after changing game content."
      : "Saved. It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.";
    result();
  }

  return {
    show, drafts, leave: queue.cancel,
    start(id) { drafts.set(id, {draft: newClass(), was:""}); },
    invalidate() {queue.cancel(); trials.clear();},
    discard,
    keep: () => ({ open, drafts: [...drafts].map(([id, entry]) => ({ id, ...entry })) }),
    // The workspace offers recovery before mounting a stale class.
    bringBack(kept) {
      if (!kept) return; // it's from before there was a Classes tab
      open = kept.open;
      for (const { id, draft, was } of kept.drafts) drafts.set(id, { draft, was });
    },
  };
}
