// Cards and fragments use the same deeds. Their editors own different drafts,
// so each passes an edit callback for just its list of actions.
import { optionsFor, actionWords, hasAim } from "./action-fields.js";
import { argLabel, argOf, parametersOf, settingsOf, inWay, kindOf, newDeed, ranks, ranksIn, setArg, titleOf, wayOf } from "./deeds.js";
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
    group.does = (group.does ?? []).filter(d => d.name !== "stop");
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

const rankChoices = ranks.map(n => [n, String(n)]);

// Movement involves individual ranks, whereas area effects use a range.
export function actionText(kinds, deed, literal = false) {
  const template = wayOf(kinds, deed.name).says;
  if (kindOf(kinds, deed.name).ways[0].name === "push") return movementWords(deed, template, literal);
  const arg = kind => argOf(kinds, deed, kind);
  return actionWords(deed, template.replace("{ranks}", () => ranksIn(kinds, deed)), arg, literal);
}

// Keep legacy files untouched until the user edits this draw.
function editable(deed) {
  if (deed.name !== "set_up") return deed;
  return {name:"draw_bonus", args:[1, {filter:"attack", discount:deed.args[0]}]};
}

export function actionRows(kinds, forms, list, prefix, edit, when) {
  function row(original, at) {
    const deed = editable(original);
    const { label, asks, ways } = kindOf(kinds, deed.name);
    const title = titleOf(kinds, deed.name);
    const key = prefix + "-" + at;
    const move = at > 0 ? make("button", { type: "button", "aria-label": "Move up: " + title,
      onclick: () => edit(rows => rows.splice(at - 1, 0, ...rows.splice(at, 1))) }, "Move up") : "";
    const remove = make("button", { type: "button", "aria-label": "Remove: " + title,
      onclick: () => edit(rows => rows.splice(at, 1)) }, "Remove");
    const fields = ways[0].name === "push"
      ? movementFields(deed, key, when, hasAim(forms, when), next => edit(rows => { rows[at] = next; }))
      : parameters(deed, at, key, asks, ways);
    // Keep the controls for moving the entire action out of its parameters.
    return make("div", { class: "effect deed", role: "group", "aria-label": title },
      make("div", { class: "row" }, make("strong", { class: "title" }, label), move, remove),
      fields);
  }

  function parameters(deed, at, key, asks, ways) {
    ways = ways.filter(w => w.name !== "set_up");
    const controls = optionsFor(kinds, deed, forms, list, key, when, (change, redraw, typing) =>
      edit(rows => { rows[at] = change(editable(rows[at])); }, redraw, typing));
    const way = controls.way ?? (ways.length > 1 ? redrawn(key + "-way", update =>
      choice(asks, ways.map(w => [w.name, w.label, waysHelp[w.name]]), deed.name, update),
      (rows, name) => {
        const before = editable(rows[at]), next = inWay(kinds, before, name);
        if (settingsOf(before)) next.args.push(settingsOf(before));
        rows[at] = next;
      }) : "");
    const args = wayOf(kinds, deed.name).args.map((arg, i) => {
      const id = key + "-" + i;
      const value = parametersOf(deed)[i];
      const set = (rows, v) => {
        rows[at] = editable(rows[at]);
        setArg(kinds, rows[at], i, v);
      };
      if (arg.kind === "card") return picker("Card", forms.cards(), value, v => edit(rows => set(rows,v)));
      if (arg.kind === "damage_type") return choice("Damage type", [["","Physical","Ordinary damage."],["fire","Fire","Triggers fire reactions."],["poison","Poison","Triggers poison reactions."],["true","True","Ignores damage reduction."]], value === "physical" ? "" : value ?? "", v => edit(rows => set(rows,v || null)));
      if (arg.kind === "rank") return redrawn(id, update => segments(argLabel(arg), rankChoices, value, update), set);
      if (arg.kind === "aura") return picker(argLabel(arg), forms.auraChoices(), value, v => edit(rows => set(rows, v), false));
      if (arg.kind === "term") return choice("Lasts", forms.termChoices(value), value ?? "",
        v => edit(rows => set(rows, /^\d+$/.test(v) ? Number(v) : v || null), false));
      const label = settingsOf(deed)?.value && arg.scale ? "Multiply by" : argLabel(arg);
      return amount(label, arg.optional, value, id, (v, typing) => edit(rows => set(rows, v), false, typing ? id : ""));
    });
    return make("div", {class:"action-fields"}, make("div", { class: "parameters" }, way, ...args, ...controls.extra), controls.calc);
  }

  // Changing a range can move its other end. Restore keyboard focus after
  // updating both fields, including inside a particular fragment.
  function redrawn(id, render, set) {
    const field = render(value => {
      edit(rows => set(rows, value));
      document.getElementById(id)?.querySelector("button, input:checked")?.focus();
    });
    field.id = id;
    return field;
  }
  const allowed = ({ ways: [first] }) => {
    switch (first.name) {
      case "end_turn": return !when;
      case "stop": return forms.hooks[when]?.Stop && !list.some(d => d.name === "stop");
      case "spill": return when === "on_kill";
      case "damage_beside": return when === "on_hit";
      case "damage_behind": return false; // available through Who to
      default: return true;
    }
  };
  const add = deedPicker("Add action", kinds.filter(allowed), way => edit(rows => {
    const fallback = { damage:"damage_all", apply:"gain" }[way.name];
    const next = newDeed(!hasAim(forms, when) && fallback ? wayOf(kinds, fallback) : way);
    if (!hasAim(forms, when) && next.name === "delay") next.args.push({target:"all"});
    if (next.name === "apply") next.args.push({target:"selected"});
    if (next.name === "add_to_hand") next.args[0] = forms.cards()[0]?.id ?? "";
    rows.push(next);
  }));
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
      input.focus();
      update(n, false);
    } }, n));
  }
  return make("div", { class: "box" }, make("label", { for: id }, label), make("div", { class: "amount-input" }, input, button, panel));
}
