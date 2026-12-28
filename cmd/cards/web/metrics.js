// A single subject picker serves both arithmetic and comparisons. Keeping
// statuses in a second menu avoids listing each one for every possible rank.
import { make } from "./make.js";
import { choice, picker, segments } from "./picker.js";
import { comparisons, conditionWords, measure } from "./rule-text.js";
import { values } from "./hints.js";
import { ranks } from "./deeds.js";

const sources = [
  ["has", "Has aura", "Check whether you, the target, any enemy or all targets have a status."],
  ["offensive", "Has offensive aura", "Check for any aura marked Offensive or Both."],
  ["defensive", "Has defensive aura", "Check for any aura marked Defensive or Both."],
  ["stacks", "Status stacks", "Count a status on a combatant or across all enemies."],
  ["lost", "Health lost by rank", "Count actual health lost this turn by the current occupant."],
  ["health", "Health by rank", "Read the current occupant’s remaining health."],
];
const byRank = ranks.map(n => [String(n), "Rank " + n, "Use whoever occupies this rank when the action resolves."]);
const holders = [
  ["you", "You", "Check the player."],
  ["target", "Selected enemy", "Check the enemy this action or trigger is about."],
  ["any", "Any enemy", "At least one enemy in the line must have the aura."],
  ["all", "Every enemy", "All targets in the line must have the aura. Waiting enemies do not count."],
];
const subjects = [["you", "You"], ["target", "Selected enemy"], ["all", "All enemies"], ...byRank];

export const available = (keys, key) => keys.includes(key) ||
  (key.includes(":") && (key.split(":")[1] !== "target" || keys.includes("target_health")));

export function metricFields(label, choices, current, auras, update, target) {
  const [kind, who, id] = current.split(":");
  const options = sources.map(([key, name, says]) => ({ id: key + ":", name, says, group: "By subject" }));
  const basis = picker(label, [...choices, ...options], who ? kind + ":" : current, key => {
    if (key === "has:" || key === "stacks:") {
      const subject = who && ["you","target","all"].includes(who) ? who : target ? "target" : "you";
      const initial = key === "has:" ? "burning" : "bleeding";
      update(key + subject + ":" + (id ?? auras.find(a => a.id === initial)?.id ?? auras[0].id));
    }
    else if (key === "offensive:" || key === "defensive:") update(key + (target ? "target" : "you"));
    else update(key.endsWith(":") ? key + "1" : key);
  });
  if (!who) return basis;
  const groups = { has:holders, offensive:holders, defensive:holders, stacks:subjects };
  const scope = (groups[kind] ?? byRank).filter(([key]) => target || key !== "target");
  return make("div", { class: "metric-fields" }, basis,
    choice(isFlag(current) ? "Who" : "Whose", scope, who, next => update([kind, next, id].filter(Boolean).join(":"))),
    id ? picker(kind === "has" ? "Aura" : "Count status", auras, id, next => update(kind + ":" + who + ":" + next)) : "");
}

export const isFlag = value => /^(has:|offensive:|defensive:|is_attack$|is_defensive$)/.test(value);

// Presence is a yes/no question. Preserve custom numeric comparisons
// when opening a hand-written condition that uses the same fact.
export function presence(value, op, n, update) {
  if (!isFlag(value) || op !== "=" || ![0,1].includes(n)) return null;
  return segments("Is this true?", [[1,"Yes"],[0,"No"]], n, update);
}

const common = ["one","health","missing","block","exertion","spent","room","hand","enemies","attacks","hits","plays","lost","enemy_loss","previous_spent","previous_end","previous_lost","previous_enemy_loss","last_action_lost","last_action_enemy_loss","fight_lost","fight_enemy_loss","fight_spent","round"];
const arithmetic = ["value","divide","round_up","add","minimum","cap"];

// Flat amounts stay a single field. Advanced arithmetic appears only when
// a designer chooses a variable, and the original amount becomes its factor.
export function scaling(when, target, settings, forms, set, rawAmount, id, quantity) {
  const keys = [...common];
  if (when) keys.unshift("strength");
  if (["on_hit","on_blow","on_break","on_kill","on_hurt","on_hurting","on_enemy_loss","on_health_loss","on_enemy_move","on_wait"].includes(when)) keys.unshift("size");
  if (target) keys.push("target_health","target_loss");
  const options = keys.map(id => ({ id, name: measure(id), says: values[id] }));
  const choices = [{ id: "", name: "Fixed amount" }, ...options];
  const basis = metricFields("Amount based on", choices, settings.value || "", forms.auraChoices(),
    v => set(o => { if (v) o.value = v; else for (const k of arithmetic) delete o[k]; }, rawAmount), target);
  const number = (label, key, min, value, max = 10000) => make("label", { class: "rule-field" }, label,
    make("input", { type: "number", min, max, value: settings[key] ?? value,
      oninput: e => set(o => { o[key] = Number(e.target.value); }, null, false, id + key) }));
  const formula = make("details", { class: "scale", open: !!settings.value },
    make("summary", {}, settings.value ? "Calculate from " + measure(settings.value) : "Use a calculated amount"),
    basis, settings.value ? make("div", { class: "parameters" }, number("Divide by","divide",1,1,1000),
      choice("Rounding", [["down","Down"],["up","Up"]], settings.round_up ? "up" : "down", v => set(o => { o.round_up = v === "up"; })),
      number("Then add","add",-10000,0), number("Minimum","minimum",0,0), number("Maximum","cap",1,10000)) : "");

  // A check belongs to one step. Later actions may still run if it fails.
  const check = metricFields("Check", [{ id: "", name: "Always" }, ...options], settings.check || "", forms.auraChoices(),
    v => set(o => {
      if (!v) {
        for (const k of ["check","op","threshold","instead"]) delete o[k];
        return;
      }
      if (isFlag(v) !== isFlag(o.check) || !o.check) {
        o.op = isFlag(v) ? "=" : ">=";
        o.threshold = 1;
      }
      o.check = v;
    }), target);
  const alternative = settings.instead != null;
  const label = settings.check && conditionWords(settings.check,settings.op,settings.threshold);
  const condition = make("details", { class:"scale", open:!!settings.check },
    make("summary", {}, label ? "If " + label : "Add a condition"),
    check, settings.check ? make("div", {class:"parameters"},
      presence(settings.check,settings.op,settings.threshold,v => set(o => o.threshold = v)) ??
        make("div",{class:"parameters"},segments("Compare", comparisons, settings.op, v => set(o => o.op = v)),
          number("Threshold","threshold",0,1,1000000)),
      segments("When true", [[false,"Only run then"],[true,"Change amount"]], alternative,
        v => set(o => { if (v) o.instead = 1; else delete o.instead; })),
      alternative ? number(quantity + " instead","instead",1,1) : "") : "");
  return make("div", {}, formula, condition);
}
