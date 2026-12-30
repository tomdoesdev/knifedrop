// The card builder's page. Documents own drafts. The catalog is a read-only
// view of saved data plus those drafts, shared by Browse, tabs and search.
import { repaint, focusField, waitForPicker } from "./focus.js";
import { actionRows, actionText } from "./actions.js";
import { actionBar, formSection, previewQueue } from "./editor.js";
import { workshopLibrary } from "./workshop.js";
import { placeholderTabs, wordPicker, insertWord, captionParts } from "./placeholders.js";
import { diceTabs } from "./dice.js";
import { studio } from "./studio.js";
import { classTab } from "./classes.js";
import { deckTab } from "./decks.js";
import { argOf, settingsOf, newDeed, upToDate, wayOf } from "./deeds.js";
import { lookForms } from "./looks.js";
import { make } from "./make.js";
import { combatRole, picker, segments, statusChoice, tagPicker } from "./picker.js";
import { priceTab } from "./prices.js";
import { luaEditor } from "./lua.js";
import { sure, tell } from "./question.js";

const $ = (id) => document.getElementById(id);
const state = { cards: [], drafts: new Map(), trials: new Map(), open: "", star: 1, saved: "", view: "browse" };
const originals = new Map(), sources = new Map(), stars = new Map(), samples = new Map();
const testSetups = new Map();
let look, serial = 0;

// Spaces can't occur in a Lua ID. A persisted counter also distinguishes
// unnamed documents which survive closing the app.
const temporary = kind => "new " + kind + " " + (++serial);
const isNew = id => id.startsWith("new card");
const staleCard = id => isChanged(id) && !isNew(id) && cardOf(id)?.lua !== originals.get(id)?.lua;

async function request(question) {
  try {
    const response = await fetch("/ask", { method: "POST", body: JSON.stringify(question) });
    if (!response.ok) return { error: await response.text() };
    return await response.json();
  } catch {
    return { error: "The card builder has stopped. Run mise run cards to start it again" };
  }
}

// A write may change multiple files and the options available in every
// editor. Hold navigation until the writer can adopt the new catalog. Live
// previews never take this lock and still have per-document cancellation.
let writing = false;
async function ask(question) {
  if (!/^(save\b|export$|remove deck$)/.test(question.do)) return request(question);
  if (writing) return {error:"Another save is in progress"};
  writing = document.body.inert = true;
  $("sync").textContent = "Saving…";
  try {
    const answer = await request(question);
    if (answer.error || question.do === "save look") return answer;
    // A whole-file edit can affect any open document. Park the mounted
    // form against its original shelf before adopting the new catalog.
    const reopen = question.do === "save lua" ? ui.park() : null;
    const [page] = await Promise.all([
      question.do === "save effect" ? request({do:"cards"}) : answer,
      workshop.load(),
    ]);
    if (page.error) setTimeout(tell, 0, "Saved, but the card list needs a reload. " + page.error); // once you can click again
    else {
      setCards(page.result);
      classes.invalidate();
      prices.invalidate();
      for (const queue of queues.values()) queue.cancel();
      state.trials.clear();
      samples.clear();
      reopen?.();
      // The writer removes its own draft synchronously upon return.
      setTimeout(validateDrafts, 0);
    }
    return answer;
  } finally {
    writing = document.body.inert = false;
    $("sync").textContent = "";
    setTimeout(keep, 0);
  }
}

const blank = {
  draft: { id: "", name: "", cost: "1-6", role: "", description: "", critical: "", keywords: [], range: [], does: [], in_range: [], stars: [] },
  when: "on_use", others: [], lua: "", faces: [{ verdict: "", percent: null, geared: null, points: 0, budget: 0 }],
};

const cardOf = (id) => (isNew(id) ? blank : state.cards.find((card) => card.draft.id === id));
const isChanged = (id) => state.drafts.has(id);
const draftOf = (id) => state.drafts.get(id) ?? cardOf(id).draft;
// faceNow is how a card is with your changes, or as it's saved if they don't work.
const faceNow = (card, star = 1, id = card.draft.id || state.open) => (state.trials.get(id)?.faces ?? card.faces)[star - 1] ?? card.faces.at(-1);

// atStar is what a card does with some stars. With 1, that's the card itself.
const atStar = (draft, star = state.star) => (star === 1 ? draft : draft.stars[star - 2]);
const mostStars = 3;
const starWords = (n) => (n === 1 ? "1 star" : `${n} stars`);

const percent = (n) => (n === null || n === undefined ? "–" : `${Math.round(n)}%`);
const points = (n) => n.toFixed(1);
const tones = { Weak: "weak", Strong: "strong", "On budget": "fine" };
const toneOf = (face) => tones[face.verdict] ?? "quiet";

function setCards({ words:library,cards, deeds, hooks, modifiers, auras, from, prices, decks: found, classes: roles, effects: does, options, negatives, enchantments, dice: kinds, keywords: words, old }) {
  $("old").hidden = !old;
  options.rankChoices = Array.from({ length: options.Ranks }, (_,i) => [i + 1, String(i + 1)]);
  Object.assign(state, { words:library,cards, deeds, hooks, modifiers, auras, from, prices, decks: found, classes: roles, effects: does, options, negatives, enchantments, dice: kinds, keywords: words });
  decks.forgetFights();
  dice.forget();
}

const openCard = id => ui.open("cards:" + id);
const openPrices = key => ui.open("prices", key);
const openEffects = (Kind, ID) => workshop.create("effects", "game", {owner:{Kind,ID,Strength:1}});
const prices = priceTab({
  state, ask, everyCard, percent, toneOf, sentence, openCard,
  changed: () => { if (state.view === "prices") prices.result(); },
  saved: () => ui.replace("prices"),
});
const decks = deckTab({
  state, ask, percent, toneOf, sentence, plainly: error => plainly(error), openCard, openPrices,
  replaced: key => ui.replace(key && "decks:" + key), difference,
});
const looks = lookForms({ ask, sentence });
const lua = luaEditor({ask, request, hasDrafts:()=>catalog().some(doc=>doc.dirty)});
const editLua = lua.link;
const workshop = workshopLibrary({ editLua, looks, state, ask, difference, termChoices, navigation: () => ui, temporary, reload });
const forms = {
  get hooks() { return state.hooks; }, get options() { return state.options; },
  effects: () => state.effects, negatives: () => state.negatives, enchantments: () => state.enchantments, auraChoices, termChoices,
  cards: () => state.cards.map(({ draft, faces }) => ({ id: draft.id, name: draft.name, says: faces[0].aloud })) };
const classes = classTab({
  editLua, looks, openEffects, state, ask, percent, toneOf, sentence, plainly: error => plainly(error),
  startCard, replaced: id => ui.replace(id && "classes:" + id),
  openCard, difference, openPrices, openDeck: key => ui.open("decks:" + key), forms,
});

const placeholders=placeholderTabs({editLua,state,ask,temporary,navigate:()=>ui,conflict,returnToCard});
const dice=diceTabs({editLua,state,ask,temporary,navigate:()=>ui,conflict,forms,symbol:icon,toneOf:means=>toneFor(means)[0],difference,sentence});

// Return from a new definition only if the original card, star and
// selection still refer to the same text after the catalog refresh.
function returnToCard(back,id) {
  const draft=state.drafts.get(back.card) ?? cardOf(back.card)?.draft;
  if(!draft || atStar(draft,back.star)?.[back.key]!==back.text || staleCard(back.card)){
    tell("Saved. The card has changed. Use Insert placeholder to choose the new token.");
    return;
  }
  stars.set(back.card,back.star);
  ui.open("cards:"+back.card,true);
  const field=$("wording-"+back.key)?.querySelector("textarea");
  if(field && field.value===back.text) {
    field.setSelectionRange(back.start,back.end);
    insertWord(field,id);
  }
}

function everyCard() {
  return [...new Set([...state.cards.map(c => c.draft.id), ...state.drafts.keys()])].map(id => ({
    id, name: draftOf(id).name || "New card", face: faceNow(cardOf(id) ?? blank,1,id),
    question: isChanged(id) && !staleCard(id) && question("try", id),
  }));
}

function catalog() {
  const cards = everyCard().map(({id, name, face}) => {
    const draft = draftOf(id);
    return {type:"cards", key:"cards:"+id, id, name, cost:draft.cost, art:draft.id || "new",
      dirty:isChanged(id) || looks.changed("card",id), score:percent(face.percent), percent:face.percent,
      tone:toneOf(face), tags:[face.shape], detail:face.aloud || draft.description || "New card",
      meta:[face.shape,"Cost "+draft.cost, draft.stars.length ? "★".repeat(draft.stars.length+1) : ""].filter(Boolean).join(" · "),
      search:[cardOf(id)?.file,draft.keywords].join(" ")};
  });
  const rows = new Map(decks.all().map(d => [d.key,d.deck]));
  const packs = [...new Set([...rows.keys(), ...decks.drafts.keys()])].map(id => {
    const saved = rows.get(id), deck = decks.drafts.get(id) ?? saved;
    const game = id.startsWith("game ");
    return {type:"decks",key:"decks:"+id,id,name:deck.name || "New deck",tags:[game?"game":"mine"],
      meta:game?"Game deck":"My decks",detail:deck.cards.length+" cards · "+(deck.class || deck.adventurer),
      score:saved && !decks.drafts.has(id) ? percent(saved.percent) : "",tone:saved && toneOf(saved),
      dirty:decks.drafts.has(id),search:deck.cards.join(" ")};
  });
  const roles = new Map(state.classes.map(c => [c.draft.id,c]));
  const people = [...new Set([...roles.keys(),...classes.drafts.keys()])].map(id => {
    const saved = roles.get(id), edit = classes.drafts.get(id)?.draft, draft = edit ?? saved.draft;
    const fragments = edit ? [...edit.fragments, ...(saved?.fragments ?? []).filter(f=>f.locked)] : saved.fragments;
    return {type:"classes",key:"classes:"+id,id,name:draft.name || "New class",detail:draft.text || saved?.always || "New class",
      meta:fragments.length+" fragments",search:[draft.id,...fragments.map(f=>f.name+" "+f.id)].join(" "),
      dirty:classes.drafts.has(id) || fragments.some(f=>looks.changed("aura",f.id))};
  });
  const docs = [...cards,...workshop.catalog(),...packs,...people,...placeholders.catalog(),...dice.catalog(),
    {type:"prices",key:"prices",name:"Prices",meta:"Card budget",dirty:prices.size()>0}];
  // Distinguish simultaneously open untitled drafts without changing their
  // actual names, suggested IDs or generated descriptions.
  const seen = new Map();
  for (const doc of docs) {
    const key=[doc.type,doc.space,doc.name].join(":");
    const n=(seen.get(key) ?? 0)+1;
    seen.set(key,n);
    if(n>1) doc.name += " ("+n+")";
  }
  return docs;
}

function create(type,space) {
  if (type==="cards") return startCard();
  if (type==="placeholders") return placeholders.start();
  if (type==="dice" || type==="enchantments") return dice.start(type);
  if (type==="classes") {
    const key = temporary("class");
    classes.start(key);
    ui.open("classes:"+key);
    return $("class-name").focus();
  }
  if (type==="decks") {
    const key = temporary("deck");
    decks.start(key);
    ui.open("decks:"+key);
    return $("deck-name").select();
  }
  workshop.create(type,space);
}

// Source mismatches must outlive navigation. Keep the user's version
// available for comparison without enabling a save against different Lua.
function conflict(doc,draft,discard) {
  $("form").append(make("h2",{},"Recover "+doc.name),
    make("p",{class:"problem"},"The source changed on disk. Your draft is kept below. Compare it with the current file before discarding it."),
    make("pre",{},JSON.stringify(draft,null,2)));
  const undo = make("button",{onclick:async ()=>{
    if (!(await sure("Discard this draft?","You’ll lose your draft of "+doc.name+", and see the current version.","Discard draft"))) return;
    discard();
    ui.replace(catalog().some(d=>d.key===doc.key) ? doc.key : "");
  }},"Discard draft");
  actionBar("Source changed",undo);
}

// Saving an attachment can change a card with another edit in progress.
// Offer a review only for disjoint fields. Treat lists (including stars)
// as a whole, since two edits can move the same action to different rows.
function recoverCard(doc) {
  const {id}=doc, latest=cardOf(id), draft=draftOf(id), original=originals.get(id);
  conflict(doc,draft,()=>forget(id));
  if (!latest) return;
  $("result").append(make("h2",{},"Changes on disk"), difference(original.lua,latest.lua));
  if (latest.locked || !original.draft) return;
  const merged=structuredClone(latest.draft);
  const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
  for (const key of Object.keys(draft)) {
    if (same(draft[key],original.draft[key])) continue;
    if (!same(latest.draft[key],original.draft[key]) && !same(latest.draft[key],draft[key])) {
      $("result").append(make("p",{class:"problem"},"Both versions changed "+key+". Your draft is kept separately."));
      return;
    }
    merged[key]=draft[key];
  }
  const review=make("button",{class:"main",onclick:()=>{
    originals.set(id,latest);
    state.drafts.set(id,merged);
    ui.replace(doc.key);
    tryDraft(id);
  }},"Review on latest version");
  $("result").append(make("p",{},"These edits affect different fields. Review them together before saving."),review);
}

function mount(doc,target) {
  actionBar();
  const {id,type} = doc;
  state.view = ["auras","abilities"].includes(type) ? "effects" : type;
  switch (state.view) {
    case "effects": return workshop.open(doc,target);
    case "placeholders": return placeholders.show(doc);
    case "dice": case "enchantments": return dice.show(doc);
    case "classes": {
      const saved = state.classes.find(c => c.draft.id===id);
      const edit = classes.drafts.get(id);
      if (edit && !edit.draft.new && (saved?.was!==edit.was || edit.draft.fragments.some(f=>f.was && !saved.fragments.some(a=>a.id===f.id && a.lua===f.was)))) {
        return conflict(doc,edit,()=>classes.discard(id));
      }
      return classes.show(id);
    }
    case "decks":
      if (decks.stale(id)) return conflict(doc,decks.drafts.get(id),()=>decks.discard(id));
      return decks.show(id);
    case "prices":
      if (prices.stale()) return conflict(doc,prices.keep(),prices.forget);
      prices.show(target);
      prices.result();
      return prices.attempt();
    case "cards":
      state.open=id;
      state.star=stars.get(id) ?? 1;
      state.saved="";
      if(staleCard(id)) return recoverCard(doc);
      try {
        showForm();
        showResult();
      } catch (error) {
        cannotShow(cardOf(id), error);
      }
  }
}

function leave() {
  switch (state.view) {
    case "effects": workshop.leave(); break;
    case "cards": stars.set(state.open,state.star); break;
    case "decks": decks.leave(); break;
    case "classes": classes.leave(); break;
    case "prices": prices.invalidate(); break;
    case "dice": case "enchantments": dice.leave(); break;
  }
  state.view="browse";
}

const ui = studio({catalog,mount,leave,create,issue:workshop.issue});
$("open-lua").onclick = () => lua.open();
$("actions").addEventListener("document-change",()=>queueMicrotask(ui.refresh));

// cannotShow is for a mistake in the builder. The page opens the last card you looked at, so
// without this, 1 card could stop it opening at all.
function cannotShow({ draft, file }, error) {
  console.error(error);
  $("form").replaceChildren(make("h2", {}, draft.name || "New card"),
    make("p", { class: "problem" }, `The card builder can’t show this card. That’s a mistake in the builder, not in your card: ${sentence(error.message)}`),
    make("p", {}, "Everything else here still works. ", file && editLua({file})));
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
  if (!isNew(id) && JSON.stringify(draft) === JSON.stringify(cardOf(id).draft)) forget(id);
  else {
    if (!isChanged(id)) originals.set(id,cardOf(id));
    state.drafts.set(id, draft);
  }
  samples.delete(id);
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
  queues.delete(id);
  sources.delete(id);
  originals.delete(id);
  samples.delete(id);
  state.drafts.delete(id);
  state.trials.delete(id);
}

// question is about a card you've changed, or a new one.
function question(what, id) {
  const card = state.drafts.get(id);
  if (isNew(id)) return { do: `${what} new`, card, from: sources.get(id) };
  return { do: what, card, was: originals.get(id)?.lua ?? cardOf(id).lua };
}

const newSource = () => ({class:"",copies:0,suits:2});
function startCard(role = "") {
  const id = temporary("card");
  sources.set(id,{...newSource(),class:role});
  state.drafts.set(id,structuredClone(blank.draft));
  openCard(id);
  $("form").querySelector("input").focus();
  tryDraft(id);
}

function validateDrafts() {
  for(const id of state.drafts.keys()) if(!staleCard(id)) tryDraft(id);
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
    if (state.view === "cards" && state.open === id) showResult();
  }, typing);
}

let boxes = 0;
function box(label, control) {
  control.id = `box-${++boxes}`;
  control.dataset.field = label;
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

// Test cards can still cost exertion, which is a number. Everything else costs dice, which is text.
function costBox(cost) {
  const typed = value => typeof cost === "number" && /^\d+$/.test(value) ? Number(value) : value;
  return textBox(typeof cost === "number" ? "Cost in exertion" : "Cost in dice", String(cost ?? ""), (d, value) => { d.cost = typed(value.trim()); });
}

function showForm() {
  const card = cardOf(state.open);
  const fresh = card === blank;
  const add = fresh ? null : make("button", { type: "button", onclick: () => openEffects("card", card.draft.id) }, "Add triggered effect");
  const related = fresh ? [] : workshop.attached("card",card.draft.id).map(item =>
    make("button",{class:"plain",onclick:()=>ui.open(item.key)},item.name));
  const top = [make("div", { class: "effect-heading" }, make("h2", {}, card.draft.name || "New card"), add),
    fresh ? "" : make("p", { class: "quiet small" }, `assets/content/${card.file} `,editLua(card)),
    related.length ? make("div",{class:"row buttons"},"Triggered effects",...related) : ""];
  if (card.locked) {
    $("form").replaceChildren(...top, make("p", { class: "problem" }, `${sentence(card.locked)}`), looking(card), make("pre", {}, card.lua));
    return;
  }
  const whole = draftOf(state.open);
  state.star = Math.min(state.star, whole.stars.length + 1);
  const draft = atStar(whole);
  repaint($("form"), ...top,
    formSection("Card details", make("div", { class: "boxes" },
      textBox("Name", whole.name, (_, value, card) => { card.name = value; }),
      costBox(draft.cost)),
      typeof draft.cost === "number" ? "" : make("p", { class: "quiet small" }, "A cost can be 1-6, 3+, 6, odd, even, odd and 4+, charge 12 or free."),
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
  const pick = (n) => { state.star = n; showForm(); showResult(); focusField($(`star-${n}`)); };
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
  const id = state.open, source = sources.get(id);
  const update = (key, value, typing = false) => {
    source[key] = value;
    state.drafts.set(id, { ...draftOf(id) }); // so an answer about the old one doesn't count
    tryDraft(id, typing);
  };
  const choices = [{ id: "", name: "An unknown memory", says: "It’s one of the cards you might be offered" },
    ...state.from.map(({ id, name, says }) => ({ id, name, says, group: "Classes" }))];
  const where = picker("From", choices, source.class, (id) => {
    Object.assign(source, { copies: 0 });
    update("class", id);
    showForm();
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
    ...Object.entries(state.options.Endings).map(([key, text]) => [key, text[0].toUpperCase() + text.slice(1)])];
}

function wording(label, text, key, deeds) {
  const suggest = make("button", { type: "button", onclick: () => change((d) => { d[key] = suggestion(d[key === "critical" ? "in_range" : "does"]); }, true) }, "Suggest wording");
  const box=textBox(label,text,(d,value)=>{ d[key]=value; },2);
  const field=box.querySelector("textarea");
  const keys=()=>faceNow(cardOf(state.open),state.star)?.[key==="critical"?"extraKeys":"keys"] ?? [];
  const add=()=>placeholders.start({card:state.open,star:state.star,key,text:field.value,start:field.selectionStart,end:field.selectionEnd});
  return make("div",{class:"wording",id:"wording-"+key},box,
    make("div",{class:"row"},wordPicker(field,state.words.Entries??[],keys,add),deeds.length?suggest:null));
}

function suggestion(deeds) {
  const says = (deed) => actionText(state.deeds, deed, state.auras).replace("{aura}", () => auraWords(deed));
  return deeds.map(says).filter(Boolean).join(" ");
}

function auraWords(deed) {
  const id = argOf(state.deeds, deed, "aura");
  const { name, counts } = state.auras.find((aura) => aura.id === id);
  return counts && !settingsOf(deed)?.value ? `${name} {${id}}` : name;
}

function bonus(draft) {
  if (draft.range.length === 0) {
    const add = make("button", { type: "button", onclick: () => {
      change(d => Object.assign(d, { range: [1, 2], in_range: [newDeed(wayOf(state.deeds, "draw_bonus"))], critical: "Draw {bonus}." }), true);
      focusField($("form").querySelector('[aria-label="Rank bonus"] input:checked'));
    }, id: "add-bonus" }, "Add a bonus");
    return [formSection("Rank bonus", add)];
  }
  const rankBox = (label, i) => segments(label, state.options.rankChoices, draft.range[i], value => change(d => { d.range[i] = value; }));
  const remove = make("button", { type: "button", onclick: () => {
    change(d => Object.assign(d, { range: [], in_range: [], critical: "" }), true);
    focusField($("add-bonus"));
  } }, "Remove the bonus");
  return [formSection("Rank bonus", make("div", { class: "parameters" }, rankBox("From rank", 0), rankBox("To rank", 1), remove),
    ...effects(draft.in_range, "in_range"), wording("Bonus wording", draft.critical, "critical", draft.in_range))];
}

function left(others) {
  if (others.length === 0) return [];
  return [formSection("Other parts", make("p", { class: "quiet small" }, "You can only change these in the file. Saving leaves them as they are."), make("pre", {}, others.join("\n")))];
}

// The preview and budget

function showResult() {
  const card = cardOf(state.open);
  const id = state.open;
  const trial = state.trials.get(id);
  const face = faceNow(card, state.star);
  const draft = draftOf(id);
  cardActions(trial);
  if (waitForPicker($("result"), showResult)) return;
  repaint($("result"), preview({ ...atStar(draft), id: draft.id, name: draft.name }, face), make("div", { role: "status" }, ...verdict(card, trial, face)),
    sample(card,draft), ...sums(face), ...saving(card, trial));
}

// Keep results local to the mounted card. A late response cannot replace a
// new card, another star or the save controls of a different tab.
function sample(card, draft) {
  if (card.locked || card.when !== "on_use") return "";
  // Reuse the live test controls for this exact card and star. Any edit
  // retires them, so a slow sample can only update its own detached output.
  if (!samples.has(state.open)) samples.set(state.open,new Map());
  const tests=samples.get(state.open);
  if (tests.has(state.star)) return tests.get(state.star);
  const output = make("div", { role: "status", class:"small" });
  // Test inputs are cheap to restore even after a catalog save has
  // invalidated every result and the set of available auras.
  const key=state.open+":"+state.star;
  const setup=testSetups.get(key) ?? {Rank:2,StartAura:"",Holder:"target"};
  testSetups.set(key,setup);
  let revision = 0;
  const update = key => value => {
    setup[key] = value;
    revision++;
    output.replaceChildren();
    holder.hidden = !setup.StartAura;
  };
  const holder = segments("Starts on", [["you","You"],["target","Target"],["all","All enemies"]],setup.Holder,update("Holder"));
  holder.hidden = !setup.StartAura;
  const run = make("button", { type:"button", onclick:async () => {
    run.setAttribute("aria-disabled", "true");
    output.textContent = "Resolving…";
    const token = revision;
    const {result,error} = await ask({...question("sample",state.open),card:draft,Star:state.star,...setup});
    run.removeAttribute("aria-disabled");
    if (token !== revision) return;
    if (error) output.textContent = error;
    else output.replaceChildren(
      result.Words?.length ? make("div",{class:"sample-caption"},make("b",{},"Forecast wording"),
        make("p",{class:"words"},...spans(result.Words)),
        result.Critical?.length?make("p",{class:"words bonus"},...spans(result.Critical)):null):null,
      ...(result.Lines ?? []).map(line => make("p",{},line)));
  } }, "Test this card");
  const test = make("details",{class:"sample"},make("summary",{},"Try against three enemies"),
    make("p",{class:"small quiet"},"Three test enemies with 100 health each. A single play uses your current draft."),
    segments("Aim at rank", state.options.rankChoices.slice(0,3), setup.Rank, update("Rank")),
    picker("Starting aura", [{id:"",name:"None"},...auraChoices()], setup.StartAura, update("StartAura")),
    holder, run, output);
  test.id="card-sample";
  tests.set(state.star,test);
  return test;
}
function preview(draft, face) {
  const art = make("img", { src: `/pictures/cards/${draft.id || "new"}`, alt: "" }); // or a placeholder, if it isn't drawn yet
  return make("div", { class: "card" }, make("h3", {class:"preview-title"}, "Card preview"), make("header", {}, make("span", {}, draft.name || "New card", state.star > 1 ? make("span", { role: "img", "aria-label": `, ${starWords(state.star)}` }, ` ${"★".repeat(state.star)}`) : ""), make("span", {}, String(draft.cost ?? ""), " ", icon(typeof draft.cost === "number" ? "exertion" : "die"))),
    make("div", { class: "picture" }, art, tags(draft)), make("p", { class: "words" }, ...spans(face.words)),
    face.critical ? make("p", { class: "words bonus" }, make("span", { class: "quiet small" }, `${rankWords(draft.range)}: `), ...spans(face.critical)) : "");
}

// tags are a card's keywords, drawn as they are in the game. Point at one to see what it means.
function tags(draft) {
  const has = keywordsOf(draft);
  return make("div", { class: "tags" }, ...state.keywords.filter(({ id }) => has.includes(id)).map(({ name, says }) => make("span", { class: "tag", tabindex: 0 }, name, make("span", { class: "tag-says", role: "tooltip" }, sentence(says)))));
}

const rankWords = ([from, to]) => (from === to ? `Rank ${from}` : `Ranks ${from} to ${to}`);
const spans = words => captionParts(words,icon);

// toneFor is the 2 colors of something that has a meaning: one for a dark page, and one for a light one.
function toneFor(name) {
  const [tone] = Object.entries(look.means).find(([, icons]) => icons.includes(name)) ?? ["plain"];
  return look.tones[tone];
}

function icon(name, says) {
  const [dark, light] = toneFor(name);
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
  if (by === 0 && Number.isNaN(less) && atStar(draftOf(state.open), state.star - 1).cost !== atStar(draftOf(state.open)).cost) return `The same as ${starWords(state.star - 1)}, for a different cost`;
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
  const undo = make("button", { type: "button", onclick: async () => {
    if (isNew(id) && !(await sure("Throw this card away?", "It isn’t saved anywhere else.", "Throw it away"))) return;
    forget(id);
    ui.replace(isNew(id) ? "" : "cards:"+id);
  } }, isNew(id) ? "Throw it away" : "Undo changes");
  const save = make("button", { type: "button", class: "main", disabled: !trial?.faces, onclick: () => saveCard(id) }, "Save to the game");
  actionBar("Game card · " + (trial ? "Unsaved" : "Checking…"), undo, save);
}

function saving(card, trial) {
  if (state.saved) return [make("p", { class: "end" }, state.saved)];
  if (!isChanged(state.open) || !trial?.lua) return [];
  const fresh = isNew(state.open);
  return [make("details", { class: "changes" }, make("summary", {}, fresh ? "What will be added to the game" : "What will change in the game"),
    fresh && trial.file ? make("p", { class: "quiet small" }, `In assets/content/${trial.file}.${givesWords()}`) : "", difference(card.lua, trial.lua))];
}

// givesWords is what else changes, if a class starts with the card.
function givesWords() {
  const { class: id, copies } = sources.get(state.open);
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
  if (result.added) {
    for (let n=1; n<=mostStars; n++) {
      const key=id+":"+n;
      if (testSetups.has(key)) testSetups.set(result.added+":"+n,testSetups.get(key));
      testSetups.delete(key);
    }
  }
  stars.set(result.added ?? id,state.star);
  ui.replace("cards:"+(result.added ?? id));
  state.saved = `Saved. It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.${
    result.needs ? ` It has a placeholder picture until you add one at ${result.needs}.` : ""}`;
  showResult();
}

// plainly leaves out where in a file a problem is.
const plainly = (error) => error.replace(/^\S+\.lua:(\d+:)? /, "");

function sentence(text) {
  const whole = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(whole) ? whole : `${whole}.`;
}

// Keep each draft's actual starting revision alongside it. Serializing the
// current catalog here would silently bless a stale draft after another save.
function work() {
  if (state.view==="cards") stars.set(state.open,state.star);
  return {serial,studio:ui.keep(),lua:lua.keep(),stars:[...stars],testSetups:[...testSetups],
    drafts:[...state.drafts].map(([id,draft])=>({id,draft,lua:originals.get(id)?.lua ?? "",base:originals.get(id)?.draft,source:sources.get(id)})),
    placeholders:placeholders.keep(), dice:dice.keep(), rules:workshop.keep(), prices:prices.keep(), decks:decks.keep(), classes:classes.keep(), looks:looks.keep()};
}

// Serialize recovery writes so an older request can't win a race with a
// newer snapshot. Failed writes remain eligible for the next retry.
let kept="", savingWork, recoveryRevision;
let recoveryCopy = location.hash.match(/^#recovery=([a-z2-7]{26})$/)?.[1] ?? "shared";
const recoveryPath = () => "/recovery/" + recoveryCopy + "/work";

// The address belongs to this window only. Opening a clean window still
// restores the shared project, even after overlapping background saves.
// A copy can outlive its creating window. Switching writes only the
// current window's pending edits before loading a different generation.
function offerRecoveryCopies(copies = []) {
  if (!copies.length && recoveryCopy === "shared") return;
  const menu = $("recovery-list");
  menu.hidden = false;
  menu.replaceChildren(make("option",{value:""},"Recovery…"));
  if (recoveryCopy !== "shared") menu.append(make("option",{value:"shared"},"Shared workspace"));
  for (const {id,modified} of copies.sort((a,b) => b.modified-a.modified)) {
    if (id === recoveryCopy) continue;
    menu.append(make("option",{value:id},new Date(modified).toLocaleString()+" · "+id.slice(0,7)));
  }
  menu.onchange = async () => {
    const next = menu.value;
    menu.value = "";
    if (!next || !await keep()) return;
    location.hash = next === "shared" ? "" : "recovery=" + next;
    location.reload();
  };
}

function showRecoveryCopy() {
  if (recoveryCopy === "shared") return;
  $("recovery-copy").hidden = false;
  $("recovery-copy").textContent = "Another window saved first. This window has a separate recovery copy. Save your edits before closing. Copy ID " + recoveryCopy;
}

async function keep() {
  while(savingWork) await savingWork;
  if(writing) return;
  const now=JSON.stringify(work());
  if(now===kept) return true;
  savingWork=saveWork(now);
  return savingWork;
}
async function saveWork(now) {
  try {
    const body = JSON.stringify({revision:recoveryRevision,work:JSON.parse(now)});
    const response = await fetch(recoveryPath(), {method:"PUT",body,keepalive:new Blob([body]).size<60000});
    if(!response.ok) throw new Error();
    const saved = await response.json();
    recoveryRevision = saved.revision;
    if (saved.copy !== recoveryCopy) {
      recoveryCopy = saved.copy;
      location.hash = "recovery=" + saved.copy;
      offerRecoveryCopies();
      showRecoveryCopy();
    }
    kept=now;
    if(!writing) $("sync").textContent="";
    return true;
  } catch {
    $("sync").textContent="Recovery failed";
    return false;
  } finally {
    savingWork=null;
  }
}
async function reload() {
  if(await keep()) location.reload();
}

// Migrate the previous one-new-card and one-workshop format in memory.
// Never start writing recovery data until the whole file has been read.
function bringBack(before) {
  serial=before.serial ?? 0;
  for(const [key,setup] of before.testSetups ?? []) testSetups.set(key,setup);
  for(const [id,star] of before.stars ?? []) stars.set(id,star);
  looks.bringBack(before.looks);
  for(const {id,draft,lua,base,source} of before.drafts ?? []) {
    if(isNew(id)) sources.set(id,source ?? (before.source?.class!==undefined ? before.source : newSource()));
    else originals.set(id,{lua,draft:base ?? (cardOf(id)?.lua===lua ? cardOf(id).draft : undefined)});
    state.drafts.set(id,{...draft,does:draft.does.map(upToDate),in_range:draft.in_range.map(upToDate),
      stars:draft.stars ?? cardOf(id)?.draft.stars ?? []});
  }
  prices.bringBack(before.prices ?? []);
  decks.bringBack(before.decks);
  classes.bringBack(before.classes);
  placeholders.restore(before.placeholders);
  dice.restore(before.dice);
  const effect=workshop.restore(before);
  const legacy={effects:effect,cards:"cards:"+before.open,prices:"prices",decks:"decks:"+before.decks?.open,classes:"classes:"+before.classes?.open};
  ui.restore(before.studio,legacy[before.view]);
  validateDrafts();
}

async function start() {
  const {result,error,lost}=await ask({do:"cards"});
  if(error) {
    const choose=lost && make("button",{type:"button",onclick:chooseProject},"Choose the folder");
    const repair=!lost && make("button",{onclick:()=>lua.repair(error)},"Edit Lua");
    $("form").replaceChildren(make("p",{class:"problem"},"The cards won’t load: "+sentence(error)),choose || repair);
    return;
  }
  setCards(result);
  const [theme,recovery]=await Promise.all([fetch("/look.json"),fetch(recoveryPath()),looks.load(),workshop.load()]);
  look=await theme.json();
  if(!recovery.ok) throw new Error("Couldn’t read the recovery file");
  const recovered = await recovery.json();
  recoveryRevision = recovered.revision;
  bringBack(recovered.work ?? {});
  if (recovered.work?.lua) await lua.restore(recovered.work.lua);
  offerRecoveryCopies(recovered.copies);
  showRecoveryCopy();
  kept = JSON.stringify(work());
  // Flush soon after direct edits. The slower timer also covers changes
  // made by picker callbacks, asynchronous saves and keyboard shortcuts.
  let timer;
  const soon=()=>{ clearTimeout(timer); timer=setTimeout(keep,100); };
  document.addEventListener("input",soon);
  document.addEventListener("click",soon);
  document.addEventListener("visibilitychange",()=>{ if(document.hidden) keep(); });
  setInterval(keep,500);
  addEventListener("pagehide",keep);
}

async function chooseProject() {
  const {error,lost}=await ask({do:"choose"});
  if(error) $("form").querySelector("p").textContent=sentence(error);
  else if(!lost) start().catch(startFailed);
}

function startFailed(error) {
  console.error(error);
  $("old").hidden=false;
  $("old").textContent="Couldn’t finish loading the builder. Recovery is paused to protect your drafts. "+error.message;
}
start().catch(startFailed);
