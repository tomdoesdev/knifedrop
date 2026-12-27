// The part of a talent's form about what it does in a fight. Several talents can have the same
// effect, each with its own strength.
import { argOf, inWay, kindOf, newDeed, ranks, ranksIn, setArg, titleOf, wayOf } from "./deeds.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const N = "n"; // a number that's as big as the effect is strong

// units is what comes after a number. A card shows a symbol instead, but an effect is all words.
const units = { damage: "damage", block: "block", heal: "health", recover: "exertion", draw: "cards", bonus: "bonus cards", discount: "exertion" };

export function effectForms({ state, now, change, editTalent, freshID, button, textBox, adder, sentence, forms }) {
  const open = new Set(); // the ones you're changing

  const saved = (id) => state.effects.find((effect) => effect.id === id);
  const draftOf = (id) => now().effects.find((effect) => effect.id === id);
  const effectOf = (id) => draftOf(id) ?? saved(id);
  const plain = ({ id, name, text, when, does, once }, was) => ({ id, name, text, when, does, once, was });

  // edit changes an effect, and forgets about it if you change everything back.
  function edit(id, act, options) {
    change((draft) => {
      const was = saved(id);
      const next = structuredClone(draft.effects.find((effect) => effect.id === id) ?? plain(was, was.lua));
      act(next);
      const others = draft.effects.filter((effect) => effect.id !== id);
      const back = was && JSON.stringify(next) === JSON.stringify(plain(was, was.lua));
      draft.effects = back ? others : [...others, next];
    }, options && { ...options, name: `${options.name} ${id}` });
  }

  const words = (effect, n) => (effect.text || "nothing yet").replaceAll("{n}", n || "1");
  const counts = (effect) => effect.text.includes("{n}");

  function rows(t) {
    const left = [...state.effects, ...now().effects.filter((effect) => !effect.was)].filter(({ id }) => !t.effects.some((has) => has.id === id));
    const choices = left.map((effect) => ({ id: effect.id, name: effect.name || "New effect", says: words(effect, "some") }));
    return [...(t.effects.length > 0 ? t.effects.map((has, at) => row(t, has, at)) : [make("p", { class: "quiet" }, "Nothing yet.")]),
      make("div", { class: "row adders" }, adder("Add an effect that’s in the game", "Choose an effect", choices, (id) => editTalent((d) => { d.effects.push({ id, n: counts(effectOf(id)) ? 1 : 0 }); })),
        button("Make a new effect", start))];
  }

  function start() {
    const id = freshID(now());
    open.add(id);
    editTalent((d, draft) => {
      d.effects.push({ id, n: 1 });
      draft.effects.push({ id, name: "", text: "when you defeat an enemy, recover {n} exertion", when: "on_kill", does: [{ name: "recover", args: [N] }], once: false, was: "" });
    });
    document.getElementById(`effect-name-${id}`).focus();
  }

  function row(t, { id, n }, at) {
    const effect = effectOf(id);
    const name = effect.name || "New effect";
    const users = state.trees.flatMap((tree) => (tree.draft.id === now().id ? now() : tree.draft).talents).filter((one) => one.id !== t.id && one.effects.some((has) => has.id === id));
    const strength = make("input", { id: `strength-${id}`, type: "number", min: 1, step: 1 });
    strength.value = n || 1;
    const text = make("p", { class: "says" }, sentence(words(effect, n)));
    strength.addEventListener("input", () => {
      const value = Number(strength.value);
      text.textContent = sentence(words(effect, value));
      editTalent((d) => { d.effects[at].n = value; }, { name: `strength ${id}`, redraw: false });
    });
    const toggle = () => { if (!open.delete(id)) open.add(id); editTalent(() => {}); };
    return make("div", { class: "talent-effect" }, make("div", { class: "row" }, make("b", { class: "title" }, name),
      counts(effect) ? make("div", { class: "row" }, make("label", { for: strength.id, class: "quiet small" }, "Strength"), strength) : "",
      saved(id)?.locked ? "" : button(open.has(id) ? "Done" : "Change", toggle, { id: `change-${id}`, "aria-label": `${open.has(id) ? "Finish changing" : "Change"} ${name}` }),
      button("Remove", () => editTalent((d) => { d.effects.splice(at, 1); }), { "aria-label": `Remove ${name}` })), text,
    users.length > 0 ? make("p", { class: "quiet small" }, `${users.map((one) => one.name || "New talent").join(", ")} ${users.length === 1 ? "has" : "have"} this too${open.has(id) ? ", so this changes for them as well" : ""}.`) : "",
    saved(id)?.locked ? make("p", { class: "quiet small" }, `You can change its strength here. To change what it does, edit assets/content/${saved(id).file}, because ${saved(id).locked.replace(/, so you can only change it in its file$/, "")}.`) : "",
    ...(open.has(id) && !saved(id)?.locked ? inside(id, effect) : []));
  }

  function inside(id, effect) {
    const typed = (key) => (value) => edit(id, (d) => { d[key] = value; }, { name: key, redraw: false });
    const once = make("input", { id: `once-${id}`, type: "checkbox" });
    once.checked = effect.once;
    once.addEventListener("change", () => edit(id, (d) => { d.once = once.checked; }));
    const when = picker("When", state.moments.map((moment) => ({ id: moment.name, name: moment.label, says: "" })), effect.when, (name) => edit(id, (d) => { d.when = name; }));
    const add = make("select", { id: `add-deed-${id}`, "aria-label": "Add something it does" }, make("option", { value: "" }, "Add something it does…"),
      ...state.deeds.map((kind, i) => make("option", { value: i }, kind.label)));
    add.addEventListener("change", () => edit(id, (d) => { d.does.push(newDeed(state.deeds[add.value].ways[0])); }));
    const suggest = () => edit(id, (d) => { d.text = suggestion(d); });
    return [textBox(`effect-name-${id}`, "Name", effect.name, typed("name")), make("div", { class: "row adders" }, when, make("label", { class: "row" }, once, "Only the first time each turn")),
      ...effect.does.map((deed, at) => deedRow(id, deed, at)), add,
      textBox(`effect-text-${id}`, "Wording. {n} is its strength", effect.text, typed("text"), 2), make("p", { class: "row" }, button("Suggest wording", suggest)),
      saved(id)?.others.length > 0 ? make("pre", {}, saved(id).others.join("\n")) : ""];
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
    const numbers = [...new Set([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, ...(typeof value === "number" ? [value] : [])])].map((n) => [String(n), String(n)]);
    return choice(arg.label, [...(arg.optional ? [["", "1, as usual"]] : []), [N, "Its strength"], ...numbers], value ?? "", (text) => set(text === N ? N : text === "" ? null : Number(text)));
  }

  let boxes = 0;
  function choice(label, options, value, set) {
    const control = make("select", { id: `effect-box-${++boxes}` }, ...options.map(([key, text]) => make("option", { value: key }, text)));
    control.value = String(value);
    control.addEventListener("change", () => set(control.value));
    return make("div", { class: "box" }, make("label", { for: control.id }, label), control);
  }

  // suggestion is a first go at the wording. The numbers in it are filled in, except for its strength.
  function suggestion({ when, does }) {
    const says = does.map((deed) => {
      const text = wayOf(state.deeds, deed.name).says.replace("{ranks}", () => ranksIn(state.deeds, deed));
      const number = argOf(state.deeds, deed, "number");
      const aura = state.auras.find(({ id }) => id === argOf(state.deeds, deed, "aura"));
      const amount = number === N ? "{n}" : String(number ?? 1);
      const named = { aura: aura && `${aura.name}${aura.counts ? ` ${amount}` : ""}`, ...(text.includes("{discount}") ? { bonus: "a bonus card" } : {}) };
      return text.replace(/\{(\w+)\}/g, (_, key) => named[key] ?? [amount, units[key]].filter(Boolean).join(" "))
        .replace(/\.$/, "").replace(/^[A-Z]/, (letter) => letter.toLowerCase());
    });
    return `${state.moments.find((moment) => moment.name === when).says}${says.join(" and ")}`;
  }

  return { rows };
}
