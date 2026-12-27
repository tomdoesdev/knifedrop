// A list you can search, for when there are too many choices for a menu. Each choice has an id,
// a name, what it says about itself, and the group it's in. It can have a picture too.
import { make } from "./make.js";

let pickers = 0;

export function picker(label, choices, value, choose) {
  const id = `picker-${++pickers}`;
  const chosen = make("span", { id: `${id}-chosen`, class: "chosen" });
  const button = make("button", { type: "button", "aria-haspopup": "listbox", "aria-labelledby": `${id}-label ${id}-chosen` }, chosen);
  const list = make("ul", { id: `${id}-list`, role: "listbox", "aria-label": label });
  const search = make("input", {
    type: "text", role: "combobox", placeholder: "Search by name or what it does", autocomplete: "off",
    "aria-label": `Search: ${label}`, "aria-expanded": "true", "aria-controls": list.id, "aria-autocomplete": "list",
  });
  const panel = make("div", { class: "panel", popover: "auto" }, search, list);
  let shown = [];
  let at = 0;

  function show(id) {
    const choice = choices.find((c) => c.id === id);
    chosen.replaceChildren(choice.picture?.() ?? "", choice.name);
  }

  function filter() {
    shown = matching(choices, search.value);
    at = Math.max(0, search.value ? 0 : shown.findIndex((c) => c.id === value));
    list.replaceChildren(...rows());
    if (shown.length === 0) list.append(make("li", { class: "quiet none", role: "presentation" }, "Nothing matches that."));
    mark();
  }

  // rows is every choice, with a heading before each group.
  function rows() {
    return shown.flatMap((choice, i) => {
      const row = make("li", { id: `${id}-${i}`, role: "option", onclick: () => pick(choice), onmousemove: () => { if (at !== i) { at = i; mark(false); } } },
        choice.picture ? make("span", { class: "picture" }, choice.picture()) : "", make("span", {}, make("b", {}, choice.name), make("span", { class: "quiet small says" }, choice.says)));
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
    if (row && scroll) row.scrollIntoView({ block: "nearest" });
  }

  function pick(choice) {
    value = choice.id;
    show(value);
    panel.hidePopover();
    button.focus();
    choose(value);
  }

  const keys = {
    ArrowDown: () => { at = Math.min(at + 1, shown.length - 1); mark(); },
    ArrowUp: () => { at = Math.max(at - 1, 0); mark(); },
    Enter: () => { if (shown[at]) pick(shown[at]); },
    Tab: () => panel.hidePopover(),
  };
  search.addEventListener("input", filter);
  search.addEventListener("keydown", (event) => {
    if (!keys[event.key]) return;
    if (event.key !== "Tab") event.preventDefault();
    keys[event.key]();
  });
  button.popoverTargetElement = panel;
  panel.addEventListener("toggle", (event) => {
    if (event.newState !== "open") return;
    search.value = "";
    place(panel, button);
    filter();
    search.focus();
  });
  show(value);
  return make("div", { class: "box picker" }, make("label", { id: `${id}-label` }, label), button, panel);
}

// matching puts names before descriptions, so "bleeding" finds Bleeding first. Without a
// search, it's everything in the order it came.
function matching(choices, text) {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return choices;
  const has = (where) => words.every((word) => where.toLowerCase().includes(word));
  const named = choices.filter((c) => has(c.name));
  const others = choices.filter((c) => !named.includes(c) && has(`${c.name} ${c.says} ${c.group ?? ""}`));
  return [...named, ...others].map((choice) => ({ ...choice, group: "" }));
}

// place puts the panel under its button, or above if there's more room there.
function place(panel, button) {
  const { left, top, bottom } = button.getBoundingClientRect();
  const gap = 4;
  const below = innerHeight - bottom;
  const up = below < 280 && top > below;
  panel.style.maxHeight = `${Math.min(420, (up ? top : below) - 2 * gap)}px`;
  panel.style.left = `${Math.max(gap, Math.min(left, innerWidth - panel.offsetWidth - gap))}px`;
  panel.style.top = up ? "auto" : `${bottom + gap}px`;
  panel.style.bottom = up ? `${innerHeight - top + gap}px` : "auto";
}
