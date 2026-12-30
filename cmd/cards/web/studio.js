// Navigation owns document identities and layout, never a second copy of the
// editable data. All entry points resolve a key through the same catalog.
import { repaint, selectionOf, restoreSelection } from "./focus.js";
import { make } from "./make.js";
import { searchText, segments } from "./picker.js";

const $ = (id) => document.getElementById(id);
const types = {
  cards: ["Cards", "card", "M5 3h14v18H5z M12 7l3.5 5-3.5 5-3.5-5z"],
  effects: ["Effects", "effect", "M14 2 3 14h8l-1 8 11-13h-8z"],
  auras: [
    "Auras",
    "aura",
    "M18 12a6 6 0 1 1-12 0 6 6 0 0 1 12 0M12 2v1m0 18v1M2 12h1m18 0h1M5 5l1 1m12 12 1 1M5 19l1-1M18 6l1-1",
  ],
  abilities: ["Abilities", "ability", "M12 2l3 7 7 3-7 3-3 7-3-7-7-3 7-3zM4 3v4M2 5h4M19 17v4M17 19h4"],
  decks: ["Decks", "deck", "M2 7l10-5 10 5-10 5zM2 12l10 5 10-5M2 17l10 5 10-5"],
  classes: ["Classes", "class", "M12 2 4 5v6q0 7 8 11 8-4 8-11V5z M9 11l2 2 4-4"],
  placeholders: ["Placeholders","placeholder","M8 3H6v7l-3 2 3 2v7h2M16 3h2v7l3 2-3 2v7h-2M10 12h4"],
  dice: ["Dice", "die", "M4 4h16v16H4zM8 8h.5M15.5 8h.5M12 12h.5M8 16h.5M15.5 16h.5"],
  enchantments: ["Enchantments", "enchantment", "M3 9h12v12H3zM9 15h.5M18 2l1.2 2.8L22 6l-2.8 1.2L18 10l-1.2-2.8L14 6l2.8-1.2z"],
  prices: ["Prices", "price", "M2 12 12 2h10v10L12 22zM18 6h-1v1h1z"],
};
const symbols = {
  plus: "M5 12h14M12 5v14",
  down: "m6 9 6 6 6-6",
  close: "M6 6l12 12M6 18 18 6",
  search: "M18 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0M16 16l5 5",
  grid: "M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z",
  list: "M8 5h13M8 12h13M8 19h13M3 5h.5M3 12h.5M3 19h.5",
  sun: "M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.4 1.4m11.2 11.2L19 19M5 19l1.4-1.4M17.6 6.4 19 5",
  moon: "M20.7 14A9 9 0 0 1 10 3.3 9 9 0 1 0 20.7 14Z",
  test: "M9 3h6m-5 0v7L4 19q-1 2 2 2h12q3 0 2-2l-6-9V3M7 15h10",
  check: "M4 12l5 5L20 6",
  hidden: "M2 2l20 20M5 8Q3 9 2 12q6 9 14 6M9 5.5Q16 3 22 12l-2 3M10 10a3 3 0 0 0 4 4",
};
export function icon(name, size = 16) {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg"),
    path = document.createElementNS(ns, "path");
  for (const [attr, value] of Object.entries({
    width: size,
    height: size,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    "stroke-width": "1.8",
    "stroke-linejoin": "round",
    "stroke-linecap": "round",
    "aria-hidden": true,
  }))
    svg.setAttribute(attr, value);
  path.setAttribute("d", types[name]?.[2] ?? symbols[name]);
  svg.append(path);
  return svg;
}

const title = (node, name) => {
  node.title = name;
  node.setAttribute("aria-label", name);
};
const button = (onclick, ...children) => make("button", { type: "button", onclick }, ...children);
const pressed = (node, value) => node.setAttribute("aria-pressed", String(value));
const entries = Object.keys(types);
const creatable = ["cards", "effects", "auras", "abilities", "decks", "classes", "placeholders", "dice", "enchantments"];
const dirtyDot = () => make("i", { class: "dirty", "aria-label": "Unsaved", role: "img" });
const image = (id) => make("img", { alt: "", loading: "lazy", src: "/pictures/cards/" + encodeURIComponent(id) });
const text = (item, query) => {
  const haystack = searchText(
    [item.name, item.id, item.type, item.space, item.detail, item.meta, item.search].join(" ")
  );
  return searchText(query)
    .trim()
    .split(/\s+/)
    .every((word) => haystack.includes(word));
};

// Menus stay in the toolbar, with no modal layer to intercept clicks on
// other controls. Escape dismisses only the innermost open surface.
function menu(id, choices) {
  const panel = $(id),
    trigger = document.querySelector(`[aria-controls="${id}"]`);
  const close = () => {
    panel.hidden = true;
    trigger.setAttribute("aria-expanded", "false");
  };
  function show(index) {
    panel.replaceChildren(...choices());
    for (const item of panel.children) {
      item.setAttribute("role", "menuitem");
      item.tabIndex = -1;
    }
    panel.hidden = false;
    trigger.setAttribute("aria-expanded", "true");
    if (index !== undefined) [...panel.children].at(index)?.focus();
    else trigger.focus();
  }
  trigger.onclick = (e) => (panel.hidden ? show(e.detail ? undefined : 0) : close());
  panel.addEventListener("click", close);
  for (const event of ["pointerdown", "focusin"])
    document.addEventListener(
      event,
      (e) => {
        if (!panel.hidden && !panel.contains(e.target) && !trigger.contains(e.target)) close();
      },
      true
    );
  trigger.parentElement.addEventListener("keydown", (e) => {
    const k = e.key;
    if (!panel.hidden && (k === "Escape" || k === "Tab")) {
      close();
      trigger.focus();
      if (k === "Escape") e.preventDefault();
      return;
    }
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(k)) return;
    e.preventDefault();
    const list = [...panel.children],
      i = list.indexOf(e.target);
    const step = k === "ArrowDown" ? 1 : -1;
    if (panel.hidden) show(step === 1 || k === "Home" ? 0 : -1);
    else if (k === "Home" || (i < 0 && step === 1)) list[0].focus();
    else if (k === "End" || i < 0) list.at(-1).focus();
    else list[(i + step + list.length) % list.length].focus();
  });
  return close;
}

export function studio({ catalog, mount, leave, create, issue }) {
  let active = "",
    tabs = [],
    recent = [],
    first = 0,
    kind = "cards",
    space = "debug",
    shelves = {},
    positions = {};
  let scope = "",
    selected = 0,
    results = [],
    closing = "";
  const shelfKey = () => (scoped(kind) ? kind + ":" + space : kind);
  const shelf = () =>
    (shelves[shelfKey()] ??= {
      query: "",
      filter: "",
      tag: "",
      order: "default",
      scroll: 0,
      list: false,
      editing: "",
      owner: "",
    });
  const records = () => new Map(catalog().map((doc) => [doc.key, doc]));
  const chosen = () => records().get(active);
  const scoped = (type) => ["effects","auras","abilities"].includes(type);
  const theme = (light) => {
    document.documentElement.dataset.theme = light ? "light" : "dark";
    title($("theme"), "Switch to " + (light ? "dark" : "light") + " mode");
    $("theme").replaceChildren(icon(light ? "moon" : "sun", 18));
  };
  const light = () => document.documentElement.dataset.theme === "light";
  $("theme").onclick = () => theme(!light());

  // A clicked tab can blur the editor before bookmark() runs. Keep the
  // last text selection per tab in memory, without moving keyboard focus
  // off the tab strip or copying the text into the recovery file.
  const selections = new Map();
  let owner;
  $("form").addEventListener("focusin", () => { owner = active; });
  $("form").addEventListener("focusout", event => {
    if (!tabs.includes(owner) || event.target.closest("[popover]")) return;
    const selection = selectionOf(event.target);
    if (selection) selections.set(owner, selection);
  });

  // Remember the outgoing document before a catalog refresh or a save
  // changes its key. Picker popovers cannot follow their owner to a new tab.
  function bookmark() {
    if (!active) {
      shelf().scroll = $("list").scrollTop;
      return;
    }
    const scroll = (id) => ($(id).clientHeight ? $(id).scrollTop : (positions[active]?.[id] ?? 0));
    positions[active] = {
      form: scroll("form"),
      result: scroll("result"),
      testing: $("workspace").classList.contains("testing"),
      expanded: [...document.querySelectorAll("#workspace details[open][id]")].map((d) => d.id),
      collapsed: [...document.querySelectorAll("#form details.scale[id]:not([open])")].map((d) => d.id),
    };
  }
  function exit() {
    bookmark();
    for (const node of document.querySelectorAll(":popover-open")) node.hidePopover();
    if (active) leave();
    $("workspace").classList.remove("testing");
    previewToggle();
  }
  function previewToggle() {
    const testing = $("workspace").classList.contains("testing");
    $("preview").replaceChildren(icon(testing ? "close" : "test"), testing ? "Edit" : "Preview");
    $("preview").setAttribute("aria-expanded", String(testing));
  }
  $("preview").onclick = () => {
    bookmark();
    const testing = $("workspace").classList.toggle("testing");
    const panel = testing ? "result" : "form";
    $(panel).scrollTop = positions[active][panel];
    previewToggle();
  };
  function display(item, target) {
    active = item?.key ?? "";
    $("workspace").hidden = !active;
    $("library").hidden = !!active;
    $("toolbar").hidden = !active;
    if (item) {
      $("list").replaceChildren();
      if (!tabs.includes(active)) tabs.push(active);
      recent = [active, ...recent.filter((key) => key !== active)].slice(0, 10);
      $("workspace").setAttribute("aria-label", item.name);
      $("crumb").replaceChildren(icon(item.type), types[item.type][0]);
      $("crumb").onclick = () => browse(item.type, item.space);
      $("form").replaceChildren();
      $("result").replaceChildren();
      mount(item, target);
      const pos = positions[active];
      $("workspace").classList.toggle("testing", !!pos?.testing && !target);
      previewToggle();
      for (const id of pos?.expanded ?? []) if ($(id)?.matches("details")) $(id).open = true;
      for (const id of pos?.collapsed ?? []) if ($(id)?.matches("details.scale")) $(id).open = false;
      if (!target) {
        restoreSelection($("form"), selections.get(active));
        $("form").scrollTop = pos?.form ?? 0;
      }
      $("result").scrollTop = pos?.result ?? 0;
    } else {
      $("form").replaceChildren();
      $("result").replaceChildren();
      gallery();
    }
    header();
  }
  function open(key, target) {
    const item = records().get(key);
    if (!item || (key === active && !target)) return;
    exit();
    display(item, target);
  }
  function browse(type = kind, workspace = space) {
    exit();
    space = workspace;
    kind = type;
    display();
  }
  // Saving a new document promotes its temporary identity in place. Do
  // not snapshot the old editor again after the save has cleared its draft.
  function replace(key, target) {
    bookmark();
    const old = active;
    tabs = tabs.map((k) => (k === old ? key : k)).filter((k, i, a) => k && a.indexOf(k) === i);
    recent = recent.filter((k) => k !== old);
    if (key !== old) {
      if (key) positions[key] = positions[old];
      delete positions[old];
      selections.delete(old);
    }
    const next = key || tabs.at(-1);
    display(records().get(next), target);
  }
  function close(key) {
    if (active === key) exit();
    const at = tabs.indexOf(key);
    tabs = tabs.filter((k) => k !== key);
    selections.delete(key);
    if (active === key) display(records().get(tabs[at] || tabs.at(-1)));
    else header();
    document.querySelector("#strip [aria-selected=true]")?.focus();
  }
  function requestClose(doc) {
    if (!doc.dirty) return close(doc.key);
    closing = doc.key;
    const dialog = $("close-draft");
    dialog.returnValue = "";
    dialog.querySelector("p").textContent =
      `${doc.name} has unsaved changes. Keep the draft in Browse and quick search, or cancel to continue editing.`;
    dialog.showModal();
  }
  $("close-draft").onclose = () => {
    if ($("close-draft").returnValue === "keep") close(closing);
  };

  // Keep a contiguous slice of complete tabs. Pinned Browse and the full
  // document menu remain available even with dozens of unsaved documents.
  function fit() {
    const lane = $("documents"),
      count = Math.max(1, Math.floor(lane.clientWidth / 180)),
      index = tabs.indexOf(active);
    first = Math.min(first, Math.max(0, tabs.length - count));
    if (index >= 0) first = Math.max(index - count + 1, Math.min(first, index));
    [...lane.children].forEach((slot, i) => (slot.hidden = i < first || i >= first + count));
  }
  new ResizeObserver(fit).observe($("documents"));
  function selection(tab, on) {
    tab.setAttribute("aria-selected", String(on));
    tab.tabIndex = on ? 0 : -1;
  }
  function slot(doc) {
    const tab = button(
      () => {
        open(doc.key);
        focusTab();
      },
      icon(doc.type),
      make("span", {}, doc.name),
      doc.dirty ? dirtyDot() : null
    );
    tab.setAttribute("role", "tab");
    tab.setAttribute("aria-controls", "workspace");
    tab.setAttribute("aria-keyshortcuts", "Delete");
    tab.dataset.key = doc.key;
    tab.dataset.field = "tab-" + doc.key;
    title(tab, [doc.name, types[doc.type][1], doc.space, doc.dirty ? "unsaved" : ""].filter(Boolean).join(" · "));
    selection(tab, active === doc.key);
    if (doc.dirty) tab.setAttribute("aria-description", "Unsaved changes");
    const cross = button(() => requestClose(doc), icon("close", 14));
    cross.dataset.field = "close-" + doc.key;
    title(cross, "Close " + doc.name);
    cross.tabIndex = -1;
    return make("div", { class: "slot " + doc.type, role: "presentation" }, tab, cross);
  }
  function focusTab() {
    document.querySelector("#strip [aria-selected=true]")?.focus({ preventScroll: true });
  }
  $("browse").append(icon("grid"), "Browse");
  $("browse").onclick = () => {
    browse();
    focusTab();
  };
  $("strip").addEventListener("keydown", (event) => {
    const tab = event.target.closest('[role="tab"]');
    if (!tab || event.defaultPrevented) return;
    const keys = ["", ...tabs],
      index = keys.indexOf(tab.dataset.key ?? "");
    if (event.key === "Delete" && index > 0) return requestClose(records().get(keys[index]));
    const i = {
      Home: 0,
      End: keys.length - 1,
      ArrowLeft: (index + keys.length - 1) % keys.length,
      ArrowRight: (index + 1) % keys.length,
    }[event.key];
    if (i === undefined) return;
    event.preventDefault();
    if (i) open(keys[i]);
    else browse();
    focusTab();
  });

  // Keep the same button alive across previews so a validation response
  // cannot swallow a click or steal focus while an author types.
  let signature = "";
  function refresh() {
    const all = records();
    tabs = tabs.filter((k) => all.has(k));
    const docs = tabs.map((k) => all.get(k));
    const now = JSON.stringify([active, ...docs.map((d) => [d.key, d.name, d.dirty])]);
    if (signature === now) return;
    signature = now;
    selection($("browse"), !active);
    repaint($("documents"), ...docs.map(slot));
    if (active && all.has(active)) $("workspace").setAttribute("aria-label", all.get(active).name);
    $("all-tabs").hidden = !tabs.length;
    $("all-tabs")
      .querySelector("button")
      .replaceChildren(icon("list"), make("span", {}, "Open tabs"), tabs.length, icon("down", 14));
    fit();
  }
  // Workshop entries have a debug workspace. Show the destination
  // on every New choice and inherit it from the open rule or gallery.
  function newSpace(type) {
    if (!scoped(type)) return "";
    const doc = chosen();
    return doc?.space || (!doc && scoped(kind) ? space : "game");
  }
  function header() {
    refresh();
    const type = chosen()?.type ?? kind;
    const primary = creatable.includes(type) ? type : "cards";
    const dest = newSpace(primary);
    $("start").replaceChildren(icon("plus"), "New " + types[primary][1]);
    $("start").title = dest === "debug" ? "Debug only" : primary === "decks" ? "My decks" : "Game content";
    $("start").onclick = () => create(primary, dest);
  }
  const more = document.querySelector('[aria-controls="create-menu"]');
  more.append(icon("down"));
  menu("create-menu", () =>
    creatable.map((type) => {
      const dest = newSpace(type),
        name = "New " + types[type][1];
      const hint = {
        cards: "Game content",
        decks: "My decks",
        classes: "Starting deck and fragments",
        placeholders: "Inline icons and combat values",
        dice: "Its 6 numbers",
        enchantments: "Goes on a die or a side",
        auras: "Status or hidden marker",
        effects: "Given, When, Then",
        abilities: "What a class can do in combat",
      }[type];
      const item = button(
        () => create(type, dest),
        icon(type, 18),
        make("span", {}, name, make("small", {}, hint + (dest ? " · " + (dest === "game" ? "Game" : "Debug") : "")))
      );
      title(item, name);
      return item;
    })
  );
  menu("tab-menu", () => {
    const all = records();
    return tabs.map((key) => row(all.get(key), key === active));
  });

  function thumb(doc) {
    if (doc.thumbnail) return make("span",{class:"thumb "+doc.type},doc.thumbnail());
    if (doc.art) return image(doc.art);
    return make("span", { class: "thumb " + doc.type }, icon(doc.hidden ? "hidden" : doc.type, 19));
  }
  function row(doc, check = false) {
    const item = button(
      () => {
        $("switcher").close();
        open(doc.key);
        $("form").focus({ preventScroll: true });
      },
      thumb(doc),
      make(
        "span",
        { class: "identity" },
        make("b", {}, doc.name, doc.dirty ? dirtyDot() : null),
        make("small", {}, doc.meta)
      ),
      make("small", {}, types[doc.type][0]),
      check ? icon("check") : null
    );
    item.className = "item";
    item.tabIndex = -1;
    return item;
  }
  function tile(doc) {
    const art = doc.art
      ? make("div", { class: "painting" }, image(doc.art), make("b", { class: "cost" }, String(doc.cost ?? "–")))
      : make("div", { class: "tile-head" }, thumb(doc), make("small", {}, doc.meta));
    const name = make("b", {}, doc.name, doc.dirty ? dirtyDot() : null);
    const info = make(
      "div",
      { class: "tile-info" },
      make("div", {}, name, doc.score ? make("small", { class: doc.tone }, doc.score) : null),
      make("small", {}, doc.detail)
    );
    if (doc.labels?.length) info.append(make("span", {class:"definition-tags"},
      ...doc.labels.map(tag => make("span", {}, tag))));
    const item = button(() => open(doc.key), art, info);
    item.className = "tile";
    item.dataset.key = doc.key;
    item.title = [doc.name, doc.meta, doc.detail, doc.labels?.join(" · ")].filter(Boolean).join(" · ");
    return item;
  }
  function list(reset = false) {
    const s = shelf();
    if (reset) s.scroll = 0;
    const items = catalog().filter(
      (d) =>
        d.type === kind &&
        (!d.space || d.space === space) &&
        text(d, s.query) &&
        (!s.filter || (s.filter === "drafts" ? d.dirty : d.tags?.includes(s.filter))) &&
        (!s.tag || (s.tag === "-" ? d.labels?.length === 0 : d.labels?.includes(s.tag))) &&
        (!s.editing || d.locked === (s.editing === "lua")) &&
        (!s.owner || d.uses?.some((u) => u.startsWith(s.owner + " ")))
    );
    const sort = {
      name: (a, b) => a.name.localeCompare(b.name),
      cost: (a, b) => String(a.cost ?? "").localeCompare(String(b.cost ?? ""), undefined, { numeric: true }),
      weakest: (a, b) => (a.percent ?? Infinity) - (b.percent ?? Infinity),
      strongest: (a, b) => (b.percent ?? -Infinity) - (a.percent ?? -Infinity),
    };
    if (sort[s.order]) items.sort(sort[s.order]);
    $("library")
      .querySelector("h1")
      .replaceChildren(types[kind][0], make("span", {}, items.length));
    $("list").className = s.list ? "rows" : "tiles";
    const problem = issue(kind, space);
    $("list").replaceChildren(...items.map(tile));
    if (problem) $("list").prepend(make("p", { class: "problem" }, problem));
    if (!items.length)
      $("list").append(
        make(
          "div",
          { class: "empty" },
          kind==="placeholders" && !catalog().some(d=>d.type===kind) ?
            make("div",{class:"start-words"},make("h2",{},"Reusable card text"),
              make("p",{},"Add an image or a live combat value, then insert it into any card’s wording."),
              button(()=>create(kind),"Create first placeholder")):"No matching items.",
          button(() => {
            delete shelves[shelfKey()];
            gallery();
          }, "Clear filters")
        )
      );
    $("list").scrollTop = s.scroll;
    for (const b of $("layout").children) pressed(b, (b.id === "list-view") === s.list);
  }
  function filter(label, prop, choices) {
    const select = make(
      "select",
      {
        "aria-label": label,
        onchange: () => {
          shelf()[prop] = select.value;
          list(true);
        },
      },
      ...Object.entries(choices).map(([key, text]) => make("option", { value: key }, text))
    );
    select.value = shelf()[prop] ?? "";
    if (select.selectedIndex < 0) {
      select.selectedIndex = 0;
      shelf()[prop] = select.value;
    }
    return select;
  }
  function gallery() {
    const s = shelf();
    for (const item of $("types").children) pressed(item, item.id === kind + "-tab");
    $("find").value = s.query;
    $("find").placeholder = "Filter " + kind;
    const filters = $("criteria");
    filters.replaceChildren();
    if (scoped(kind)) {
      filters.append(
        segments(
          "Workspace",
          [
            ["debug", "Debug only"],
            ["game", "Game content"],
          ],
          space,
          (value) => {
            space = value;
            gallery();
            header();
            filters.querySelector('input:checked')?.focus({preventScroll:true});
          }
        )
      );
      const owners = new Set(
        catalog()
          .filter((d) => d.space === space && d.type === "effects")
          .flatMap((d) => d.uses ?? [])
          .map((u) => u.split(" ")[0])
      );
      if (kind === "effects")
        filters.append(
          filter("Used by", "owner", {
            "": "All owners",
            ...Object.fromEntries([...owners].map((k) => [k, k[0].toUpperCase() + k.slice(1)])),
          })
        );
      filters.append(filter("Editing", "editing", { "": "All entries", editable: "Editable", lua: "Lua only" }));
      const tags = catalog().filter(d => d.type === kind && d.space === space).flatMap(d => d.labels ?? []);
      const options = [...new Set(tags)].sort().map(tag => [tag, tag]);
      if (kind !== "abilities") filters.append(filter("Filter by tag", "tag", {"": "All tags", "-": "Untagged", ...Object.fromEntries(options)}));
    }
    const base = {
      cards: {
        "": "All cards",
        attack: "Attacks",
        defend: "Defenses",
        trick: "Tricks",
        storm: "Storms",
        junk: "Junk",
        item: "Items",
      },
      effects: { "": "All effects", rule: "Rules", quick: "Equipment actions" },
      abilities: { "": "All abilities", assigned: "Assigned", free: "Unassigned" },
      auras: { "": "All auras", hidden: "Hidden", visible: "Visible", marker: "Markers" },
      decks: { "": "All decks", mine: "My decks", game: "In the game" },
      classes: { "": "All classes" },
      placeholders: {"":"All placeholders",icon:"Images",value:"Combat values"},
      dice: {"":"All dice"},
      enchantments: {"":"All enchantments",good:"Helpful",bad:"Curses"},
    };
    filters.append(filter("Filter library", "filter", { ...base[kind], drafts: "Unsaved" }));
    if (kind === "cards")
      filters.append(
        filter("Order", "order", {
          default: "Catalog order",
          weakest: "Weakest first",
          strongest: "Strongest first",
          name: "Name",
          cost: "Cost",
        })
      );
    list();
  }
  for (const type of entries) {
    // Show the playable roster on first entry from Cards. Keep explicit
    // debug choices and the current workspace when navigating between rules.
    function select() {
      if (type === "prices") return open("prices");
      const firstVisit = !shelves["abilities:game"] && !shelves["abilities:debug"];
      browse(type, type === "abilities" && firstVisit && !scoped(kind) ? "game" : space);
    }
    const node = button(select, icon(type), types[type][0]);
    node.id = type + "-tab";
    $("types").append(node);
  }
  for (const key of ["grid", "list"]) {
    const node = button(() => {
      shelf().list = key === "list";
      list(true);
    }, icon(key));
    node.id = key + "-view";
    title(node, key === "list" ? "List view" : "Grid view");
    $("layout").append(node);
  }
  $("find").oninput = (e) => {
    shelf().query = e.target.value;
    list(true);
  };
  $("find").onkeydown = (e) => {
    if (e.key === "Enter") document.querySelector("#list button")?.click();
  };

  // Search ignores local library filters and includes both workspaces.
  // Leave the caret in the input as the active result changes.
  function highlight(index) {
    const nodes = $("matches").children;
    $("matches").querySelector("[aria-selected=true]")?.setAttribute("aria-selected", "false");
    if (!results.length) return $("query").removeAttribute("aria-activedescendant");
    selected = (index + results.length) % results.length;
    const match = nodes[selected];
    match.setAttribute("aria-selected", "true");
    $("query").setAttribute("aria-activedescendant", match.id);
    match.scrollIntoView({ block: "nearest" });
  }
  function search() {
    const query = $("query").value;
    function rank(d) {
      if (query.trim()) return searchText(d.name).startsWith(searchText(query.trim())) ? 0 : 1;
      const i = recent.indexOf(d.key);
      return i < 0 ? recent.length : i;
    }
    results = catalog()
      .filter((d) => (!scope || scope === d.type) && text(d, query))
      .sort((a, b) => rank(a) - rank(b));
    $("matches").replaceChildren(
      ...results.map((item, i) => {
        const node = row(item);
        node.id = "match-" + i;
        node.setAttribute("role", "option");
        return node;
      })
    );
    if (!results.length) $("matches").append(make("p", { class: "empty" }, "No matches. Try another name or type."));
    $("switcher").querySelector("footer small").textContent = results.length + " results";
    for (const b of $("scope").children) pressed(b, b.dataset.type === scope);
    highlight(0);
  }
  for (const type of ["", ...entries]) {
    const node = button(
      () => {
        scope = type;
        search();
        $("query").focus();
      },
      type ? types[type][0] : "All"
    );
    node.dataset.type = type;
    $("scope").append(node);
  }
  $("query").oninput = search;
  $("query").onkeydown = (e) => {
    if (e.isComposing) return;
    if (e.key === "Enter") $("matches").querySelector("[aria-selected=true]")?.click();
    else if (e.key === "ArrowDown" || e.key === "ArrowUp") highlight(selected + (e.key === "ArrowDown" ? 1 : -1));
    else if (e.key === "Escape") $("switcher").close();
    else return;
    e.preventDefault();
  };
  function jump() {
    if ($("close-draft").open) return;
    if (!$("switcher").open) {
      // A search opened over a picker should return to its owning
      // button, since the popover's search field will then be hidden.
      const picker = document.activeElement.closest(".picker:has(:popover-open)");
      if (picker) {
        picker.querySelector(":popover-open").hidePopover();
        picker.querySelector("button").focus({preventScroll:true});
      }
      $("switcher").showModal();
      scope = "";
      $("query").value = "";
      search();
    }
    $("query").focus();
  }
  const shortcut = /Win|Linux/.test(navigator.platform) ? "Ctrl K" : "⌘ K";
  for (const label of document.querySelectorAll("label.search")) label.prepend(icon("search"));
  $("jump").append(icon("search"), make("span", {}, "Search or jump to…"), make("kbd", {}, shortcut));
  title($("jump"), "Quick search (" + shortcut + ")");
  $("jump").onclick = jump;
  const closeSearch = $("switcher").querySelector("header button");
  closeSearch.append(icon("close"));
  closeSearch.onclick = () => $("switcher").close();
  $("switcher").onclick = (e) => {
    const r = $("switcher").getBoundingClientRect();
    if (
      e.target === $("switcher") &&
      (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom)
    )
      $("switcher").close();
  };
  document.addEventListener("keydown", (e) => {
    if (e.defaultPrevented || document.body.inert || document.querySelector("dialog[open]:not(#switcher)") || $("strip").hidden) return;
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      return jump();
    }
    if ($("switcher").open || document.querySelector(":popover-open")) return;
    if (e.key === "Escape" && active) {
      if ($("workspace").classList.contains("testing")) $("preview").click();
      else browse();
    }
    if (e.key === "/" && !e.target.matches("input,select,textarea")) {
      e.preventDefault();
      if (active) jump();
      else $("find").focus();
    }
  });

  function restore(saved = {}, fallback = "") {
    const all = records();
    tabs = [...new Set(saved.tabs ?? [])].filter((k) => all.has(k));
    recent = saved.recent ?? [];
    shelves = saved.shelves ?? {};
    positions = saved.positions ?? {};
    kind = saved.kind || "cards";
    space = saved.space || "debug";
    theme(saved.light);
    previewToggle();
    $("strip").hidden = false;
    document.querySelector(".app-bar").inert = false;
    display(all.get(saved.active ?? fallback));
  }
  function keep() {
    bookmark();
    return { active, tabs, recent, kind, space, shelves, positions, light: light() };
  }
  // Keep the selected tab when a file changes underneath it. A source
  // edit can also remove or rename a definition, in which case browse.
  function park() {
    exit();
    return () => display(chosen());
  }
  return { open, restore, keep, refresh, replace, park };
}
