// The Talents tab. It changes a whole tree at a time, because the game won't load a talent that
// nothing leads to. The Go half says what the game makes of it.
import { make } from "./make.js";
import { picker } from "./picker.js";
import { mapOf, stepsOf } from "./tree-map.js";
import { effectForms } from "./effects.js";

const $ = (id) => document.getElementById(id);
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const without = (list, item) => list.filter((one) => one !== item);
const TREE = ""; // stands in for the tree itself, when that's what you're changing

export function talentTab({ state, ask, percent, toneOf, sentence, plainly, openCard, loaded, difference, forms }) {
  const drafts = new Map(); // of each tree you've changed, with the Lua it started from
  const trials = new Map(); // what the game makes of them
  const past = new Map(); // how each draft was before every change, so you can go back
  let open = ""; // the tree
  let chosen = TREE; // the talent
  let shown = ""; // the keystone whose path is on the map
  let message = "";
  let last = ""; // what you changed last, so that typing a word is only 1 change

  const find = (id) => state.trees.find((tree) => tree.draft.id === id);
  const tree = () => find(open);
  const now = (id = open) => drafts.get(id)?.draft ?? find(id).draft;
  const talentIn = (draft, id) => draft.talents.find((t) => t.id === id);
  const talent = (id) => talentIn(now(), id);
  const nameOf = (id) => talent(id)?.name || "New talent";
  const cardName = (id) => state.decks.names[id] ?? id;
  const question = (what) => ({ do: what, tree: drafts.get(open).draft, was: drafts.get(open).was });

  function tierOf(id, draft = now()) {
    if (draft.keystones.includes(id)) return "keystone";
    return draft.minors.includes(id) ? "minor" : "major";
  }
  // linked is every major that a keystone leads to.
  const linked = (draft) => new Set(draft.keystones.flatMap((id) => stepsOf(talentIn(draft, id)).flat()));

  // change edits a copy. Changes with the same name, 1 after another, count as 1.
  function change(edit, { name = "", redraw = true } = {}) {
    const before = now();
    const draft = structuredClone(before);
    edit(draft);
    if (!name || name !== last) past.set(open, [...(past.get(open) ?? []), before]);
    last = name;
    use(draft);
    if (redraw) form();
  }

  function use(draft) {
    draft.effects = draft.effects.filter((effect) => effect.was || draft.talents.some((t) => t.effects.some(({ id }) => id === effect.id)));
    if (same(draft, tree().draft)) forget(open);
    else drafts.set(open, { draft, was: drafts.get(open)?.was ?? tree().was });
    message = "";
    attempt();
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
    if (chosen !== TREE && !talent(chosen)) chosen = TREE;
    form();
  }

  const editTalent = (edit, options) => change((draft) => edit(talentIn(draft, chosen), draft), options);

  async function attempt() {
    const entry = drafts.get(open);
    if (entry) {
      const id = open;
      const { result: trial, error } = await ask(question("try tree"));
      if (drafts.get(id) !== entry) return; // you've changed it since
      trials.set(id, trial ?? { problem: error });
    }
    if (state.view !== "talents") return;
    list();
    result();
  }

  // The list

  const label = () => { $("talents-tab").textContent = drafts.size > 0 ? "Talents (changed)" : "Talents"; };

  function list() {
    label();
    $("trees").replaceChildren(...state.trees.flatMap(({ draft: { id } }) => {
      const draft = now(id);
      const row = (key, name, note) => make("li", {}, make("button", { type: "button", "aria-current": id === open && key === chosen && "true", onclick: () => show(id, key) },
        make("span", {}, name), make("span", { class: "quiet small" }, note)));
      const heading = (text) => make("li", { class: "quiet small group" }, text);
      const rows = [row(TREE, make("b", {}, draft.name || "No name"), drafts.has(id) ? "changed" : "")];
      if (id !== open) return rows;
      for (const [tier, title] of [["keystone", "Keystones"], ["major", "Majors"], ["minor", "Minors"]]) {
        const some = draft.talents.filter((t) => tierOf(t.id, draft) === tier);
        rows.push(heading(`${title} (${some.length})`), ...some.map((t) => row(t.id, t.name || "New talent", markOf(t, draft))));
      }
      return rows;
    }));
  }

  function markOf(t, draft) {
    if (t.new) return "not saved";
    if (tierOf(t.id, draft) === "major" && !linked(draft).has(t.id)) return "not linked";
    return same(t, talentIn(tree().draft, t.id)) ? "" : "changed";
  }

  // The form

  function show(id = open, key = chosen) {
    if (!find(id)) [id, key] = [state.trees[0].draft.id, TREE];
    open = id;
    chosen = key === TREE || talent(key) ? key : TREE;
    message = "";
    last = "";
    list();
    form();
    result();
    $("form").scrollTop = 0;
    if (drafts.has(open) && !trials.has(open)) attempt();
  }

  // onPath makes sure that the map shows a keystone that leads to whatever you've chosen.
  function onPath() {
    const { keystones } = now();
    if (keystones.includes(chosen)) shown = chosen;
    const leads = (id) => stepsOf(talent(id)).flat().includes(chosen);
    if (!keystones.includes(shown)) shown = keystones[0] ?? "";
    if (chosen !== TREE && tierOf(chosen) === "major" && !(shown && leads(shown))) shown = keystones.find(leads) ?? shown;
  }

  function form() {
    onPath();
    const focused = document.activeElement?.id;
    const draft = now();
    $("form").replaceChildren(make("h2", {}, tree().draft.name),
      ...theMap(draft), ...(chosen === TREE ? treeForm(draft) : talentForm(talent(chosen))));
    if (focused) $(focused)?.focus();
  }

  const button = (label, act, props = {}) => make("button", { type: "button", onclick: act, ...props }, label);

  function theMap(draft) {
    const links = linked(draft);
    const node = (id) => button(nameOf(id), () => show(open, id), { class: "node", id: `node-${id}`, "aria-current": id === chosen && "true" });
    const lost = draft.talents.filter((t) => tierOf(t.id) === "major" && !links.has(t.id));
    const keys = draft.keystones.map((id) => button(nameOf(id), () => { shown = id; show(open, id); }, { id: `key-${id}`, "aria-current": id === shown && "true" }));
    return [
      make("h3", {}, "Keystones"),
      make("div", { class: "row keystones" }, ...keys, button("New keystone", () => add("keystone"), { class: "quiet" })),
      shown ? mapOf(talent(shown), node) : "",
      make("div", { class: "row" }, button(leadsOn(chosen) ? `New major after ${nameOf(chosen)}` : "New major", () => add("major"), { class: "quiet" }), button("New minor", () => add("minor"), { class: "quiet" })),
      lost.length > 0 ? make("h3", {}, "Nothing leads to these yet") : "",
      make("div", { class: "row" }, ...lost.map((t) => node(t.id))),
    ].filter(Boolean);
  }

  // leadsOn is whether something can come after a talent. Nothing comes after the last step.
  function leadsOn(id) {
    if (id === TREE || !shown) return false;
    return id === shown || stepsOf(talent(shown)).slice(0, 2).flat().includes(id);
  }

  const freshID = ({ talents, effects }) => {
    const used = [...talents, ...effects].map(({ id }) => id);
    for (let n = 1; ; n++) if (!used.includes(`new${n}`)) return `new${n}`;
  };

  // add makes a talent. A keystone starts with the same cards and path as the one on the map,
  // because the majors on a path can need some of its cards.
  function add(tier) {
    const id = freshID(now());
    const parent = leadsOn(chosen) ? chosen : "";
    change((draft) => {
      const fresh = { id, name: "", new: true, cards: [], loses: [], swaps: [], replace: "", effects: [], majors: [], paths: {} };
      if (tier === "keystone") {
        const { cards, loses, swaps, majors, paths } = structuredClone(talentIn(draft, shown) ?? fresh);
        Object.assign(fresh, { cards, loses, swaps, majors, paths });
        draft.keystones.push(id);
      }
      if (tier === "minor") draft.minors.push(id);
      if (tier === "major" && parent) lead(talentIn(draft, shown), parent, (list) => [...list, id]);
      draft.talents.push(fresh);
    }, { redraw: false });
    show(open, id);
    $("talent-name").focus();
  }

  // lead changes what a keystone, or a major on its path, leads to.
  function lead(key, from, edit) {
    if (from === key.id) key.majors = edit(key.majors);
    else key.paths[from] = edit(key.paths[from] ?? []);
    if (from !== key.id && key.paths[from].length === 0) delete key.paths[from];
  }

  function remove() {
    const id = chosen;
    chosen = TREE;
    change((draft) => {
      draft.talents = draft.talents.filter((t) => t.id !== id);
      draft.keystones = without(draft.keystones, id);
      draft.minors = without(draft.minors, id);
      for (const key of draft.talents.filter((t) => draft.keystones.includes(t.id))) {
        for (const from of [key.id, ...Object.keys(key.paths)]) lead(key, from, (list) => without(list, id));
        delete key.paths[id];
      }
    });
  }

  function textBox(id, label, value, set, rows) {
    const control = make(rows ? "textarea" : "input", { id, rows, type: rows ? undefined : "text", autocomplete: "off" });
    control.value = value;
    control.addEventListener("input", () => set(control.value));
    return make("div", { class: "box" }, make("label", { for: id }, label), control);
  }

  function treeForm(draft) {
    const set = (key) => (value) => change((d) => { d[key] = value; }, { name: key, redraw: false });
    const order = (key, title) => (draft[key].length < 2 ? [] : [make("h3", {}, title), ...draft[key].map((id, at) => make("div", { class: "price" }, make("span", {}, nameOf(id)),
      at > 0 ? button("Move up", () => change((d) => { d[key].splice(at - 1, 0, ...d[key].splice(at, 1)); }), { "aria-label": `Move up: ${nameOf(id)}` }) : ""))]);
    return [make("section", { class: "chosen-part" }, make("h3", {}, "The tree"), make("p", { class: "quiet small" }, `assets/content/${tree().files[""]}`),
      textBox("tree-name", "Name", draft.name, set("name")), textBox("tree-text", "What it’s about", draft.text, set("text"), 2),
      ...order("keystones", "The order you see keystones in"), ...order("minors", "The order you see minors in"))];
  }

  function talentForm(t) {
    const tier = tierOf(t.id);
    const start = t.new && tier === "keystone" ? "It starts with the cards and path of the keystone you were looking at. Change whatever you like." : "";
    const file = tree().files[t.id];
    const others = tree().others[t.id];
    return [make("section", { class: "chosen-part" }, make("h3", {}, t.new ? `New ${tier}` : `${tier[0].toUpperCase()}${tier.slice(1)}`),
      file || start ? make("p", { class: "quiet small" }, start || `assets/content/${file}`) : "",
      textBox("talent-name", "Name", t.name, (value) => { editTalent((d) => { d.name = value; }, { name: "name", redraw: false }); rename(t.id, value); }),
      ...(tier === "minor" ? [] : path(t, tier)),
      ...cards(t, tier),
      make("h3", {}, "What it does in a fight"), ...effects.rows(t),
      others ? make("h3", {}, "Other parts") : "", others ? make("pre", {}, others) : "",
      make("div", { class: "end" }, button("Delete this talent", remove),
        t.effects.length > 0 ? make("p", { class: "quiet small" }, "Its effects stay in the file, so you can give them to another talent.") : ""))];
  }

  // rename changes the map without drawing the box you're typing in again.
  function rename(id, name) {
    for (const el of [$(`node-${id}`), $(`key-${id}`)]) if (el) el.textContent = name || "New talent";
  }

  // The path

  const chip = (label, act) => make("span", { class: "chip" }, label, button("×", act, { "aria-label": `Remove ${label}` }));

  function path(t, tier) {
    if (!shown) return [];
    const key = talent(shown);
    const steps = stepsOf(key);
    const majors = now().talents.filter((one) => tierOf(one.id) === "major" && one.id !== t.id);
    const choices = (list) => list.map(({ id, name }) => ({ id, name: name || "New talent", says: saysOf(id) }));
    const linkTo = (from, to) => change((draft) => lead(talentIn(draft, shown), from, (list) => [...list, to]));
    const unlink = (from, to) => change((draft) => lead(talentIn(draft, shown), from, (list) => without(list, to)));
    const next = t.id === shown ? key.majors : key.paths[t.id] ?? [];
    const parts = [];
    if (tier === "major") {
      const before = [key, ...steps.slice(0, 2).flat().map(talent)].filter(Boolean);
      const parents = before.filter(({ id }) => (id === shown ? key.majors : key.paths[id] ?? []).includes(t.id));
      const left = before.filter((one) => !parents.includes(one) && one.id !== t.id);
      parts.push(links("Comes after", parents.map(({ id }) => chip(nameOf(id), () => unlink(id, t.id))), choices(left), (id) => linkTo(id, t.id)));
    }
    if (leadsOn(t.id)) {
      parts.push(links(tier === "keystone" ? "Starts with a choice of" : "Leads to a choice of", next.map((id) => chip(nameOf(id), () => unlink(t.id, id))),
        choices(majors.filter(({ id }) => !next.includes(id))), (id) => linkTo(t.id, id)));
    }
    return [make("h3", {}, tier === "keystone" ? "Its path" : `Its place on the ${key.name || "New talent"} path`), ...parts,
      tier === "major" && now().keystones.length > 1 ? make("p", { class: "quiet small" }, "Each keystone has its own path. To change another one, choose that keystone first, then this major on the map or in the list.") : ""];
  }

  const links = (label, chips, choices, add) => make("div", { class: "effect" }, make("span", { class: "title" }, label),
    make("span", { class: "row" }, ...(chips.length > 0 ? chips : [make("span", { class: "quiet" }, "Nothing yet")])), choices.length > 0 ? adder("Add", "Choose a talent", choices, add) : "");

  const adder = (label, prompt, choices, act) => picker(label, [{ id: "", name: prompt, says: "" }, ...choices], "", (id) => { if (id) act(id); });

  // The cards

  const cardChoices = (ids) => ids.map((id) => {
    const card = state.cards.find((c) => c.draft.id === id);
    const words = card?.face.aloud;
    return { id, name: cardName(id), says: words ? `Costs ${card.draft.cost}. ${words}` : "" };
  });
  const everyCard = () => cardChoices(state.cards.map((card) => card.draft.id)).sort((a, b) => a.name.localeCompare(b.name));

  // had is what a talent can take out or swap: your first cards for a keystone, or what every
  // keystone that leads to it gives you, for a major.
  function had(t, tier) {
    if (tier === "keystone") return [...new Set(tree().starter)];
    const gives = now().keystones.map(talent).filter((key) => stepsOf(key).flat().includes(t.id)).map((key) => [...key.cards, ...key.swaps.map((swap) => swap.to)]);
    return [...new Set(gives[0] ?? [])].filter((id) => gives.every((list) => list.includes(id)));
  }

  function cards(t, tier) {
    if (t.replace) {
      return [make("h3", {}, "Cards"), make("div", { class: "effect" },
        picker("Swaps a card that you choose for", everyCard(), t.replace, (id) => editTalent((d) => { d.replace = id; })),
        button("Remove", () => editTalent((d) => { d.replace = ""; })))];
    }
    const kinds = [...new Set(t.cards)];
    const count = (id) => t.cards.filter((card) => card === id).length;
    const step = (id, sign, label, edit) => button(sign, () => editTalent(edit), { id: `${sign === "+" ? "more" : "less"}-${id}`, "aria-label": `${label} ${cardName(id)}` });
    const row = (id) => make("div", { class: "deck-card" }, make("span", { class: "quiet number" }, String(state.cards.find((c) => c.draft.id === id)?.draft.cost ?? "")),
      button(cardName(id), () => openCard(id), { class: "plain" }), make("span", {}),
      make("span", { class: "row" }, step(id, "−", "1 fewer", (d) => { d.cards.splice(d.cards.lastIndexOf(id), 1); }), make("span", { class: "number" }, String(count(id))),
        step(id, "+", "1 more", (d) => { d.cards.splice(d.cards.lastIndexOf(id) + 1, 0, id); })));
    const parts = [make("h3", {}, "Cards it gives you"), ...kinds.map(row),
      make("div", { class: "row adders" }, adder("Add a card", "Choose a card", everyCard(), (id) => editTalent((d) => { d.cards.push(id); })),
        tier === "major" && t.cards.length + t.loses.length + t.swaps.length === 0
          ? adder("Or swap a card that you choose for", "Choose a card", everyCard(), (id) => editTalent((d) => { d.replace = id; })) : "")];
    return tier === "minor" ? parts : [...parts, ...takes(t, tier)];
  }

  function takes(t, tier) {
    const used = [...t.loses, ...t.swaps.map((swap) => swap.from)];
    const left = cardChoices(had(t, tier).filter((id) => !used.includes(id)));
    const swaps = t.swaps.map(({ from, to }, at) => make("div", { class: "effect" }, make("span", { class: "title" }, `Every ${cardName(from)} becomes`),
      picker("Card", [...(to ? [] : [{ id: "", name: "Choose a card", says: "" }]), ...everyCard()], to, (id) => editTalent((d) => { d.swaps[at].to = id; })),
      button("Remove", () => editTalent((d) => { d.swaps.splice(at, 1); }), { "aria-label": `Remove the swap for ${cardName(from)}` })));
    return [make("h3", {}, "Cards it swaps or takes out"),
      left.length + used.length === 0 ? make("p", { class: "quiet small" }, "A major can only change cards that every keystone leading to it gives you. There aren’t any here.") : "",
      ...swaps, t.loses.length > 0 ? make("div", { class: "effect" }, make("span", { class: "title" }, "Takes out every"),
        make("span", { class: "row" }, ...t.loses.map((id) => chip(cardName(id), () => editTalent((d) => { d.loses = without(d.loses, id); }))))) : "",
      left.length > 0 ? make("div", { class: "row adders" },
        adder("Swap a card", "Choose a card", left, (id) => editTalent((d) => { d.swaps.push({ from: id, to: "" }); })),
        adder("Take out a card", "Choose a card", left, (id) => editTalent((d) => { d.loses.push(id); }))) : ""];
  }

  const effects = effectForms({ state, now, change, editTalent, freshID, button, textBox, adder, sentence, forms });

  // What the game says

  // saysOf is how the game describes a talent, with your changes if they work.
  const saysOf = (id) => trials.get(open)?.says?.[id] || tree().says[id] || "";

  // named has names in place of IDs, since the game's own messages are for whoever writes the files.
  function named(problem) {
    const all = [...state.effects, ...state.trees.flatMap((one) => [one.draft, ...now(one.draft.id).talents]), ...now().effects];
    const idOf = (one) => (/^new\d+$/.test(one.id) ? one.name.toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^_|_$/g, "") : one.id);
    const names = new Map(all.map((one) => [idOf(one), one.name]));
    return plainly(problem).replace(/"(\w+)"/g, (whole, id) => state.decks.names[id] ?? names.get(id) ?? whole)
      .replace(/^(tree|talent|effect) /, "").replace(`${now().name}: `, "").replace(/^(.+?): \1 /, "$1 ");
  }

  function result() {
    const trial = trials.get(open);
    const changed = drafts.has(open);
    const parts = [];
    if (message) parts.push(make("p", {}, message));
    if (chosen !== TREE) parts.push(...about(talent(chosen), trial));
    if (changed && trial?.problem) parts.push(make("p", { class: "problem" }, `This won’t work yet: ${sentence(named(trial.problem))}`));
    $("result").replaceChildren(make("div", { role: "status" }, ...parts), ...saving(changed, trial));
  }

  function about(t, trial) {
    const tier = tierOf(t.id);
    const says = saysOf(t.id);
    const deck = trial?.decks?.[t.id] ?? tree().decks[t.id];
    return [make("h2", {}, t.name || "New talent"), make("p", { class: "quiet" }, `${tier[0].toUpperCase()}${tier.slice(1)}. Costs ${tree().prices[tier]} memories.`),
      says ? make("div", { class: "says" }, ...says.split(". ").map((text) => make("p", {}, sentence(text)))) : "",
      deck ? make("p", {}, `You start with ${deck.cards} cards. `, make("span", { class: toneOf(deck) }, deck.percent === null ? "The deck can’t be scored yet" : `${percent(deck.percent)}, ${deck.verdict.toLowerCase()}`), ".") : ""];
  }

  function saving(changed, trial) {
    if (!changed) return [];
    const ready = trial && !trial.problem && trial.changes?.length > 0;
    const list = new Intl.ListFormat("en", { type: "conjunction" });
    return [make("div", { class: "end" }, make("div", { class: "row" },
      ready ? button("Save to the game", save, { class: "main" }) : "",
      past.get(open)?.length > 0 ? button("Undo last change", goBack) : "",
      button("Undo all changes", () => { forget(open); past.delete(open); show(); })),
    ready ? make("h3", {}, "What will change in the game") : "",
    ready && trial.offered.length > 0 ? make("p", { class: "weak" }, `Nothing else gives you ${list.format(trial.offered)}, so an unknown memory will offer ${trial.offered.length === 1 ? "it" : "them"} instead.`) : "",
    ...(ready ? trial.changes.flatMap(({ file, was, lua }) => [make("p", { class: "quiet small" }, `assets/content/${file}`), difference(was, lua)]) : []))];
  }

  async function save() {
    const { name } = talent(chosen) ?? {};
    const { result: page, error } = await ask(question("save tree"));
    if (error) {
      trials.set(open, { problem: error });
      result();
      return;
    }
    forget(open);
    past.delete(open);
    loaded(page);
    // A new talent has its real ID now.
    show(open, tree().draft.talents.find((t) => t.name === name)?.id ?? TREE);
    message = "Saved. It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.";
    result();
  }

  return {
    show, label,
    keep: () => ({ open, chosen, drafts: [...drafts].map(([id, entry]) => ({ id, ...entry })) }),
    // bringBack leaves out any tree that's changed in its files since.
    bringBack(kept) {
      if (!kept) return; // it's from before there was a Talents tab
      ({ open, chosen } = kept);
      for (const { id, draft, was } of kept.drafts) if (find(id)?.was === was) drafts.set(id, { draft, was });
    },
  };
}
