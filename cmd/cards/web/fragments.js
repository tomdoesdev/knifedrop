// The part of a class's form about its memory fragments. Each does something extra while you use
// the card it's in.
import { focusField, changeRows } from "./focus.js";
import { actionRows, actionText, switchTrigger, modifierFields } from "./actions.js";
import { settingsOf, argOf } from "./deeds.js";
import { timing, words } from "./rule-text.js";
import { triggers } from "./hints.js";
import { make } from "./make.js";
import { choice, picker } from "./picker.js";

// units is what comes after a number. A card shows a symbol instead, but a fragment is all words.
const units = { damage: "damage", block: "block", heal: "health", recover: "exertion", roll: "more dice", draw: "cards", bonus: "bonus cards", discount: "exertion" };

const fits = [
  ["", "Any card", "Fits any of your own cards."],
  ["attack", "Attacks", "Cards that hit enemies directly."],
  ["defend", "Defenses", "Cards that guard you or help you evade an attack."],
  ["trick", "Tricks", "Utility cards such as drawing or recovering exertion."],
  ["storm", "Cards that you call down", "Strikes and cards you place in the line."],
];

export function fragmentForms({ editLua, looks, state, saved, change, button, textBox, sentence, forms, openPrices }) {
  // Unsaved fragments have temporary row IDs such as "new 1". Scope
  // expanded rows to their class so another draft can reuse those IDs.
  const expanded = new Map();
  let open;
  const titles = new Map();

  // edit changes 1 fragment. Without a name, it draws the form again.
  const edit = (id, act, name) => change((draft) => act(draft.fragments.find((one) => one.id === id)), name && { name: `${name} ${id}`, redraw: false });

  function rows(draft, key) {
    if (!expanded.has(key)) expanded.set(key, new Set());
    open = expanded.get(key);
    titles.clear();
    return [...draft.fragments.map(row), ...saved().fragments.filter((one) => one.locked).map(locked),
      make("p", { class: "row" }, button("New fragment", start, {id:"add-fragment"}))];
  }

  const fitsWords = (key) => (key ? `Fits ${(fits.find(([id]) => id === key)?.[1] ?? key).toLowerCase()}` : "Fits any card");

  // worth is what it adds to a card, if you've said. A new one has to be saved first.
  function worth({ id, was, lua }) {
    if (!was && !lua) return "";
    const price = state.prices.fragments.find(({ name }) => name === id);
    const go = button(price ? "Change this" : "Set a price", () => openPrices(`fragments.${id}`), { class: "plain small", "aria-label": `${price ? "Change" : "Set"} the price of this fragment` });
    return make("p", { class: "quiet small" }, price ? `Worth about ${price.value} points each time you use its card. ` : "It has no price yet. ", go);
  }

  function locked(one) {
    return make("div", { class: "fragment" }, make("b", {}, one.name), make("span", { class: "quiet small" }, ` ${fitsWords(one.fits)}`), make("p", { class: "says" }, sentence(one.says)), worth(one),
      make("details", {}, make("summary", {}, "How it looks"), looks.section("aura", one.id)),
      make("p", { class: "quiet small" }, `assets/content/${one.file} `, editLua(one, "game", "Edit fragment in Lua")));
  }

  function start() {
    let n = 1;
    change((draft) => {
      while (draft.fragments.some((one) => one.id === `new ${n}`)) n++;
      draft.fragments.push({ id: `new ${n}`, name: "", fits: "", text: "when you play this card, draw 1 card", when: "on_play", does: [{ name: "draw", args: [1] }], was: "" });
      open.add(`new ${n}`);
    });
    focusField(document.getElementById(`fragment-name-new ${n}`));
  }

  function row(one, at) {
    const { id } = one;
    const toggle = () => { if (!open.delete(id)) open.add(id); change(() => {}); };
    const remove = () => changeRows(() => change((draft) => {
      draft.fragments = draft.fragments.filter((other) => other.id !== id);
      if (one.was) draft.gone.push(id);
    }), ".fragment.editable", at, 'button[id^="change-"]', "#add-fragment");
    const title = make("b");
    const expand = button(open.has(id) ? "Done" : "Change", toggle, { id: `change-${id}` });
    const drop = button("Delete", remove);
    // Refresh the visible title and both accessible names without replacing
    // an input that is still receiving keystrokes.
    const rename = value => {
      const name = value || "New fragment";
      title.textContent = name;
      expand.setAttribute("aria-label", `${open.has(id) ? "Finish changing" : "Change"} ${name}`);
      drop.setAttribute("aria-label", `Delete ${name}`);
      const field = document.getElementById(`fragment-name-${id}`);
      if (field && field.value !== value) field.value = value;
    };
    titles.set(id,rename);
    rename(one.name);
    return make("div", { class: "fragment editable", "data-row": "fragment-" + id }, make("div", { class: "row" },
      make("span", { class: "title" }, title, make("span", { class: "quiet small" }, ` ${fitsWords(one.fits)}`)), expand, drop),
      make("p", { class: "says" }, sentence(one.text || "nothing yet")), worth(one), ...(open.has(id) ? inside(one) : []));
  }

  function inside({ id, name, text, does, answer, when, fits: sort, extra = [] }) {
    const kinds = state.deeds;
    const typed = key => value => {
      edit(id, d => { d[key] = value; }, key);
      if (key === "name") titles.get(id)(value);
    };
    const choices = Object.keys(state.hooks).filter(key => state.hooks[key].Card)
      .map(id => ({ id, name: words(id), says: triggers[id] }));
    const moment = picker("When", choices, when, key => edit(id, d => switchTrigger(state, d, key)));
    const actions = answer ? [modifierFields(state, { answer, when }, v => edit(id, d => d.answer = v))] : actionRows(kinds, forms, does, "fragment-" + id, (apply, redraw = true, name = "") =>
      change(d => {
        const fragment = d.fragments.find(f => f.id === id);
        const generated = redraw && fragment.text === suggestion(state, fragment);
        apply(fragment.does);
        if (generated) fragment.text = suggestion(state, fragment);
      }, { name, redraw }), when);
    const others = saved().fragments.find((one) => one.id === id)?.others ?? [];
    const group = '[data-row="' + CSS.escape("fragment-" + id) + '"]';
    const editTriggers = (index, apply) => changeRows(() => edit(id, apply), group + " .extra-trigger",
      index, ".picker > button", group + " .add-trigger");
    return [textBox(`fragment-name-${id}`, "Name", name, typed("name")),
      make("div", { class: "row adders" }, choice("Which cards it fits", fits, sort, (value) => edit(id, (d) => { d.fits = value; })), moment),
      ...actions,
      ...extra.map((r,i) => make("section", { class:"extra-trigger", "data-row": "fragment-" + id + "-trigger-" + i },
        make("div", {class:"row"},picker("When", choices, r.when, v => edit(id, d => switchTrigger(state, d.extra[i], v))),
          button("Remove trigger", () => editTriggers(i, d => d.extra.splice(i,1)))),
        ...(r.answer ? [modifierFields(state, r, v => edit(id, d => d.extra[i].answer = v))]
          : actionRows(kinds,forms,r.does,"fragment-" + id + "-" + i,(apply,redraw = true,name = "") =>
          change(d => apply(d.fragments.find(f => f.id === id).extra[i].does),{name,redraw}),r.when)))),
      button("Add trigger", () => editTriggers(extra.length, d => {
        const free = choices.filter(m => ![d.when,...extra.map(e => e.when)].includes(m.id));
        const next = free.find(m => m.id.startsWith("on_")) ?? free[0];
        if (next) (d.extra ??= []).push(switchTrigger(state, {}, next.id));
      }), {class:"add-trigger"}),
      textBox(`fragment-text-${id}`, "Wording", text, typed("text"), 2), make("p", { class: "row" }, button("Suggest wording", () => edit(id, (d) => { d.text = suggestion(state, d); }))),
      others.length > 0 ? make("pre", {}, others.join("\n")) : "",
      saved().fragments.some((one) => one.id === id) ? looks.section("aura", id) : ""];
  }

  return {
    rows, clear: key => expanded.delete(key),
    rename: fragments => fragments.forEach(f => titles.get(f.id)?.(f.name)),
  };
}

// suggestion is a first go at the wording.
export function suggestion(state, { when, does, answer, extra = [] }) {
  const also = extra.map(one => suggestion(state, one));
  const trigger = words(when);
  if (answer?.Key === "fixed" && when === "before_attack") return ["each hit does " + answer.Number + " more damage", ...also].join(". ");
  if (answer) {
    const form = state.modifiers.find(m => m.Key === answer.Key);
    const number = form.Prompt ? " " + form.Prompt.toLowerCase() + " " + answer.Number : "";
    return [trigger + " based on " + form.Label.toLowerCase() + number, ...also].filter(Boolean).join(". ");
  }
  const kinds = state.deeds;
  const says = does.map((deed) => {
    const text = actionText(kinds, deed, state.auras, true);
    const amount = String(argOf(kinds, deed, "number") ?? 1);
    const aura = state.auras.find(({ id }) => id === argOf(kinds, deed, "aura"));
    const named = { aura: aura && `${aura.name}${aura.counts && !settingsOf(deed)?.value ? ` ${amount}` : ""}`, ...(text.includes("{discount}") ? { bonus: "a bonus card" } : {}) };
    const unit = (key) => (amount === "1" ? units[key]?.replace(/cards$/, "card") : units[key]);
    return text.replace(/\{(\w+)\}/g, (_, key) => named[key] ?? [amount, unit(key)].filter(Boolean).join(" "))
      .replace(/\.$/, "").replace(/^[A-Z]/, (letter) => letter.toLowerCase());
  });
  const actions = says.filter(Boolean).join(" and ");
  return [actions && (timing[when] ?? trigger) + ", " + actions, ...also].filter(Boolean).join(". ");
}
