// The Prices tab. It changes what everything's worth, and shows which cards that moves. Like
// the cards, nothing's written to a file until you save.
import { actionBar, formSection, previewQueue } from "./editor.js";
import { kindOf, titleOf } from "./deeds.js";
import { repaint, focusField } from "./focus.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const groups = [
  { id: "auras", title: "Auras", says: "Points for 1 stack, for 1 turn. If time doesn’t end it, that counts as 1 turn." },
  { id: "effects", title: "Effects", says: "Points for 1 of each, such as 1 damage or 1 card." },
  { id: "keywords", title: "Keywords", says: "Points a keyword adds to a card. One that makes it harder to use takes points away, so the card can do more." },
  { id: "fragments", title: "Memory fragments", says: "Points a fragment adds each time you use the card it’s in. These aren’t worked out for you, because it depends on the card." },
  { id: "multiply", title: "Only sometimes, or to several ranks", says: "The points are multiplied by this." },
  { id: "budget", title: "What a card should be worth", says: "A card’s score is its points, as a percentage of its budget." },
  { id: "gear", title: "Gear", says: "This only changes the “With gear” score." },
];

// names is for anything that isn't an aura, or something you can add to a card.
const names = {
  "effects.damage": "Deal damage",
  "effects.push": "Push back (per move)",
  "effects.drag": "Pull forward (per move)",
  "effects.step_past": "Swap enemies (per swap)",
  "effects.discount": "Make a card cost 1 less",
  "effects.loud": "Add threat",
  "multiply.front": "A bonus in ranks 1 and 2",
  "multiply.back": "A bonus in ranks further back",
  "multiply.later": "It happens next turn",
  "multiply.each_turn": "It happens every turn",
  "multiply.attack_card": "Only if you draw an attack",
  "multiply.death": "Only if you defeat an enemy",
  "multiply.everyone": "It reaches several ranks",
  "budget.each_exertion": "Points for each exertion",
  "budget.free_card": "Points for a free card",
  "budget.weak_below": "Weak below this %",
  "budget.strong_above": "Strong above this %",
  "gear.each_hit": "Points gear adds to each hit",
};

const keyOf = ({ group, name }) => `${group}.${name}`;

// priceTab gets what it needs from the page: its state, how to ask the Go half
// something, and what to do when something changes or has been saved.
export function priceTab({ state, ask, everyCard, percent, toneOf, sentence, openCard, changed, saved }) {
  const drafts = new Map(); // what you've changed
  const added = new Set(); // auras you've chosen to price
  // Older drafts may include a diagnostic that looked like an effect price.
  // Preserve its value for review, but never send it to Lua or block real edits.
  let obsolete = null;
  let trial = null;
  let message = "";

  const auraOf = (name) => state.auras.find((aura) => aura.id === name);
  const fragmentOf = (id) => state.classes.flatMap((one) => one.fragments).find((one) => one.id === id);
  const savedPrice = ({ group, name }) => state.prices[group].find((price) => price.name === name);

  function nameOf(price) {
    if (price.group === "auras") return auraOf(price.name).name;
    if (price.group === "keywords") return state.keywords.find((word) => word.id === price.name).name;
    if (price.group === "fragments") return fragmentOf(price.name).name;
    if (names[keyOf(price)]) return names[keyOf(price)];
    return kindOf(state.deeds, price.name) ? titleOf(state.deeds, price.name) : sentence(price.name.replaceAll("_", " ")).slice(0, -1);
  }

  // needs is everything your cards use that has no price, and which cards those are.
  function needs() {
    const all = new Map();
    for (const { name, face } of everyCard()) {
      for (const price of face.missing ?? []) {
        const key = keyOf(price);
        if (!all.has(key)) all.set(key, { ...price, cards: [] });
        all.get(key).cards.push(name);
      }
    }
    return [...all.values()];
  }

  const queue = previewQueue();
  function set(price, value) {
    const was = drafts.has(keyOf(price)) ? drafts.get(keyOf(price)).was : savedPrice(price)?.value ?? null;
    if (value === was) drafts.delete(keyOf(price));
    else drafts.set(keyOf(price), { group: price.group, name: price.name, value, was });
    message = "";
    attempts++;
    trial = null;
    result();
    queue.run(attempt, true);
  }

  // attempt only listens to the answer about the newest prices.
  let attempts = 0;
  async function attempt() {
    const mine = ++attempts;
    if (drafts.size === 0) trial = null;
    else {
      const prices = [...drafts.values()];
      const [{ result, error }, ...unsaved] = await Promise.all([ask({ do: "try prices", prices }),
        ...everyCard().filter((card) => card.question).map(async ({ id, question }) => ({ id, ...await ask({ ...question, prices }) }))]);
      if (mine !== attempts) return;
      trial = result ?? { problem: error };
      for (const { id, result: card } of unsaved) {
        if (trial.faces && card?.faces) trial.faces[id] = card.faces;
      }
    }
    changed();
  }

  // The form

  let boxes = 0;
  function row(price, says) {
    const id = `price-${++boxes}`;
    const before = savedPrice(price)?.value;
    const was = make("span", { class: "quiet small" });
    const input = make("input", { id, type: "number", step: 0.1, "data-price": keyOf(price), "aria-describedby": says ? `${id}-says` : undefined });
    const draft = drafts.get(keyOf(price));
    input.value = (draft ? draft.value : before) ?? "";
    const compare = () => { was.textContent = before !== undefined && Number(input.value) !== before ? `was ${before}` : ""; };
    input.addEventListener("input", () => {
      set(price, input.value.trim() === "" ? null : Number(input.value));
      compare();
    });
    compare();
    return make("div", { class: "price", "data-missing": before === undefined }, make("label", { for: id }, nameOf(price)), make("span", {}, was, input),
      says ? make("p", { id: `${id}-says`, class: "quiet small" }, says) : "");
  }

  function usedBy({ name, group, cards }) {
    const by = `Used by ${cards.join(", ")}.`;
    return group === "auras" ? `${sentence(auraOf(name).says)} ${by}` : by;
  }

  // unpriced is every fragment that has no price yet. They aren't needed for a card's score.
  const unpriced = () => state.classes.flatMap((one) => one.fragments).filter(({ id }) => !savedPrice({ group: "fragments", name: id }));

  // Keep a category on each group so filtering doesn't rebuild its inputs.
  function priceGroup(id, title, ...children) {
    const group = formSection(title, ...children);
    group.dataset.category = id;
    return group;
  }

  function section({ id, title, says }, needed) {
    const mine = state.prices[id].filter(p => !needed.has(id + "." + p.name)).map((price) => row({ group: id, name: price.name }, price.note && sentence(price.note)));
    const fresh = [...added].filter((name) => id === "auras" && !needed.has(`auras.${name}`)).map((name) => row({ group: id, name }, sentence(auraOf(name).says)));
    return priceGroup(id, title, make("p", { class: "quiet small" }, says), ...mine, ...fresh, ...(id === "fragments" ? unpriced().filter(f => !needed.has("fragments." + f.id)).map((one) => row({ group: id, name: one.id }, sentence(one.says))) : []), id === "auras" ? adder(needed) : "");
  }

  // adder is for pricing an aura before any card uses it.
  function adder(needed) {
    const priced = (name) => savedPrice({ group: "auras", name }) || added.has(name) || needed.has(`auras.${name}`);
    const choices = state.auras.filter((aura) => !priced(aura.id)).map(({ id, name, says }) => ({ id, name, says }));
    if (choices.length === 0) return "";
    return make("div", { class: "effect" }, picker("Price another aura", [{ id: "", name: "Choose an aura", says: "" }, ...choices], "", (name) => {
      if (name) added.add(name);
      show(`auras.${name}`);
    }));
  }

  function recoveryNote() {
    if (!obsolete) return "";
    const value = obsolete.value == null ? "blank" : String(obsolete.value);
    return make("div", { class: "row" },
      make("p", {}, `An earlier version offered “Combat-dependent effect” as a price. Your draft value was ${value}. It has no fixed price and will be left out when you save.`),
      make("button", {type:"button", onclick: () => {
        obsolete = null;
        show();
        changed();
      }}, "Remove obsolete entry"));
  }

  // Filter the mounted rows so searches never discard a partly typed price.
  let category = "", search = "";
  function show(key) {
    if (key) { category = ""; search = ""; }
    const wanted = needs();
    const needed = new Set(wanted.map(keyOf));
    const first = wanted.length && priceGroup("missing", "Needed to score cards",
      make("p", { class: "quiet small" }, "These prices are missing from the card budget."),
      ...wanted.map(price => row(price, usedBy(price))));
    const sections = [first, ...groups.map(group => section(group, needed))].filter(Boolean);
    const variable = everyCard().filter(c => c.face.combatDependent).map(c => c.name);
    const combat = formSection("Combat-dependent effects",
      make("p", {class:"quiet"}, "These cards depend on combat conditions and have no fixed score. Use the card preview to try them in a fight."),
      make("p", {}, variable.join(", ")));
    const form = document.getElementById("form");
    const none = make("p", { class: "quiet" }, "No matching prices.");
    const links = make("ul", { class: "list" });
    const find = make("input", { type: "search", "aria-label": "Find a price", placeholder: "Find a price", value: search,
      oninput: e => { search = e.target.value; filter(); } });
    const options = [{ id: "", title: "All prices" }, { id: "missing", title: "Needs a price" }, ...groups];
    function filter() {
      const counts = new Map();
      const query = search.toLowerCase().trim();
      for (const section of sections) {
        let visible = 0;
        for (const line of section.querySelectorAll(".price")) {
          const key = line.querySelector("input").dataset.price;
          const categories = ["", key.split(".")[0]];
          if (line.hasAttribute("data-missing")) categories.push("missing");
          const found = (line.textContent + " " + key).toLowerCase().includes(query);
          if (found) for (const id of categories) counts.set(id, (counts.get(id) ?? 0) + 1);
          line.hidden = !found || !categories.includes(category);
          if (!line.hidden) visible++;
        }
        const add = section.querySelector(".effect");
        if (add) add.hidden = !!query || (!!category && category !== "auras");
        section.hidden = !visible && (!add || add.hidden);
      }
      combat.hidden = !variable.length || (category && category !== "effects") || !combat.textContent.toLowerCase().includes(query);
      none.hidden = !combat.hidden || sections.some(section => !section.hidden);
      repaint(links, ...options.map(({ id, title }) => make("li", {}, make("button", {
        type: "button", "data-field": "category-" + id, "aria-current": id === category && "true", onclick: () => { category = id; filter(); },
      }, make("span", {}, title), make("span", { class: "quiet number" }, counts.get(id) ?? 0)))));
    }
    const filters = make("div", {id:"price-list"}, find, links);
    repaint(form, make("h2", {}, "Prices"), make("p", { class: "quiet" }, "1 point is worth 1 damage to 1 enemy."), recoveryNote(), filters, ...sections, combat, none);
    filter();
    if (key) focusField(form.querySelector(`[data-price="${key}"]`));
  }

  // What it changes

  // moves is how a card's score changes, or nothing if it doesn't.
  function moves(card) {
    const now = trial?.faces?.[card.id]?.[0];
    if (!now) return null;
    const from = card.face;
    const pair = (a, b) => (percent(a) === percent(b) ? "" : `${percent(a)} → ${percent(b)}`);
    const alone = pair(from.percent, now.percent);
    const says = alone || pair(from.geared, now.geared);
    const verdict = from.verdict === now.verdict ? "" : now.verdict;
    return says || verdict ? { card, now, says: says || percent(now.percent), verdict, gear: !alone && says } : null;
  }

  function moved() {
    const all = everyCard().map(moves).filter(Boolean);
    if (all.length === 0) return [make("p", { class: "quiet" }, "No card’s score changes.")];
    const line = ({ card, now, says, verdict, gear }) => make("tr", {}, make("th", { scope: "row" },
      make("button", { type: "button", class: "plain", onclick: () => openCard(card.id) }, card.name),
      gear ? make("span", { class: "small" }, " with gear") : ""),
      make("td", {}, says, verdict ? make("div", { class: `small ${toneOf(now)}` }, verdict) : ""));
    return [make("p", { class: "quiet" }, all.length === 1 ? "1 card’s score changes." : `${all.length} cards’ scores change.`),
      make("table", { class: "numbers" }, ...all.map(line))];
  }

  function result() {
    const says = [];
    if (message) says.push(make("p", {}, message));
    else if (drafts.size === 0) says.push(make("p", { class: "quiet" }, "Change a price to see which scores it moves."));
    else if (trial?.problem) says.push(make("p", { class: "problem" }, `This won’t work yet: ${sentence(trial.problem.replace(/^\S+\.lua: /, ""))}`));
    const save = make("button", { type: "button", class: "main", disabled: !trial?.faces, onclick: store }, "Save prices");
    const undo = make("button", { type: "button", onclick: () => { forget(); show(); changed(); } }, "Undo changes");
    actionBar(drafts.size ? "Scoring prices · " + (trial ? "Unsaved" : "Checking…") : "", undo, save);
    repaint(document.getElementById("result"), make("h2", {}, "What changes"),
      make("div", { role: "status" }, ...says), ...(trial?.faces ? moved() : []));
  }

  function forget() {
    attempts++;
    drafts.clear();
    obsolete = null;
    added.clear();
    trial = null;
    message = "";
  }

  async function store() {
    const { result: page, error } = await ask({ do: "save prices", prices: [...drafts.values()] });
    if (error) {
      trial = { problem: error };
      changed();
      return;
    }
    forget();
    message = "Saved. Prices are only for scoring, so this doesn’t change the game or your recorded runs.";
    saved(page);
  }

  return {
    show, result, attempt, forget,
    invalidate() {queue.cancel(); attempts++; trial=null;},
    stale: () => [...drafts.values()].some(d => (savedPrice(d)?.value ?? null) !== d.was),
    size: () => drafts.size + Number(!!obsolete),
    keep: () => obsolete ? [...drafts.values(), obsolete] : [...drafts.values()],

    bringBack(kept) {
      for (const draft of kept) {
        if (keyOf(draft) === "effects.combat-dependent effect") {
          obsolete = draft;
          continue;
        }
        drafts.set(keyOf(draft), draft);
        if (draft.group === "auras" && draft.was === null) added.add(draft.name);
      }

    },
  };
}
