// Display old and new movement calls through the same controls. Reading a
// card never rewrites it, including the special targeting on step_past().
import { make } from "./make.js";
import { segments } from "./picker.js";

const exception = "allow_immobilized";
// The old drag shortcut moves all the way to the front.
function settings({ name, args }, farthest) {
  const legacy = { push_one: 1, pull_one: 1, drag: farthest };
  const [a, b] = args.filter(v => typeof v === "number");
  const pass = name === "step_past";
  return {
    mode: name === "swap" || pass ? "swap" : "move",
    direction: ["pull", "pull_one", "drag"].includes(name) ? "pull" : "push",
    distance: legacy[name] ?? a ?? 2,
    first: b ? a : "target", second: b ?? a ?? 1,
    pass, allow: args.includes(exception),
  };
}

// Fixed ranks have no ordering. If the two choices meet, put the other
// endpoint in the newly free rank so a self-swap can never be saved.
function changed(current, key, value) {
  const next = { ...current, [key]: value };
  if (key === "mode") {
    next.first = "target";
    next.second = 1;
    next.distance = 2;
    next.pass = false;
  }
  if (next.first === next.second) {
    if (key === "first") next.second = current.first === "target" ? (value === 1 ? 2 : 1) : current.first;
    else next.first = current.second;
  }
  const { mode, direction, distance, first, second, pass, allow } = next;
  const args = allow ? [exception] : [];
  if (mode === "move") {
    const defaultPush = direction === "push" && distance === 2 && !allow;
    return { name: direction, args: defaultPush ? [] : [distance, ...args] };
  }
  if (first === "target" && second === 1 && pass) return { name: "step_past", args };
  return { name: "swap", args: first === "target" ? [second, ...args] : [first, second, ...args] };
}

// A pair of places is different from a continuous range. Insert each
// endpoint in the wording and describe the exception only when selected.
export function movementWords(deed, template, literal) {
  // The original two-rank push uses a card placeholder. Fragments have
  // plain text, so spell out the distance for them even for that call.
  if (!literal && deed.name === "push" && !deed.args.length) return template;
  const { distance, first, second, allow } = settings(deed);
  const pair = first === "target" ? "the target with the enemy in rank " + second :
    `the enemies in ranks ${first} and ${second}`;
  const words = template.replace("{pair}", pair).replace(/\{push\}|\{pull\}/, distance + (distance === 1 ? " rank" : " ranks"));
  return allow ? words.replace(/\.$/, " even if Immobilized.") : words;
}

function help({ mode, direction, distance, first, pass }, when, aim, lastRank) {
  if ((mode === "move" || first === "target") && !aim) {
    return "This trigger has no target. Swap two fixed ranks or choose a trigger that involves an enemy.";
  }
  if (mode === "move") {
    if (direction === "push") return "Stops at rank " + lastRank + ". Landing on another enemy causes a collision.";
    return distance === lastRank - 1 ? "Brings the target to rank 1." : "Stops at rank 1. Pulls don’t cause collisions.";
  }
  if (pass) return "You must be able to move. Choose an enemy behind rank 1. Damage and auras follow that enemy after the swap.";
  if (first !== "target") return "No target needed. Both ranks must be occupied.";
  return when ? "Swaps the enemy involved in this trigger with the occupant of the chosen rank." :
    "Choose the target when you play the card. Both ranks must be occupied.";
}

export function movementFields(deed, id, when, aim, rankOptions, replace) {
  const distances = rankOptions.slice(0, -1);
  const current = settings(deed, distances.length);
  const { mode, first, second, pass } = current;
  function set(key, value) {
    replace(changed(current, key, value));
    const field = document.getElementById(id + "-" + key);
    field?.querySelector("input:checked, input[type=checkbox]")?.focus();
  }
  function options(key, label, choices) {
    const field = segments(label, choices, current[key], v => set(key, v));
    field.id = id + "-" + key;
    return field;
  }
  const check = (key, label) => make("label", { id: id + "-" + key },
    make("input", { type: "checkbox", checked: current[key], onchange: e => set(key, e.target.checked) }), label);

  const moving = mode === "move";
  return make("div", { class: "movement" },
    make("div", { class: "parameters" },
      options("mode", "Movement", [["move", "Move"], ["swap", "Swap"]]),
      moving ? options("direction", "Direction", [["push", "Back"], ["pull", "Forward"]]) :
        options("first", "Swap", [["target", "Target"], ...rankOptions]),
      moving ? options("distance", "Ranks", distances) : options("second", "With rank", rankOptions)),
    make("p", { class: "small quiet" }, help(current, when, aim, rankOptions.length)),
    make("div", { class: "row" }, check("allow", "Allow moving Immobilized enemies"),
      (!when || pass) && !moving && first === "target" && second === 1 ? check("pass", "Requires player movement") : null));
}
