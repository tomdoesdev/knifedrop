// The part of a class's form about its memory fragments. Each does something extra while you use
// the card it's in.
import { argOf, inWay, kindOf, newDeed, ranks, ranksIn, setArg, titleOf, wayOf } from "./deeds.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

// units is what comes after a number. A card shows a symbol instead, but a fragment is all words.
const units = { damage: "damage", block: "block", heal: "health", recover: "exertion", draw: "cards", bonus: "bonus cards", discount: "exertion" };

const fits = [["", "Any card"], ["attack", "Attacks"], ["defend", "Defenses"], ["trick", "Tricks"], ["storm", "Cards that you call down"]];

export function fragmentForms({ state, saved, change, button, textBox, sentence, forms, openPrices }) {
  const open = new Set(); // the ones you're changing

  // edit changes 1 fragment. Without a name, it draws the form again.
  const edit = (id, act, name) => change((draft) => act(draft.fragments.find((one) => one.id === id)), name && { name: `${name} ${id}`, redraw: false });

  function rows(draft) {
    return [...draft.fragments.map(row), ...saved().fragments.filter((one) => one.locked).map(locked),
      make("p", { class: "row" }, button("New fragment", start))];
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
      make("p", { class: "quiet small" }, `To change this one, edit assets/content/${one.file}. Some of it is written as code.`));
  }

  function start() {
    let n = 1;
    change((draft) => {
      while (draft.fragments.some((one) => one.id === `new ${n}`)) n++;
      draft.fragments.push({ id: `new ${n}`, name: "", fits: "", text: "when you play this card, draw 1 card", when: "on_play", does: [{ name: "draw", args: [1] }], was: "" });
      open.add(`new ${n}`);
    });
    document.getElementById(`fragment-name-new ${n}`).focus();
  }

  function row(one) {
    const { id } = one;
    const name = one.name || "New fragment";
    const toggle = () => { if (!open.delete(id)) open.add(id); change(() => {}); };
    const remove = () => change((draft) => {
      draft.fragments = draft.fragments.filter((other) => other.id !== id);
      if (one.was) draft.gone.push(id);
    });
    return make("div", { class: "fragment" }, make("div", { class: "row" }, make("span", { class: "title" }, make("b", {}, name), make("span", { class: "quiet small" }, ` ${fitsWords(one.fits)}`)),
      button(open.has(id) ? "Done" : "Change", toggle, { id: `change-${id}`, "aria-label": `${open.has(id) ? "Finish changing" : "Change"} ${name}` }),
      button("Delete", remove, { "aria-label": `Delete ${name}` })),
    make("p", { class: "says" }, sentence(one.text || "nothing yet")), worth(one), ...(open.has(id) ? inside(one) : []));
  }

  function inside({ id, name, text, does, when, fits: sort }) {
    const typed = (key) => (value) => edit(id, (d) => { d[key] = value; }, key);
    const moment = picker("When", state.moments.map((one) => ({ id: one.name, name: one.label, says: "" })), when, (key) => edit(id, (d) => { d.when = key; }));
    const add = make("select", { id: `add-deed-${id}`, "aria-label": "Add something it does" }, make("option", { value: "" }, "Add something it does…"),
      ...state.deeds.map((kind, i) => make("option", { value: i }, kind.label)));
    add.addEventListener("change", () => edit(id, (d) => { d.does.push(newDeed(state.deeds[add.value].ways[0])); }));
    const others = saved().fragments.find((one) => one.id === id)?.others ?? [];
    return [textBox(`fragment-name-${id}`, "Name", name, typed("name")),
      make("div", { class: "row adders" }, choice("Which cards it fits", fits, sort, (value) => edit(id, (d) => { d.fits = value; })), moment),
      ...does.map((deed, at) => deedRow(id, deed, at)), add,
      textBox(`fragment-text-${id}`, "Wording", text, typed("text"), 2), make("p", { class: "row" }, button("Suggest wording", () => edit(id, (d) => { d.text = suggestion(d); }))),
      others.length > 0 ? make("pre", {}, others.join("\n")) : ""];
  }

  function deedRow(id, deed, at) {
    const { label, asks, ways } = kindOf(state.deeds, deed.name);
    const set = (i) => (value) => edit(id, (d) => setArg(state.deeds, d.does[at], i, value));
    const way = ways.length > 1 && choice(asks, ways.map((one) => [one.name, one.label]), deed.name, (name) => edit(id, (d) => { d.does[at] = inWay(state.deeds, d.does[at], name); }));
    return make("div", { class: "effect" }, make("span", { class: "title" }, label), way || "", ...wayOf(state.deeds, deed.name).args.map((arg, i) => argBox(arg, deed.args[i], set(i))),
      button("Remove", () => edit(id, (d) => { d.does.splice(at, 1); }), { "aria-label": `Remove: ${titleOf(state.deeds, deed.name)}` }));
  }

  function argBox(arg, value, set) {
    if (arg.kind === "aura") return picker(arg.label, forms.auraChoices(), value, set);
    if (arg.kind === "rank") return choice(arg.label, ranks.map((n) => [String(n), String(n)]), value, (text) => set(Number(text)));
    if (arg.kind === "term") return choice("Lasts", forms.termChoices(value), value ?? "", (text) => set(/^\d+$/.test(text) ? Number(text) : text || null));
    const numbers = [...new Set([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 15, 20, ...(typeof value === "number" ? [value] : [])])].sort((a, b) => a - b).map((n) => [String(n), String(n)]);
    return choice(arg.label, [...(arg.optional ? [["", "1, as usual"]] : []), ...numbers], value ?? "", (text) => set(text === "" ? null : Number(text)));
  }

  let boxes = 0;
  function choice(label, options, value, set) {
    const control = make("select", { id: `fragment-box-${++boxes}` }, ...options.map(([key, text]) => make("option", { value: key }, text)));
    control.value = String(value);
    control.addEventListener("change", () => set(control.value));
    return make("div", { class: "box" }, make("label", { for: control.id }, label), control);
  }

  // suggestion is a first go at the wording.
  function suggestion({ when, does }) {
    const says = does.map((deed) => {
      const text = wayOf(state.deeds, deed.name).says.replace("{ranks}", () => ranksIn(state.deeds, deed));
      const amount = String(argOf(state.deeds, deed, "number") ?? 1);
      const aura = state.auras.find(({ id }) => id === argOf(state.deeds, deed, "aura"));
      const named = { aura: aura && `${aura.name}${aura.counts ? ` ${amount}` : ""}`, ...(text.includes("{discount}") ? { bonus: "a bonus card" } : {}) };
      const unit = (key) => (amount === "1" ? units[key]?.replace(/cards$/, "card") : units[key]);
      return text.replace(/\{(\w+)\}/g, (_, key) => named[key] ?? [amount, unit(key)].filter(Boolean).join(" "))
        .replace(/\.$/, "").replace(/^[A-Z]/, (letter) => letter.toLowerCase());
    });
    return `${state.moments.find((moment) => moment.name === when).says}${says.join(" and ")}`;
  }

  return { rows };
}
