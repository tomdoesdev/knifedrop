import { inWay, parametersOf, ranks, setArg, settingsOf, wayOf } from "./deeds.js";
import { choice, segments } from "./picker.js";
import { make } from "./make.js";
import { scaling } from "./metrics.js";
import { waysHelp } from "./hints.js";
import { amountWords, conditionWords, words } from "./rule-text.js";

const targeting = [
  ["selected", "The target", "Follow the selected enemy, even after it moves."],
  ["original", "Original rank", "Affect whoever is now at the rank originally selected."],
  ["area", "Target and neighbours", "Include the occupied rank on each side."],
  ["neighbours", "Neighbours only", "Skip the target. Empty ranks stay empty."],
  ["next", "Next enemy behind", "Skip empty ranks until the first enemy."],
  ["behind", "Everyone behind", "Include all occupied ranks farther back."],
  ["hit", "Enemies hit earlier", "Once per surviving enemy hit by earlier actions in this list."],
  ["moved", "Enemies this moved", "Everyone the card has moved, once each. A swap moves 2."],
  ["all", "Every enemy", "Use all occupied ranks."],
  ["ranks", "Ranks you choose", "Include both ends of the range."],
];
const filters = [["","All cards"],["attack","Attacks"],["defend","Defences"],["trick","Tricks"],["storm","Storms"]];
const targeted = ["on_attack","on_blow","on_hit","on_break","on_push","on_collide","on_kill","on_enemy_move","on_enemy_loss","on_hurt","on_landing","on_strike","on_blind"];
export const hasAim = when => !when || targeted.includes(when);
const draws = ["draw","draw_bonus","add_to_hand"];
const areas = { damage_all:"all", apply_all:"all", damage_ranks:"ranks", apply_ranks:"ranks", sweep:"area" };
const patterns = {
  damage:"damage", damage_ranks:"damage", damage_all:"damage", sweep:"damage",
  apply:"apply", apply_ranks:"apply", apply_all:"apply", gain:"apply", delay:"delay",
};
const bands = { damage:"damage_ranks", apply:"apply_ranks" };
// Use the existing short Lua calls when they already express the pattern.
function destination(base, target) {
  if (target === "gain") return "gain";
  if (target === "ranks" && bands[base]) return bands[base];
  if (target === "all" && bands[base]) return base + "_all";
  if (target === "area" && base === "damage") return "sweep";
  return base;
}

const ranksList = ranks.map(n => [n, String(n)]);

export function optionsFor(kinds, deed, forms, list, key, when, replace) {
  const { name } = deed;
  const args = wayOf(kinds, name).args;
  const o = settingsOf(deed) ?? {};
  const hasTarget = hasAim(when);
  const index = args.findIndex(a => a.kind === "number");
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
      for (const k of ["first","last"]) extra.push(segments(k === "first" ? "From rank" : "To rank", ranksList, o[k], v => set(opt => {
        opt[k] = v;
        if (opt.last < opt.first) opt.first = opt.last = v;
      })));
    }
  }
  if (draws.includes(name)) extra.push(discount(o, set, key));
  const calc = index < 0 || ["set_up","damage_beside","spill","damage_behind"].includes(name) ? "" :
    scaling(when, hasTarget, o, forms, set, index, key, args[index].label);

  // Existing unqualified apply calls share a sweep's original aim. Keep
  // these visible and make all newly authored targets independent.
  const base = patterns[name];
  if (!base) return { extra, calc };
  const options = targeting.filter(([k]) => hasTarget || ["all","ranks","hit","moved"].includes(k));
  if (base === "apply") options.unshift(["gain", "You", waysHelp.gain]);
  const legacy = name === "apply" && !when && !o.target && (forms.sweep ?? list.some(x => x.name === "sweep"));
  if (legacy) options.push(["legacy", "Original sweep group", "Keeps this card’s existing shared aim."]);
  const value = o.target ?? areas[name] ?? (name === "gain" ? "gain" : legacy ? "legacy" : "selected");
  const way = choice("Who to", options, value, v => replace(next => {
    const dest = destination(base, v);
    const changed = inWay(kinds, next, dest);
    const opt = { ...settingsOf(next) };
    delete opt.target; delete opt.first; delete opt.last;
    if (dest === base && (v !== "selected" || base === "apply")) opt.target = v;
    if (opt.target === "ranks") opt.first = opt.last = 1;
    if (v === "legacy") delete opt.target;
    if (Object.keys(opt).length) changed.args.push(opt);
    return changed;
  }));
  return { way, extra, calc };
}

function number(label,value,update) {
  return make("label", { class: "rule-field" }, label,
    make("input", { type: "number", min: 1, max: 99, value, oninput: e => update(Number(e.target.value)) }));
}

function discount(o, set, key) {
  return make("div", { class: "draw-discount" },
    make("label", {}, make("input", { type:"checkbox", checked: o.discount != null, onchange:e => set(opt => {
      if (e.target.checked) opt.discount = 1;
      else { delete opt.filter; delete opt.discount; delete opt.this_turn; }
    }) }), " Discount these cards"),
    o.discount != null ? make("div", { class:"parameters" },
      number("Cost reduction", o.discount, n => set(opt => opt.discount = n, null, false, key + "-discount")),
      choice("Discount applies to", filters, o.filter ?? "", v => set(opt => { if (v) opt.filter = v; else delete opt.filter; })),
      segments("Duration", [[false,"While held"],[true,"This turn"]], !!o.this_turn, v => set(opt => opt.this_turn = v))) : "");
}

// Describe non-default settings without inserting unevaluated placeholder
// numbers. The game evaluates dynamic values when it resolves the action.
export function actionWords(deed, text, arg, literal) {
  const o = settingsOf(deed) ?? {};
  const target = targeting.find(([id]) => id === o.target)?.[1];
  const count = arg("number") ?? 1;
  const type = arg("damage_type");
  const repeats = parametersOf(deed)[deed.name === "damage_ranks" ? 3 : 1];
  const n = o.value ? amountWords({Value:o.value, Times:count, Divide:o.divide ?? 1, RoundUp:o.round_up, Add:o.add}) : count;
  if (deed.name === "delay") {
    const turns = o.turns ?? 1;
    text = "Delay " + (o.move ? "the " + o.move : "the move") + " by " + turns + (turns === 1 ? " turn." : " turns.");
  }
  if (deed.name === "add_to_hand") text = "Create " + n + " × " + words(arg("card") ?? "") + ".";
  if (deed.name === "tire") text = "Add " + n + " exertion.";
  if (o.value) {
    const units = {damage:"damage", block:"block", heal:"health", draw:"cards", bonus:"bonus cards", recover:"exertion", aura:"{aura}"};
    text = text.replace(/\{(damage|block|heal|draw|bonus|recover|aura)\}/g, (_, key) => units[key] + " equal to " + n);
    if (o.minimum) text = text.slice(0,-1) + ", at least " + o.minimum + ".";
    if (o.cap) text = text.slice(0,-1) + ", up to " + o.cap + ".";
  }
  if (type && type !== "physical") text = text.replace(/\{damage\}|damage/, match => match === "damage" ? type + " damage" : match + " (" + type + ")");
  if (patterns[deed.name] === "damage" && repeats > 1 && (literal || o.value)) text = text.slice(0,-1) + ", " + repeats + " times.";
  if (target && o.target !== "selected") {
    const scope = o.target === "ranks" ? "Ranks " + o.first + "–" + o.last : target;
    text = text.slice(0,-1) + " · " + scope + ".";
  }
  if (o.discount) text += " " + (filters.find(([id]) => id === (o.filter ?? ""))?.[1] ?? "Cards") + " cost " + o.discount + " less " + (o.this_turn ? "this turn." : "while held.");
  if (o.check) {
    const test = conditionWords(o.check, o.op, o.threshold);
    if (o.instead != null) text = text.slice(0,-1) + ", or " + o.instead + " if " + test + ".";
    else text = "If " + test + ", " + text[0].toLowerCase() + text.slice(1);
  }
  return text;
}
