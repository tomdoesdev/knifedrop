// The Classes tab. It changes what a class is about, what's always true of it, and the memory
// fragments that its elites teach you. The Go half says what the game makes of it.
import { actionBar, formSection, markDraft, previewQueue } from "./editor.js";
import { fragmentForms } from "./fragments.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const $ = (id) => document.getElementById(id);
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

export function classTab({ looks, openEffects, state, ask, percent, toneOf, sentence, plainly, openCard, openDeck, openPrices, loaded, difference, forms }) {
  const drafts = new Map(); // each class you've changed, with the Lua it started from
  const trials = new Map(); // what the game makes of them
  const past = new Map(); // how each draft was before every change, so you can go back
  let open = "";
  let message = "";
  let last = ""; // what you changed last, so that typing a word is only 1 change

  const find = (id) => state.classes.find((one) => one.draft.id === id);
  const saved = () => find(open);
  // whole is a class with every fragment that the form can change.
  const whole = ({ draft, fragments }) => ({ ...draft, fragments: fragments.filter((one) => !one.locked).map(({ id, name, fits, text, when, does, answer, extra, lua }) => ({ id, name, fits, text, when, does, answer, extra, was: lua })) });
  const now = (id = open) => drafts.get(id)?.draft ?? whole(find(id));

  // question only sends the fragments that you've changed.
  function question(what) {
    const { draft, was } = drafts.get(open);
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
    if (same(draft, whole(saved()))) forget(open);
    else drafts.set(open, { draft, was: drafts.get(open)?.was ?? saved().was });
    message = "";
    trials.delete(open);
    saving();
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
    if (entry) {
      const id = open;
      const { result: trial, error } = await ask(question("try class"));
      if (!current() || drafts.get(id) !== entry) return; // you've changed it since
      trials.set(id, trial ?? { problem: error });
    }
    if (state.view !== "classes") return;
    list();
    result();
  }

  function list() {
    markDraft("classes", drafts.size);
    $("classes").replaceChildren(...state.classes.map(({ draft: { id }, fragments }) => make("li", {}, make("button", { type: "button", "aria-current": id === open && "true", onclick: () => show(id) },
      make("span", {}, now(id).name || "No name", drafts.has(id) ? make("span", { class: "quiet small" }, " changed") : ""),
      make("span", { class: "quiet small" }, `${now(id).fragments.length + fragments.filter((one) => one.locked).length} fragments`)))));
  }

  function show(id = open) {
    queue.cancel();
    if (state.classes.length === 0) return; // the page is still loading
    open = find(id) ? id : state.classes[0].draft.id;
    message = "";
    last = "";
    list();
    form();
    result();
    $("form").scrollTop = 0;
    if (drafts.has(open) && !trials.has(open)) attempt();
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
    const focused = document.activeElement?.id;
    const draft = now();
    const set = (key) => (value) => change((d) => { d[key] = value; }, { name: key, redraw: false });
    $("form").replaceChildren(make("h2", {}, saved().draft.name), make("p", { class: "quiet small" }, `assets/content/${saved().file}`),
      formSection("Class details", textBox("class-name", "Name", draft.name, set("name")), textBox("class-text", "What it’s about", draft.text, set("text"), 2)),
      formSection("Starting deck", deck()),
      formSection("Passive effects", ...always(draft), make("button", { type: "button", class: "plain", onclick: () => openEffects("class", draft.id) }, "Create a passive")),
      formSection("Memory fragments", make("p", { class: "quiet small" }, taught()), ...fragments.rows(draft)),
      formSection(`Cards it can offer you (${saved().cards.length})`, cards()));
    if (focused) $(focused)?.focus();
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
    if (saved().cards.length === 0) return make("p", { class: "quiet" }, "None yet. Make a new card in the Cards tab, and choose this class.");
    return make("p", { class: "row" }, ...saved().cards.map((id) => button(state.decks.names[id] ?? id, () => openCard(id))));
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
        change((d) => { d.always[at].n = Number(strength.value); }, { name: `strength ${id}`, redraw: false });
      });
      return make("div", { class: "fragment" }, make("div", { class: "row" }, make("b", { class: "title" }, effect.name),
        effect.says.includes("{n}") ? make("div", { class: "row" }, make("label", { for: strength.id, class: "quiet small" }, "Strength"), strength) : "",
        button("Remove", () => change((d) => { d.always.splice(at, 1); }), { "aria-label": `Remove ${effect.name}` })), text);
    };
    const left = state.effects.filter(({ id }) => !draft.always.some((has) => has.id === id));
    const choices = [{ id: "", name: "Choose an effect", says: "" }, ...left.map((effect) => ({ id: effect.id, name: effect.name, says: words(effect, "some") }))];
    return [...(draft.always.length > 0 ? draft.always.map(row) : [make("p", { class: "quiet" }, "Nothing yet.")]),
      left.length > 0 ? make("div", { class: "row adders" }, picker("Add an effect that’s in the game", choices, "", (id) => {
        if (id) change((d) => { d.always.push({ id, n: effectOf(id).says.includes("{n}") ? 1 : 0 }); });
      })) : ""];
  }

  const fragments = fragmentForms({ looks, state, saved, change, button, textBox, sentence, forms, openPrices });

  // What the game says

  function result() {
    const trial = trials.get(open);
    const parts = [];
    if (message) parts.push(make("p", {}, message));
    parts.push(make("h2", {}, now().name || "No name"), make("p", {}, sentence(now().text || "nothing yet")));
    const helps = trial?.always ?? saved().always;
    if (helps) parts.push(make("h3", {}, "Always"), make("p", {}, helps));
    const says = Object.values(trial?.says ?? {}).filter(Boolean);
    if (says.length > 0) parts.push(make("h3", {}, "Fragments you’ve changed"), ...says.map((text) => make("p", { class: "says" }, sentence(text))));
    if (drafts.has(open) && trial?.problem) parts.push(make("p", { class: "problem" }, `This won’t work yet: ${sentence(plainly(trial.problem))}`));
    $("result").replaceChildren(make("div", { role: "status" }, ...parts), ...saving(trial));
  }

  function saving(trial) {
    if (!drafts.has(open)) { actionBar(); return []; }
    const ready = trial && !trial.problem && trial.changes?.length > 0;
    actionBar("Game class · " + (trial ? "Unsaved" : "Checking…"),
      past.get(open)?.length > 0 ? button("Undo last change", goBack) : "",
      button("Undo all changes", () => { forget(open); past.delete(open); show(); }),
      button("Save to the game", save, { class: "main", disabled: !ready }));
    return ready ? [make("details", { class: "changes" }, make("summary", {}, "What will change in the game"),
      ...trial.changes.flatMap(({ file, was, lua }) => [make("p", { class: "quiet small" }, `assets/content/${file}`), difference(was, lua)]))] : [];
  }

  async function save() {
    const { result: page, error } = await ask(question("save class"));
    if (error) {
      trials.set(open, { problem: error });
      result();
      return;
    }
    forget(open);
    past.delete(open);
    loaded(page);
    show(open);
    message = "Saved. It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.";
    result();
  }

  return {
    show, size: () => drafts.size,
    keep: () => ({ open, drafts: [...drafts].map(([id, entry]) => ({ id, ...entry })) }),
    // bringBack leaves out any class that's changed in its files since.
    bringBack(kept) {
      if (!kept) return; // it's from before there was a Classes tab
      open = kept.open;
      for (const { id, draft, was } of kept.drafts) if (find(id)?.was === was) drafts.set(id, { draft, was });
    },
  };
}
