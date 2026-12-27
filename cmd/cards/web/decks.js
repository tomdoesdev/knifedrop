// The Decks tab. It puts decks together from your cards, scores them, and plays test fights. You
// can change any deck to see what happens. Yours are saved apart from the game.
import { exporting, fights, report, without, withOneMore } from "./deck-report.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const NEW = "new deck";
const START = "Bare hands";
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
  const plain = ({ name, adventurer, talents, cards }) => ({ name, adventurer, talents, cards });
  const empty = () => ({ name: unused("New deck"), adventurer: state.decks.who[0].id, talents: [], cards: [] });
  const saved = (key) => (find(key) ? plain(find(key).deck) : null);
  const deck = () => drafts.get(open) ?? saved(open);
  const cardOf = (id) => state.cards.find((card) => card.draft.id === id);
  const nameOf = (id) => cardOf(id)?.draft.name ?? state.decks.names[id] ?? id;
  const talentOf = (id) => state.decks.talents.find((talent) => talent.id === id);
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  const fightKey = ({ adventurer, talents, cards }) => JSON.stringify([adventurer, talents, cards]);

  function unused(name) {
    const taken = new Set([...all().map((entry) => entry.deck.name), ...[...drafts.values()].map((d) => d.name)]);
    if (!taken.has(name)) return name;
    let n = 2;
    while (taken.has(`${name} ${n}`)) n++;
    return `${name} ${n}`;
  }

  // change makes a draft the first time. A deck from the game gets a new name, since you can't
  // save over it.
  function change(edit, focus) {
    const before = deck();
    const after = structuredClone(before);
    edit(after);
    const was = saved(open);
    if (was && same({ ...after, name: was.name }, was) && (find(open).mine ? after.name === was.name : true)) drafts.delete(open);
    else drafts.set(open, open.startsWith("game ") && after.name === was.name ? { ...after, name: unused(was.name) } : after);
    message = "";
    removing = false;
    plan = null;
    if (focus !== undefined) form(focus);
    attempt();
  }

  // attempt only listens to the answer about the newest deck.
  async function attempt() {
    const mine = deck();
    if (mine.cards.length === 0) score = { problem: "" };
    else {
      const { result, error } = await ask({ do: "try deck", deck: { ...mine, name: mine.name || "A deck" }, other: drafts.has(open) ? saved(open) : null });
      if (deck() !== mine && !same(deck(), mine)) return;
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
    open = drafts.has(key) || find(key) ? key : `game ${START}`;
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
    const who = make("select", { id: "deck-who" }, ...state.decks.who.map(({ id, name: text }) => make("option", { value: id }, text)));
    who.value = d.adventurer;
    who.addEventListener("change", () => change((next) => { next.adventurer = who.value; }, "deck-who"));
    $("form").replaceChildren(make("h2", {}, find(open)?.deck.name ?? "New deck"),
      state.decks.problem ? make("p", { class: "problem" }, `Your decks won’t load: ${sentence(state.decks.problem)}`) : "",
      make("div", { class: "boxes" }, box("Name", name), box("Adventurer", who)),
      make("h3", {}, "Talents"), ...talents(d),
      make("h3", {}, `Cards (${d.cards.length})`), ...cards(d), make("div", { id: "card-adder", class: "effect" }));
    links();
    adder();
    if (focus) ($(focus) ?? $("card-adder").querySelector("button"))?.focus();
  }

  const box = (label, control) => make("div", { class: "box" }, make("label", { for: control.id }, label), control);

  function talents(d) {
    const row = (id) => make("div", { class: "price" }, make("span", {}, talentOf(id).name, make("span", { class: "quiet small" }, ` ${talentOf(id).tier}`)),
      make("button", { type: "button", "aria-label": `Remove ${talentOf(id).name}`, onclick: () => retrain(d.talents.filter((t) => t !== id)) }, "Remove"),
      make("p", { class: "quiet small" }, talentOf(id).says));
    const left = state.decks.talents.filter((talent) => !d.talents.includes(talent.id));
    const choices = left.map(({ id, name, says, tier, tree }) => ({ id, name, says, group: `${tree} ${tier}s` }));
    return [...d.talents.map(row), make("div", { class: "effect" }, picker("Add a talent", [{ id: "", name: "Choose a talent", says: "" }, ...choices], "", (id) => {
      if (id) retrain([...d.talents, id]);
    }))];
  }

  // retrain changes the same cards that the talents would in the game, and leaves the rest.
  async function retrain(next) {
    const d = deck();
    const [was, is] = await Promise.all([d.talents, next].map((list) => ask({ do: "deal", deck: { ...d, talents: list } })));
    if (was.error || is.error || deck() !== d && !same(deck(), d)) return;
    let kept = d.cards;
    let gained = is.result;
    for (const id of was.result) {
      if (gained.includes(id)) gained = without1(gained, id);
      else if (kept.includes(id)) kept = without1(kept, id);
    }
    change((after) => { Object.assign(after, { talents: next, cards: [...kept, ...gained] }); }, "");
  }

  const shapeOf = (id) => { const shape = cardOf(id)?.face.shape; return groups.some(([key]) => key === shape) ? shape : ""; };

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

  const unscored = (id) => cardOf(id)?.face.percent === null;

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
      .map(({ draft: { id, name, cost }, face }) => ({ id, name, group, says: `Costs ${cost}. ${face.aloud.replace(/\.$/, "")}${says(id)}` })));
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
    if (plan) parts.push(exporting(plan, d.talents.length === 0, difference));
    else if (d.cards.length === 0) parts.push(make("p", { class: "quiet" }, "Add some cards to see how good it is."));
    else if (score?.problem) parts.push(make("p", { class: "problem" }, sentence(score.problem)));
    else if (score) parts.push(...report({ score, nameOf, toneOf, unpriced: unpriced(), trained: d.talents.length > 0 }), ...testFights(d));
    $("result").replaceChildren(...saving(d), make("div", { role: "status" }, ...parts));
  }

  function unpriced() {
    const missing = score.cards.filter((card) => card.less === null).map((card) => card.id).filter(unscored);
    if (missing.length === 0) return "";
    const price = missing.flatMap((id) => cardOf(id).face.missing ?? [])[0];
    return make("div", {}, make("p", { class: "weak" }, `That leaves out ${missing.map(nameOf).join(" and ")}, which can’t be scored.`),
      price ? make("button", { type: "button", onclick: () => openPrices(`${price.group}.${price.name}`) }, "Set a price") : "");
  }

  // rivals is what you could compare a deck with, and the first is the most useful.
  function rivals(d) {
    const list = drafts.has(open) && saved(open) ? [{ key: "before", name: "it was before", deck: saved(open) }] : [];
    for (const { key, deck: rival } of all()) {
      if (key !== open) list.push({ key, name: rival.name, deck: rival.name === START ? { ...plain(rival), adventurer: d.adventurer } : plain(rival) });
    }
    return list;
  }

  function testFights(d) {
    const list = rivals(d);
    const rival = list.find((r) => r.key === other) ?? list[0];
    const key = `${fightKey(d)} ${fightKey(rival.deck)}`;
    const done = tests.get(key);
    const cards1 = tests.get(`each ${fightKey(d)}`);
    const choose = make("select", { id: "rival" }, ...list.map((r) => make("option", { value: r.key }, r.key === "before" ? "How it was before" : r.name)));
    choose.value = rival.key;
    choose.addEventListener("change", () => { other = choose.value; result(); });
    const button = (label, act) => make("button", { type: "button", disabled: testing !== "", onclick: act }, label);
    return [make("section", {}, make("h3", {}, "Test fights"), make("p", { class: "quiet small" }, "An auto-player plays each fight many times, with the game’s own rules. Use it to compare decks. It doesn’t plan ahead like you would."),
      box("Compare with", choose),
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
      ready ? button(entry?.mine ? "Save deck" : "Save as my deck", () => store({ do: "save deck", deck: d, was: entry?.mine ? entry.deck.name : "" }, `mine ${d.name}`, "Saved with your decks. It’s not in the game until you put it there."), "main") : "",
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
    const now = state.decks.game.find((deck) => same(deck.talents, d.talents));
    return now !== undefined && same([...now.cards].sort(), [...d.cards].sort());
  }

  async function look(d) {
    const { result: answer, error } = await ask({ do: "plan export", deck: { ...d, name: d.name || "A deck" } });
    if (deck() !== d && !same(deck(), d)) return; // you've changed it since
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
    store({ do: "remove deck", was: find(open).deck.name }, `game ${START}`, "Deleted.");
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
