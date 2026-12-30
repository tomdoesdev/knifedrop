// How a card or an aura looks: which movement it uses, and which effects go with it. This never changes
// the rules, so it has its own drafts and its own save button. The Go half works out how each person
// moves, and this only draws it.
import { formSection } from "./editor.js";
import { repaint, changeRows } from "./focus.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const none = "none";
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const small = (text) => make("p", { class: "quiet small" }, text);

// Each part of a look, with the kinds of effect that can go there.
const around = "around one person", fromTo = "from one person to another", lasting = "for as long as an aura lasts";
const parts = {
  card: [["target", "On whoever it reaches", [around]], ["self", "On you", [around]], ["between", "From you to them", [fromTo]]],
  ability: [["self", "On you", [around]]],
  aura: [["lasts", "On whoever has it", [lasting]], ["gained", "When someone gets it", [around]], ["hurts", "When it hurts someone", [around, fromTo]]],
};

export function lookForms({ ask, sentence }) {
  const drafts = new Map(); // by kind and ID, with how each was when you started
  let page, problem = "", who = "marta";

  const keyOf = (kind, id) => `${kind} ${id}`;
  const savedLook = (kind, id) => page.styles[kind][id] ?? {};
  const nameOf = (list, id) => list.find((one) => one.id === id)?.name ?? id;

  async function load() {
    const { result, error } = await ask({ do: "looks" });
    problem = error ?? "";
    if (result) page = result;
  }

  // section looks after itself, so whatever it's in never has to draw it again. usual is the movement
  // for a card that doesn't say.
  function section(kind, id, usual, actor = "") {
    if (kind === "ability") usual = page?.usual.rest;
    const inside = make("div", { class: "look" });
    const now = () => drafts.get(keyOf(kind, id))?.now ?? savedLook(kind, id);
    let message = "";

    function change(edit) {
      const next = structuredClone(now());
      edit(next);
      for (const key of Object.keys(next)) if (!next[key]?.length) delete next[key];
      const was = drafts.get(keyOf(kind, id))?.was ?? savedLook(kind, id);
      if (same(tidy(next), tidy(savedLook(kind, id)))) drafts.delete(keyOf(kind, id));
      else drafts.set(keyOf(kind, id), { now: next, was });
      message = "";
      draw();
    }

    async function save() {
      const { now: next, was } = drafts.get(keyOf(kind, id));
      const { result, error } = await ask({ do: "save look", look: { kind, id, was, now: next } });
      if (error) message = make("p", { class: "problem", role: "alert" }, sentence(error));
      else {
        page = result;
        drafts.delete(keyOf(kind, id));
        message = make("p", { class: "fine small", role: "status" }, "Saved. You’ll see it the next time you start the game. The rules haven’t changed.");
      }
      draw();
    }

    function draw() {
      const changed = drafts.has(keyOf(kind, id));
      const stale = changed && !same(tidy(savedLook(kind,id)), tidy(drafts.get(keyOf(kind,id)).was));
      document.getElementById("actions").dispatchEvent(new Event("document-change"));
      repaint(inside,
        ...(kind === "card" ? movements(now(), usual, change) : []),
        ...(kind === "ability" ? gesture(now(), usual, change, id) : []),
        make("div", { class: "parameters" }, ...parts[kind].map((part) => effect(part, now(), usual, change))),
        stale ? make("p",{class:"problem"},"This look changed on disk. Your changes are kept separately. Undo to load the current look.") : "",
        changed ? make("div", { class: "row" },
          make("button", { type: "button", class: "main", disabled:stale, "data-part": "save", onclick: save }, "Save how it looks"),
          make("button", { type: "button", onclick: () => { drafts.delete(keyOf(kind, id)); message = ""; draw(); } }, "Undo")) : "",
        message);
    }

    if (!page) inside.append(make("p", { class: "problem" }, `The looks won’t load: ${sentence(problem)}`));
    else draw();
    return formSection(actor ? actor + " · How it looks" : "How it looks", inside);
  }

  const tidy = ({ moves = [], ...rest }) => [moves, ...Object.entries(rest).filter(([, value]) => value).sort()];

  // The game animates the adventurer once when their ability starts.
  // This gesture belongs to that slot even when the ability is shared.
  function gesture(now, usual, change, actor) {
    const moves = now.moves ?? [];
    const first = { id:"", name:"As usual · " + nameOf(page.movements,usual) };
    const choose = picker("Movement", [first,...page.movements], moves[0] ?? "", id => change(d => {
      d.moves = id ? [id] : [];
    }));
    return [
      small("Applies to any ability this adventurer uses. Saved separately from the ability."),
      moves.length > 1 ? small("Custom movement sequence. Edit the sequence in Lua.") : choose,
      preview([moves[0] ?? usual], actor),
    ];
  }

  // movements is one for each blow. A card that hits more times than that starts again from the first.
  function movements(now, usual, change) {
    const moves = now.moves ?? [];
    const usualChoice = { id: "", name: `As usual: ${nameOf(page.movements, usual)}`, says: "What every card of its kind does, unless it says something else." };
    const blow = (id, i) => {
      const label = moves.length > 1 ? `Movement for blow ${i + 1}` : "Movement";
      const choices = moves.length > 1 ? page.movements : [usualChoice, ...page.movements];
      const pick = picker(label, choices, id, (value) => change((d) => { (d.moves ??= [])[i] = value; d.moves = d.moves.filter(Boolean); }));
      pick.dataset.part = `move-${i}`;
      pick.querySelector("button").dataset.field = pick.dataset.part;
      return make("div", { class: "row blow" }, pick, moves.length > 1 ? make("button", { type: "button", "aria-label": `Remove blow ${i + 1}`, onclick: () => changeRows(() => change((d) => { d.moves.splice(i, 1); }), ".blow", i, ".picker > button", ".look button") }, "×") : "");
    };
    const rows = (moves.length ? moves : [""]).map(blow);
    const add = moves.length > 0 && moves.length < 5 ? make("button", { type: "button", "data-part": "add", onclick: () => changeRows(() => change((d) => { d.moves.push(d.moves.at(-1)); }), ".blow", moves.length, ".picker > button", ".look button") }, "Add a different blow") : "";
    return [make("div", { class: "parameters" }, ...rows, add),
      moves.length > 1 ? small("If the card hits more times than this, it starts again from the first.") : "", preview(moves.length ? moves : [usual])];
  }

  // effect offers only what can go there. A card without its own uses its movement's.
  function effect([key, label, reaches], now, usual, change) {
    const fits = page.effects.filter((e) => reaches.includes(e.reach));
    const move = page.movements.find((m) => m.id === (now.moves?.[0] ?? usual));
    const own = move?.[key] && move[key] !== none ? nameOf(page.effects, move[key]) : "nothing";
    const first = move ? [{ id: "", name: `As usual: ${own}`, says: `What goes with ${move.name}.` }, { id: none, name: "Nothing", says: "No effect, whatever the movement is." }]
      : [{ id: "", name: "Nothing", says: "It has no effect here." }];
    const pick = picker(label, [...first, ...fits], now[key] ?? "", (value) => change((d) => { d[key] = value; }));
    pick.dataset.part = key;
    const says = fits.find((e) => e.id === now[key])?.says;
    if (says) pick.append(small(says));
    return pick;
  }

  // preview shows a movement once when you choose it, and again whenever you ask.
  function preview(moves, actor) {
    let shown = actor ?? who;
    const canvas = make("canvas", { width: 520, height: 440, role: "img", "aria-label": `${nameOf(page.people, shown)} doing ${moves.map((id) => nameOf(page.movements, id)).join(", then ")}` });
    const status = small("");
    const says = small([...new Set(moves)].map((id) => page.movements.find((m) => m.id === id)?.says).filter(Boolean).join(" "));
    let run = 0, ready;
    async function play(still) {
      const token = ++run;
      ready ??= fetchMove(moves, shown);
      const move = await ready;
      if (token !== run) return;
      if (move.error) { status.textContent = sentence(move.error); return; }
      if (still) return paint(canvas, move, 0);
      const start = performance.now();
      const step = (now) => {
        if (token !== run || !canvas.isConnected) return;
        const at = Math.max(0, Math.floor((now - start) / move.every));
        paint(canvas, move, Math.min(at, move.frames.length - 1));
        if (at < move.frames.length) requestAnimationFrame(step);
      };
      requestAnimationFrame(step);
    }
    const people = actor ? "" : picker("Shown by", page.people, who, (id) => {
      shown = who = id;
      ready = undefined;
      canvas.setAttribute("aria-label", canvas.getAttribute("aria-label").replace(/^.* doing/, `${nameOf(page.people, who)} doing`));
      play();
    });
    play(matchMedia("(prefers-reduced-motion: reduce)").matches);
    return make("div", { class: "moving" }, canvas, make("div", {}, says, people,
      make("button", { type: "button", onclick: () => play() }, "Play it again"), small("Everyone has their own version of each movement. The effects only show in the game."), status));
  }

  async function fetchMove(moves, shown) {
    const { result, error } = await ask({ do: "show move", shown, look: { now: { moves } } });
    if (error) return { error };
    const images = await Promise.all(result.parts.map(({ file }) => picture(`/people/${shown}/${file}`)));
    return { ...result, images };
  }

  const pictures = new Map();
  function picture(address) {
    if (!pictures.has(address)) {
      const image = new Image();
      image.src = address;
      pictures.set(address, image.decode().then(() => image, () => null));
    }
    return pictures.get(address);
  }

  // paint draws one moment. A bigger person is drawn smaller, so that they fit.
  function paint(canvas, { parts: pieces, frames, images, scale, feet, tall }, at) {
    const pen = canvas.getContext("2d");
    const size = 330 / Math.max(350, tall);
    pen.setTransform(1, 0, 0, 1, 0, 0);
    pen.clearRect(0, 0, canvas.width, canvas.height);
    pieces.forEach(({ x, y }, i) => {
      const image = images[i];
      if (!image) return;
      pen.setTransform(size, 0, 0, size, canvas.width / 2 - feet[0] * size, 410 - feet[1] * size);
      pen.transform(...frames[at][i]);
      pen.drawImage(image, x, y, image.naturalWidth / scale, image.naturalHeight / scale);
    });
  }

  const usualFor = (shape) => (page ? page.usual[{ attack: "attack", defend: "defend" }[shape] ?? "other"] : "");

  // Retain the original style for conflict checks, even if the saved look changed.
  const keep = () => [...drafts];
  function bringBack(kept) {
    for (const [key, draft] of kept ?? []) {
      drafts.set(key, draft);
    }
  }

  return { load, section, usualFor, keep, bringBack, changed: (kind,id) => drafts.has(keyOf(kind,id)) };
}
