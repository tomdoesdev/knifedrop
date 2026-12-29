// A list you can search. Each choice has an id,
// a name, what it says about itself, and the group it's in. It can have a picture too.
import { deedsHelp } from "./hints.js";
import { editFrom, reveal } from "./focus.js";
import { make } from "./make.js";

let pickers = 0;

// Keep the game's spelling in saved content while accepting either
// spelling in both the effect library and the status menus.
export const searchText = text => text.toLowerCase().replaceAll("immobilis","immobiliz");

// The same status should be recognizable in the card, effect and trial
// pickers. Build a fresh icon for the menu and the selected value.
export function statusChoice({ id, name, says, hidden }) {
  if (hidden) return { id, name: name + " · Hidden", says: says || "Hidden from players" };
  return { id, name, says, picture: () => make("span", { class: "icon",
    style: `--shape:url(/pictures/coins/${id});--dark:currentColor;--light:currentColor` }) };
}

// Most forms only need a value and a caption. Normalize numbers here so
// ranks, durations and optional defaults keep their existing string keys.
export function choice(label, pairs, value, choose) {
  return picker(label, pairs.map(([id, name, says]) => ({ id: String(id), name, says })), String(value), choose);
}

// A role changes how rules match the action, independently of movement.
// Untagged auras have no inferred role, so Neutral clears the saved value.
export function combatRole(value, update, aura = false) {
  return segments("Combat role", [
    ...(aura ? [] : [["", "Auto", "Use the actions to determine the role. A swap alone is neutral."]]),
    [aura ? "" : "neutral", "Neutral", "Matches neither role."],
    ["offensive", "Offensive", "Matches offensive checks."],
    ["defensive", "Defensive", "Matches defensive checks."],
    ["both", "Both", "Matches either check, once per trigger."],
  ], aura && value === "neutral" ? "" : value || "", update);
}

// A card and a fragment start with the same action and can then change its target.
export function deedPicker(label, kinds, add) {
  const choices = kinds.map(({ label: name, ways }, i) => ({
    id: String(i), name, says: deedsHelp[ways[0].name], search: ways.map(way => way.label).join(" "),
  }));
  return picker(label, [{ id: "", name: "Choose an action" }, ...choices], "", id => {
    if (id) add(kinds[id].ways[0]);
  });
}

// Short ordered sets stay visible. Native radios provide arrow keys, a
// single tab stop and an accessible selected state without a second menu.
export function segments(label, options, value, choose, focusKey) {
  const name = `group-${++pickers}`;
  return make("fieldset", { class: "segments" }, make("legend", {}, label),
    make("div", {}, ...options.map(([id, text, hint]) =>
      make("label", { title: hint }, make("input", {
        type: "radio", name, value: id, checked: id === value, "data-field": label + ":" + id, "aria-description": hint,
        id: focusKey && focusKey + "-" + id,
        onchange: () => choose(id),
      }), text))));
}

export function picker(label, choices, value, choose) {
  const id = `picker-${++pickers}`;
  const chosen = make("span", { id: `${id}-chosen`, class: "chosen" });
  const button = make("button", { type: "button", "aria-expanded": "false", "aria-haspopup": "listbox", "data-field": label, "aria-labelledby": `${id}-label ${id}-chosen` }, chosen);
  const search = searchInput("Search: " + label, "Search by name or what it does");
  const { list, filter } = suggestions(label, search, () => choices, () => value, pick, close);
  const panel = make("div", { class: "panel", popover: "auto" }, search, list);
  search.addEventListener("input", filter);

  function show(id) {
    const choice = choices.find((c) => c.id === id);
    chosen.replaceChildren(choice?.picture?.() ?? "", choice?.name ?? id);
  }

  // Escape and Tab return to this exact trigger. Outside clicks and
  // delayed close notifications must leave a newly focused control alone.
  function close() {
    panel.hidePopover();
    button.focus({preventScroll:true});
  }

  function pick(choice) {
    value = choice.id;
    show(value);
    close();
    editFrom(button, () => choose(value));
  }

  button.popoverTargetElement = panel;
  button.addEventListener("keydown", event => {
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
    event.preventDefault();
    button.click();
  });
  // Clear the last query before the popup becomes interactive. The toggle
  // event can arrive after the user has already started typing.
  panel.addEventListener("beforetoggle", event => {
    if (event.newState === "open") search.value = "";
  });
  panel.addEventListener("toggle", (event) => {
    button.setAttribute("aria-expanded", String(event.newState === "open"));
    search.setAttribute("aria-expanded", String(event.newState === "open"));
    if (event.newState !== "open" || !panel.matches(":popover-open")) return;
    place(panel, button);
    filter();
    search.focus({preventScroll:true});
  });
  show(value);
  return make("div", { class: "box picker" }, make("label", { id: `${id}-label` }, label), button, panel);
}

function searchInput(label, placeholder) {
  return make("input", {
    type: "text", role: "combobox", placeholder, autocomplete: "off", spellcheck: "false",
    "aria-label": label, "aria-expanded": "false", "aria-autocomplete": "list",
  });
}

// The popup and the inline tag field share matching, highlighting and keys.
function suggestions(label, search, choices, current, pick, close) {
  const id = "options-" + ++pickers;
  const list = make("ul", { id, role: "listbox", "aria-label": label });
  search.setAttribute("aria-controls", id);
  let shown = [];
  let at = 0;

  function filter() {
    shown = matching(choices(), search.value);
    at = Math.max(0, search.value ? 0 : shown.findIndex((c) => c.id === current()));
    list.replaceChildren(...rows());
    if (shown.length === 0) list.append(make("li", { class: "quiet none", role: "presentation" }, "Nothing matches that."));
    mark();
  }

  // rows is every choice, with a heading before each group.
  function rows() {
    return shown.flatMap((choice, i) => {
      const row = make("li", { id: `${id}-${i}`, role: "option", onclick: () => pick(choice), onmousemove: () => { if (at !== i) { at = i; mark(false); } } },
        choice.picture ? make("span", { class: "picture" }, choice.picture()) : "", make("span", {}, make("b", {}, choice.name), make("span", { class: "quiet small says" }, choice.note, choice.says)));
      const starts = choice.group && choice.group !== shown[i - 1]?.group;
      return starts ? [make("li", { class: "group quiet small", role: "presentation" }, choice.group), row] : [row];
    });
  }

  // mark shows which one Enter would choose.
  function mark(scroll = true) {
    for (const row of list.querySelectorAll("[role=option]")) row.setAttribute("aria-selected", String(row.id === `${id}-${at}`));
    const row = document.getElementById(`${id}-${at}`);
    if (row) search.setAttribute("aria-activedescendant", row.id);
    else search.removeAttribute("aria-activedescendant");
    if (row && scroll) reveal(list, row);
  }

  const keys = {
    ArrowDown: () => { at = Math.min(at + 1, shown.length - 1); mark(); },
    ArrowUp: () => { at = Math.max(at - 1, 0); mark(); },
    Enter: () => { if (shown[at]) pick(shown[at]); },
    Tab: close, Escape: close,
  };
  search.addEventListener("keydown", (event) => {
    if (search.getAttribute("aria-expanded") === "false" || event.isComposing || !Object.hasOwn(keys, event.key)) return;
    if (event.key !== "Tab") event.preventDefault();
    keys[event.key]();
  });
  return { list, filter };
}

// Keep the input mounted so the next tag can be typed without another click.
// The display follows entry order. The draft keeps the game's keyword order.
export function tagPicker(label, choices, values, clashes, update, create) {
  const selected = new Set(values);
  const byID = new Map(choices.map(c => [c.id, c]));
  const search = searchInput(label, create ? "Find or create a tag…" : "Type to add a keyword…");
  const { list, filter } = suggestions(label, search, available, () => null, add, close);
  const panel = make("div", { class: "panel keyword-options", hidden: true }, list);
  const field = make("div", { class: "keywords" }, search);
  const live = make("span", { class: "visually-hidden", role: "status" });

  function available() {
    // Card keywords have a fixed vocabulary. Definition tags may also
    // offer a new ID, normalized by the authoring form.
    if (create) {
      const proposed = create(search.value);
      if (proposed && selected.has(proposed.id)) return [];
      const rest = choices.filter(c => !selected.has(c.id) && c.id !== proposed?.id);
      if (!proposed) return rest;
      return [{ ...(byID.get(proposed.id) ?? proposed), search: search.value }, ...rest];
    }
    return choices.filter(c => !selected.has(c.id)).map(c => {
      const old = clashes[c.id];
      // Searching for a tag already on the card must not offer its opposite.
      return selected.has(old) ? { ...c, note: "Replaces " + byID.get(old).name + ". " } : c;
    });
  }

  function render() {
    field.querySelectorAll("button").forEach(tag => tag.remove());
    for (const id of selected) {
      const tag = byID.get(id);
      if (!tag) continue;
      search.before(make("button", {
        type: "button", title: tag.says, "aria-label": "Remove " + tag.name, onclick: () => remove(id),
      }, tag.name, make("span", { "aria-hidden": "true" }, "×")));
    }
  }

  function changed(message) {
    render();
    close();
    live.textContent = message;
    if (create) editFrom(search, () => update([...selected]));
    else update(choices.filter(c => selected.has(c.id)).map(c => c.id));
    search.focus({preventScroll:true});
    reveal(field.closest("#form"),search);
  }

  function add(tag) {
    if (create) byID.set(tag.id, tag);
    const old = clashes[tag.id];
    const replaced = selected.delete(old);
    selected.add(tag.id);
    changed(replaced ? tag.name + " replaced " + byID.get(old).name : "Added " + tag.name);
  }

  function remove(id) {
    selected.delete(id);
    changed("Removed " + byID.get(id).name);
  }

  function open() {
    panel.hidden = false;
    search.setAttribute("aria-expanded", "true");
    filter();
  }

  function close() {
    panel.hidden = true;
    search.value = "";
    search.setAttribute("aria-expanded", "false");
    search.removeAttribute("aria-activedescendant");
  }

  // Keep focus in the text box until the suggestion receives its click.
  panel.addEventListener("mousedown", e => e.preventDefault());
  field.addEventListener("click", e => {
    if (e.target === field || e.target === search) { search.focus(); open(); }
  });
  search.addEventListener("input", open);
  search.addEventListener("blur", close);
  search.addEventListener("keydown", e => {
    if (e.isComposing || e.defaultPrevented) return;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); open(); }
    if (e.key === "Backspace" && !e.repeat && !search.value && selected.size) remove([...selected].at(-1));
  });
  render();
  return make("div", { class: "keyword-field" }, field, panel, live);
}

// matching puts names before descriptions, so "bleeding" finds Bleeding first. Without a
// search, it's everything in the order it came.
function matching(choices, text) {
  const words = searchText(text).split(/\s+/).filter(Boolean);
  if (words.length === 0) return choices;
  const has = (where) => words.every((word) => searchText(where).includes(word));
  // Prefer an exact label such as "Has aura" over "Has defensive aura",
  // independent of the order in which the engine returned the choices.
  const exact = [], named = [], others = [];
  const query = searchText(text).trim();
  for (const c of choices) {
    if (searchText(c.name) === query) exact.push(c);
    else if (has(c.name)) named.push(c);
    else if (has(`${c.name} ${c.id} ${c.says ?? ""} ${c.group ?? ""} ${c.search ?? ""}`)) others.push(c);
  }
  return [...exact, ...named, ...others].map((choice) => ({ ...choice, group: "" }));
}

// place puts the panel under its button, or above if there's more room there.
export function place(panel, button) {
  const { left, top, bottom } = button.getBoundingClientRect();
  const gap = 4;
  const below = innerHeight - bottom;
  const up = below < 280 && top > below;
  panel.style.maxHeight = `${Math.min(420, (up ? top : below) - 2 * gap)}px`;
  panel.style.left = `${Math.max(gap, Math.min(left, innerWidth - panel.offsetWidth - gap))}px`;
  panel.style.top = up ? "auto" : `${bottom + gap}px`;
  panel.style.bottom = up ? `${innerHeight - top + gap}px` : "auto";
}
