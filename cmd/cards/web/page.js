// The card builder's page. It keeps a draft of each card you change, and asks the Go half what
// the game would make of it. Nothing's written to a file until you save.

import { actionRows, actionText } from "./actions.js";
import { actionBar, formSection, markDraft, previewQueue } from "./editor.js";
import { effectTab } from "./effects.js";
import { classTab } from "./classes.js";
import { deckTab } from "./decks.js";
import { argOf, settingsOf, newDeed, ranks, upToDate, wayOf } from "./deeds.js";
import { lookForms } from "./looks.js";
import { make } from "./make.js";
import { choice, combatRole, picker, segments, statusChoice, tagPicker } from "./picker.js";
import { priceTab } from "./prices.js";

const $ = (id) => document.getElementById(id);
const state = { cards: [], deeds: [], auras: [], drafts: new Map(), trials: new Map(), from: [], prices: {}, decks: {}, classes: [], effects: [], moments: [], keywords: [], open: "", star: 1, saved: "", source: null, view: "cards" };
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
  draft: { id: "", name: "", cost: 1, role: "", description: "", critical: "", keywords: [], range: [], does: [], in_range: [], stars: [] },
  when: "on_use", others: [], lua: "", faces: [{ verdict: "", percent: null, geared: null, points: 0, budget: 0 }],
};

const cardOf = (id) => (id === NEW ? blank : state.cards.find((card) => card.draft.id === id));
const isChanged = (id) => state.drafts.has(id);
const draftOf = (id) => state.drafts.get(id) ?? cardOf(id).draft;
// faceNow is how a card is with your changes, or as it's saved if they don't work.
const faceNow = (card, star = 1) => (state.trials.get(card.draft.id || NEW)?.faces ?? card.faces)[star - 1] ?? card.faces.at(-1);

// atStar is what a card does with some stars. With 1, that's the card itself.
const atStar = (draft, star = state.star) => (star === 1 ? draft : draft.stars[star - 2]);
const mostStars = 3;
const starWords = (n) => (n === 1 ? "1 star" : `${n} stars`);

const percent = (n) => (n === null || n === undefined ? "–" : `${Math.round(n)}%`);
const points = (n) => n.toFixed(1);
const tones = { Weak: "weak", Strong: "strong", "On budget": "fine" };
const toneOf = (face) => tones[face.verdict] ?? "quiet";

function setCards({ cards, deeds, reactions, hooks, modifiers, auras, from, prices, decks: found, classes: roles, effects: does, moments, keywords: words, old }) {
  $("old").hidden = !old;
  Object.assign(state, { cards, deeds, reactions, hooks, modifiers, auras, from, prices, decks: found, classes: roles, effects: does, moments, keywords: words });
  decks.forgetFights();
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

const decks = deckTab({
  state, ask, percent, toneOf, sentence, plainly: (error) => plainly(error), openCard: (id) => openCard(id), openPrices: (key) => openPrices(key), loaded: (page) => setCards(page), difference,
});

const looks = lookForms({ ask, sentence });

const workshop = effectTab({ looks, state, ask, difference, loaded: setCards, termChoices });

// A view owns its preview and footer. Cancel callbacks before another view
// starts drawing into the shared containers.
function switchTo(view) {
  if (state.view === "effects") workshop.leave();
  state.view = view;
  actionBar();
  $("result").scrollTop = 0;
  $("form").scrollTop = 0;
}

function openEffects(kind, id) {
  switchTo("effects");
  showList();
  workshop.open(kind, id);
}

const forms = { get hooks() { return state.hooks; }, auraChoices, termChoices, cards: () => state.cards.map(({ draft, faces }) => ({ id: draft.id, name: draft.name, says: faces[0].aloud })) };
const classes = classTab({
  looks,
  openEffects,
  state, ask, percent, toneOf, sentence, plainly: (error) => plainly(error), openCard: (id) => openCard(id), difference,
  openPrices: (key) => openPrices(key),
  openDeck: (key) => { openDecks(); decks.show(key); },
  forms,
  loaded: (page) => {
    setCards(page);
    for (const id of state.drafts.keys()) tryDraft(id);
  },
});

function openClasses() {
  switchTo("classes");
  showList();
  classes.show();
}

function openDecks() {
  switchTo("decks");
  showList();
  decks.show();
}

function openPrices(key) {
  switchTo("prices");
  showList();
  prices.show(key);
  showResult();
}

// The list

// orders go by what's saved, so a card doesn't jump away while you're changing it.
let order = "weakest";
const orders = {
  weakest: (a, b) => (a.faces[0].percent ?? Infinity) - (b.faces[0].percent ?? Infinity),
  strongest: (a, b) => (b.faces[0].percent ?? -Infinity) - (a.faces[0].percent ?? -Infinity),
  name: (a, b) => a.draft.name.localeCompare(b.draft.name),
  cost: (a, b) => a.draft.cost - b.draft.cost,
};

function showList() {
  for (const view of ["cards", "classes", "decks", "prices", "effects"]) {
    $(`${view}-tab`).setAttribute("aria-current", String(state.view === view));
  }
  markDraft("cards", state.drafts.size);
  markDraft("prices", prices.size());
  $("effect-list").hidden = state.view !== "effects";
  $("deck-list").hidden = state.view !== "decks";
  $("class-list").hidden = state.view !== "classes";
  $("price-list").hidden = state.view !== "prices";
  $("card-list").hidden = state.view !== "cards";
  if (state.view !== "cards") return;
  const wanted = $("find").value.trim().toLowerCase();
  const cards = state.cards.filter((card) => card.draft.name.toLowerCase().includes(wanted)).sort(orders[order]);
  $("list").replaceChildren(...cards.map(listRow));
  if (isChanged(NEW)) $("list").prepend(listRow(blank));
  else if (cards.length === 0) $("list").append(make("li", { class: "quiet" }, "No cards have that name."));
}

function listRow(card) {
  const id = card.draft.id || NEW;
  const draft = draftOf(id);
  const face = faceNow(card);
  const stars = draft.stars.length + 1;
  const name = make("span", {}, draft.name || "New card", stars > 1 ? make("span", { class: "quiet small", role: "img", "aria-label": `, up to ${starWords(stars)}` }, ` ${"★".repeat(stars)}`) : "", isChanged(id) ? make("span", { class: "quiet small" }, id === NEW ? " not saved" : " changed") : "");
  return make("li", {}, make("button", { type: "button", "aria-current": id === state.open && "true", onclick: () => openCard(id) },
    make("span", { class: "quiet number" }, String(draft.cost ?? "")), name,
    make("span", { class: `number ${toneOf(face)}` }, percent(face.percent))));
}

function openCard(id) {
  switchTo("cards");
  if (state.open !== id) state.star = 1;
  state.open = id;
  state.saved = "";
  showList();
  try {
    showForm();
    showResult();
  } catch (error) {
    cannotShow(cardOf(id), error);
  }
}

// cannotShow is for a mistake in the builder. The page opens the last card you looked at, so
// without this, 1 card could stop it opening at all.
function cannotShow({ draft, file }, error) {
  console.error(error);
  $("form").replaceChildren(make("h2", {}, draft.name || "New card"),
    make("p", { class: "problem" }, `The card builder can’t show this card. That’s a mistake in the builder, not in your card: ${sentence(error.message)}`),
    make("p", {}, file ? `You can still change it in assets/content/${file}, and everything else here still works.` : "Everything else here still works."));
  $("result").replaceChildren();
}

// The form

// change is about the star you're looking at. An edit gets the whole card too.
const change = (edit, redraw, typing) => changeCard(card => edit(atStar(card), card), redraw, typing);

// changeCard makes a draft the first time you change a card, and throws it away if you change
// everything back.
function changeCard(edit, redraw = false, typing = false) {
  const id = state.open;
  const draft = structuredClone(draftOf(id));
  edit(draft);
  follow(draftOf(id), draft);
  if (id !== NEW && JSON.stringify(draft) === JSON.stringify(cardOf(id).draft)) forget(id);
  else state.drafts.set(id, draft);
  state.saved = "";
  if (redraw) showForm();
  tryDraft(id, typing);
}

// follow makes the stars after the one you changed match it, wherever they were the same before.
function follow(was, is) {
  if (was.stars.length !== is.stars.length) return;
  for (let star = 2; star <= is.stars.length + 1; star++) {
    const [before, old] = [atStar(was, star - 1), atStar(was, star)];
    const [now, next] = [atStar(is, star - 1), atStar(is, star)];
    for (const key of ["cost", "role", "description", "critical", "keywords", "range", "does", "in_range"]) {
      const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
      // Different upgrades may share a sentence but supply different
      // values. Never copy a new placeholder to a star without its action.
      const actions = {description:"does", critical:"in_range"}[key];
      if (actions && !same(before[actions], old[actions]) && !same(before[actions], now[actions])) continue;
      if (same(before[key], old[key]) && same(old[key], next[key])) next[key] = structuredClone(now[key]);
    }
  }
}

function forget(id) {
  queues.get(id)?.cancel();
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
    state.source = { class: "", copies: 0, suits: 2 };
    state.drafts.set(NEW, structuredClone(blank.draft));
  }
  openCard(NEW);
  $("form").querySelector("input").focus();
  tryDraft(NEW);
}

// A card can have a pending draft while the designer edits another card.
const queues = new Map();
function tryDraft(id, typing = false) {
  if (!queues.has(id)) queues.set(id, previewQueue());
  const draft = state.drafts.get(id);
  state.trials.delete(id);
  if (state.view === "cards" && state.open === id) cardActions();
  queues.get(id).run(async current => {
    if (draft) {
      const { result, error } = await ask(question("try", id));
      if (!current() || state.drafts.get(id) !== draft) return;
      state.trials.set(id, result ?? { problem: error });
    }
    showList();
    if (state.open === id || state.view === "prices") showResult();
  }, typing);
}

let boxes = 0;
function box(label, control) {
  control.id = `box-${++boxes}`;
  return make("div", { class: "box" }, make("label", { for: control.id }, label), control);
}

function textBox(label, value, set, rows) {
  const control = rows ? make("textarea", { rows }) : make("input", { type: "text", autocomplete: "off" });
  control.value = value;
  control.addEventListener("input", () => change((draft, card) => set(draft, control.value, card), false, true));
  return box(label, control);
}

const numberFrom = (text) => (text.trim() === "" ? null : Number(text));

function numberBox(label, value, set) {
  const control = make("input", { type: "number", min: 0, step: 1 });
  control.value = value ?? "";
  control.addEventListener("input", () => change((draft) => set(draft, numberFrom(control.value)), false, true));
  return box(label, control);
}

function showForm() {
  const card = cardOf(state.open);
  const fresh = card === blank;
  const add = fresh ? null : make("button", { type: "button", onclick: () => openEffects("card", card.draft.id) }, "Add triggered effect");
  const top = [make("div", { class: "effect-heading" }, make("h2", {}, card.draft.name || "New card"), add),
    fresh ? "" : make("p", { class: "quiet small" }, `assets/content/${card.file}`)];
  if (card.locked) {
    $("form").replaceChildren(...top, make("p", { class: "problem" }, `${sentence(card.locked)}`), looking(card), make("pre", {}, card.lua));
    return;
  }
  const whole = draftOf(state.open);
  state.star = Math.min(state.star, whole.stars.length + 1);
  const draft = atStar(whole);
  $("form").replaceChildren(...top,
    formSection("Card details", make("div", { class: "boxes" },
      textBox("Name", whole.name, (_, value, card) => { card.name = value; }),
      numberBox("Cost", draft.cost, (d, value) => { d.cost = value; })),
      make("div", {}, ...starTabs(whole)),
      combatRole(draft.role, value => change(d => { d.role = value; })), keywords(draft)),
    formSection(whens[card.when], ...effects(draft.does, "does"), wording("Wording", draft.description, "description", draft.does)),
    ...bonus(draft), looking(card), ...left(state.star === 1 ? card.others : draft.others ?? []), ...(fresh ? origin() : []));
}

// looking is how a card moves. A new one has no ID to keep that with until it's saved.
function looking(card) {
  if (card === blank) return formSection("How it looks", make("p", { class: "quiet small" }, "Save the card first. Then you can choose its movement and effects."));
  return looks.section("card", card.draft.id, looks.usualFor(card.faces[0].shape));
}

// starTabs choose which star the rest of the form is about.
function starTabs(whole) {
  const count = whole.stars.length + 1;
  const tab = (n) => make("button", { type: "button", id: `star-${n}`, "aria-pressed": String(n === state.star), "aria-label": starWords(n), onclick: () => pick(n) }, "★".repeat(n));
  const pick = (n) => { state.star = n; showForm(); showResult(); $(`star-${n}`)?.focus(); };
  const add = () => { changeCard((card) => { card.stars.push({ ...details(atStar(card, count)), others: [] }); }); pick(count + 1); };
  const drop = () => { changeCard((card) => { card.stars.pop(); }); pick(Math.min(state.star, count - 1)); };
  const says = state.star === 1 ? "This is how you first get it. If you change it here, any star that’s the same changes too."
    : `This is all it does with ${starWords(state.star)}. Its file only says what’s different.`;
  return [make("div", { class: "stars", role: "group", "aria-label": "Stars" }, ...Array.from({ length: count }, (_, i) => tab(i + 1)),
    count < mostStars ? make("button", { type: "button", class: "quiet", "aria-label": `Say what ${starWords(count + 1)} would do`, onclick: add }, `Add ${"★".repeat(count + 1)}`) : "",
    count > 1 ? make("button", { type: "button", class: "quiet", "aria-label": `Take away ${starWords(count)}`, onclick: drop }, `Remove ${"★".repeat(count)}`) : ""),
  make("p", { class: "quiet small" }, count === 1 ? "It only has 1 star, so a camp can’t improve it." : says)];
}

const details = ({ cost, role, description, critical, keywords, range, does, in_range }) => structuredClone({ cost, role, description, critical, keywords: keywords ?? [], range, does, in_range });

// Adding a keyword replaces its incompatible counterpart.
const clashes = { retain: "ethereal", ethereal: "retain", expend: "purge", purge: "expend" };

const keywordsOf = (draft) => draft.keywords ?? atStar(cardOf(state.open).draft)?.keywords ?? []; // unsaved work can be older than keywords

function keywords(draft) {
  const choices = state.keywords.map(word => ({ ...word, says: sentence(word.says) }));
  const tags = tagPicker("Keywords", choices, keywordsOf(draft), clashes, ids => change(d => { d.keywords = ids; }));
  return make("div", { class: "box" }, make("span", { class: "small quiet" }, "Keywords"), tags);
}

// origin is where a new card comes from. Every card needs that.
function origin() {
  const { source } = state;
  const update = (key, value, typing = false) => {
    source[key] = value;
    state.drafts.set(NEW, { ...draftOf(NEW) }); // so an answer about the old one doesn't count
    tryDraft(NEW, typing);
  };
  const choices = [{ id: "", name: "An unknown memory", says: "It’s one of the cards you might be offered" },
    ...state.from.map(({ id, name, says }) => ({ id, name, says, group: "Classes" }))];
  const where = picker("From", choices, source.class, (id) => {
    Object.assign(source, { copies: 0 });
    update("class", id);
    showForm();
    $("form").querySelector(".origin button").focus();
  });
  const starts = !source.class || state.from.find(({ id }) => id === source.class).plays;
  const [label, key, least] = source.class ? ["How many you start with", "copies", 0] : ["How often (2 is usual)", "suits", 1];
  const many = make("input", { type: "number", min: least, step: 1 });
  many.value = source[key];
  many.addEventListener("input", () => update(key, Number(many.value), true));
  return [formSection("Where it comes from", make("div", { class: "parameters origin" }, where, starts ? box(label, many) : ""),
    source.class ? make("p", { class: "quiet small" }, "You could be offered it after any fight, if this is your first class.") : "")];
}

const whens = { on_use: "When you play it", on_strike: "When it lands", on_turn: "At the start of each turn" };

const rankChoices = ranks.map(n => [n, String(n)]);

function effects(list, key) {
  const card = atStar(draftOf(state.open));
  const hasSweep = () => [...card.does, ...card.in_range].some(step => step.name === "sweep");
  const cardForms = { ...forms, sweep:hasSweep() };
  return actionRows(state.deeds, cardForms, list, key, (apply, redraw = true, typing) =>
    change(d => {
      // Follow changes to generated wording, leaving custom prose untouched.
      const text = key === "does" ? "description" : "critical";
      const generated = d[text] === suggestion(d[key]);
      apply(d[key]);
      // Adding the first sweep must not silently widen an old single-target
      // status. Existing grouped cards retain their original intent.
      if (!cardForms.sweep && d[key].some(step => step.name === "sweep")) {
        for (const step of [...d.does, ...d.in_range]) {
          if (step.name !== "apply" || settingsOf(step)?.target) continue;
          if (!settingsOf(step)) step.args.push({});
          settingsOf(step).target = "selected";
        }
      }
      if (generated) {
        d[text] = suggestion(d[key]);
        if (!redraw) $("wording-" + text).querySelector("textarea").value = d[text];
      }
    }, redraw, !!typing));
}

// auraChoices starts with the ones you use already.
function auraChoices() {
  const deeds = state.cards.flatMap(({ draft }) => [...draft.does, ...draft.in_range]);
  const used = new Set(deeds.flatMap((deed) => deed.args.filter((arg) => typeof arg === "string")));
  const choice = aura => ({ ...statusChoice(aura), group: used.has(aura.id) ? "Your cards use these" : "All the others" });
  return state.auras.map(choice).sort((a, b) => used.has(b.id) - used.has(a.id));
}

function termChoices(value) {
  const turns = [1, 2, 3, 4, 5];
  if (typeof value === "number" && !turns.includes(value)) turns.push(value);
  return [["", "As long as usual", "Use the status’s default duration."], ...turns.map((n) => [String(n), n === 1 ? "1 turn" : `${n} turns`]),
    ...Object.entries(untils).map(([key, text]) => [key, `Until ${text}`])];
}

function wording(label, text, key, deeds) {
  const suggest = make("button", { type: "button", onclick: () => change((d) => { d[key] = suggestion(d[key === "critical" ? "in_range" : "does"]); }, true) }, "Suggest wording");
  return make("div", { class: "wording", id:"wording-" + key }, textBox(label, text, (d, value) => { d[key] = value; }, 2),
    make("div", { class: "row" }, make("p", { class: "quiet small" }, "Use brackets for values, like {damage}."), deeds.length ? suggest : null));
}

function suggestion(deeds) {
  const says = (deed) => actionText(state.deeds, deed).replace("{aura}", () => auraWords(deed));
  return deeds.map(says).join(" ");
}

function auraWords(deed) {
  const id = argOf(state.deeds, deed, "aura");
  const { name, counts } = state.auras.find((aura) => aura.id === id);
  return counts && !settingsOf(deed)?.value ? `${name} {${id}}` : name;
}

function bonus(draft) {
  if (draft.range.length === 0) {
    const add = make("button", { type: "button", onclick: () => change((d) => { Object.assign(d, { range: [1, 2], in_range: [newDeed(wayOf(state.deeds, "draw_bonus"))], critical: "Draw {bonus}." }); }, true) }, "Add a bonus");
    return [formSection("Rank bonus", add)];
  }
  const rankBox = (label, i) => segments(label, rankChoices, draft.range[i], value => change(d => { d.range[i] = value; }));
  const remove = make("button", { type: "button", onclick: () => change((d) => { Object.assign(d, { range: [], in_range: [], critical: "" }); }, true) }, "Remove the bonus");
  return [formSection("Rank bonus", make("div", { class: "parameters" }, rankBox("From rank", 0), rankBox("To rank", 1), remove),
    ...effects(draft.in_range, "in_range"), wording("Bonus wording", draft.critical, "critical", draft.in_range))];
}

function left(others) {
  if (others.length === 0) return [];
  return [formSection("Other parts", make("p", { class: "quiet small" }, "You can only change these in the file. Saving leaves them as they are."), make("pre", {}, others.join("\n")))];
}

// The preview and budget

function showResult() {
  if (["decks", "classes", "effects"].includes(state.view)) return; // they look after themselves
  if (state.view === "prices") {
    prices.result();
    return;
  }
  const card = cardOf(state.open);
  const id = state.open;
  const trial = state.trials.get(id);
  const face = faceNow(card, state.star);
  const draft = draftOf(id);
  cardActions(trial);
  $("result").replaceChildren(preview({ ...atStar(draft), id: draft.id, name: draft.name }, face), make("div", { role: "status" }, ...verdict(card, trial, face)),
    sample(card,draft), ...sums(face), ...saving(card, trial));
}

// Keep results local to the mounted card. A late response cannot replace a
// new card, another star or the save controls of a different tab.
function sample(card, draft) {
  if (card.locked || card.when !== "on_use") return "";
  const output = make("div", { role: "status", class:"small" });
  const setup = { Rank:2, StartAura:"", Holder:"target" };
  let revision = 0;
  const update = key => value => {
    setup[key] = value;
    revision++;
    output.replaceChildren();
    holder.hidden = !setup.StartAura;
  };
  const holder = segments("Starts on", [["you","You"],["target","Target"],["all","All enemies"]],setup.Holder,update("Holder"));
  holder.hidden = true;
  const run = make("button", { type:"button", onclick:async () => {
    run.disabled = true;
    output.textContent = "Resolving…";
    const token = revision;
    const {result,error} = await ask({...question("sample",state.open),card:draft,Star:state.star,...setup});
    run.disabled = false;
    if (token !== revision) return;
    if (error) output.textContent = error;
    else output.replaceChildren(...(result ?? []).map(line => make("p",{},line)));
  } }, "Test this card");
  return make("details",{class:"sample"},make("summary",{},"Try against three enemies"),
    make("p",{class:"small quiet"},"Three test enemies with 100 health each. A single play uses your current draft."),
    segments("Aim at rank", rankChoices.slice(0,3), setup.Rank, update("Rank")),
    picker("Starting aura", [{id:"",name:"None"},...auraChoices()], setup.StartAura, update("StartAura")),
    holder, run, output);
}
function preview(draft, face) {
  const art = make("img", { src: `/pictures/cards/${draft.id || "new"}`, alt: "" }); // or a placeholder, if it isn't drawn yet
  return make("div", { class: "card" }, make("header", {}, make("span", {}, draft.name || "New card", state.star > 1 ? make("span", { role: "img", "aria-label": `, ${starWords(state.star)}` }, ` ${"★".repeat(state.star)}`) : ""), make("span", {}, String(draft.cost ?? ""), icon("exertion"))),
    make("div", { class: "picture" }, art, tags(draft)), make("p", { class: "words" }, ...spans(face.words)),
    face.critical ? make("p", { class: "words bonus" }, make("span", { class: "quiet small" }, `${rankWords(draft.range)}: `), ...spans(face.critical)) : "");
}

// tags are a card's keywords, drawn as they are in the game. Point at one to see what it means.
function tags(draft) {
  const has = keywordsOf(draft);
  return make("div", { class: "tags" }, ...state.keywords.filter(({ id }) => has.includes(id)).map(({ name, says }) => make("span", { class: "tag", tabindex: 0 }, name, make("span", { class: "tag-says", role: "tooltip" }, sentence(says)))));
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
  const before = card === blank ? face : card.faces[state.star - 1] ?? face; // there might be nothing to compare it with
  const title = make("p", { class: `verdict ${state.star > 1 ? "" : toneOf(face)}`, style: "margin-top:16px" }, state.star > 1 ? improved(card, face) : face.verdict);
  const row = (name, from, to) => make("tr", {}, make("th", { scope: "row" }, name), make("td", {}, from === to ? to : `${from} → ${to}`));
  return [title, face.note ? make("p", { class: "quiet" }, sentence(face.note)) : "", pricing(face), make("table", { class: "numbers" },
    row("Alone", percent(before.percent), percent(face.percent)),
    row("With gear", percent(before.geared), percent(face.geared)),
    row("Points", points(before.points), points(face.points)),
    row("Budget", points(before.budget), points(face.budget)))];
}

// improved compares a star with the one before it. A star should be worth having, so it doesn't matter
// if it's over budget.
function improved(card, face) {
  const last = faceNow(card, state.star - 1);
  if (face.percent === null || last.percent === null) return "Can’t be compared yet";
  const by = Math.round(face.percent) - Math.round(last.percent);
  const less = atStar(draftOf(state.open), state.star - 1).cost - atStar(draftOf(state.open)).cost;
  if (by === 0 && less > 0) return `The same as ${starWords(state.star - 1)}, for ${less} less exertion`;
  if (by <= 0) return `No better than ${starWords(state.star - 1)}, by its score`;
  return `${by}% more than with ${starWords(state.star - 1)}`;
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

function cardActions(trial) {
  const id = state.open;
  if (!isChanged(id)) return actionBar();
  const undo = make("button", { type: "button", onclick: () => { forget(id); openCard(id === NEW ? weakest() : id); } }, id === NEW ? "Throw it away" : "Undo changes");
  const save = make("button", { type: "button", class: "main", disabled: !trial?.faces, onclick: () => saveCard(id) }, "Save to the game");
  actionBar("Game card · " + (trial ? "Unsaved" : "Checking…"), undo, save);
}

function saving(card, trial) {
  if (state.saved) return [make("p", { class: "end" }, state.saved)];
  if (!isChanged(state.open) || !trial?.lua) return [];
  const fresh = state.open === NEW;
  return [make("details", { class: "changes" }, make("summary", {}, fresh ? "What will be added to the game" : "What will change in the game"),
    fresh && trial.file ? make("p", { class: "quiet small" }, `In assets/content/${trial.file}.${givesWords()}`) : "", difference(card.lua, trial.lua))];
}

// givesWords is what else changes, if a class starts with the card.
function givesWords() {
  const { class: id, copies } = state.source;
  if (!id || !copies) return "";
  const { name } = state.from.find((one) => one.id === id);
  return ` Everyone who starts as the ${name} will also have ${copies === 1 ? "1 copy" : `${copies} copies`} of it.`;
}

// difference shows the lines that change, which are never many.
function difference(was, is) {
  const [old, now] = [was, is].map((text) => (text ? text.split("\n") : []));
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
  state.saved = `Saved. It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.${
    result.needs ? ` It has a placeholder picture until you add one at ${result.needs}.` : ""}`;
  showResult();
}

const weakest = () => [...state.cards].sort(orders.weakest)[0].draft.id;

// plainly leaves out where in a file a problem is.
const plainly = (error) => error.replace(/^\S+\.lua:(\d+:)? /, "");

function sentence(text) {
  const whole = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(whole) ? whole : `${whole}.`;
}

// Your unsaved work is kept outside the page, so it's still there after you close the window. A
// card only comes back if it's still the same in its file.
const work = () => ({
  drafts: [...state.drafts].map(([id, draft]) => ({ id, draft, lua: cardOf(id).lua })),
  source: state.source, open: state.open, view: state.view, prices: prices.keep(), decks: decks.keep(), classes: classes.keep(), effects: workshop.keep(), looks: looks.keep(),
});

// keep sends your work if it's changed since the last time.
let kept = "";
async function keep() {
  const now = JSON.stringify(work());
  if (now === kept) return;
  const last = kept;
  kept = now;
  try {
    const response = await fetch("/work", { method: "PUT", body: now, keepalive: now.length < 60000 }); // browsers won't finish a bigger one after you leave
    if (!response.ok) throw new Error(await response.text());
  } catch {
    kept = last; // so it tries again
  }
}

function bringBack({ drafts, source, open, view, prices: keptPrices, decks: keptDecks, classes: keptClasses, effects, looks: keptLooks }) {
  state.source = source && "class" in source ? source : { class: "", copies: 0, suits: 2 };
  looks.bringBack(keptLooks);
  for (const { id, draft, lua } of drafts) {
    if (cardOf(id)?.lua !== lua) continue;
    state.drafts.set(id, { ...draft, does: draft.does.map(upToDate), in_range: draft.in_range.map(upToDate), stars: draft.stars ?? cardOf(id).draft.stars }); // it could be from before cards had stars
  }
  openCard(isChanged(open) || (open !== NEW && cardOf(open)) ? open : weakest());
  prices.bringBack(keptPrices);
  decks.bringBack(keptDecks);
  classes.bringBack(keptClasses);
  workshop.restore(effects);
  markDraft("classes", classes.size());
  markDraft("decks", decks.size());
  markDraft("prices", prices.size());
  if (view === "effects") openEffects();
  if (view === "prices") openPrices();
  if (view === "decks") openDecks();
  if (view === "classes") openClasses();
  for (const id of state.drafts.keys()) tryDraft(id);
}

$("find").addEventListener("input", showList);
$("order").append(choice("Order", [
  ["weakest", "Weakest first", "Lowest share of the card budget first."],
  ["strongest", "Strongest first", "Highest share of the card budget first."],
  ["name", "Name", "Alphabetical order from A to Z."],
  ["cost", "Cost", "Lowest exertion cost first."],
], order, key => { order = key; showList(); }));
$("start").addEventListener("click", startCard);
$("cards-tab").addEventListener("click", () => openCard(state.open));
$("effects-tab").addEventListener("click", () => openEffects());
$("classes-tab").addEventListener("click", openClasses);
$("decks-tab").addEventListener("click", openDecks);
$("start-deck").addEventListener("click", () => decks.start());
$("prices-tab").addEventListener("click", () => openPrices());

async function start() {
  const { result, error, lost } = await ask({ do: "cards" });
  if (error) {
    const choose = lost && make("button", { type: "button", onclick: chooseProject }, "Choose the folder");
    $("form").replaceChildren(make("p", { class: "problem" }, `The cards won’t load: ${sentence(error)}`), choose || "");
    return;
  }
  look = await (await fetch("/look.json")).json();
  await looks.load();
  setCards(result);
  document.querySelector(".app-bar").inert = false;
  document.querySelector("nav").inert = false;
  const before = await (await fetch("/work")).json();
  if (before) bringBack(before);
  else openCard(weakest());
  setInterval(keep, 500); // not before now, or it would replace your work with nothing
  addEventListener("pagehide", keep);
}

async function chooseProject() {
  const { error, lost } = await ask({ do: "choose" });
  if (error) $("form").querySelector("p").textContent = sentence(error);
  else if (!lost) start();
}

start();
