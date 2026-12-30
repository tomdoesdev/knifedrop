// Cards and fragments use the same deeds. Their editors own different drafts,
// so each passes an edit callback for just its list of actions.
import { focusField } from "./focus.js";
import { optionsFor, actionWords, hasAim } from "./action-fields.js";
import { argLabel, argOf, parametersOf, settingsOf, inWay, kindOf, newDeed, ranksIn, setArg, titleOf, wayOf } from "./deeds.js";
import { movementFields, movementWords } from "./movement.js";
import { waysHelp } from "./hints.js";
import { make } from "./make.js";
import { choice, deedPicker, picker, place, segments } from "./picker.js";

// Both editors use the hooks returned by the loader. Keep compatible actions
// across trigger changes and add the one required action for an interceptor.
export function switchTrigger(state, group, when) {
  const hook = state.hooks[when];
  group.when = when;
  if (hook.Modifier) {
    group.does = [];
    if (!amounts(state, when).some(form => form.Key === group.answer?.Key)) group.answer = { Key: "fixed", Number: 1 };
  } else {
    delete group.answer;
    group.does = (group.does ?? []).filter(d => d.name !== "stop" && hook.Actions.includes(d.name));
    if (hook.Stop) group.does.unshift({ name: "stop", args: [] });
  }
  return group;
}

function amounts(state, when) {
  return state.modifiers.filter(form => state.hooks[when].Size || !form.Size);
}

// Only send the selected arithmetic form and number. Lua stays on the server.
export function modifierFields(state, { when, answer }, update) {
  const forms = amounts(state, when);
  const selected = forms.find(form => form.Key === answer.Key);
  return make("div", { class: "row" },
    choice("Amount based on", forms.map(form => [form.Key, form.Label]), answer.Key, key => update({ Key: key, Number: 1 })),
    selected.Prompt ? make("label", { class: "rule-field" }, make("span", {}, selected.Prompt),
      make("input", { type: "number", min: answer.Key === "fixed" ? 0 : 1, max: 10000, value: answer.Number,
        onchange: event => update({ ...answer, Number: Number(event.target.value) }) })) : "");
}

const damageHints = { physical: "Ordinary damage.", fire: "Triggers fire reactions.", poison: "Triggers poison reactions.", true: "Ignores damage reduction." };

// Movement involves individual ranks, whereas area effects use a range.
export function actionText(kinds, deed, auras, literal = false) {
  const template = wayOf(kinds, deed.name).says;
  if (kindOf(kinds, deed.name).ways[0].name === "push") return movementWords(deed, template, literal);
  const arg = kind => argOf(kinds, deed, kind);
  if (auras.some(a => a.hidden && a.id === arg("aura"))) return "";
  return actionWords(deed, template.replace("{ranks}", () => ranksIn(kinds, deed)), arg, literal, auras);
}

// Keep legacy files untouched until the user edits this draw.
function editable(deed) {
  if (deed.name !== "set_up") return deed;
  return {name:"draw_bonus", args:[1, {filter:"attack", discount:deed.args[0]}]};
}

export function actionRows(kinds, forms, list, prefix, edit, when) {
  const hook = when ? forms.hooks[when] : forms.options.Use;
  const items = { card: forms.cards, effect: forms.effects, negative_card: forms.negatives, enchantment: forms.enchantments, aura: forms.auraChoices };

  // An insertion, move or removal changes indices. Pick the destination
  // after the owner has redrawn its draft, including a fragment or bonus.
  const rowID = at => "action-" + prefix + "-" + at;
  function focusRow(at) {
    const group = document.getElementById(rowID(at)) ?? document.getElementById(rowID(at - 1));
    if (!group) return focusField(document.getElementById("add-" + prefix)?.querySelector("button"));
    const field = group.querySelector('[data-field="Aura"]') ??
      group.querySelector('.parameters input[type=number], .movement input:checked') ??
      group.querySelector(".parameters .picker > button, .movement input") ?? group;
    focusField(field, group);
  }

  // Detail IDs include the list index. Apply the same permutation to
  // the open panels so moving an action doesn't expand its neighbour.
  function rearrange(at, apply) {
    const panels = i => [...document.getElementById(rowID(i)).querySelectorAll("details.scale")];
    const open = list.map((_, i) => panels(i).map(detail => detail.open));
    apply(open);
    edit(apply);
    open.forEach((states, i) => panels(i).forEach((detail, j) => { detail.open = states[j]; }));
    focusRow(at);
  }

  function row(original, at) {
    const deed = editable(original);
    const { label, asks, ways } = kindOf(kinds, deed.name);
    const title = titleOf(kinds, deed.name);
    const key = prefix + "-" + at;
    const move = at > 0 ? make("button", { type: "button", "aria-label": "Move up: " + title,
      "data-refocus": true, onclick: () => rearrange(at - 1, rows => rows.splice(at - 1, 0, ...rows.splice(at, 1))) }, "Move up") : "";
    const remove = make("button", { type: "button", "aria-label": "Remove: " + title,
      "data-refocus": true, onclick: () => rearrange(at, rows => rows.splice(at, 1)) }, "Remove");
    const fields = ways[0].name === "push"
      ? movementFields(deed, key, when, hook.Target, forms.options.rankChoices, next => edit(rows => { rows[at] = next; }))
      : parameters(deed, at, key, asks, ways);
    // Keep the controls for moving the entire action out of its parameters.
    return make("div", { class: "effect deed", role: "group", "aria-label": title, id: rowID(at), "data-row": rowID(at), tabindex: -1 },
      make("div", { class: "row" }, make("strong", { class: "title" }, label), move, remove),
      fields);
  }

  function parameters(deed, at, key, asks, ways) {
    ways = ways.filter(w => w.name !== "set_up");
    const controls = optionsFor(kinds, deed, forms, list, key, when, (change, redraw, typing) =>
      edit(rows => { rows[at] = change(editable(rows[at])); }, redraw, typing));
    const way = controls.way ?? (ways.length > 1 ?
      choice(asks, ways.map(w => [w.name, w.label, waysHelp[w.name]]), deed.name, name => edit(rows => {
        const before = editable(rows[at]), next = inWay(kinds, before, name);
        if (settingsOf(before)) next.args.push(settingsOf(before));
        rows[at] = next;
      })) : "");
    const args = wayOf(kinds, deed.name).args.map((arg, i) => {
      const id = key + "-" + i;
      const value = parametersOf(deed)[i];
      const set = (rows, v) => {
        rows[at] = editable(rows[at]);
        setArg(kinds, rows[at], i, v);
      };
      if (items[arg.kind]) return picker(argLabel(arg), items[arg.kind](), value, v => edit(rows => set(rows, v), arg.kind === "aura"));
      if (arg.kind === "damage_type") {
        const types = forms.options.Damage.map(type => [type, type[0].toUpperCase() + type.slice(1), damageHints[type]]);
        return choice("Damage type", types, value ?? "physical", v => edit(rows => set(rows, v === "physical" ? null : v)));
      }
      if (arg.kind === "rank") return segments(argLabel(arg), forms.options.rankChoices, value, v => edit(rows => set(rows, v)));
      if (arg.kind === "term") return choice("Lasts", forms.termChoices(value), value ?? "",
        v => edit(rows => set(rows, /^\d+$/.test(v) ? Number(v) : v || null), false));
      const label = settingsOf(deed)?.value && arg.scale ? "Multiply by" : argLabel(arg);
      return amount(label, arg.optional, value, id, (v, typing) => edit(rows => set(rows, v), false, typing ? id : ""));
    });
    return make("div", {class:"action-fields"}, make("div", { class: "parameters" }, way, ...args, ...controls.extra), controls.calc);
  }

  // The engine supplies owner and trigger constraints. The editor only
  // suppresses a second copy of the required cancellation marker.
  const allowed = ({ ways: [first] }) => hook.Actions.includes(first.name) &&
    !(first.name === "stop" && list.some(d => d.name === "stop"));
  function append(way) {
    const at = list.length;
    const fallback = { damage:"damage_all", apply:"gain" }[way.name];
    const selected = !hook.Target && fallback ? wayOf(kinds, fallback) : way;
    const next = newDeed(selected);
    selected.args.forEach((arg,i) => {
      if (!items[arg.kind]) return;
      const choices = items[arg.kind]();
      const starter = arg.kind === "aura" && choices.find(c => c.id === "vulnerability");
      next.args[i] = starter?.id ?? choices[0]?.id ?? "";
    });
    if (!hasAim(forms, when) && next.name === "delay") next.args.push({target:"all"});
    if (next.name === "enchant" && when) next.args.push({dice:"lowest"});
    if (next.name === "apply") next.args.push({target:"selected"});
    edit(rows => rows.push(next));
    focusRow(at);
  }
  const add = deedPicker("Add action", kinds.filter(allowed), append);
  add.id = "add-" + prefix;
  add.dataset.refocus = "";
  return [...list.map(row), add];
}

// Unset optional arguments use the game default. Presets are shortcuts,
// leaving every integer available to type directly.
function amount(label, optional, value, id, update) {
  const input = make("input", { id, type: "number", min: 0, step: 1, value: value ?? "",
    placeholder: optional ? "1" : undefined,
    oninput: e => update(e.target.value === "" ? null : Number(e.target.value), true) });
  const button = make("button", { type: "button", "aria-label": label + " presets" }, "▾");
  const panel = make("div", { popover: "auto", class: "amount-presets" });
  button.popoverTargetElement = panel;
  panel.addEventListener("toggle", e => { if (e.newState === "open") place(panel, button); });
  for (const n of [1, 2, 3, 5, 10, 15, 20]) {
    panel.append(make("button", { type: "button", onclick: () => {
      input.value = n;
      panel.hidePopover();
      focusField(input);
      update(n, false);
    } }, n));
  }
  return make("div", { class: "box" }, make("label", { for: id }, label), make("div", { class: "amount-input" }, input, button, panel));
}
