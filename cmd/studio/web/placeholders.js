// A token belongs to the project, not to one card. Keep the exact source
// with each draft so another save cannot silently rebase a stale edit.
import { repaint, focusField } from "./focus.js";
import { make } from "./make.js";
import { actionBar, formSection } from "./editor.js";
import { picker, segments, statusChoice } from "./picker.js";
import { metricFields, available } from "./metrics.js";
import { sure, tell } from "./question.js";
import { measure, words } from "./rule-text.js";
import { values, triggers } from "./hints.js";

const $ = (id) => document.getElementById(id);
const button = (text, onclick, props = {}) => make("button", { type: "button", onclick, ...props }, text);
const note = (text) => make("p", { class: "quiet small" }, text);
const token = (id) => "{" + id + "}";
const keyOf = (id) => "placeholders:" + id;
const initial = () => ({
  ID: "",
  Name: "",
  Fallback: "",
  Image: "",
  When: "",
  Effect: "",
  Value: "health",
  Times: 1,
  Divide: 1,
  Add: 0,
  Minimum: 0,
  Cap: 10000,
  RoundUp: false,
  Reveal: false,
});
const imageURL = (image, png) => (png ? "data:image/png;base64," + png : "/pictures/" + image);
const picture = (image, text = "", png) => make("img", { class: "word-art", src: imageURL(image, png), alt: text, loading: "lazy" });
const slug = (name) =>
  name
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .slice(0, 48);

// Treat adjacent text and an image as one unbreakable run until a real
// word boundary. In particular, punctuation cannot wrap by itself.
export function captionParts(spans, symbol) {
  const result = [];
  let group = [];
  function finish() {
    if (group.length) result.push(make("span", { class: "word-run" }, ...group));
    group = [];
  }
  for (const s of spans ?? []) {
    if (s.image) {
      group.push(s.image.startsWith("symbols/") ? symbol(s.image.slice(8), s.text) : picture(s.image, s.text));
    } else if (s.icon) {
      group.push(make("span", { class: s.boosted ? "word-boost" : "" }, s.text, symbol(s.icon, s.unit)));
    } else
      for (const bit of s.text.split(/(\s+)/)) {
        if (!bit) continue;
        if (/^\s/.test(bit)) {
          finish();
          result.push(bit);
        } else group.push(bit);
      }
  }
  finish();
  return result;
}

export function insertWord(field, id) {
  field.setRangeText(token(id), field.selectionStart, field.selectionEnd, "end");
  field.dispatchEvent(new Event("input", { bubbles: true }));
  focusField(field);
}

// The actions can change without replacing their textarea. Resolve the
// current star's available built-ins just before opening the picker.
export function wordPicker(field, entries, keys, create) {
  const choices = [];
  const menu = picker("Insert placeholder", choices, "", (id) => {
    insertWord(field, id);
    menu.querySelector(".chosen").textContent = "Insert placeholder";
  });
  menu.classList.add("insert-word");
  menu.querySelector(".chosen").textContent = "Insert placeholder";
  menu.querySelector("button").setAttribute("aria-label", "Insert placeholder");
  menu.querySelector("[popover]").addEventListener("beforetoggle", (e) => {
    if (e.newState !== "open") return;
    const builtins = keys().map((id) => ({ id, name: token(id), says: "From the current actions", group: "Built in" }));
    const saved = entries
      .map(({ Word: w }) => ({
        id: w.ID,
        name: w.Name + "  " + token(w.ID),
        picture: w.Image ? () => picture(w.Image) : null,
        group: w.Image ? "Icons" : "Combat values",
        says: w.Image ? w.Fallback : measure(w.Value),
      }))
      .sort((a, b) => a.group.localeCompare(b.group));
    choices.splice(0, choices.length, ...builtins, ...saved);
  });
  return make("div", { class: "word-tools" }, menu, create ? button("New placeholder", create, { class: "plain" }) : null);
}

function input(label, value, update, props = {}) {
  const box = make("input", { type: "text", autocomplete: "off", value, oninput: (e) => update(e.target.value), ...props });
  return make("label", { class: "rule-field" }, make("span", {}, label), box);
}

function calculations(w, set) {
  const number = (label, key, min, max = 10000) =>
    input(label, w[key], (v) => set(key, v === "" ? null : Number(v), false), { type: "number", min, max, step: 1, required: true });
  return formSection(
    "Calculation",
    make(
      "div",
      { class: "word-grid math" },
      number("Multiply by", "Times", 1, 1000),
      number("Divide by", "Divide", 1, 1000),
      segments(
        "Round",
        [
          [false, "Down"],
          [true, "Up"],
        ],
        w.RoundUp,
        (v) => set("RoundUp", v),
      ),
      number("Then add", "Add", -10000),
      number("Minimum", "Minimum", 0),
      number("Maximum", "Cap", 1),
    ),
  );
}

// Triggers, facts and subjects come from the simulator. Changing the
// moment keeps any compatible metric and retires an invalid event amount.
function factForm(state, w, set, change) {
  const timings = state.words.Timings;
  const known = timings.find((t) => t.When === w.When);
  const current = known ?? timings[0];
  const when = picker(
    "Read at",
    timings.map((t) => ({
      id: t.When,
      name: t.When ? words(t.When) : "Current fight",
      says: t.When ? (triggers[t.When] ?? "Read during the play forecast.") : "Read before playing this card.",
    })),
    w.When,
    (key) =>
      change((d) => {
        d.When = key;
        d.Reveal = false;
        if (!available(timings.find((t) => t.When === key).Values, d.Value)) d.Value = "health";
        d.Effect = "";
      }),
  );
  const sources = state.effects.filter((e) => state.words.Sources[w.When]?.includes(e.id));
  const options = current.Values.map((id) => ({ id, name: measure(id), says: values[id] }));
  const fact = metricFields(
    "Combat value",
    options,
    w.Value,
    state.auras.map(statusChoice),
    (key) =>
      change((d) => {
        d.Value = key;
        d.Effect = "";
        d.Reveal = false;
      }),
    current.Values.includes("target_health"),
    state.options.Metrics,
  );
  const named = state.auras.find((a) => a.id === w.Value.split(":")[2]);
  const lifecycle = ["on_applied", "on_raised", "before_removed", "after_removed", "on_time_up", "on_giver_died", "on_called_back"];
  const exposure = named?.hidden || lifecycle.includes(w.When) || /^(offensive:|defensive:|strength$)/.test(w.Value);
  return [
    formSection(
      "Combat information",
      make("div", { class: "word-grid" }, when, fact),
      w.Value === "strength"
        ? picker(
            "Reacting effect",
            [{ id: "", name: sources.length ? "Choose an effect" : "No effects use this event" }, ...sources],
            w.Effect,
            (id) => set("Effect", id),
          )
        : null,
      exposure
        ? make(
            "label",
            { class: "reveal-word" },
            make("input", { type: "checkbox", checked: w.Reveal, onchange: (e) => set("Reveal", e.target.checked) }),
            " Show the result of hidden auras to players",
          )
        : null,
      note(
        !known ? `${words(w.When)} is outside a card play. This will show the fallback until you choose another moment.` : w.When
          ? "Uses the first matching event in the play forecast. An aimed card follows the selected enemy. If the event never happens, the fallback stays visible."
          : "Choose an event under Read at for facts like blow damage. Selected-enemy values need a target. Outside combat the card shows its fallback.",
      ),
    ),
    calculations(w, set),
  ];
}

// A file stays in this draft until Save. Check the signature and dimensions
// before previewing it. The server independently decodes and re-encodes it.
async function readIcon(file) {
  if (file.size > 512 * 1024) throw new Error("Choose a PNG no larger than 512 KB.");
  const header = new DataView(await file.slice(0, 24).arrayBuffer());
  if (
    header.byteLength < 24 ||
    header.getUint32(0) !== 0x89504e47 ||
    header.getUint32(4) !== 0x0d0a1a0a ||
    header.getUint32(16) > 512 ||
    header.getUint32(20) > 512
  )
    throw new Error("Choose a PNG up to 512 × 512 pixels.");
  const encoded = await new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result.split(",")[1]);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
  const img = new Image();
  img.src = imageURL("", encoded);
  await img.decode();
  return encoded;
}

function artForm(images, edit, change) {
  const grid = make("div", { class: "word-gallery", "aria-label": "Project images" });
  let group = edit.word.Image.split("/")[0] || "all";
  const find = make("input", { type: "search", "aria-label": "Find icon", placeholder: "Filter images…", oninput: show });
  function show() {
    const query = find.value.toLowerCase().replaceAll(" ", "_");
    const visible = images.filter((id) => (group === "all" || id.startsWith(group + "/")) && id.includes(query));
    grid.replaceChildren(
      ...visible.map((id) =>
        button(
          picture(id),
          (event) => {
            // Keep the filtered grid and its own scroll position intact.
            grid.querySelector('[aria-pressed="true"]')?.setAttribute("aria-pressed","false");
            event.currentTarget.setAttribute("aria-pressed","true");
            event.currentTarget.focus({preventScroll:true});
            change((d, e) => {
              d.Image = id;
              e.png = "";
            }, false);
          },
          { "aria-label": id, title: id, "aria-pressed": String(id === edit.word.Image) },
        ),
      ),
    );
    if (!visible.length) grid.append(note("No matching images."));
  }
  show();
  const file = make("input", { type: "file", accept: "image/png,.png", "aria-label": "Import PNG", hidden: true });
  file.onchange = async () => {
    const selected = file.files[0];
    if (!selected) return;
    try {
      const png = await readIcon(selected);
      if (file.isConnected && file.files[0] === selected)
        change((d, e) => {
          d.Image = "";
          e.png = png;
        });
    } catch (error) {
      if (file.isConnected) tell(error.message);
    }
  };
  return formSection(
    "Choose an image",
    make(
      "div",
      { class: "word-import" },
      button("Import PNG…", () => file.click()),
      file,
      note("Up to 512 × 512 px and 512 KB. Transparency is preserved."),
    ),
    segments(
      "Library",
      [
        ["all", "All"],
        ["symbols", "Symbols"],
        ["coins", "Coins"],
        ["inline", "Imports"],
      ],
      group,
      (g) => {
        group = g;
        show();
      },
    ),
    find,
    grid,
  );
}

export function placeholderTabs({ editLua, state, ask, temporary, navigate, returnToCard, conflict }) {
  const drafts = new Map(),
    history = new Map();
  const saved = () => state.words?.Entries ?? [];
  const entry = (id) => saved().find((e) => e.Word.ID === id);
  const fromEntry = (e) => ({ word: { ...initial(), ...e.Word }, kind: e.Word.Image ? "icon" : "value", was: e.Was });
  function catalog() {
    return [...new Set([...saved().map((e) => e.Word.ID), ...drafts.keys()])].map((id) => {
      const original = entry(id),
        draft = drafts.get(id) ?? fromEntry(original);
      const w = draft.word,
        icon = draft.kind === "icon";
      return {
        type: "placeholders",
        key: keyOf(id),
        id,
        name: w.Name || "New placeholder",
        meta: icon ? "Icon" : "Combat value",
        detail: [token(w.ID || "…"), icon ? w.Fallback : measure(w.Value, state.auras)].join(" · "),
        tags: [draft.kind],
        dirty: drafts.has(id),
        search: w.ID + " " + w.Fallback,
        thumbnail: icon && (draft.png || w.Image) ? () => picture(w.Image, "", draft.png) : null,
      };
    });
  }
  function start(back) {
    const id = temporary("placeholder");
    drafts.set(id, { word: initial(), kind: "icon", back });
    navigate().open(keyOf(id));
    $("word-name").focus();
  }
  function clear(id) {
    drafts.delete(id);
    history.delete(id);
  }
  function show(doc) {
    const id = doc.id,
      original = entry(id),
      fresh = id.startsWith("new ");
    let edit = drafts.get(id) ?? fromEntry(original),
      typing = "";
    if (!fresh && original?.Was !== edit.was) return conflict(doc, edit, () => clear(id));
    const undo = history.get(id) ?? [];
    history.set(id, undo);
    const problem = make("p", { class: "problem", role: "alert" });
    function change(apply, redraw = true, key = "") {
      // PNG data is an immutable string. Keep one reference across typing
      // history instead of copying up to half a megabyte for each field.
      if (!key || typing !== key) undo.push({ ...edit, word: { ...edit.word } });
      if (undo.length > 30) undo.shift();
      typing = key;
      apply(edit.word, edit);
      drafts.set(id, edit);
      if (redraw) draw();
      preview();
    }
    const set = (key, value, redraw = true) =>
      change(
        (d) => {
          d[key] = value;
        },
        redraw,
        redraw ? "" : key,
      );
    function draw() {
      const w = edit.word,
        icon = edit.kind === "icon";
      const name = input(
        "Name",
        w.Name,
        (v) =>
          change(
            (d) => {
              if (fresh && !edit.customID) $("word-id").value = d.ID = slug(v);
              d.Name = v;
            },
            false,
            "Name",
          ),
        { id: "word-name", maxlength: 80 },
      );
      const code = input(
        "Placeholder ID",
        w.ID,
        (v) =>
          change(
            (d, e) => {
              d.ID = v;
              e.customID = !!v;
            },
            false,
            "ID",
          ),
        { id: "word-id", readonly: !fresh, spellcheck: false, maxlength: 48 },
      );
      const kind = segments(
        "Insert",
        [
          ["icon", "Image icon"],
          ["value", "Combat value"],
        ],
        edit.kind,
        (v) =>
          change((d, e) => {
            e.kind = v;
            if (v === "value" && !d.Fallback) d.Fallback = "—";
            if (v === "icon" && d.Fallback === "—") d.Fallback = "";
            if (!d.Times) Object.assign(d, { Times: 1, Divide: 1, Cap: 10000, Value: "health" });
          }),
      );
      const alt = input(icon ? "Text alternative" : "Fallback text", w.Fallback, (v) => set("Fallback", v, false), { maxlength: 80 });
      const controls = make(
        "fieldset",
        { class: "word-controls", disabled: original?.Locked },
        formSection("Placeholder", make("div", { class: "word-grid" }, name, code, kind, alt)),
        ...(icon ? [artForm(state.words.Pictures ?? [], edit, change)] : factForm(state, w, set, change)),
      );
      repaint($("form"),
        make("h2", {}, fresh ? "New placeholder" : original.Word.Name),
        original && editLua({file:original.File, lua:original.Was}),
        note("Use in card wording and rank bonuses. The ID stays fixed after the first save."),
        problem,
        controls,
        !fresh && !original.Locked ? button("Remove placeholder", () => save(true), { class: "plain remove-word" }) : "",
      );
    }
    function validate() {
      const w = edit.word;
      if (!w.Name.trim() || !w.Fallback.trim()) return "Enter a name and " + (edit.kind === "icon" ? "text alternative." : "fallback.");
      if (!/^[a-z][a-z0-9_]{0,47}$/.test(w.ID))
        return "Use a lowercase ID starting with a letter. Numbers and underscores are allowed.";
      if (fresh && entry(w.ID)) return "This placeholder ID is already taken.";
      if (edit.kind === "icon") return edit.png || w.Image ? "" : "Choose an image or import a PNG.";
      if (w.Value === "strength" && !w.Effect) return "Choose a reacting effect.";
      if (state.auras.some((a) => a.hidden && a.id === w.Value.split(":")[2]) && !w.Reveal) return "Confirm showing the hidden result.";
      if ($("form").querySelector("input:invalid") || w.Minimum > w.Cap) return "Check the calculation limits.";
      return "";
    }
    function uses() {
      // Doubled opening braces in prose are literal, including {{id}}.
      const contains = (d) =>
        [d, ...(d.stars ?? [])].some((s) => [s.description, s.critical].some((t) => t?.replaceAll("{{", "").includes(token(id))));
      return [...new Map([...state.cards.map((c) => [c.draft.id, c.draft]), ...state.drafts].filter(([, d]) => contains(d)))];
    }
    function preview() {
      const w = edit.word,
        icon = edit.kind === "icon",
        dirty = drafts.has(id);
      const why = original?.Locked ? "Managed in Lua" : validate();
      problem.textContent = "";
      actionBar(
        why || (dirty ? "Unsaved" : "Saved"),
        button(
          "Undo",
          () => {
            edit = undo.pop();
            if (!fresh && !undo.length && !edit.png && JSON.stringify(edit) === JSON.stringify(fromEntry(original))) drafts.delete(id);
            else drafts.set(id, edit);
            typing = "";
            draw();
            preview();
          },
          { disabled: !undo.length },
        ),
        button(
          fresh ? "Discard" : "Reset",
          () => {
            clear(id);
            navigate().replace(fresh ? "" : keyOf(id));
          },
          { disabled: !dirty },
        ),
        button(edit.back ? "Save & insert" : "Save placeholder", () => save(false), { class: "main", disabled: !!why || !dirty }),
      );
      const sample = icon && (edit.png || w.Image) ? picture(w.Image, w.Fallback, edit.png) : w.Fallback || "…";
      const links = fresh ? [] : uses();
      repaint($("result"),
        make("h3", { class: "preview-title" }, "Text preview"),
        make(
          "div",
          { class: "word-demo" },
          make("code", {}, token(w.ID || "…")),
          make("p", { class: "words" }, "Gain ", sample, " this turn."),
        ),
        note(icon ? "Text only · " + (w.Fallback || "…") : "Static preview · Test a card to see its live value."),
        icon
          ? note(
              edit.png
                ? "Local PNG · saved with this project"
                : w.Image.startsWith("inline/")
                  ? "Imported PNG · " + w.Image.slice(0, 16) + "…"
                  : w.Image,
            )
          : formSection(
              "Live value",
              make("strong", {}, measure(w.Value, state.auras)),
              note(
                (w.When ? words(w.When) : "Current fight") +
                  " · × " +
                  w.Times +
                  " ÷ " +
                  w.Divide +
                  " · round " +
                  (w.RoundUp ? "up" : "down") +
                  " · " +
                  (w.Add < 0 ? "" : "+") +
                  w.Add +
                  " · " +
                  w.Minimum +
                  "–" +
                  w.Cap,
              ),
            ),
        why ? note(why) : "",
        formSection(
          "Used by",
          ...links.map(([key, d]) => button(d.name || "New card", () => navigate().open("cards:" + key))),
          links.length ? null : note("In a card’s wording, choose Insert placeholder."),
        ),
      );
    }
    async function save(remove) {
      if (remove && uses().length) {
        problem.textContent = "Remove the token from its cards first. See Used by.";
        problem.scrollIntoView({ block: "nearest" });
        return;
      }
      if (remove && !(await sure("Remove this placeholder?", original.Word.Image ? "The image will stay in your project." : "This can’t be undone.", "Remove placeholder"))) return;
      const w = edit.word,
        image = edit.kind === "icon";
      const Draft = image ? { ID: w.ID, Name: w.Name, Fallback: w.Fallback, Image: w.Image } : { ...w, Image: "" };
      const { error } = await ask({
        do: "save placeholder",
        Word: { Draft, Remove: remove, PNG: image ? edit.png : undefined },
        was: edit.was,
      });
      if (error) {
        problem.textContent = error;
        problem.scrollIntoView({ block: "nearest" });
        return;
      }
      clear(id);
      navigate().replace(remove ? "" : keyOf(w.ID));
      if (edit.back) returnToCard(edit.back, w.ID);
    }
    draw();
    preview();
  }
  return {
    catalog,
    start,
    show,
    keep: () => [...drafts],
    restore: (items) => {
      for (const [k, v] of items ?? []) drafts.set(k, v);
    },
  };
}
