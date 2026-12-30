// Kinds of dice, and what can be on them. Each is a document of its own, but both have the same preview: a die that's
// laid out flat, what it does, and a try on any card. The server works all of that out with the game's own rules.
import { actionRows, modifierFields, switchTrigger } from "./actions.js";
import { actionBar, formSection, previewQueue } from "./editor.js";
import { changeRows, focusField, repaint, waitForPicker } from "./focus.js";
import { suggestion } from "./fragments.js";
import { triggers } from "./hints.js";
import { make } from "./make.js";
import { picker, segments, statusChoice } from "./picker.js";
import { sure } from "./question.js";
import { timing, words } from "./rule-text.js";

const $ = (id) => document.getElementById(id);
const button = (text, onclick, props = {}) => make("button", { type: "button", onclick, ...props }, text);
const note = (...text) => make("p", { class: "quiet small" }, ...text);
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const slug = (name) => name.toLowerCase().trim().replace(/[^a-z0-9]+/g, "_").replace(/^_+|_+$/g, "");

const kinds = {
  dice: { Kind: "die", name: "die", says: "A kind of die. It always has these numbers, and any enchantments you put on it here." },
  enchantments: { Kind: "enchantment", name: "enchantment", says: "Goes on a die, or on one of its sides. It works when you use that die, or when that side is up." },
};
// Opposite sides are above and below each other, because that's what matters when you flip one.
const laidOut = [1, 2, 3, 6, 5, 4];

const blank = (Kind) => ({
  Kind, ID: "", Name: "", Numbers: Kind === "die" ? [1, 2, 3, 4, 5, 6] : [], Always: [], Holds: 0,
  Text: "", Symbol: "", GoesOn: Kind === "die" ? "" : "die", Bad: false, Shows: 0, Sides: [], Signs: [], Groups: [],
});
const fieldsOf = (entry) => Object.fromEntries(Object.keys(blank("")).map((key) => [key, structuredClone(entry[key])]));

// These are the same as the ones in the game, which are in cmd/game/die.go.
const pips = {
  1: [[0, 0]],
  2: [[-1, -1], [1, 1]],
  3: [[-1, -1], [0, 0], [1, 1]],
  4: [[-1, -1], [1, -1], [-1, 1], [1, 1]],
  5: [[-1, -1], [1, -1], [0, 0], [-1, 1], [1, 1]],
  6: [[-1, -1], [1, -1], [-1, 0], [1, 0], [-1, 1], [1, 1]],
};

// An aura reacts to any of your dice, but an enchantment only reacts to its own.
const aboutThis = (text) => text.replaceAll("For each die you didn’t use", "If you don’t use this die").replaceAll(" a die,", " this die,");

// face draws one side. A line round the inside means that it's a special kind.
function face(shows, tone) {
  const at = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(at, "svg");
  svg.setAttribute("viewBox", "0 0 40 40");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("class", "die-face" + (tone ? " special" : ""));
  if (tone) svg.style.setProperty("--tone", tone);
  const shape = (name, d) => {
    const path = document.createElementNS(at, "path");
    path.setAttribute("class", name);
    path.setAttribute("d", d);
    svg.append(path);
  };
  if (tone) shape("die-line", "M5 5h30v30H5z");
  const wide = shows === 1 ? 6.5 : 4;
  for (const [x, y] of pips[shows] ?? []) shape(shows === 1 ? "pip one" : "pip", `M${20 + x * 9} ${20 + y * 9 - wide}l${wide} ${wide}l${-wide} ${wide}l${-wide} ${-wide}z`);
  return svg;
}

export function diceTabs({ editLua, state, ask, temporary, navigate, conflict, forms, symbol, toneOf, difference, sentence }) {
  const drafts = new Map(), history = new Map(), tried = new Map(), trials = new Map();
  const queue = previewQueue();
  const saved = () => state.dice?.Entries ?? [];
  const keyOf = (type, id) => type + ":" + id;
  const entry = (type, id) => saved().find((e) => e.Kind === kinds[type].Kind && e.ID === id);
  const fromEntry = (e) => ({ draft: fieldsOf(e), was: e.Was });

  // mark is an enchantment, the way the game draws one: a symbol, or a coin of its own, or the first letter of its name. A curse is a different shape, as well as a different color.
  function mark({ id, name, symbol: means, bad }) {
    return make("span", { class: "die-mark" + (bad ? " curse" : ""), role: "img", "aria-label": name + (bad ? ", a curse" : ""), title: name },
      means ? symbol(means, "") : state.dice?.Coins?.includes(id) ? statusChoice({ id }).picture() : make("b", { "aria-hidden": "true" }, (name || "?")[0]));
  }
  const specialTone = (net) => (net.kind === "plain_die" ? "" : toneOf(net.kind));

  function catalog() {
    return Object.keys(kinds).flatMap((type) => {
      const ids = saved().filter((e) => e.Kind === kinds[type].Kind).map((e) => e.ID);
      const fresh = [...drafts.keys()].filter((key) => key.startsWith(type + ":")).map((key) => key.slice(type.length + 1));
      return [...new Set([...ids, ...fresh])].map((id) => tile(type, id));
    });
  }
  function tile(type, id) {
    const key = keyOf(type, id), original = entry(type, id);
    const draft = drafts.get(key)?.draft ?? original;
    const result = tried.get(key);
    const net = drafts.has(key) ? result?.Net : original.Net;
    const dice = type === "dice";
    const says = drafts.has(key) ? result?.Says : original.Says;
    return {
      type, key, id, name: draft.Name || "New " + kinds[type].name, dirty: drafts.has(key),
      meta: dice ? draft.Numbers.join(" ") : { die: "Whole die", side: "One side", either: "Whole die or one side" }[draft.GoesOn],
      detail: dice ? (net?.marks ?? []).map((m) => m.name).join(", ") || "No enchantments" : says ? sentence(says) : "Does nothing on its own",
      tags: [dice ? "" : draft.Bad ? "bad" : "good"], search: draft.ID,
      thumbnail: () => dice ? face(draft.Numbers[0], specialTone({ kind: draft.ID })) : mark({ id: draft.ID, name: draft.Name, symbol: draft.Symbol, bad: draft.Bad }),
    };
  }

  function start(type) {
    const key = keyOf(type, temporary(kinds[type].name));
    drafts.set(key, { draft: blank(kinds[type].Kind), was: "" });
    navigate().open(key);
    $("dice-name").focus();
  }
  function clear(key) {
    drafts.delete(key);
    history.delete(key);
    tried.delete(key);
  }

  function show({ type, id, name, key }) {
    const original = entry(type, id), isNew = id.startsWith("new "), locked = !!original?.Locked;
    let edit = drafts.get(key) ?? fromEntry(original), typing = "";
    if (!isNew && original?.Was !== edit.was) return conflict({ key, name }, edit, () => clear(key));
    const undo = history.get(key) ?? [];
    history.set(key, undo);
    const trial = trials.get(key) ?? { Card: "", Side: 1, Leave: false, Weak: false };
    trials.set(key, trial);
    const problem = make("p", { class: "problem", role: "alert" });

    function change(apply, redraw = true, field = "") {
      if (!field || typing !== field) undo.push(structuredClone(edit));
      if (undo.length > 30) undo.shift();
      typing = field;
      apply(edit.draft, edit);
      keepDraft();
      if (redraw) draw();
      preview(!redraw);
    }
    // Changing everything back is the same as never changing it.
    function keepDraft() {
      if (!isNew && same(edit.draft, fieldsOf(original))) drafts.delete(key);
      else drafts.set(key, edit);
    }
    const set = (field, value, redraw = true) => change((d) => { d[field] = value; }, redraw, redraw ? "" : field);
    const input = (label, value, update, props = {}) => make("label", { class: "rule-field" }, make("span", {}, label),
      make("input", { type: "text", autocomplete: "off", value, oninput: (e) => update(e.target.value), ...props }));

    // Adding, moving and removing something keeps the suggested wording up to date, until you write your own.
    function changeEffect(apply, redraw = true, field = "") {
      change((d) => {
        const suggested = redraw && d.Text === suggest(d);
        apply(d.Groups);
        if (suggested) d.Text = suggest(d);
      }, redraw, field);
    }
    const suggest = (d) => (d.Groups.length ? aboutThis(suggestion(state, { ...d.Groups[0], extra: d.Groups.slice(1) })) : "");

    function draw() {
      const d = edit.draft;
      repaint($("form"),
        make("h2", {}, isNew ? "New " + kinds[type].name : original.Name),
        original ? editLua({ file: original.File, lua: original.Was }) : "",
        note(kinds[type].says),
        locked ? make("p", { class: "problem" }, original.Locked) : "",
        problem,
        make("fieldset", { class: "word-controls", disabled: locked }, formSection(type === "dice" ? "Die" : "Enchantment", make("div", { class: "word-grid" },
          input("Name", d.Name, (v) => change((draft, e) => {
            if (isNew && !e.customID) $("dice-id").value = draft.ID = slug(v);
            draft.Name = v;
          }, false, "Name"), { id: "dice-name", maxlength: 40 }),
          input("ID", d.ID, (v) => change((draft, e) => { draft.ID = v; e.customID = !!v; }, false, "ID"),
            { id: "dice-id", readonly: !isNew, spellcheck: false, maxlength: 48 })),
        isNew ? note("The ID stays fixed after the first save.") : ""), ...(type === "dice" ? dieForm(d) : enchantmentForm(d))),
        original?.Others.length ? formSection("Only in Lua", note("The form leaves these as they are."), make("pre", {}, original.Others.join("\n"))) : "",
        !isNew && !locked ? button("Remove " + kinds[type].name, () => save(true), { class: "plain remove-word" }) : "");
    }

    function dieForm(d) {
      const choices = library().filter((e) => e.GoesOn !== "side").map(option);
      const rows = d.Always.map((one, at) => make("div", { class: "row always-on", "data-row": "always-" + at },
        picker("Enchantment", choices, one, (v) => change((draft) => { draft.Always[at] = v; })),
        button("Remove", () => changeRows(() => change((draft) => draft.Always.splice(at, 1)), ".always-on", at, ".picker > button", "#add-always"),
          { "aria-label": "Remove enchantment " + (at + 1) })));
      return [
        formSection("Numbers", make("div", { class: "die-numbers" }, ...laidOut.map((side) =>
          input("Side " + side, d.Numbers[side - 1] ?? "", (v) => change((draft) => { draft.Numbers[side - 1] = v === "" ? 0 : Math.trunc(Number(v)); }, false, "side " + side),
            { type: "number", min: 1, max: 6, step: 1, required: true }))),
        note("Each number is from 1 to 6. Opposite sides are above and below each other. Flipping the die goes from one to the other.")),
        formSection("Always on it", ...rows,
          button("Add enchantment", () => changeRows(() => change((draft) => draft.Always.push(choices[0].id)), ".always-on", d.Always.length, ".picker > button", "#add-always"),
            { id: "add-always", disabled: !choices.length }),
          note("Every die of this kind has these. They don’t take up room for more.")),
        formSection("Room for more", input("How many you can add during a run", d.Holds || "", (v) => set("Holds", Math.trunc(Number(v)), false),
          { type: "number", min: 1, max: 99, step: 1, placeholder: id === "plain_die" ? "" : "Same as a plain die: " + state.dice.Holds })),
      ];
    }

    function enchantmentForm(d) {
      const others = [{ id: "", name: "Nothing" }, ...library().filter((e) => e.GoesOn !== "die" && e.ID !== d.ID).map(option)];
      const sides = make("details", { class: "scale", id: "dice-sides", open: d.Sides.some(Boolean) }, make("summary", {}, "Put another enchantment on each side"),
        make("div", { class: "word-grid" }, ...laidOut.map((side) => picker("Side " + side, others, d.Sides[side - 1] ?? "", (v) => change((draft) => {
          const all = Array.from({ length: 6 }, (_, i) => draft.Sides[i] ?? "");
          all[side - 1] = v;
          draft.Sides = all.some(Boolean) ? all : [];
        })))));
      return [
        formSection("How it looks", make("div", { class: "word-grid" },
          picker("Symbol", [{ id: "", name: "The first letter of its name" }, ...state.dice.Symbols.map((means) => ({ id: means, name: words(means), picture: () => symbol(means, "") }))],
            d.Symbol, (v) => set("Symbol", v)),
          segments("Is it a curse?", [["no", "No"], ["yes", "Yes", "It has a red diamond round it."]], d.Bad ? "yes" : "no", (v) => set("Bad", v === "yes")))),
        formSection("Where it goes", segments("It can go on", [["die", "The whole die"], ["side", "One side"], ["either", "Either"]], d.GoesOn, (v) => change((draft) => {
          draft.GoesOn = v;
          if (v !== "side") draft.Shows = 0;
          if (v !== "die") draft.Sides = [];
        })), note(d.GoesOn === "side" ? "It only works while that side is up." : d.GoesOn === "die" ? "It works whichever side is up." : "On one side, it only works while that side is up."),
          d.GoesOn === "side" ? segments("That side shows", [["0", "Its own number"], ...[1, 2, 3, 4, 5, 6].map((n) => [String(n), String(n)])], String(d.Shows), (v) => set("Shows", Number(v))) : "",
          d.GoesOn === "die" ? sides : ""),
        effectForm(d),
      ];
    }

    function effectForm(d) {
      const moments = Object.keys(state.hooks).filter((when) => state.hooks[when].Die)
        .sort((a, b) => b.includes("_die_") - a.includes("_die_"))
        .map((when) => ({ id: when, name: aboutThis((timing[when] ?? words(when)) + ",").slice(0, -1), says: triggers[when] }));
      const rowsOf = (index, apply) => changeRows(() => changeEffect(apply), ".die-effect", index, ".picker > button", "#add-trigger");
      const groups = d.Groups.map((group, at) => make("section", { class: "extra-trigger die-effect", "data-row": "trigger-" + at },
        make("div", { class: "row" }, picker("When", moments, group.when, (v) => changeEffect((all) => switchTrigger(state, all[at], v))),
          button("Remove trigger", () => rowsOf(at, (all) => all.splice(at, 1)))),
        ...(group.answer ? [modifierFields(state, group, (v) => changeEffect((all) => { all[at].answer = v; }))]
          : actionRows(state.deeds, forms, group.does, "dice-" + at, (apply, redraw = true, field = "") => changeEffect((all) => apply(all[at].does), redraw, field), group.when))));
      const add = button("Add trigger", () => rowsOf(d.Groups.length, (all) => {
        const free = moments.filter((m) => !all.some((g) => g.when === m.id));
        const next = free.find((m) => m.id === "on_die_spent") ?? free[0];
        if (next) all.push(switchTrigger(state, {}, next.id));
      }), { id: "add-trigger" });
      if (!groups.length) return formSection("What it does", add, note("Without a trigger, it does nothing on its own. The game writes its words from the choices above."));
      const text = make("textarea", { id: "dice-text", rows: 2, oninput: (e) => set("Text", e.target.value, false) });
      text.value = d.Text;
      const signs = make("textarea", { id: "dice-signs", rows: 2, spellcheck: false, placeholder: "+2 damage", oninput: (e) => set("Signs", e.target.value.split("\n").filter((line) => line.trim()), false) });
      signs.value = d.Signs.join("\n");
      return formSection("What it does", ...groups, add,
        make("div", { class: "box" }, make("label", { for: "dice-text" }, "Wording"), text),
        make("p", { class: "row" }, button("Suggest wording", () => change((draft) => { draft.Text = suggest(draft); }))),
        d.Groups.some((g) => g.answer) || d.Signs.length ? make("div", { class: "box" }, make("label", { for: "dice-signs" }, "In symbols, 1 on each line"), signs,
          note("The game draws actions as symbols by itself, but not a change to a number. Write the number and then the symbol, such as +2 damage.")) : "");
    }

    const library = () => saved().filter((e) => e.Kind === "enchantment");
    const option = (e) => ({ id: e.ID, name: e.Name, says: e.Says, picture: () => mark({ id: e.ID, name: e.Name, symbol: e.Symbol, bad: e.Bad }) });

    function validate() {
      const d = edit.draft;
      if (!d.Name.trim()) return "Give it a name.";
      if (!/^[a-z][a-z0-9_]*$/.test(d.ID)) return "Start the ID with a small letter. Then use small letters, numbers and underscores.";
      if (isNew && entry(type, d.ID)) return "Something else has this ID.";
      if (type === "dice" && !d.Numbers.every((n) => n >= 1 && n <= 6)) return "Give each side a number from 1 to 6.";
      if (d.Groups.some((g) => !g.answer && !g.does.length)) return "Add an action to each trigger.";
      if (d.Groups.length && !d.Text.trim()) return "Say what it does, in its wording.";
      return "";
    }

    // The last result stays on the page while the next one is on its way, so nothing jumps about.
    function preview(isTyping = false) {
      const why = locked ? "" : validate();
      if (why) {
        queue.cancel();
        tried.set(key, { ...tried.get(key), Missing: why, Problem: "" });
        return drawResult();
      }
      drawActions(false);
      queue.run(async (current) => {
        const { result, error } = await ask({ do: "try dice", dice: { Draft: edit.draft, Trial: trial }, was: edit.was });
        if (!current()) return;
        tried.set(key, error ? { ...tried.get(key), Missing: "", Problem: error } : { ...result, Net: result.Net ?? tried.get(key)?.Net });
        drawResult();
      }, isTyping);
    }

    function drawActions(ready) {
      const dirty = drafts.has(key);
      actionBar(locked ? "Only in Lua" : dirty ? "Unsaved" : "Saved",
        button("Undo", () => {
          edit = undo.pop();
          typing = "";
          keepDraft();
          draw();
          preview();
        }, { disabled: !undo.length }),
        button(isNew ? "Discard" : "Reset", () => {
          clear(key);
          navigate().replace(isNew ? "" : key);
        }, { disabled: !dirty }),
        button("Save " + kinds[type].name, () => save(false), { class: "main", disabled: !ready || !dirty }));
    }

    function drawResult() {
      const result = tried.get(key) ?? {};
      drawActions(!result.Problem && !result.Missing);
      const root = $("result");
      if (waitForPicker(root, drawResult)) return;
      const net = result.Net ?? original?.Net, says = result.Says ?? original?.Says;
      repaint(root,
        make("h3", { class: "preview-title" }, "Die preview"),
        result.Missing ? make("p", {}, result.Missing) : "",
        result.Problem ? make("p", { class: "problem" }, "This won’t work yet: " + sentence(result.Problem)) : "",
        ...(net ? netOf(net) : [note("Fill in the form to see it here.")]),
        type === "enchantments" ? make("p", { class: "die-says" }, says ? sentence(says) : "Does nothing on its own.") : "",
        trying(result.Trial),
        result.Changes?.length && drafts.has(key) ? make("details", { class: "changes scale", id: "dice-lua" }, make("summary", {}, "What will change in the game"),
          note("In assets/content/" + result.Changes[0].File), difference(edit.was, result.Lua)) : "",
        isNew ? "" : usedBy());
    }

    // You choose a side of the die to put it up. One that only goes on a side goes there too.
    function netOf(net) {
      const tone = specialTone(net);
      return [
        make("div", { class: "die-net", role: "group", "aria-label": "Which side is up" }, ...laidOut.map((side) => {
          const { shows, marks = [] } = net.sides[side - 1];
          return make("button", { type: "button", "aria-pressed": String(trial.Side === side), "data-field": "Side up " + side,
            "aria-label": [`Side ${side} shows ${shows}`, ...marks.map((m) => m.name)].join(", "),
            onclick: () => { trial.Side = side; drawResult(); preview(); } },
          face(shows, tone), make("span", { class: "die-marks" }, ...marks.map(mark)));
        })),
        make("p", { class: "die-whole" }, ...(net.marks?.length ? ["On the whole die: ", ...net.marks.flatMap((m) => [mark(m), " " + m.name + " "])] : ["Nothing is on the whole die."])),
        note("Choose a side to put it up. Opposite sides are above and below each other."),
      ];
    }

    function trying(outcome) {
      const update = (field) => (value) => { trial[field] = value; preview(); };
      const cards = [{ id: "", name: "Choose a card" }, ...forms.cards()];
      const story = (title, { Shows, Problem, Lines }) => make("div", {}, make("h4", {}, title), note(`It shows ${Shows}.`),
        ...(Problem ? [make("p", {}, sentence(Problem))] : (Lines ?? []).map((line) => make("p", {}, line))));
      const weak = make("label", { class: "reveal-word" }, make("input", { type: "checkbox", checked: trial.Weak, onchange: (e) => update("Weak")(e.target.checked) }), " The first enemy has 1 health left");
      return make("section", { class: "die-trial", "aria-label": "Try it in a fight" }, make("h3", {}, "Try it in a fight"),
        note("You have this die and 3 plain dice, against 3 test enemies."),
        segments("What you do with it", [["play", "Play a card"], ["leave", "Leave it"]], trial.Leave ? "leave" : "play", (v) => { trial.Leave = v === "leave"; drawResult(); preview(); }),
        trial.Leave ? note("You end your turn without using any dice.") : picker("Card", cards, trial.Card, update("Card")), weak,
        make("div", { role: "status", class: "die-stories" }, ...(!outcome ? [] : outcome.Problem ? [make("p", {}, sentence(outcome.Problem))]
          : [story("With this die", outcome.With), story("With a plain die", outcome.Plain)])));
    }

    function usedBy() {
      return formSection("Where it is", ...original.Uses.map((file) => make("p", {}, file + " ", editLua({ file }))),
        original.Uses.length ? "" : make("p", { class: "quiet small" }, "Nothing in the game gives you this yet. An event can, and events are only in Lua. ", editLua({ file: "board/stops.lua" })));
    }

    async function save(remove) {
      if (remove && !(await sure(`Remove ${original.Name}?`, "You can’t undo this.", "Remove " + kinds[type].name))) return;
      queue.cancel();
      const { error } = await ask({ do: "save dice", dice: { Draft: edit.draft, Remove: remove }, was: edit.was });
      if (error) {
        problem.textContent = sentence(error);
        return focusField(problem);
      }
      const next = keyOf(type, edit.draft.ID);
      clear(key);
      trials.delete(key);
      if (!remove) trials.set(next, trial);
      navigate().replace(remove ? "" : next);
    }

    draw();
    drawResult();
    preview();
  }

  return {
    catalog, start, show, leave: queue.cancel, forget: () => tried.clear(),
    keep: () => [...drafts],
    restore: (items) => { for (const [key, draft] of items ?? []) drafts.set(key, draft); },
  };
}
