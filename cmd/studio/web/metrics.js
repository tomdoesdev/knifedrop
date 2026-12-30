// A single subject picker serves both arithmetic and comparisons. Keeping
// statuses in a second menu avoids listing each one for every possible rank.
import { make } from "./make.js";
import { choice, picker, segments } from "./picker.js";
import { comparisons, conditionWords, measure } from "./rule-text.js";
import { values } from "./hints.js";

const sources = {
  has_aura_tag: ["Has aura tag", "At least one active aura carries this tag."],
  has_effect_tag: ["Has effect tag", "An active aura grants a matching effect to this holder."],
  aura_tag_stacks: ["Tagged aura stacks", "Sum the active stacks of matching auras."],
  effect_tag_strength: ["Tagged effect strength", "Sum each matching effect’s strength multiplied by its aura’s stacks."],
  has: ["Has aura", "Check whether you, the target, any enemy or all targets have a status."],
  offensive: ["Has offensive aura", "Check for any aura marked Offensive or Both."],
  defensive: ["Has defensive aura", "Check for any aura marked Defensive or Both."],
  stacks: ["Status stacks", "Count a status on a combatant or across all enemies."],
  lost: ["Health lost by rank", "Count actual health lost this turn by the current occupant."],
  health: ["Health by rank", "Read the current occupant’s remaining health."],
};
const holders = {
  you: ["You", "Check the player."],
  target: ["Selected enemy", "Check the enemy this action or trigger is about."],
  any: ["Any enemy", "At least one enemy in the line must have the aura."],
  all: ["Every enemy", "All targets in the line must have the aura. Waiting enemies do not count."],
};

export const available = (keys, key) => keys.includes(key) ||
  (key.includes(":") && (key.split(":")[1] !== "target" || keys.includes("target_health")));

// Subject and status requirements come from the same metric definitions
// that validate Lua. Here we supply labels and preserve valid selections.
export function metricFields(label, choices, current, auras, update, target, metrics, tags) {
  const [kind, who, id] = current.split(":");
  const subjects = k => metrics[k].Subjects.filter(key => target || key !== "target");
  // Keep a reference to a now-empty category editable. Its membership
  // may change independently of this rule, including in another tab.
  const tagNames = k => {
    const type = metrics[k].Tag;
    const names = tags?.[type] ?? [];
    return type && metrics[kind]?.Tag === type && id && !names.includes(id) ? [id, ...names] : names;
  };
  const options = Object.keys(metrics).filter(k => metrics[k].Tag ? tagNames(k).length : !metrics[k].Aura || auras.length).map(k => {
    const [name, says] = sources[k] ?? [measure(k)];
    return { id: k + ":", name, says, group: "By subject" };
  });
  const basis = picker(label, [...choices, ...options], who ? kind + ":" : current, key => {
    if (!key.endsWith(":")) return update(key);
    const measure = key.slice(0, -1);
    const allowed = subjects(measure);
    const subject = allowed.includes(who) ? who : target && allowed.includes("you") ? "target" : allowed[0];
    if (metrics[measure].Tag) {
      const names = tagNames(measure);
      return update(key + subject + ":" + (names.includes(id) ? id : names[0]));
    }
    // Preserve the starter examples when the workspace contains them.
    const initial = measure === "has" ? "burning" : "bleeding";
    const aura = metrics[measure].Aura ? ":" + (auras.find(a => a.id === id)?.id ?? auras.find(a => a.id === initial)?.id ?? auras[0].id) : "";
    update(key + subject + aura);
  });
  if (!who) return basis;
  const scope = subjects(kind).map(key => {
    if (key === "all" && !isFlag(current)) return [key, "All enemies", "Sum across the enemy line."];
    return [key, ...(holders[key] ?? ["Rank " + key, "Use the occupant of this rank."])];
  });
  const tag = metrics[kind].Tag;
  const pickID = next => update(kind + ":" + who + ":" + next);
  const detail = tag ? choice(tag === "effect" ? "Effect tag" : "Aura tag", tagNames(kind).map(name => [name, name]), id, pickID) :
    id ? picker(kind === "has" ? "Aura" : "Count status", auras, id, pickID) : "";
  return make("div", { class: "metric-fields" }, basis,
    choice(isFlag(current) ? "Who" : "Whose", scope, who, next => update([kind, next, id].filter(Boolean).join(":"))),
    detail);
}

export const isFlag = value => /^(has:|has_aura_tag:|has_effect_tag:|offensive:|defensive:|is_attack$|is_defensive$)/.test(value);

// Presence is a yes/no question. Preserve custom numeric comparisons
// when opening a hand-written condition that uses the same fact.
export function presence(value, op, n, update) {
  if (!isFlag(value) || op !== "=" || ![0,1].includes(n)) return null;
  return segments("Is this true?", [[1,"Yes"],[0,"No"]], n, update);
}

const arithmetic = ["value","divide","round_up","add","minimum","cap"];

// Flat amounts stay a single field. Advanced arithmetic appears only when
// a designer chooses a variable, and the original amount becomes its factor.
export function scaling(when, target, settings, forms, set, rawAmount, id, quantity) {
  const keys = (when ? forms.hooks[when] : forms.options.Use).Values;
  const options = keys.map(id => ({ id, name: measure(id), says: values[id] }));
  const choices = [{ id: "", name: "Fixed amount" }, ...options];
  const basis = metricFields("Amount based on", choices, settings.value || "", forms.auraChoices(),
    v => set(o => { if (v) o.value = v; else for (const k of arithmetic) delete o[k]; }, rawAmount), target, forms.options.Metrics, forms.tags);
  const number = (label, key, min, value, max = 10000) => make("label", { class: "rule-field" }, label,
    make("input", { type: "number", min, max, value: settings[key] ?? value,
      oninput: e => set(o => { o[key] = Number(e.target.value); }, null, false, id + key) }));
  const formula = make("details", { class: "scale", id: id + "-formula", "data-row": id + "-formula", open: !!settings.value },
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
    }), target, forms.options.Metrics, forms.tags);
  const alternative = settings.instead != null;
  const label = settings.check && conditionWords(settings.check,settings.op,settings.threshold);
  const condition = make("details", { class:"scale", id: id + "-check", "data-row": id + "-check", open:!!settings.check },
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
