// The card builder's page. It keeps a draft of each card you change, and asks the Go half what
// the game would make of it. Nothing's written to a file until you save.

import { make } from "./make.js";
import { picker } from "./picker.js";
import { priceTab } from "./prices.js";

const $ = (id) => document.getElementById(id);
const state = { cards: [], deeds: [], auras: [], drafts: new Map(), trials: new Map(), from: [], prices: {}, open: "", saved: "", source: null, view: "cards" };
let look;

// Until is what can end an aura, apart from a number of turns.
const untils = {
  hit: "the next hit", attack: "your next attack", death: "whoever gave it dies",
  rest: "you rest", level: "you go down a level", run: "the run ends",
};

async function ask(question) {
  try {
    const response = await fetch("/ask", { method: "POST", body: JSON.stringify(question) });
    if (!response.ok) return { error: await response.text() };
    return await response.json();
  } catch {
    return { error: "The card builder has stopped. Run mise run cards to start it again" };
  }
}

// NEW stands in for the ID of the card you're making, which doesn't have one yet.
const NEW = "new card";
const blank = {
  draft: { id: "", name: "", cost: 1, description: "", critical: "", range: [], does: [], in_range: [] },
  when: "on_use", others: [], lua: "", face: { verdict: "", percent: null, geared: null, points: 0, budget: 0 },
};

const cardOf = (id) => (id === NEW ? blank : state.cards.find((card) => card.draft.id === id));
const isChanged = (id) => state.drafts.has(id);
const draftOf = (id) => state.drafts.get(id) ?? cardOf(id).draft;
// faceNow is how a card is with your changes, or as it's saved if they don't work.
const faceNow = (card) => state.trials.get(card.draft.id || NEW)?.face ?? card.face;

const percent = (n) => (n === null || n === undefined ? "–" : `${Math.round(n)}%`);
const points = (n) => n.toFixed(1);
const tones = { Weak: "weak", Strong: "strong", "On budget": "fine" };
const toneOf = (face) => tones[face.verdict] ?? "quiet";

function setCards({ cards, deeds, auras, from, prices }) {
  Object.assign(state, { cards, deeds, auras, from, prices });
}

// everyCard is as you've changed them, with the one you're making first. The question asks how
// it would score if it's not saved yet.
function everyCard() {
  return [...(isChanged(NEW) ? [blank] : []), ...state.cards].map((card) => {
    const id = card.draft.id || NEW;
    return { id, name: draftOf(id).name || "New card", face: faceNow(card), question: isChanged(id) && question("try", id) };
  });
}

const prices = priceTab({
  state, ask, everyCard, percent, toneOf, sentence, openCard: (id) => openCard(id),
  changed: () => { showList(); showResult(); },
  saved: (page) => {
    setCards(page);
    for (const id of state.drafts.keys()) tryDraft(id);
    openPrices();
  },
});

function openPrices(key) {
  state.view = "prices";
  showList();
  prices.show(key);
  showResult();
}

// The list

// orders go by what's saved, so a card doesn't jump away while you're changing it.
const orders = {
  weakest: (a, b) => (a.face.percent ?? Infinity) - (b.face.percent ?? Infinity),
  strongest: (a, b) => (b.face.percent ?? -Infinity) - (a.face.percent ?? -Infinity),
  name: (a, b) => a.draft.name.localeCompare(b.draft.name),
  cost: (a, b) => a.draft.cost - b.draft.cost,
};

function showList() {
  for (const view of ["cards", "prices"]) {
    $(`${view}-tab`).setAttribute("aria-current", String(state.view === view));
  }
  $("prices-tab").textContent = prices.size() > 0 ? "Prices (changed)" : "Prices";
  const wanted = $("find").value.trim().toLowerCase();
  const cards = state.cards.filter((card) => card.draft.name.toLowerCase().includes(wanted)).sort(orders[$("order").value]);
  $("list").replaceChildren(...cards.map(listRow));
  if (isChanged(NEW)) $("list").prepend(listRow(blank));
  else if (cards.length === 0) $("list").append(make("li", { class: "quiet" }, "No cards have that name."));
}

function listRow(card) {
  const id = card.draft.id || NEW;
  const draft = draftOf(id);
  const onPrices = state.view === "prices";
  const face = (onPrices && prices.faceOf(id)) || faceNow(card);
  const name = make("span", {}, draft.name || "New card", isChanged(id) ? make("span", { class: "quiet small" }, id === NEW ? " not saved" : " changed") : "");
  return make("li", {}, make("button", { type: "button", "aria-current": !onPrices && id === state.open && "true", onclick: () => openCard(id) },
    make("span", { class: "quiet number" }, String(draft.cost ?? "")), name,
    make("span", { class: `number ${toneOf(face)}` }, percent(face.percent))));
}

function openCard(id) {
  state.view = "cards";
  state.open = id;
  state.saved = "";
  showList();
  showForm();
  showResult();
}

// The form

// change makes a draft the first time you change a card, and throws it away if you change
// everything back.
function change(edit, redraw = false) {
  const id = state.open;
  const draft = structuredClone(draftOf(id));
  edit(draft);
  if (id !== NEW && JSON.stringify(draft) === JSON.stringify(cardOf(id).draft)) forget(id);
  else state.drafts.set(id, draft);
  state.saved = "";
  if (redraw) showForm();
  tryDraft(id);
}

function forget(id) {
  state.drafts.delete(id);
  state.trials.delete(id);
}

// question is about a card you've changed, or a new one.
function question(what, id) {
  const card = state.drafts.get(id);
  if (id === NEW) return { do: `${what} new`, card, from: state.source };
  return { do: what, card, was: cardOf(id).lua };
}

function startCard() {
  if (!isChanged(NEW)) {
    state.source = { talent: "", copies: 1, suits: 2 };
    state.drafts.set(NEW, structuredClone(blank.draft));
  }
  openCard(NEW);
  $("form").querySelector("input").focus();
  tryDraft(NEW);
}

async function tryDraft(id) {
  const draft = state.drafts.get(id);
  if (draft) {
    const { result, error } = await ask(question("try", id));
    if (state.drafts.get(id) !== draft) return; // you've changed it since
    state.trials.set(id, result ?? { problem: error });
  }
  showList();
  showResult();
}

let boxes = 0;
function box(label, control) {
  control.id = `box-${++boxes}`;
  return make("div", { class: "box" }, make("label", { for: control.id }, label), control);
}

function textBox(label, value, set, rows) {
  const control = rows ? make("textarea", { rows }) : make("input", { type: "text", autocomplete: "off" });
  control.value = value;
  control.addEventListener("input", () => change((draft) => set(draft, control.value)));
  return box(label, control);
}

const numberFrom = (text) => (text.trim() === "" ? null : Number(text));

function numberBox(label, value, set, optional = false) {
  const control = make("input", { type: "number", min: 0, step: 1, placeholder: optional ? "1" : undefined });
  control.value = value ?? "";
  control.addEventListener("input", () => change((draft) => set(draft, numberFrom(control.value))));
  return box(label, control);
}

function choiceBox(label, options, value, set, redraw = false) {
  const control = make("select", {}, ...options.map(([key, text]) => make("option", { value: key }, text)));
  control.value = value;
  control.addEventListener("change", () => change((draft) => set(draft, control.value), redraw));
  return box(label, control);
}

function showForm() {
  const card = cardOf(state.open);
  const fresh = card === blank;
  const top = [make("h2", {}, card.draft.name || "New card"), fresh ? "" : make("p", { class: "quiet small" }, `assets/content/${card.file}`)];
  if (card.locked) {
    $("form").replaceChildren(...top, make("p", { class: "problem" }, `${sentence(card.locked)}`), make("pre", {}, card.lua));
    return;
  }
  const draft = draftOf(state.open);
  $("form").replaceChildren(...top,
    make("div", { class: "boxes" },
      textBox("Name", draft.name, (d, value) => { d.name = value; }),
      numberBox("Cost", draft.cost, (d, value) => { d.cost = value; })),
    make("h3", {}, whens[card.when]), ...effects(draft.does, "does"), adder("does"),
    wording("Wording", draft.description, "description", draft.does),
    ...bonus(draft), ...left(card), ...(fresh ? origin() : []));
}

// origin is where a new card comes from. Every card needs that.
function origin() {
  const { source } = state;
  const update = (key, value) => {
    source[key] = value;
    state.drafts.set(NEW, { ...draftOf(NEW) }); // so an answer about the old one doesn't count
    tryDraft(NEW);
  };
  const choices = [{ id: "", name: "An unknown memory", says: "It’s one of the cards you might be offered" },
    ...state.from.map((t) => ({ id: t.id, name: t.name, says: t.tree ? `${t.tree} ${t.tier}` : "Everyone starts with this", group: t.tree ? `${t.tree} talents` : "" }))];
  const where = picker("From", choices, source.talent, (id) => {
    update("talent", id);
    showForm();
    $("form").querySelector(".origin button").focus();
  });
  const many = make("input", { type: "number", min: 1, step: 1 });
  const [label, key] = source.talent ? ["How many", "copies"] : ["How often (2 is usual)", "suits"];
  many.value = source[key];
  many.addEventListener("input", () => update(key, Number(many.value)));
  return [make("h3", {}, "Where it comes from"), make("div", { class: "effect origin" }, where, box(label, many))];
}

const whens = { on_use: "When you play it", on_strike: "When it lands", on_turn: "At the start of each turn" };

function effects(list, key) {
  if (list.length === 0) return [make("p", { class: "quiet" }, "Nothing yet.")];
  return list.map((deed, at) => {
    const kind = state.deeds.find((k) => k.name === deed.name);
    const move = at > 0 && make("button", { type: "button", "aria-label": `Move up: ${kind.label}`, onclick: () => change((d) => { d[key].splice(at - 1, 0, ...d[key].splice(at, 1)); }, true) }, "Move up");
    const remove = make("button", { type: "button", "aria-label": `Remove: ${kind.label}`, onclick: () => change((d) => { d[key].splice(at, 1); }, true) }, "Remove");
    return make("div", { class: "effect" }, make("span", { class: "title" }, kind.label),
      ...kind.args.map((arg, i) => argBox(arg, deed.args[i], (d, value) => setArg(d[key][at], i, value))), move || "", remove);
  });
}

// setArg drops empty boxes from the end, so they match a card that never had them.
function setArg(deed, i, value) {
  while (deed.args.length < i) deed.args.push(null);
  deed.args[i] = value;
  while (deed.args.length > 0 && deed.args.at(-1) === null) deed.args.pop();
}

function argBox(arg, value, set) {
  if (arg.kind === "aura") return picker(arg.label, auraChoices(), value, (id) => change((draft) => set(draft, id)));
  if (arg.kind === "term") return choiceBox("Lasts", termChoices(value), value ?? "", (d, text) => set(d, /^\d+$/.test(text) ? Number(text) : text || null));
  return numberBox(arg.label, value, set, arg.optional);
}

// auraChoices starts with the ones you use already.
function auraChoices() {
  const deeds = state.cards.flatMap(({ draft }) => [...draft.does, ...draft.in_range]);
  const used = new Set(deeds.flatMap((deed) => deed.args.filter((arg) => typeof arg === "string")));
  const choice = ({ id, name, says }) => ({ id, name, says, picture: () => coin(id), group: used.has(id) ? "Your cards use these" : "All the others" });
  return state.auras.map(choice).sort((a, b) => used.has(b.id) - used.has(a.id));
}

const coin = (id) => make("span", { class: "icon", style: `--shape:url(/pictures/coins/${id});--dark:currentColor;--light:currentColor` });

function termChoices(value) {
  const turns = [1, 2, 3, 4, 5];
  if (typeof value === "number" && !turns.includes(value)) turns.push(value);
  return [["", "As long as usual"], ...turns.map((n) => [String(n), n === 1 ? "1 turn" : `${n} turns`]),
    ...Object.entries(untils).map(([key, text]) => [key, `Until ${text}`])];
}

// adder is a menu that adds what you choose, with the smallest numbers.
function adder(key) {
  const control = make("select", { "aria-label": "Add an effect" }, make("option", { value: "" }, "Add an effect…"),
    ...state.deeds.map((kind) => make("option", { value: kind.name }, kind.label)));
  control.addEventListener("change", () => change((d) => { d[key].push(newDeed(control.value)); }, true));
  return control;
}

function newDeed(name) {
  const { args } = state.deeds.find((kind) => kind.name === name);
  return { name, args: args.filter((arg) => !arg.optional).map((arg) => (arg.kind === "aura" ? "vulnerability" : 1)) };
}

function wording(label, text, key, deeds) {
  const suggest = make("button", { type: "button", onclick: () => change((d) => { d[key] = suggestion(d[key === "critical" ? "in_range" : "does"]); }, true) }, "Suggest wording");
  return make("div", {}, make("h3", {}, label), textBox("Put a number’s name in brackets, such as {damage}", text, (d, value) => { d[key] = value; }, 2),
    deeds.length > 0 ? make("p", { class: "row", style: "margin-top:8px" }, suggest) : "");
}

function suggestion(deeds) {
  return deeds.map((deed) => state.deeds.find((kind) => kind.name === deed.name).says.replace("{aura}", () => auraWords(deed))).join(" ");
}

function auraWords({ args: [id] }) {
  const { name, counts } = state.auras.find((aura) => aura.id === id);
  return counts ? `${name} {${id}}` : name;
}

const ranks = [1, 2, 3, 4, 5, 6];

function bonus(draft) {
  if (draft.range.length === 0) {
    const add = make("button", { type: "button", onclick: () => change((d) => { Object.assign(d, { range: [1, 2], in_range: [newDeed("draw_bonus")], critical: "Draw {bonus}." }); }, true) }, "Add a bonus");
    return [make("h3", {}, "Bonus in some ranks"), add];
  }
  const rankBox = (label, i) => choiceBox(label, ranks.map((n) => [String(n), String(n)]), String(draft.range[i]), (d, value) => { d.range[i] = Number(value); });
  const remove = make("button", { type: "button", onclick: () => change((d) => { Object.assign(d, { range: [], in_range: [], critical: "" }); }, true) }, "Remove the bonus");
  return [make("h3", {}, "Bonus in some ranks"), make("div", { class: "effect" }, rankBox("From rank", 0), rankBox("To rank", 1), remove),
    ...effects(draft.in_range, "in_range"), adder("in_range"), wording("Bonus wording", draft.critical, "critical", draft.in_range)];
}

function left(card) {
  if (card.others.length === 0) return [];
  return [make("h3", {}, "Other parts"), make("p", { class: "quiet small" }, "You can only change these in the file. Saving leaves them as they are."), make("pre", {}, card.others.join("\n"))];
}

// The preview and budget

function showResult() {
  if (state.view === "prices") {
    prices.result();
    return;
  }
  const card = cardOf(state.open);
  const id = state.open;
  const trial = state.trials.get(id);
  const face = faceNow(card);
  $("result").replaceChildren(preview(draftOf(id), face), make("div", { role: "status" }, ...verdict(card, trial, face)),
    ...sums(face), ...saving(card, trial));
}

function preview(draft, face) {
  const art = make("img", { src: `/pictures/cards/${draft.id || "new"}`, alt: "" }); // or a placeholder, if it isn't drawn yet
  return make("div", { class: "card" }, make("header", {}, make("span", {}, draft.name || "New card"), make("span", {}, String(draft.cost ?? ""), icon("exertion"))),
    art, make("p", { class: "words" }, ...spans(face.words)),
    face.critical ? make("p", { class: "words bonus" }, make("span", { class: "quiet small" }, `${rankWords(draft.range)}: `), ...spans(face.critical)) : "");
}

const rankWords = ([from, to]) => (from === to ? `Rank ${from}` : `Ranks ${from} to ${to}`);
const spans = (words) => (words ?? []).flatMap((span) => [span.text, span.icon ? icon(span.icon, span.unit) : ""]);

function icon(name, says) {
  const [tone] = Object.entries(look.means).find(([, icons]) => icons.includes(name)) ?? ["plain"];
  const [dark, light] = look.tones[tone];
  return make("span", { class: "icon", role: "img", "aria-label": says ?? name, style: `--shape:url(/pictures/symbols/${name});--dark:${dark};--light:${light}` });
}

function verdict(card, trial, face) {
  if (trial?.problem) return [make("p", { class: "problem" }, `This won’t work yet: ${sentence(trial.problem)}`)];
  if (!face.verdict) return [];
  if (card === blank) card = { face }; // there's nothing to compare it with
  const title = make("p", { class: `verdict ${toneOf(face)}`, style: "margin-top:16px" }, face.verdict);
  const row = (name, before, after) => make("tr", {}, make("th", { scope: "row" }, name), make("td", {}, before === after ? after : `${before} → ${after}`));
  return [title, face.note ? make("p", { class: "quiet" }, sentence(face.note)) : "", pricing(face), make("table", { class: "numbers" },
    row("Alone", percent(card.face.percent), percent(face.percent)),
    row("With gear", percent(card.face.geared), percent(face.geared)),
    row("Points", points(card.face.points), points(face.points)),
    row("Budget", points(card.face.budget), points(face.budget)))];
}

// pricing takes you to whatever has no price.
function pricing({ missing: [price] = [] }) {
  if (!price) return "";
  return make("p", { class: "row", style: "margin-top:8px" }, make("button", { type: "button", onclick: () => openPrices(`${price.group}.${price.name}`) }, "Set a price"));
}

function sums(face) {
  if (!face.parts) return [];
  const rows = face.parts.map((part) => make("tr", {}, make("th", { scope: "row" }, part.says), make("td", {}, points(part.points))));
  return [make("h3", {}, "How the points add up"), make("table", { class: "numbers" }, ...rows)];
}

function saving(card, trial) {
  const id = state.open;
  if (state.saved) return [make("p", { class: "end" }, state.saved)];
  if (!isChanged(id)) return [];
  const undo = make("button", { type: "button", onclick: () => { forget(id); openCard(id === NEW ? weakest() : id); } }, id === NEW ? "Throw it away" : "Undo changes");
  const save = trial?.face ? make("button", { type: "button", class: "main", onclick: () => saveCard(id) }, "Save to Lua") : "";
  return [make("div", { class: "end" }, make("div", { class: "row" }, save, undo),
    trial?.lua ? make("h3", {}, id === NEW ? "What will be added" : "What will change in the file") : "",
    id === NEW && trial?.file ? make("p", { class: "quiet small" }, `In assets/content/${trial.file}.${givesWords()}`) : "", trial?.lua ? difference(card.lua, trial.lua) : "")];
}

// givesWords is what else changes in the file, if a talent gives you the card.
function givesWords() {
  const { talent, copies } = state.source;
  if (!talent) return "";
  const { name } = state.from.find((t) => t.id === talent);
  return ` ${name} will also give you ${copies === 1 ? "1 copy" : `${copies} copies`} of it.`;
}

// difference shows the lines that change, which are never many.
function difference(was, is) {
  const [old, now] = [was ? was.split("\n") : [], is.split("\n")];
  const line = (mark, kind, text) => make("div", { class: kind }, `${mark} ${text}`);
  return make("pre", {}, ...old.filter((text) => !now.includes(text)).map((text) => line("−", "old", text)),
    ...now.filter((text) => !old.includes(text)).map((text) => line("+", "new", text)));
}

async function saveCard(id) {
  const { result, error } = await ask(question("save", id));
  if (error) {
    state.trials.set(id, { problem: error });
    if (state.open === id) showResult();
    return;
  }
  forget(id);
  setCards(result);
  prices.attempt();
  openCard(result.added ?? state.open);
  state.saved = `Saved. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.${
    result.needs ? ` It has a placeholder picture until you add one at ${result.needs}.` : ""}`;
  showResult();
}

const weakest = () => [...state.cards].sort(orders.weakest)[0].draft.id;

function sentence(text) {
  const whole = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(whole) ? whole : `${whole}.`;
}

// Reloading the page keeps your changes, as long as the card's still the same in its file.
const KEPT = "unsaved cards";
function keep() {
  const drafts = [...state.drafts].map(([id, draft]) => ({ id, draft, lua: cardOf(id).lua }));
  sessionStorage.setItem(KEPT, JSON.stringify({ drafts, source: state.source, open: state.open, view: state.view, prices: prices.keep() }));
}

function bringBack() {
  const { drafts, source, open, view, prices: kept = [] } = JSON.parse(sessionStorage.getItem(KEPT)) ?? { drafts: [] };
  sessionStorage.removeItem(KEPT);
  state.source = source;
  for (const { id, draft, lua } of drafts) {
    if (cardOf(id)?.lua === lua) state.drafts.set(id, draft);
  }
  openCard(isChanged(open) || (open !== NEW && cardOf(open)) ? open : weakest());
  prices.bringBack(kept);
  if (view === "prices") openPrices();
  for (const id of state.drafts.keys()) tryDraft(id);
}

addEventListener("beforeunload", (event) => { if (state.drafts.size + prices.size() > 0) event.preventDefault(); });
$("find").addEventListener("input", showList);
$("order").addEventListener("change", showList);
$("start").addEventListener("click", startCard);
$("cards-tab").addEventListener("click", () => openCard(state.open));
$("prices-tab").addEventListener("click", () => openPrices());

look = await (await fetch("/look.json")).json();
const { result, error } = await ask({ do: "cards" });
if (error) {
  $("form").replaceChildren(make("p", { class: "problem" }, `The cards won’t load: ${sentence(error)}`));
} else {
  setCards(result);
  bringBack();
  addEventListener("pagehide", keep); // not before now, or reloading twice would keep nothing
}
