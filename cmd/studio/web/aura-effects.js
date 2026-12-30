import { changeRows } from "./focus.js";
import { make } from "./make.js";
import { picker } from "./picker.js";
import { formSection } from "./editor.js";

// An old saved aura didn't carry its links at all. Only new auras had
// a single optional seed. Never interpret an absent list as "delete all".
export function restoreStatus(saved, original) {
  const status = { ...original, ...saved };
  status.Effects = structuredClone(
    saved.Effects ?? original?.Effects ?? (saved.Effect ? [{ id: saved.Effect, n: saved.Strength }] : [])
  );
  delete status.Effect;
  delete status.Strength;
  return status;
}

// On explicit recovery merge independent strengths by effect ID. A conflict
// includes removal against an edit. Leave the original draft intact if the
// two versions disagree rather than quietly overwriting either association.
export function mergeEffects(before, draft, latest) {
  if (!before?.Effects || !draft.Effects || !latest) return latest?.Effects;
  const amounts = (rows) => new Map(rows.map(({ id, n }) => [id, n]));
  const initial = amounts(before.Effects),
    mine = amounts(draft.Effects),
    merged = amounts(latest.Effects);
  for (const id of new Set([...initial.keys(), ...mine.keys()])) {
    const old = initial.get(id),
      next = mine.get(id),
      saved = merged.get(id);
    if (next === old || next === saved) continue;
    if (latest.EffectsLocked || old !== saved) return null;
    if (next === undefined) merged.delete(id);
    else merged.set(id, next);
  }
  return [...merged].map(([id, n]) => ({ id, n }));
}

const nameOf = (options, id) => options.find((o) => o.id === id)?.name || id;
const label = (effect, options) => nameOf(options, effect.id) + " ×" + effect.n;

// Every selection is an association on this aura. Editing a shared effect
// requires a separate, explicit jump to its own tab and save controls.
export function auraEffects(status, options, { change, numeric, open }) {
  const { Effects: list, EffectsLocked: locked } = status;
  const spending = id => options.some(o => o.id === id && o.consumesOwnStacks);
  const exclusive = list.some(effect => spending(effect.id));
  const available = options.filter(o => !list.some(effect => effect.id === o.id) && (!o.consumesOwnStacks || !list.length));
  const set = (next) => change(status, "Effects", next, true);
  const resize = (next, i, field) => changeRows(() => set(next), ".aura-link", i, field, ".aura-effects > .picker > button");
  const note = (value) => make("p", { class: "quiet small" }, value);
  const button = (text, name, onclick) =>
    make("button", { type: "button", "aria-label": name, title: name, onclick }, text);
  const rows = list.map((effect, i) => {
    const name = nameOf(options, effect.id);
    const link = options.some((o) => o.id === effect.id)
      ? button("Open effect ↗", "Open " + name, () => open(effect.id))
      : null;
    if (locked) return make("div", { class: "row" }, make("strong", {}, label(effect, options)), link);
    const choices = options.filter((o) => o.id === effect.id || available.includes(o));
    const replace = (id) => {
      if (id !== effect.id) set(list.with(i, { ...effect, id }));
    };
    return make(
      "div",
      { class: "aura-link", "data-row": "aura-effect-" + i, role: "group", "aria-label": "Effect " + (i + 1) },
      picker("Effect", choices, effect.id, replace),
      spending(effect.id) ? note("Strength 1 · spends its own stacks") : numeric("Strength", effect, "n", 1, Math.max(99, effect.n)),
      link,
      button("Remove", "Remove " + name, () => resize(list.toSpliced(i, 1), i, ".picker > button"))
    );
  });
  const add =
    !locked && !exclusive && available.length
      ? picker("Add effect", [{ id: "", name: "Choose an effect" }, ...available], "", (id) => {
          if (id) resize([...list, { id, n: 1 }], list.length, 'input[type="number"]');
        })
      : null;
  const section = formSection(
    "Effects",
    status.Paired
      ? note("This aura shares its name with its effect. Each stack gives strength 1.")
      : note("Strength is per stack. Changing it here only affects this aura."),
    ...rows,
    add,
    locked && !status.Paired ? note("This mapping uses custom Lua. Edit the effects in the source file.") : null,
    status.Inline ? note("This aura also runs its own Lua hooks. They stay in the source file.") : null,
    make("div", { id: "effect-summary", class: "rule-summary", "aria-live": "polite" })
  );
  section.classList.add("aura-effects");
  return section;
}

// Show the author strengths immediately, even for effects without player
// wording. The trial separately evaluates the staged Lua against a real fight.
export function auraSummary(status, options) {
  const lines = status.Effects.map((effect) => {
    const text = options.find((o) => o.id === effect.id)?.says?.replaceAll("{n}", String(effect.n));
    return label(effect, options) + (text ? " · " + text : "");
  });
  if (status.Inline) lines.push("Custom Lua hooks");
  if (lines.length) return lines.join("\n");
  return status.Hidden
    ? "Marker only. Check it with Has aura or Status stacks in another rule."
    : "Add an effect or hide this marker from players.";
}
