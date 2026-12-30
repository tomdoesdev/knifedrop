import { effectTab } from "./effects.js";
import { make } from "./make.js";
import { words } from "./rule-text.js";
import { tell } from "./question.js";

const spaces = ["game", "debug"];
const keyOf = (space, id) => "effect:" + space + ":" + id;
const entry = (shelf, id) => shelf?.Entries.find((e) => e.ID === id);
const owner = (shelf, attachment) => shelf?.Owners.find((o) => o.Kind === attachment.Kind && o.id === attachment.ID);

const ability = (draft) => draft?.Quick && draft.Quick.Kind !== "item";

// Make trigger names, roles and author-only marker labels searchable even
// when neither the ID nor the in-game wording contains those words.
function category(draft, marker) {
  if (draft?.Status) {
    const kind = draft.Status.Hidden ? "Hidden aura" : "Aura";
    return kind + " · " + (marker ? "Marker" : words(draft.Status.Role || "neutral"));
  }
  if (draft?.Quick) return draft.Quick.Kind === "item" ? "Equipment action" : "Class ability";
  if (draft?.Adds) return "Stat modifier";
  return words(draft?.Rule?.When || draft?.Groups?.[0]?.when || "Reaction");
}

// The Go API checks a whole-workspace revision. After our own write we
// can carry a draft forward only when both the edited block and the optional
// attachment target are byte-for-byte unchanged. On restart we don't have
// both shelves and must let the editor offer recovery instead.
function unaffected(saved, before, after) {
  if (!before || saved.revision !== before.Revision) return false;
  if (saved.id) {
    const original = entry(before, saved.id);
    if (!original || original.Lua !== entry(after, saved.id)?.Lua) return false;
    if (ability(original) && JSON.stringify(original.Uses) !== JSON.stringify(entry(after,saved.id)?.Uses)) return false;
  }
  if (!saved.owner.Kind || saved.owner.Kind === "new_status") return true;
  if (ability(saved.draft)) {
    const current = before.Slots.find(s => s.ID === saved.owner.ID)?.Current;
    if (entry(before,current)?.Lua !== entry(after,current)?.Lua) return false;
  }
  const target = owner(before, saved.owner);
  return target && target.Source === owner(after, saved.owner)?.Source;
}

// Only one editor is mounted. Park the complete rule, undo state, attachment
// and trial script together so switching documents never restarts a fight.
export function workshopLibrary({ navigation, temporary, reload, ...deps }) {
  const shelves = {},
    problems = {},
    parked = new Map();
  let active = "";
  const editor = effectTab({ ...deps, reload, hasDraft: (space,id) => parked.get(keyOf(space,id))?.dirty, openEffect, copyEffect, reuseEffect, savedEffect, discardEffect });

  async function load() {
    await Promise.all(
      spaces.map(async (space) => {
        const { result, error } = await deps.ask({ do: "effects", Workshop: { Workspace: space } });
        problems[space] = error;
        if (error) return;
        result.Entries = [...(result.Entries ?? []), ...(result.Quick ?? []), ...(result.Statuses ?? [])];
        for (const saved of parked.values()) {
          if (saved.space === space && unaffected(saved, shelves[space], result)) saved.revision = result.Revision;
        }
        shelves[space] = result;
      })
    );
  }

  function leave() {
    if (!active) return;
    parked.set(active, editor.keep());
    active = "";
    editor.leave();
  }
  function snapshots() {
    const all = new Map(parked);
    if (active) all.set(active, editor.keep());
    return all;
  }

  function open(doc, options) {
    if (problems[doc.space]) {
      document
        .getElementById("form")
        .append(make("p", { class: "problem" }, problems[doc.space]), make("button", { onclick: reload }, "Reload"));
      return;
    }
    const saved = parked.get(doc.key);
    parked.delete(doc.key);
    editor.open(shelves[doc.space], doc, saved?.draft ? saved : null, options);
    active = doc.key;
  }

  function create(type, space, options = {}, replace = false) {
    if (problems[space]) return tell(problems[space]);
    const key = keyOf(space, temporary("effect"));
    parked.set(key, { space, type });
    if (replace) navigation().replace(key, options);
    else navigation().open(key, options);
  }
  function discardEffect() {
    editor.leave();
    active = "";
    navigation().replace("");
  }
  function copyEffect(copy, recover = false) {
    if (recover) {
      editor.leave();
      active = "";
    }
    create(ability(copy.draft) ? "abilities" : "effects", copy.space, { copy }, recover);
  }

  // Debug auras can reference shipped effects. Open the actual definition
  // in its own workspace, retaining any edits already parked in that tab.
  function openEffect(space, id) {
    navigation().open(keyOf(entry(shelves[space], id) ? space : "game", id));
  }

  function reuseEffect(space, id, attachment) {
    const key = keyOf(space, id);
    if (parked.get(key)?.dirty) {
      tell("This effect has unsaved edits. Save or reset the existing draft before attaching it.");
      return;
    }
    parked.delete(key);
    navigation().open(key, { owner: structuredClone(attachment) });
  }

  function savedEffect(space, id, name) {
    const key = keyOf(space, id);
    if (problems[space] || !entry(shelves[space], id)) {
      tell("Saved, but the catalog could not be refreshed. Reload to review the saved file.");
      return;
    }
    const trial = editor.keep().trial;
    active = "";
    parked.delete(key);
    navigation().replace(key, { notice: "Saved and reopened " + name, trial });
  }

  function catalog() {
    const all = snapshots(),
      docs = new Map();
    for (const space of spaces)
      for (const item of shelves[space]?.Entries ?? []) {
        docs.set(keyOf(space, item.ID), { space, item });
      }
    for (const [key, saved] of all) {
      // A deleted definition with no edits has no document to recover.
      if (!docs.has(key) && (!saved.id || saved.dirty)) docs.set(key, { space: saved.space });
    }
    return [...docs].map(([key, { space, item }]) => {
      const saved = all.get(key);
      const changed = saved?.id && !saved.dirty && saved.revision !== shelves[space]?.Revision;
      const draft = changed ? item : (saved?.draft ?? item);
      const status = draft?.Status,
        type = status ? "auras" : ability(draft) ? "abilities" : (saved?.type ?? "effects");
      const hidden = status?.Hidden;
      const marker =
        status &&
        (status.Effects ? !status.Inline && !status.Effects.length : status.Marker || (!item && !status.Effect));
      const tags = status
        ? [hidden ? "hidden" : "visible", marker ? "marker" : ""]
        : ability(draft) ? [item?.Uses?.length ? "assigned" : "free"] : [draft?.Quick ? "quick" : "rule"];
      // Keep authored labels separate from built-in filters such as
      // "hidden" and "rule", which are also valid user tag names.
      const labels = draft?.Quick ? undefined : (status ?? draft)?.Tags ?? [];
      const uses = item?.Uses ?? [];
      const kind = category(draft, marker);
      const name = draft?.Quick?.Name || draft?.Name || (type === "abilities" ? "New ability" : type === "auras" ? "New aura" : "New effect");
      const look = space === "game" && item && (status ? deps.looks.changed("aura",status.ID) :
        ability(draft) && shelves[space].Slots?.some(s => s.Current === item.ID && s.People.some(id => deps.looks.changed("ability",id))));
      const detail = ability(draft)
        ? [(uses.join(", ") || "Unassigned"), draft.Quick.Charges ? draft.Quick.Charges + " per fight" : ""].filter(Boolean).join(" · ")
        : status
        ? [
            status.Turns ? status.Turns + " turn" + (status.Turns === 1 ? "" : "s") : "Lasting",
            status.Max ? status.Max + " max" : "",
            status.ID,
          ]
            .filter(Boolean)
            .join(" · ")
        : uses.join(", ") || draft?.Text?.replaceAll("{n}", "1") || draft?.ID;
      return {
        key,
        space,
        type,
        name,
        id: item?.ID,
        hidden,
        tags,
        labels,
        uses,
        locked: !!item?.Locked,
        meta: (space === "debug" ? "Debug" : "Game") + " · " + kind + (item?.Locked ? " · Lua" : ""),
        detail,
        search: [draft?.ID, draft?.Text, draft?.Quick?.Description, ability(draft) ? "player action" : "", labels?.join(" "), draft?.Rule?.When, status?.Effects?.map((e) => e.id)].join(" "),
        dirty: !!(saved?.dirty || !item || look),
      };
    });
  }
  function attached(kind, id) {
    return catalog().filter((d) => d.space === "game" && d.uses.includes(kind + " · " + id));
  }
  function restore(work) {
    if (work.rules) {
      for (const [key, snapshot] of work.rules) parked.set(key, snapshot);
    } else if (work.effects?.draft) {
      const saved = work.effects;
      const key = keyOf(saved.space, saved.id || temporary("effect"));
      parked.set(key, saved);
      return key;
    }
  }
  return {
    load,
    open,
    create,
    leave,
    catalog,
    attached,
    restore,
    keep: () => [...snapshots()],
    issue: (type, space) => ["effects", "auras", "abilities"].includes(type) && problems[space],
  };
}
