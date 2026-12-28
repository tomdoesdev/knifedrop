// The Decks tab. It puts decks together from your cards, scores them, and plays test fights. You
// can change any deck to see what happens. Yours are saved apart from the game.
import { actionBar, formSection, markDraft, previewQueue } from "./editor.js";
import { exporting, fights, report, without, withOneMore } from "./deck-report.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const NEW = "new deck";
const $ = (id) => document.getElementById(id);
const groups = [["attack", "Attacks"], ["defend", "Defenses"], ["", "Others"]];
const without1 = (list, item) => list.toSpliced(list.indexOf(item), 1);

// deckTab gets what it needs from the page: its state, how to ask the Go half something, and
// where to go when you choose a card or a price.
export function deckTab({ state, ask, percent, toneOf, sentence, plainly, openCard, openPrices, loaded, difference }) {
  const drafts = new Map(); // what you've changed, by where it came from
  const tests = new Map(); // how decks did in the test fights
  let open = "";
  let score = null; // of the deck that's open, or a problem
  let message = "";
  let other = ""; // which deck to compare with, if you've chosen
  let testing = "";
  let removing = false;
  let plan = null; // what would change if you put this deck in the game

  // Each deck's key says if it's from the game or one of yours.
  const all = () => [...state.decks.game.map((deck) => ({ key: `game ${deck.name}`, deck })), ...state.decks.mine.map((deck) => ({ key: `mine ${deck.name}`, deck, mine: true }))];
  const find = (key) => all().find((entry) => entry.key === key);
  const plain = ({ name, adventurer, class: role, cards }) => ({ name, adventurer, class: role, cards });
  const empty = () => ({ name: unused("New deck"), adventurer: state.decks.game[0].adventurer, class: state.decks.game[0].class, cards: [] });
  const saved = (key) => (find(key) ? plain(find(key).deck) : null);
  const deck = () => drafts.get(open) ?? saved(open);
  const cardOf = (id) => state.cards.find((card) => card.draft.id === id);
  const nameOf = (id) => cardOf(id)?.draft.name ?? state.decks.names[id] ?? id;
  const first = () => `game ${state.decks.game[0].name}`;
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  const fightKey = ({ adventurer, class: role, cards }) => JSON.stringify([adventurer, role, cards]);

  function unused(name) {
    const taken = new Set([...all().map((entry) => entry.deck.name), ...[...drafts.values()].map((d) => d.name)]);
    if (!taken.has(name)) return name;
    let n = 2;
    while (taken.has(`${name} ${n}`)) n++;
    return `${name} ${n}`;
  }

  // change makes a draft the first time. A deck from the game gets a new name, since you can't
  // save over it.
  const queue = previewQueue();
  function change(edit, focus) {
    const before = deck();
    const after = structuredClone(before);
    edit(after);
    const was = saved(open);
    if (was && (same(after, was) || (!find(open).mine && focus !== undefined && same({ ...after, name: was.name }, was)))) drafts.delete(open);
    else drafts.set(open, open.startsWith("game ") && after.name === was.name ? { ...after, name: unused(was.name) } : after);
    message = "";
    removing = false;
    plan = null;
    if (focus !== undefined) form(focus);
    actionBar("Deck · Checking…");
    queue.run(attempt, focus === undefined);
  }

  // attempt only listens to the answer about the newest deck.
  async function attempt(current = () => true) {
    const mine = deck();
    if (mine.cards.length === 0) score = { problem: "" };
    else {
      const { result, error } = await ask({ do: "try deck", deck: { ...mine, name: mine.name || "A deck" }, other: drafts.has(open) ? saved(open) : null });
      if (!current() || (deck() !== mine && !same(deck(), mine))) return;
      score = result ?? { problem: error };
    }
    if (state.view !== "decks") return;
    list();
    links();
    adder();
    result();
  }

  // The list

  function list() {
    markDraft("decks", drafts.size);
    const row = ({ key, deck: d }) => {
      const now = drafts.get(key);
      const face = key === open && score?.verdict ? score : now ? { verdict: "", percent: null } : d;
      return make("li", {}, make("button", { type: "button", "aria-current": key === open && "true", onclick: () => show(key) },
        make("span", { class: "quiet number" }, String((now ?? d).cards.length)),
        make("span", {}, d.name, now ? make("span", { class: "quiet small" }, key === NEW ? " not saved" : " changed") : ""),
        make("span", { class: `number ${toneOf(face)}` }, percent(face.percent))));
    };
    const heading = (text) => make("li", { class: "quiet small group" }, text);
    const fresh = drafts.has(NEW) ? [{ key: NEW, deck: { ...drafts.get(NEW), percent: null } }] : [];
    const mine = [...fresh, ...all().filter((entry) => entry.mine)];
    $("decks").replaceChildren(heading("In the game"), ...all().filter((entry) => !entry.mine).map(row),
      heading("Yours"), ...(mine.length > 0 ? mine.map(row) : [make("li", { class: "quiet small group" }, "None yet. Change a deck and save it, or make a new one.")]));
  }

  // The form

  function show(key = open) {
    queue.cancel();
    open = drafts.has(key) || find(key) ? key : first();
    score = null;
    message = "";
    other = "";
    removing = false;
    plan = null;
    list();
    form();
    result();
    attempt();
  }

  function form(focus) {
    const d = deck();
    const name = make("input", { id: "deck-name", type: "text", autocomplete: "off" });
    name.value = d.name;
    name.addEventListener("input", () => change((next) => { next.name = name.value; }));
    const who = picker("Adventurer", state.decks.who, d.adventurer, id => change(next => { next.adventurer = id; }, "deck-who"));
    who.querySelector("button").id = "deck-who";
    $("form").replaceChildren(make("h2", {}, find(open)?.deck.name ?? "New deck"),
      state.decks.problem ? make("p", { class: "problem" }, `Your decks won’t load: ${sentence(state.decks.problem)}`) : "",
      formSection("Deck details", box("Name", name), make("div", { class: "boxes deck-details" }, who, role(d))),
      formSection(`Cards (${d.cards.length})`, make("div", { class: "deck-contents" }, ...cards(d)), make("div", { id: "card-adder" })));
    links();
    adder();
    if (focus) ($(focus) ?? $("card-adder").querySelector("button"))?.focus();
  }

  const box = (label, control) => make("div", { class: "box" }, make("label", { for: control.id }, label), control);

  // role is what's always true of you in the test fights, and who starts with this deck if you export it.
  function role(d) {
    const choices = state.decks.classes;
    return picker("Class", [{ id: "", name: "The adventurer’s own", says: "Whatever class they start as" }, ...choices], d.class, (id) => change((next) => { next.class = id; }, ""));
  }

  const shapeOf = (id) => { const shape = cardOf(id)?.faces[0].shape; return groups.some(([key]) => key === shape) ? shape : ""; };

  function cards(d) {
    if (d.cards.length === 0) return [make("p", { class: "quiet" }, "Nothing yet. Most starting decks have 10 to 14 cards.")];
    return groups.flatMap(([shape, title]) => {
      const kinds = [...new Set(d.cards)].filter((id) => shapeOf(id) === shape);
      const total = d.cards.filter((id) => shapeOf(id) === shape).length;
      return kinds.length === 0 ? [] : [make("p", { class: "quiet small group" }, `${title} (${total})`), ...kinds.map((id) => cardRow(d, id))];
    });
  }

  function cardRow(d, id) {
    const n = d.cards.filter((card) => card === id).length;
    const step = (sign, label, edit) => {
      const key = `${sign === "+" ? "more" : "less"}-${id}`;
      return make("button", { id: key, type: "button", "aria-label": `${label} ${nameOf(id)}`, onclick: () => change(edit, key) }, sign);
    };
    return make("div", { class: "deck-card" }, make("span", { class: "quiet number" }, String(cardOf(id)?.draft.cost ?? "")),
      make("button", { type: "button", class: "plain", onclick: () => cardOf(id) && openCard(id) }, nameOf(id)),
      make("span", { class: "small", "data-less": id }),
      make("span", { class: "row" }, step("−", "1 fewer", (next) => { next.cards = without1(next.cards, id); }), make("span", { class: "number" }, String(n)),
        step("+", "1 more", (next) => { next.cards = next.cards.toSpliced(next.cards.lastIndexOf(id) + 1, 0, id); })));
  }

  const unscored = (id) => cardOf(id)?.faces[0].percent === null;

  // links says what each card does for the deck, once that's known.
  function links() {
    for (const span of $("form").querySelectorAll("[data-less]")) {
      const link = score?.cards?.find((card) => card.id === span.dataset.less);
      span.className = `small ${link?.weak ? "weak" : "quiet"}`;
      if (!link) span.textContent = "";
      else if (link.less) span.textContent = `${percent(score.percent + link.less.by)} with 1 fewer`;
      else span.textContent = unscored(link.id) ? "not scored" : "";
    }
  }

  // adder lists every card, and what 1 more would do to the score.
  function adder() {
    const place = $("card-adder");
    if (!place || place.querySelector(":popover-open")) return;
    const says = (id) => {
      const more = score?.more?.[id];
      if (more) return `. ${withOneMore(score, more)}`;
      return more === null && unscored(id) ? ". It can’t be scored yet" : "";
    };
    const choices = groups.flatMap(([shape, group]) => state.cards.filter((card) => shapeOf(card.draft.id) === shape)
      .map(({ draft: { id, name, cost }, faces: [face] }) => ({ id, name, group, says: `Costs ${cost}. ${face.aloud.replace(/\.$/, "")}${says(id)}` })));
    const focused = place.contains(document.activeElement);
    place.replaceChildren(picker("Add a card", [{ id: "", name: "Choose a card", says: "" }, ...choices], "", (id) => {
      if (id) change((next) => { next.cards = [...next.cards, id]; }, "card-adder-button");
    }));
    if (focused) place.querySelector("button").focus();
  }

  // The report

  function result() {
    const d = deck();
    const parts = [];
    if (message) parts.push(make("p", {}, message));
    if (plan) parts.push(exporting(plan, difference));
    else if (d.cards.length === 0) parts.push(make("p", { class: "quiet" }, "Add some cards to see how good it is."));
    else if (score?.problem) parts.push(make("p", { class: "problem" }, sentence(score.problem)));
    else if (score) parts.push(...report({ score, nameOf, toneOf, unpriced: unpriced(), helped: Boolean(always(d)) }), ...testFights(d));
    const controls = saving(d).filter(Boolean);
    const destination = plan ? "Game deck · Review changes" : drafts.has(open) ? "My decks · Unsaved" : "Deck options";
    actionBar(controls.length ? destination : "", ...controls);
    $("result").replaceChildren(make("div", { role: "status" }, ...parts));
  }

  // always is what the deck's class does in every fight.
  function always(d) {
    const id = d.class || state.decks.game.find((one) => one.adventurer === d.adventurer)?.class;
    return state.classes.find((one) => one.draft.id === id)?.always;
  }

  function unpriced() {
    const missing = score.cards.filter((card) => card.less === null).map((card) => card.id).filter(unscored);
    if (missing.length === 0) return "";
    const price = missing.flatMap((id) => cardOf(id).faces[0].missing ?? [])[0];
    return make("div", {}, make("p", { class: "weak" }, `That leaves out ${missing.map(nameOf).join(" and ")}, which can’t be scored.`),
      price ? make("button", { type: "button", onclick: () => openPrices(`${price.group}.${price.name}`) }, "Set a price") : "");
  }

  // rivals is what you could compare a deck with, and the first is the most useful.
  function rivals(d) {
    const list = drafts.has(open) && saved(open) ? [{ key: "before", name: "it was before", deck: saved(open) }] : [];
    for (const { key, deck: rival } of all()) {
      if (key !== open) list.push({ key, name: rival.name, deck: plain(rival) });
    }
    return list;
  }

  function testFights(d) {
    const list = rivals(d);
    const rival = list.find((r) => r.key === other) ?? list[0];
    const key = `${fightKey(d)} ${fightKey(rival.deck)}`;
    const done = tests.get(key);
    const cards1 = tests.get(`each ${fightKey(d)}`);
    const choices = list.map(({ key, name, deck }) => {
      const who = state.decks.who.find(w => w.id === deck.adventurer)?.name;
      const role = state.decks.classes.find(c => c.id === deck.class)?.name;
      const size = deck.cards.length;
      const says = [who, role, size === 1 ? "1 card" : size + " cards"].filter(Boolean).join(" · ");
      return { id: key, name: key === "before" ? "How it was before" : name, says };
    });
    const choose = picker("Compare with", choices, rival.key, key => {
      other = key;
      result();
      $("rival")?.focus();
    });
    choose.querySelector("button").id = "rival";
    const button = (label, act) => make("button", { type: "button", disabled: testing !== "", onclick: act }, label);
    return [make("section", {}, make("h3", {}, "Test fights"), make("p", { class: "quiet small" }, "An auto-player plays each fight many times, with the game’s own rules. Use it to compare decks. It doesn’t plan ahead like you would."),
      choose,
      make("div", { class: "row buttons" }, button("Play test fights", () => play(d, rival, key)), d.cards.length > 1 ? button("Test each card", () => playEach(d)) : ""),
      testing ? make("p", { class: "quiet" }, testing) : "",
      ...(done ? fights(done, rival.key === "before" ? "before" : rival.name, rival.key === "before" ? "Before" : rival.name) : []),
      ...(cards1 ? [make("h3", {}, "With 1 fewer of each card"), without(cards1, nameOf)] : []))];
  }

  async function play(d, rival, key) {
    testing = "Playing the fights…";
    result();
    const { result: answer, error } = await ask({ do: "fight", deck: { ...d, name: "A deck" }, other: rival.deck });
    testing = "";
    if (answer) tests.set(key, answer);
    else message = sentence(error);
    if (state.view === "decks") result();
  }

  // playEach takes out 1 of each card in turn, and stops if you change the deck.
  async function playEach(d) {
    const key = `each ${fightKey(d)}`;
    const kinds = [...new Set(d.cards)];
    const done = [];
    for (const [i, id] of kinds.entries()) {
      if (fightKey(deck()) !== fightKey(d)) break;
      testing = `Testing card ${i + 1} of ${kinds.length}…`;
      if (state.view === "decks") result();
      const { result: answer, error } = await ask({ do: "fight", deck: { ...d, name: "A deck", cards: without1(d.cards, id) }, other: { ...d, name: "A deck" } });
      if (!answer) { message = sentence(error); break; }
      done.push({ id, saves: answer.saves });
      tests.set(key, done);
    }
    testing = "";
    if (state.view === "decks") result();
  }

  // Saving

  function saving(d) {
    const button = (label, act, kind) => make("button", { type: "button", class: kind, onclick: act }, label);
    const entry = find(open);
    const changed = drafts.has(open);
    const ready = changed && d.cards.length > 0 && d.name.trim() !== "";
    if (plan) {
      return [make("div", { class: "row buttons" }, button("Change the game", () => putIn(d), "main"), button("Cancel", () => { plan = null; result(); }))];
    }
    const buttons = [
      ready ? button(entry?.mine ? "Save deck" : "Save as my deck", () => store({ do: "save deck", deck: d, was: entry?.mine ? entry.deck.was : "" }, `mine ${d.name}`, "Saved with your decks. It’s not in the game until you put it there."), "main") : "",
      d.cards.length > 0 && !inGame(d) ? button("Put it in the game", () => look(d)) : "",
      changed ? button(entry ? "Undo changes" : "Throw it away", () => { drafts.delete(open); show(); }) : "",
      entry?.mine && !changed ? button(removing ? "Yes, delete it" : "Delete deck", remove) : "",
      removing ? button("Keep it", () => { removing = false; result(); }) : "",
    ].filter(Boolean);
    return [buttons.length > 0 ? make("div", { class: "row buttons" }, ...buttons) : "",
      entry?.mine && inGame(d) ? make("p", { class: "quiet small" }, "This is the deck in the game.") : ""];
  }

  // Putting a deck in the game

  // inGame is whether you'd be dealt this deck already.
  function inGame(d) {
    const now = state.decks.game.find((one) => one.class === d.class);
    return now !== undefined && same([...now.cards].sort(), [...d.cards].sort());
  }

  async function look(d) {
    const { result: answer, error } = await ask({ do: "plan export", deck: { ...d, name: d.name || "A deck" } });
    if (state.view !== "decks" || (deck() !== d && !same(deck(), d))) return; // you've changed it since
    plan = answer ?? null;
    message = error ? `This can’t go in the game yet: ${sentence(plainly(error))}` : "";
    result();
  }

  // putIn keeps your own copy, unless it was only a change to the game's.
  async function putIn(d) {
    const { result: page, error } = await ask({ do: "export", deck: { ...d, name: d.name || "A deck" }, was: plan.was });
    plan = null;
    if (error) {
      message = `This didn’t go in the game: ${sentence(plainly(error))}`;
      result();
      return;
    }
    if (open.startsWith("game ")) drafts.delete(open);
    loaded(page);
    show(open);
    message = "It’s in the game now. This changes the rules, so run mise run check. Recorded runs and saved fights may no longer work.";
    result();
  }

  async function store(question, next, says) {
    if (question.was === undefined) {
      message = "This deck is written as code. Edit it in decks.lua.";
      result();
      return;
    }
    const { result: page, error } = await ask(question);
    if (error) {
      message = `This wasn’t saved: ${sentence(plainly(error))}`;
      result();
      return;
    }
    drafts.delete(open);
    loaded(page);
    show(next);
    message = says;
    result();
  }

  function remove() {
    if (!removing) {
      removing = true;
      result();
      return;
    }
    store({ do: "remove deck", was: find(open).deck.was }, first(), "Deleted.");
  }

  return {
    show, list,
    start() {
      if (!drafts.has(NEW)) drafts.set(NEW, empty());
      show(NEW);
      $("deck-name").select();
    },
    size: () => drafts.size,
    forgetFights: () => tests.clear(), // because a card or a price has changed
    keep: () => ({ open, drafts: [...drafts].map(([key, draft]) => ({ key, draft, was: saved(key) })) }),
    // bringBack leaves out any deck that's changed in the file since.
    bringBack(kept) {
      open = kept.open;
      for (const { key, draft, was } of kept.drafts) {
        if (same(saved(key), was)) drafts.set(key, draft);
      }
    },
  };
}
