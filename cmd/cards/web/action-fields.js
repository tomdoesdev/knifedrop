import { argLabel, inWay, kindOf, parametersOf, setArg, settingsOf, wayOf } from "./deeds.js";
import { choice, segments } from "./picker.js";
import { make } from "./make.js";
import { scaling } from "./metrics.js";
import { waysHelp } from "./hints.js";
import { amountWords, conditionWords, hiddenMetric, words } from "./rule-text.js";

const targeting = {
  selected: ["The target", "Follow the selected enemy, even after it moves."],
  aimed: ["Original sweep group", "Keep the enemies in the initial aim, even if they move or the sweep is skipped."],
  original: ["Original rank", "Affect whoever is now at the rank originally selected."],
  area: ["Target and neighbours", "Include the occupied rank on each side."],
  neighbours: ["Neighbours only", "Skip the target. Empty ranks stay empty."],
  next: ["Next enemy behind", "Skip empty ranks until the first enemy."],
  behind: ["Everyone behind", "Include all occupied ranks farther back."],
  hit: ["Enemies hit earlier", "Once per surviving enemy hit by earlier actions in this list."],
  moved: ["Enemies this moved", "Everyone the card has moved, once each. A swap moves 2."],
  all: ["Every enemy", "Use all occupied ranks."],
  ranks: ["Ranks you choose", "Include both ends of the range."],
};
const whichDice = { choose: "A die you choose", paid: "The dice you pay with", lowest: "Your lowest die", highest: "Your highest die", all: "All your dice" };
const filters = { "": "All cards", attack: "Attacks", defend: "Defences", trick: "Tricks", storm: "Storms" };
export const hasAim = (forms, when) => !when || forms.hooks[when]?.Target;


export function optionsFor(kinds, deed, forms, list, key, when, replace) {
  const { name } = deed;
  const { args, target, discount: canDiscount } = wayOf(kinds, name);
  const o = settingsOf(deed) ?? {};
  const hasTarget = hasAim(forms, when);
  const index = args.findIndex(a => a.scale);
  function set(change, amount, redraw = true, typing = "") {
    replace(next => {
      const options = { ...settingsOf(next) };
      next.args = parametersOf(next);
      change(options);
      if (amount != null && next.args[amount] == null) setArg(kinds, next, amount, 1);
      if (Object.keys(options).length) next.args.push(options);
      return next;
    }, redraw, typing);
  }
  const update = k => v => set(options => { if (v) options[k] = v; else delete options[k]; });
  const extra = [];
  if (name === "delay") {
    extra.push(choice("Move type", [["","Attack or preparation"],["attack","Attack only"],["preparation","Preparation only"]], o.move ?? "", update("move")),
      number("Turns", o.turns ?? 1, n => set(v => v.turns = n, null, false, key + "-delay")));
    if (o.target === "ranks") {
      for (const k of ["first","last"]) extra.push(segments(k === "first" ? "From rank" : "To rank", forms.options.rankChoices, o[k], v => set(opt => {
        opt[k] = v;
        if (opt.last < opt.first) opt.first = opt.last = v;
      })));
    }
  }
  if (name === "enchant") {
    const dice = forms.options.Dice.filter(id => !when || id !== "choose").map(id => [id, whichDice[id] ?? words(id)]);
    extra.push(choice("Which dice", dice, o.dice ?? "choose", v => set(opt => { if (v === "choose") delete opt.dice; else opt.dice = v; })),
      segments("Lasts", [[false, "The whole fight"], [true, "Some turns"]], o.turns != null, v => set(opt => { if (v) opt.turns = 1; else delete opt.turns; })),
      o.turns != null ? number("Turns", o.turns, n => set(opt => opt.turns = n, null, false, key + "-turns")) : "",
      segments("Goes on", [[false, "The whole die"], [true, "One side"]], !!o.side, update("side")));
  }
  if (canDiscount) extra.push(discount(o, set, key, forms.options.Filters));
  const calc = index < 0 ? "" :
    scaling(when, hasTarget, o, forms, set, index, key, argLabel(args[index]));

  // Existing unqualified apply calls share a sweep's original aim. Keep
  // these visible and make all newly authored targets independent.
  if (!target) return { extra, calc };
  const { ways } = kindOf(kinds, name);
  const base = ways.find(w => w.target === "selected").name;
  const options = forms.options.Targets.filter(t => hasTarget || !t.NeedsEnemy)
    .filter(t => t.ID !== "aimed" || (base === "apply" && !when))
    .map(({ ID }) => [ID, ...(targeting[ID] ?? [words(ID)])]);
  if (base === "apply") options.unshift(["gain", "You", waysHelp.gain]);
  const legacy = name === "apply" && !when && !o.target && (forms.sweep ?? list.some(x => x.name === "sweep"));
  const value = o.target ?? (legacy ? "aimed" : target);
  const way = choice("Who to", options, value, v => replace(next => {
    // Prefer a short Lua call when the game already defines one.
    const dest = ways.find(w => w.target === v)?.name ?? base;
    const changed = inWay(kinds, next, dest);
    const opt = { ...settingsOf(next) };
    delete opt.target; delete opt.first; delete opt.last;
    if (dest === base && (v !== "selected" || base === "apply")) opt.target = v;
    if (opt.target === "ranks") opt.first = opt.last = 1;
    if (Object.keys(opt).length) changed.args.push(opt);
    return changed;
  }));
  return { way, extra, calc };
}

function number(label,value,update) {
  return make("label", { class: "rule-field" }, label,
    make("input", { type: "number", min: 1, max: 99, value, oninput: e => update(Number(e.target.value)) }));
}

function discount(o, set, key, allowed) {
  return make("div", { class: "draw-discount" },
    make("label", {}, make("input", { type:"checkbox", checked: o.discount != null, onchange:e => set(opt => {
      if (e.target.checked) opt.discount = 1;
      else { delete opt.filter; delete opt.discount; delete opt.this_turn; }
    }) }), " Discount these cards"),
    o.discount != null ? make("div", { class:"parameters" },
      number("Cost reduction", o.discount, n => set(opt => opt.discount = n, null, false, key + "-discount")),
      choice("Discount applies to", allowed.map(id => [id, filters[id] ?? words(id)]), o.filter ?? "", v => set(opt => { if (v) opt.filter = v; else delete opt.filter; })),
      segments("Duration", [[false,"While held"],[true,"This turn"]], !!o.this_turn, v => set(opt => opt.this_turn = v))) : "");
}

// Describe non-default settings without inserting unevaluated placeholder
// numbers. The game evaluates dynamic values when it resolves the action.
export function actionWords(deed, text, arg, literal, auras) {
  const o = settingsOf(deed) ?? {};
  const target = targeting[o.target]?.[0];
  const count = arg("number") ?? 1;
  const type = arg("damage_type");
  const repeats = arg("times");
  const n = o.value ? amountWords({Value:o.value, Times:count, Divide:o.divide ?? 1, RoundUp:o.round_up, Add:o.add}, auras) : count;
  if (deed.name === "delay") {
    const turns = o.turns ?? 1;
    text = "Delay " + (o.move ? "the " + o.move : "the move") + " by " + turns + (turns === 1 ? " turn." : " turns.");
  }
  if (deed.name === "enchant") {
    const on = (whichDice[o.dice ?? "choose"] ?? words(o.dice)).toLowerCase();
    text = "Put " + words(arg("enchantment") ?? "") + " on " + (o.side ? "one side of " : "") + on +
      (o.turns ? " for " + o.turns + (o.turns === 1 ? " turn." : " turns.") : " until the fight ends.");
  }
  if (deed.name === "add_to_hand") text = "Create " + n + " × " + words(arg("card") ?? "") + ".";
  if (deed.name === "cure") text = "Cure " + words(arg("effect") ?? "") + ".";
  if (deed.name === "threat") text = "Add " + n + " threat.";
  if (deed.name === "roll_fewer") text = "Roll " + n + " fewer dice next turn.";
  if (deed.name === "tire") text = "Add " + n + " exertion.";
  if (o.value) {
    const units = {damage:"damage", block:"block", heal:"health", draw:"cards", bonus:"bonus cards", recover:"exertion", roll:"more dice", aura:"{aura}"};
    text = text.replace(/\{(damage|block|heal|draw|bonus|recover|roll|aura)\}/g, (_, key) => units[key] + " equal to " + n);
    if (o.minimum) text = text.slice(0,-1) + ", at least " + o.minimum + ".";
    if (o.cap) text = text.slice(0,-1) + ", up to " + o.cap + ".";
  }
  if (type && type !== "physical") text = text.replace(/\{damage\}|damage/, match => match === "damage" ? type + " damage" : match + " (" + type + ")");
  if (repeats > 1 && (literal || o.value)) text = text.slice(0,-1) + ", " + repeats + " times.";
  if (target && o.target !== "selected") {
    const scope = o.target === "ranks" ? "Ranks " + o.first + "–" + o.last : target;
    text = text.slice(0,-1) + " · " + scope + ".";
  }
  if (o.discount) text += " " + (filters[o.filter ?? ""] ?? "Cards") + " cost " + o.discount + " less " + (o.this_turn ? "this turn." : "while held.");
  if (hiddenMetric(o.check, auras)) {
    if (o.instead != null) text = text.slice(0,-1) + ", or " + o.instead + ".";
    else text = "You may " + text[0].toLowerCase() + text.slice(1);
  } else if (o.check) {
    const test = conditionWords(o.check, o.op, o.threshold);
    if (o.instead != null) text = text.slice(0,-1) + ", or " + o.instead + " if " + test + ".";
    else text = "If " + test + ", " + text[0].toLowerCase() + text.slice(1);
  }
  return text;
}
