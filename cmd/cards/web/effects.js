// The simulation supplies legal combinations and evaluates every draft. This
// view owns selection and presentation only, including the trial's command list.
import { wordPicker } from "./placeholders.js";
import { auraEffects, auraSummary, mergeEffects, restoreStatus } from "./aura-effects.js";
import { repaint, changeRows, focusField } from "./focus.js";
import { actionRows, switchTrigger, modifierFields } from "./actions.js";
import { metricFields, available, presence, isFlag } from "./metrics.js";
import { actionBar, formSection, previewQueue } from "./editor.js";
import { make as el } from "./make.js";
import { words, measure, comparisons, describe, calculation } from "./rule-text.js";
import * as hints from "./hints.js";
import { choice, combatRole, picker, segments, statusChoice, tagPicker } from "./picker.js";
import { sure, tell } from "./question.js";

const $ = id => document.getElementById(id);
const button = (label, run, primary = false) => el("button", { type: "button", class: primary ? "main" : "", onclick: run }, label);
const small = text => el("p", { class: "small quiet" }, text);
const box = (label, control) => el("label", { class: "rule-field" }, el("span", {}, label), control);
const row = (...children) => el("div", { class: "rule-row" }, ...children);
const check = (label, checked, update) => el("label", {}, el("input", { type: "checkbox", checked, onchange: e => update(e.target.checked) }), " " + label);

// The simulation supplies the legal keys. Group the longer lists for browsing,
// leaving new keys visible even before they have a category.
const triggerGroups = {
  "Fight and turn": ["on_fight_start", "on_turn", "on_wait", "on_fight_end"],
  "Cards and abilities": ["on_play", "on_item", "on_ability", "on_chain", "on_finisher", "on_clear", "on_overexert"],
  "Dice": ["on_die_rolled", "on_die_spent", "on_die_turned", "on_die_unused"],
  "Cost and damage": ["before_cost", "before_attack", "before_scale", "before_blow"],
  "Attacks": ["on_attack", "on_blow", "on_hit", "on_kill", "on_break", "on_push", "on_moved", "on_collide", "on_strike", "on_act"],
  "Health and defence": ["on_health_loss", "on_enemy_loss", "on_hurt", "on_unhurt", "on_guarded", "on_dodge", "on_blind", "on_blind_early"],
  "Enemy moves": ["on_landing", "on_enemy_move","on_hurting","on_miss","on_swing","on_death"],
  "Status lifecycle": ["on_applied","on_raised","before_removed","on_time_up","after_removed","on_giver_died","on_called_back"],
};
const valueGroups = {
  "Effect": ["strength", "one", "size"],
  "Cards and streaks": ["same", "same_copy", "attack_streak", "same_target", "interrupted", "is_attack", "is_defensive", "printed_cost", "repeat", "blow_number", "hand"],
  "Health and defence": ["health", "missing", "block", "target_health", "health_before", "health_after", "lost", "healed", "target_loss", "front_loss", "enemy_loss", "enemy_healed", "aura_loss", "enemy_aura_loss"],
  "Dice": ["dice_used", "die_shows"],
  "Exertion": ["exertion", "spent", "room", "cards_paid", "dodge_paid", "forced", "recovered", "opening", "peak", "locked", "pips_locked", "strains"],
  "This round": ["round", "plays", "attacks", "hits", "items", "abilities", "enemies", "enemy_attacks", "preparations"],
  "Event details": ["from_aura", "physical", "fire", "poison", "true_damage", "preparation"],
  "Previous action or round": ["last_action_lost", "last_action_enemy_loss", "previous_spent", "previous_end", "previous_lost", "previous_enemy_loss"],
  "Whole fight": ["fight_plays", "fight_spent", "fight_lost", "fight_enemy_loss"],
};

// Keep related keys together without hiding a newly supported game key.
function fieldPicker(label, list, value, update, descriptions, groups = {}, auras, metrics, tags) {
  const name = descriptions === hints.values ? measure : words;
  const remaining = new Set(list);
  const choices = [];
  function include(id, group) {
    if (remaining.delete(id)) choices.push({ id, name: name(id), says: descriptions[id], group });
  }
  for (const [group, keys] of Object.entries(groups)) {
    for (const id of keys) include(id, group);
  }
  for (const id of remaining) include(id);
  return auras ? metricFields(label, choices, value, auras.map(statusChoice), update, list.includes("target_health"), metrics, tags) : picker(label, choices, value, update);
}

// Apply only changes relative to the parked baseline. Ordered actions
// are one field because row indices don't survive insertions and moves.
function reviewedFields(saved, latest, part) {
  const edits = [], conflicts = [];
  function compare(group, keys) {
    const previous = saved.baseline?.draft;
    const fields = draft => (group ? draft?.[group] : draft);
    for (const key of keys) {
      const mine = fields(saved.draft)?.[key], disk = fields(latest)?.[key];
      const before = fields(previous)?.[key];
      const text = value => JSON.stringify(value) ?? "(none)";
      if (text(mine) === text(disk) || (previous && text(mine) === text(before))) continue;
      let pick;
      if (!previous || text(disk) !== text(before)) {
        pick = el("select", {"aria-label":"Resolve " + key},
          el("option", {value:""}, "Choose a version…"),
          el("option", {value:"disk"}, "Keep disk version"),
          el("option", {value:"draft"}, "Use my draft"));
        conflicts.push(el("section", {}, el("strong", {}, key + " changed in both versions"),
          el("pre", {}, "Disk  " + text(disk) + "\nDraft  " + text(mine)), pick));
      }
      edits.push({group,key,mine,pick});
    }
  }
  if (part === "Quick") compare(part, ["Name","Description","Role","Charges","Keywords","Does"]);
  if (part === "Status") {
    compare("", ["Name"]);
    compare(part, ["Role","Hidden","More","Max","Turns"]);
  }
  return {
    conflicts,
    ready() {
      const unresolved = edits.find(e => e.pick && !e.pick.value);
      unresolved?.pick.focus();
      return !unresolved;
    },
    apply(draft) {
      for (const {group,key,mine,pick} of edits) {
        if (pick?.value !== "disk") (group ? draft[group] : draft)[key] = structuredClone(mine);
      }
    },
  };
}

const templates = {
  sequence: { name: "Action list", says: "Combine actions and add more triggers to the same effect." },
  ticks: { name: "Damage each turn", says: "The status holder takes typed damage based on the number of stacks." },
  through: { name: "Through block", says: "An enemy gives the player a status when an attack gets past block." },
  stat: { name: "Stat while active", says: "Modify a stat for as long as the holder has this status." },
  again: {name:"Repeat an attack",When:"before_repeat",Do:"repeat_attack",Value:"one",Cap:1,says:"Repeat all the attack’s actions once. A repeat still costs one card."},
  streak: { name: "Consecutive damage", When: "before_attack", Do: "damage", Value: "same", Cap: 2, says: "Each consecutive play of the same card adds damage, up to 2." },
  discount: { name: "Repeat discount", When: "before_cost", Do: "discount", Value: "same", Cap: 1, says: "Playing the same card again takes a die that shows 1 less." },
  reserve: { name: "Next-turn protection", When: "on_wait", Do: "gain", Value: "spent", Cap: 10, says: "Turn this round’s card and dodge costs into Protection next turn." },
  guard: { name: "Protection per attack", When: "on_attack", Do: "gain", Value: "strength", Cap: 10000, says: "Gain Protection for each attack, including repeats." },
  ability: { name: "Ability based on enemy losses", When: "on_ability", Do: "block", Value: "front_loss", Cap: 10, says: "Use your ability to gain block based on health lost by the front enemy." },
  jacket: { name: "Block on activation", When: "on_item", Do: "block", Value: "strength", Cap: 10, says: "Gain block when you activate equipment." },
};
const fixture = () => ({ Health: 50, TargetHealth: 100, Exertion: 0, Enemy: "debug_target", Status: "", Stacks: 1,
  Hand: ["debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_pause"], Steps: [] });
const noOwner = () => ({ Kind: "", ID: "", Strength: 1 });

export function effectTab({ editLua, looks, state, ask, difference, hasDraft, savedEffect, openEffect, copyEffect, reuseEffect, discardEffect, reload, termChoices }) {
  let space = "debug", shelf, original, draft, owner = noOwner(), trial = fixture(), dirty = false;
  let status = {}, baseline, undo, pending, templateKey = "";
  const queue = previewQueue();
  let revision = 0, notice = "";
  const active = () => state.view === "effects";
  const trigger = () => shelf.Triggers.find(t => t.When === draft?.Rule.When);
  const isAbility = () => draft?.Quick && draft.Quick.Kind !== "item";
  const tagsOnly = () => !!original?.Locked && !draft.Quick && !original.TagsLocked;
  const request = () => ({ TagsOnly: tagsOnly(), Workspace: space, Revision: shelf.Revision, Original: original?.Lua ?? "", Draft: draft, Attach: owner, Trial: trial, Status: status });
  const safe = async () => !(pending?.dirty || dirty) || sure("Discard your changes?", "This " + (isAbility() ? "ability" : "effect") + " has changes you haven’t saved.", "Discard changes");
  const stateOfRule = () => structuredClone({ draft, owner, status, templateKey, dirty });
  function applySnapshot(snapshot) {
    ({ draft, owner, status, templateKey, dirty } = structuredClone(snapshot));
    if (draft.Status) draft.Status = restoreStatus(draft.Status,original?.Status);
  }

  // Persist data only. A fresh library must validate the original source before
  // a recovered draft can edit an existing definition or attachment.
  function keep() {
    if (pending) return pending;
    if (!draft || !shelf) return null;
    return { space, revision: shelf.Revision, tagsOnly: tagsOnly(), id: original?.ID, baseline, trial, undo, ...stateOfRule() };
  }

  function leave() {
    queue.cancel();
    ++revision;
  }

  function recover() {
    const saved = pending;
    const entry = shelf.Entries.find(e => e.ID === saved.id);
    const ability = saved.draft.Quick && saved.draft.Quick.Kind !== "item";
    if (ability) {
      // Older Studio versions kept only the combined owner and ability
      // caption. A missing name in these drafts is never an author rename.
      for (const snapshot of [saved,saved.baseline,saved.undo]) {
        const q = snapshot?.draft?.Quick;
        if (q && q.Name == null) q.Name = entry?.Quick.Name ?? snapshot.draft.Name.split(" · ").slice(1).join(" · ");
      }
      // A new ability has no disk version to merge. Recheck its ID and
      // require a fresh assignment if the workspace changed on restart.
      if (!saved.id && saved.revision !== shelf.Revision) {
        for (const snapshot of [saved,saved.baseline,saved.undo]) {
          if (snapshot) snapshot.owner = noOwner();
        }
        notice = "Project changed. Check the ability and choose the adventurer again.";
        saved.revision = shelf.Revision;
      }
    }
    if (saved.revision !== shelf.Revision && !saved.dirty && saved.id) {
      pending = null;
      return choose(entry);
    }
    // An unsaved new aura has no block to merge. Reload its draft and let
    // the usual ID and effect checks validate it against the new shelf.
    if (saved.revision !== shelf.Revision && (saved.id || !saved.draft.Status)) {
      const part = saved.tagsOnly ? "Tags" : saved.draft.Status ? "Status" : saved.draft.Quick ? "Quick" : "";
      const mine = saved.draft.Status ?? saved.draft;
      const initialTags = (saved.baseline?.draft.Status ?? saved.baseline?.draft)?.Tags ?? [];
      const changedTags = JSON.stringify(mine.Tags ?? []) !== JSON.stringify(initialTags);
      const reviewTags = !changedTags || !entry?.TagsLocked;
      const review = reviewedFields(saved,entry,part);
      const merged = part === "Status" ? mergeEffects(saved.baseline?.draft.Status, saved.draft.Status, entry?.Status) : undefined;
      // Keep the recovery offer across tab switches and reloads until the
      // designer decides. A copy must never silently overwrite the new file.
      $("form").replaceChildren(el("h2", {}, "Recover " + saved.draft.Name),
        el("p", {}, part ? "This definition changed on disk. Review your draft before merging it into the current version." : "The source changed. Recover your draft as a new effect and review where to attach it."),
        part ? el("pre",{},JSON.stringify(saved.tagsOnly ? mine.Tags : saved.draft[part],null,2)) : null,
        !reviewTags ? small("The latest tag list is computed or commented. Your draft is kept separately.") : null,
        merged === null ? el("p",{class:"problem"},"Both versions changed the same effect, or the mapping now uses custom Lua. The draft is kept separately.") : null,
        ...review.conflicts,
        part && entry && (!entry.Locked || saved.tagsOnly) && reviewTags && merged !== null ? button("Review on latest version", () => {
          if (!review.ready()) return;
          pending = null;
          choose(entry);
          const before = stateOfRule();
          review.apply(draft);
          if (part === "Status") draft.Status.Effects = merged;
          if (changedTags) {
            // Merge membership changes against the original set. Preserve
            // tags added on disk while the draft was parked.
            const current = draft.Status ?? draft;
            const kept = (current.Tags ?? []).filter(t => !initialTags.includes(t) || mine.Tags.includes(t));
            current.Tags = kept.concat(mine.Tags.filter(t => !initialTags.includes(t) && !kept.includes(t)));
          }
          undo = before;
          dirty = true;
          refresh();
        }) : null,
        ability && saved.owner.Kind ? small("Choose the adventurer again after reviewing your changes.") : null,
        row(!part || ability ? button("Recover a copy", () => {
          copyEffect(saved,true);
        }, true) : null, button("Discard draft", () => {
          pending = null;
          if (entry) choose(entry); else discardEffect();
        })));
      return;
    }
    pending = null;
    original = entry ?? null;
    applySnapshot(saved);
    // A migrated draft may be edited again, then meet a later disk
    // conflict. Keep the original strengths as its three-way merge base.
    const initial = saved.baseline?.draft;
    if (initial?.Status) initial.Status = restoreStatus(initial.Status,original?.Status);
    start(saved.trial, saved.baseline, saved.undo);
  }

  function duplicate(setup = fixture()) {
    if (isAbility()) return createAbility(draft.Quick);
    original = null;
    draft.Name += " copy";
    const base = draft.ID.slice(0, 86) + "_copy";
    draft.ID = base;
    for (let n = 2; shelf.Entries.some(e => e.ID === draft.ID); n++) draft.ID = base + n;
    if (owner.Kind !== "new_status") owner = noOwner();
    dirty = true;
    start(setup);
  }

  function kinds() {
    const keys = new Set(shelf.Owners.map(o => o.Kind));
    return [...keys].map(id => [id, words(id), hints.attachments[id]]);
  }

  const needsCard = a => ["card", "fragment"].includes(a.Kind);
  const ownerName = a => shelf.Owners.find(o => o.Kind === a.Kind && o.id === a.ID)?.name ?? a.ID;
  function acceptsCard(entry) {
    if (entry.Quick || entry.Status || entry.Only === "them") return false;
    const cardTrigger = when => state.hooks[when]?.Card;
    return entry.Rule.When ? cardTrigger(entry.Rule.When) : (entry.Groups ?? []).every(g => cardTrigger(g.when));
  }

  function compatible(entry, a) {
    return !entry.Locked && needsCard(a) && acceptsCard(entry)
      && !entry.Uses?.includes(a.Kind + " · " + a.ID);
  }

  // Reusing a rule keeps the chosen card. The designer can still see every
  // other attachment before making a change to the shared definition.
  function reuse() {
    if (!needsCard(owner)) return "";
    const options = shelf.Entries.filter(e => compatible(e, owner)).map(e => ({
      id: e.ID, name: e.Name, says: e.Text.replaceAll("{n}", String(owner.Strength)),
    }));
    return picker("Use existing rule", [{ id: "", name: "Choose a compatible effect" }, ...options], "", id => {
      if (!id) return;
      reuseEffect(space,id,owner);
    });
  }

  // A one-turn marker needs no effect, artwork or extra attachment.
  // Use the same namespaced key as saved entries, even for recovered drafts.
  function createAura() {
    original = null;
    owner = noOwner();
    status = {};
    templateKey = "";
    dirty = false;
    const id = suggestedID("New aura");
    draft = { ID: "aura:" + id, Name: "New aura", Text: "", Rule: { When: "", Conditions: [] },
      Status: { ID: id, Max: 1, Turns: 1, More: "starts_again", Hidden: true, Role: "", Effects: [] } };
    start();
  }

  // Give recovery actions some spent exertion to recover during a trial.
  // This affects only a fresh ability trial, never a parked fight.
  const abilityFixture = () => ({...fixture(), Exertion:4});

  // Duplicate the editable data, never the source identity or any
  // assignment. Saving a copy must not change the original adventurer.
  function createAbility(source) {
    const name = source ? source.Name + " copy" : "New ability";
    const base = suggestedID(name).slice(0,86);
    let id = base;
    for (let n = 2; shelf.Entries.some(e => e.ID === "ability:" + id); n++) id = base + "_" + n;
    const quick = source ?? { Charges: 1, Description: "", Role: "", Keywords: [], Does: [{name:"block",args:[3]}] };
    original = null;
    owner = noOwner();
    status = {};
    templateKey = "";
    dirty = true;
    draft = { ID: "ability:" + id, Name: name, Text: "", Rule: { When: "", Conditions: [] },
      Quick: { ...quick, Kind:"ability", Owner:id, Name:name } };
    start(abilityFixture());
    $("ability-name").select();
  }

  async function create(key, attachment = noOwner()) {
    const { name, When, Do, Value, Cap } = templates[key];
    if (!When) return createList(key, name, attachment);
    const detach = needsCard(attachment) && !shelf.Triggers.find(t => t.When === When).Card;
    if (detach && !(await sure("Continue without the attachment?", "This template can’t run on " + ownerName(attachment) + ".", "Continue"))) return refresh();
    original = null;
    templateKey = key;
    owner = detach ? noOwner() : attachment;
    status = owner.Kind === "new_status" ? status : {};
    dirty = false;
    const gain = Do === "gain";
    draft = { ID: (space === "debug" ? "debug_" : "") + key + "_effect", Name: name, Text: "", Once: false,
      Rule: { When, Do, Value, Cap, Times: 1, Divide: 1, Minimum: 0, Add: 0, RoundUp: false,
        Aura: gain ? "protection" : "", Turns: gain ? 1 : 0, Delay: key === "reserve" ? "next" : "", Conditions: [], Any: false } };
    draft.Text = wording();
    start();
  }

  async function createList(key, name, attachment) {
    const group = (when, action, ...args) => ({when,does:[{name: action,args}]});
    const groups = {
      sequence: [group("on_kill","recover",4)], ticks:[group("on_turn","hurt",1,"fire",{value:"strength"})],
      through:[group("on_hurting","gain","bleeding",1,{value:"strength"})], stat:[],
    };
    const incompatible = needsCard(attachment) && ["ticks","through"].includes(key);
    if (incompatible && !(await sure("Continue without the card?", "This trigger needs a lasting status.", "Continue"))) return refresh();
    original = null;
    templateKey = key;
    owner = incompatible ? noOwner() : attachment;
    status = {}; dirty = false;
    draft = { ID: (space === "debug" ? "debug_" : "") + key + "_effect", Name:name, Once:false, Rule:{When:"",Conditions:[]},
      Adds:key === "stat" ? "damage_dealt" : "", Only:key === "through" ? "them" : "", Bad:key === "ticks",
      Groups:groups[key], Text: { sequence:"When you defeat an enemy, recover 4 exertion.", ticks:"Take {n} fire damage each turn.",
        through:"When an attack gets past block, give the player Bleeding {n}.", stat:"Deal {n} more damage." }[key] };
    start({...fixture(),EnemyHolder:key === "through"});
  }

  // Action edits share the rule editor's undo, recovery and validation.
  // Redraw only structural changes so typing keeps the cursor in place.
  function editList(apply, redraw = true, typing = "") {
    undo = stateOfRule();
    apply();
    dirty = true;
    if (redraw) draw();
    schedule(!!typing);
  }

  // Quick actions and aura entries are not effects, even in the debug overlay.
  const effectChoices = () => space === "game" ? state.effects : [...state.effects,
    ...(shelf.Entries.filter(e => !e.Status && !e.Quick).map(e => ({ id: e.ID, name: e.Name, says: e.Text, consumesOwnStacks:e.ConsumesOwnStacks })))];

  function actions(list, id, when) {
    const forms = { hooks: state.hooks, options: state.options, tags: tagChoices(), auraChoices: () => shelf.Auras.map(statusChoice), termChoices,
      negatives: () => shelf.Negatives, enchantments: () => state.enchantments, cards: () => shelf.Owners.filter(o => o.Kind === "card"),
      effects: effectChoices };
    return actionRows(state.deeds, forms, list, id, (apply, redraw, typing) => editList(() => apply(list), redraw, typing), when);
  }

  function reactionSections() {
    const groups = draft.Groups ?? [];
    const keys = Object.keys(state.hooks).filter(key => !needsCard(owner) || state.hooks[key].Card);
    const free = keys.filter(key => !groups.some(g => g.when === key));
    const categories = { ...triggerGroups, Modifiers: keys.filter(key => state.hooks[key].Modifier),
      Interceptions: keys.filter(key => state.hooks[key].Stop) };
    const sections = groups.map((group,i) => formSection("Trigger " + (i + 1),
      row(fieldPicker("Trigger", keys.filter(k => k === group.when || free.includes(k)), group.when, async key => {
        if ((group.does?.length || group.answer) && !(await sure("Change the trigger?", "Actions and amounts that don’t work with it will be removed.", "Change trigger"))) return refresh();
        editList(() => switchTrigger(state, group, key));
      },hints.triggers,categories),
      button("Remove trigger",() => changeRows(() => editList(() => groups.splice(i,1)),
        ".reaction-group", i, ".picker > button", "#add-trigger"))),
      ...(group.answer ? [modifierFields(state, group, v => editList(() => group.answer = v))]
        : actions(group.does, "reaction-" + i, group.when))));
    sections.forEach(section => section.classList.add("reaction-group"));
    if (free.length) {
      const add = button("Add trigger", () => changeRows(() => editList(() => {
        (draft.Groups ??= []).push(switchTrigger(state, {}, ["on_play", "on_attack", "on_hit"].find(k => free.includes(k)) ?? free[0]));
      }), ".reaction-group", groups.length, ".picker > button", "#add-trigger"));
      add.id = "add-trigger";
      sections.push(add);
    }
    return sections;
  }

  const replacement = () => shelf.Slots?.find(s => s.ID === owner.ID);
  const replacementText = s => s.Name + " will use " + draft.Quick.Name + " instead of " + s.Ability +
    ". The previous ability stays in the library.";

  function assignment() {
    const uses = original?.Uses ?? [];
    if (draft.Quick.Kind === "adventurer") {
      return small("Used by " + uses.join(", ") + ". Duplicate to make a reusable ability for another adventurer.");
    }
    const slots = (shelf.Slots ?? []).filter(s => s.Current !== original?.ID);
    const choices = [["", uses.length ? "Keep assignments" : "Keep unassigned", "Save without replacing an ability."],
      ...slots.filter(s => !s.Locked).map(s => [s.ID, s.Name, "Currently using " + s.Ability])];
    const selected = replacement();
    const pick = choice("Give to", choices, owner.ID, id => editList(() => {
      owner = id ? { Kind:"adventurer", ID:id, Strength:1 } : noOwner();
      trial.Steps = [];
    }));
    return el("div", {},
      small(uses.length ? "Used by " + uses.join(", ") + (uses.length > 1 ? ". Changes apply to everyone listed." : ".") :
        "Each adventurer has one ability. Save to the library or choose who will use it."),
      choices.length > 1 ? pick : "",
      el("p", { class:"small", id:"replacement" }, selected ? replacementText(selected) : ""),
      ...slots.filter(s => s.Locked).map(s => small(s.Name + " · " + s.Locked)));
  }

  // Ability tooltips get the static action values and icons. Live card
  // calculations require a played card and do not have that context here.
  let abilityKeys = [];
  function abilityFields(field) {
    const q = draft.Quick;
    const text = el("textarea", { placeholder:"Leave blank to use the action wording",
      oninput:e => change(q,"Description",e.target.value,false,true) }, q.Description);
    const icons = (state.words.Entries ?? []).filter(e => e.Word.Image);
    return formSection("Adventurer ability",
      row(field("Ability name","Name","ability-name",false,q),
        q.Kind === "ability" ? field("Lua ID","Owner","ability-id",!!original,q) : ""),
      assignment(),
      box("Ability description", text),
      wordPicker(text, icons, () => abilityKeys));
  }

  function drawActions(head, field, template) {
    const quick = draft.Quick;
    const statLabels = { damage_lost: "Less damage dealt per hit", damage_stopped: "Damage prevented per hit", fewer_turns: "Shorter wind-up", extra_turns: "Longer wind-up",
      more_dice: "Extra dice each turn", fewer_dice: "Fewer dice each turn", breath_gained: "Extra recovery", breath_lost: "Reduced recovery", max_health_lost: "Max health lost (%)", max_health_gained: "Enemy max health gained (%)" };
    const stats = [["", "None"], ...state.options.Stats.map(id => [id, statLabels[id] ?? words(id)])];
    const parts = quick ? [
      isAbility() ? abilityFields(field) : "",
      formSection(quick.Kind === "item" ? "Using this equipment" : "When used",
        combatRole(quick.Role, v => change(quick, "Role", v)),
        row(numeric("Uses per fight",quick,"Charges",1,99),
          check("Movement action", quick.Keywords?.includes("movement"), v => change(quick,"Keywords",v ? ["movement"] : []))),
        small("You can use 1 item and your ability each turn. You can’t use movement actions while Immobilized."),
        ...actions(quick.Does,"active"))
    ] : [
      original ? button("Duplicate",() => copyEffect(keep())) : template,
      row(field("Name","Name","effect-name"),field("Lua ID","ID","effect-id",!!original)),
      tagField(draft),
      formSection("While active",row(
        choice("Applies to",[["","Any holder"],["you","Player"],["them","Enemy"]],draft.Only ?? "",v => change(draft,"Only",v)),
        choice("Modify stat",stats,draft.Adds ?? "",v => change(draft,"Adds",v))),
        small("Each stack contributes the effect strength to the chosen stat."),
        picker("Play negative cards as", [{ id: "", name: "No change" }, ...shelf.Owners.filter(o => o.CanLend)],
          draft.PlayAs ?? "", v => change(draft, "PlayAs", v)),
        row(check("Harmful",draft.Bad,v => change(draft,"Bad",v)),check("Once per turn",draft.Once,v => change(draft,"Once",v)))),
      ...reactionSections(),
      box("In-game description",el("textarea",{id:"effect-text",rows:3,oninput:e => change(draft,"Text",e.target.value,false,true)},draft.Text)),
      small("Update this wording when actions change. Use {n} for strength × stacks."),
      formSection("Attach",attachments())
    ];
    repaint($("form"),head,auraOwners(),...parts,el("p",{id:"effect-summary",hidden:!!quick,class:"rule-summary"}),looking(),el("div",{id:"effect-source"}));
  }

  function choose(entry, attachment = noOwner(), setup) {
    original = entry;
    templateKey = "";
    const { ID, Name, Text, Once, Rule, Groups, Adds, PlayAs, Only, Bad, Quick, Status, Tags } = entry;
    draft = structuredClone({ ID, Name, Text, Once, Rule, Groups, Adds, PlayAs, Only, Bad, Quick, Status, Tags });
    draft.Rule.Conditions ??= [];
    owner = attachment;
    status = {};
    dirty = !!attachment.Kind;
    const initial = isAbility() ? abilityFixture() :
      {...fixture(),EnemyHolder:draft.Only === "them" || draft.Groups?.some(g => g.when === "on_hurting")};
    start(setup ?? initial);
  }

  function start(setup = fixture(), initial = stateOfRule(), previous = null) {
    leave();
    baseline = initial;
    undo = previous;
    trial = setup;
    $("result").replaceChildren();
    $("form").replaceChildren();
    draw(); $("form").scrollTop = 0;
    schedule();
  }

  function reset() {
    const before = stateOfRule();
    applySnapshot(baseline);
    undo = before;
    refresh();
  }

  function undoChange() {
    applySnapshot(undo);
    undo = null;
    refresh();
  }

  const suggestedID = name => (space === "debug" ? "debug_" : "") + name.toLowerCase().replace(/[^a-z0-9]+/g,"_").replace(/^_+|_+$/g,"");

  // Preserve authored descriptions until the designer requests generated text.
  const wording = () => draft.Rule.When ? describe(draft, shelf.Auras) : null;

  function change(object, key, value, redraw = false, typing = false) {
    undo = stateOfRule();
    const auto = draft.Text === wording();
    // A new rule starts with one turn of Protection. When picking a
    // marker, use its own timer instead of inheriting that template value.
    if (key === "Aura" && !original && object.Aura === "protection" && object.Turns === 1 &&
        shelf.Auras.some(a => a.id === value && a.hidden)) {
      object.Turns = 0;
      redraw = true;
    }
    const previousID = (draft.Status ?? draft).ID;
    if (object === draft && key === "Name" && !original &&
        (previousID === suggestedID(draft.Name) || (templateKey && previousID === suggestedID(templateKey + "_effect")))) {
      const id = suggestedID(value);
      (draft.Status ?? draft).ID = id;
      $("effect-id").value = id;
    }
    if (isAbility() && object === draft.Quick && key === "Name" && !original && object.Owner === suggestedID(object.Name)) {
      object.Owner = suggestedID(value);
      $("ability-id").value = object.Owner;
    }
    object[key] = value;
    if (isAbility()) {
      const q = draft.Quick;
      draft.Name = q.Name;
      if (q.Kind === "ability") draft.ID = "ability:" + q.Owner;
      if ($("replacement") && replacement()) $("replacement").textContent = replacementText(replacement());
    }
    if (draft.Status) draft.ID = "aura:" + draft.Status.ID;
    if (auto && key !== "Text") draft.Text = wording();
    dirty = true;
    if (redraw) draw();
    schedule(typing);
  }

  function numeric(label, obj, key, min = 0, max = 10000) {
    return box(label, el("input", { type: "number", min, max, value: obj[key], oninput: e => {
      if (obj === trial) { trial[key] = Number(e.target.value); restart(true); }
      else change(obj, key, Number(e.target.value), false, true);
    }}));
  }

  // Compute the complete change first. Cancelling must leave the old picker
  // selection, attachment, conditions and even a zero duration intact.
  async function configure(when, action) {
    const r = draft.Rule;
    const t = shelf.Triggers.find(t => t.When === when);
    const next = t.Actions.includes(action) ? action : t.Actions[0];
    const aura = ["gain", "apply"].includes(next);
    const modifier = when.startsWith("before_");
    const detach = !t.Card && needsCard(owner);
    const losses = [];
    if (detach) losses.push("Detach " + owner.Kind + " " + ownerName(owner));
    if (next !== action) losses.push("Replace " + words(action) + " with " + words(next));
    if (!available(t.Values, r.Value)) losses.push("Replace " + measure(r.Value) + " with effect strength");
    for (const c of r.Conditions) {
      if (!available(t.Values, c.Value)) losses.push("Remove check for " + measure(c.Value));
    }
    if (modifier && draft.Once) losses.push("Remove the once per turn limit");
    const immediate = modifier || when === "on_fight_end";
    if (immediate && r.Delay) losses.push("Remove delayed delivery");
    if (!aura && r.Aura) losses.push("Remove " + words(r.Aura) + " and its duration");
    if (losses.length && !(await sure("Apply these changes?", losses.join("\n"), "Apply changes"))) return refresh();
    undo = stateOfRule();
    const auto = draft.Text === wording();
    Object.assign(r, { When: when, Do: next, Value: available(t.Values, r.Value) ? r.Value : "strength",
      Conditions: r.Conditions.filter(c => available(t.Values, c.Value)), Delay: immediate ? "" : r.Delay,
      Aura: aura ? r.Aura || "protection" : "", Turns: aura ? (r.Aura ? r.Turns : 1) : 0 });
    if (modifier) draft.Once = false;
    if (detach) owner = noOwner();
    if (auto) draft.Text = wording();
    dirty = true; refresh();
  }

  // A picker updates its caption before calling us. Repaint the unchanged
  // model too when the designer cancels a switch.
  function refresh() {
    draw();
    schedule();
  }

  // Promote an immediate result to an ordered list only when all of its
  // inputs can be preserved. Undo restores the original rule and wording.
  function expandResult(r) {
    if (!r.When.startsWith("on_") || r.Delay || r.Conditions.length || !["one","strength","size"].includes(r.Value)) return "";
    const convert = () => editList(() => {
      const args = r.Aura ? [r.Aura, r.Times] : [r.Times];
      if (r.Turns) args.push(r.Turns);
      const options = {value:r.Value, divide:r.Divide, round_up:r.RoundUp, add:r.Add, minimum:r.Minimum, cap:r.Cap};
      if (r.Do === "apply") options.target = "selected";
      args.push(options);
      draft.Groups = [{when:r.When, does:[{name:r.Do,args}]}];
      draft.Rule = {When:"",Conditions:[]};
      draft.Only = "you";
      templateKey = "sequence";
    });
    return button("Use an action list", () => {
      convert();
      focusField($("form").querySelector(".reaction-group .picker > button"));
    });
  }

  function draw() {
    const r = draft.Rule;
    const head = el("div", { class: "row" }, el("h2", {}, original ? original.Name : draft.Status ? "New aura" : isAbility() ? "New ability" : "New effect"),
      el("span", { class: "badge" }, space === "debug" ? "Debug only" : "Game content"),
      original && editLua({file:original.File, lua:original.Lua, where:original.Where}, space));
    if (original?.Locked) {
      actionBar();
      repaint($("form"), head, el("p", { class: "rule-summary" }, original.Text.replaceAll("{n}", "1") || "Custom effect"),
        !draft.Quick ? tagField(draft.Status ?? draft) : "",
        small(tagsOnly() ? "You can edit tags here. The custom behavior stays in its Lua file." : original.Locked),
        draft.Status ? links(draft.Status,true) : auraOwners(), looking(), original.Lua ? el("details", { class: "changes" }, el("summary", {}, "Lua source · " + original.File), el("pre", {}, original.Lua)) : "");
      repaint($("result"), el("h2", {}, "Used by"), small(original.Uses?.join(", ") || "No direct attachments found"),
        el("div", {id:"effect-source"}));
      return;
    }
    const field = (label, key, id, disabled, obj = draft) => box(label, el("input", { id, disabled, value: obj[key], oninput: e => change(obj, key, e.target.value, false, true) }));
    if (draft.Status) return drawAura(head, field);
    const template = picker("Start from", Object.entries(templates).map(([id, t]) => ({ id, ...t })), templateKey, async key => {
      if (key === templateKey) return;
      if (await safe()) create(key, owner); else refresh();
    });
    if (isAbility()) return drawActions(el("div", { class:"effect-heading" }, head,
      el("div",{class:"row"},
        original?.Quick.Kind === "ability" && !original.Uses?.length ? button("Remove ability",removeAbility) : "",
        button("Duplicate", () => copyEffect(keep())))),field,template);
    if (!r.When) return drawActions(head, field, template);
    const repeatable = !r.When.startsWith("before_");
    const tools = original ? button("Duplicate", () => copyEffect(keep())) : "";
    repaint($("form"), el("div", { class: "effect-heading" }, head, tools),
      auraOwners(), original?.Uses?.length ? small("Shared by " + original.Uses.join(", ")) : "",
      !original ? row(template, reuse()) : "",
      row(field("Name", "Name", "effect-name"), field("Lua ID", "ID", "effect-id", !!original)),
      tagField(draft),
      formSection("Given", r.Conditions.length ? "" : small("Optional. Without conditions, every trigger qualifies."), ...conditions(r)),
      formSection("When",
        row(fieldPicker("Trigger", shelf.Triggers.map(t => t.When), r.When, w => configure(w, r.Do), hints.triggers, triggerGroups),
          repeatable ? check("Once per turn", draft.Once, v => change(draft, "Once", v)) : null)),
      formSection("Then", outcome(r), amount(r),
        repeatable && r.When !== "on_fight_end" ? segments("Deliver", [["", "Immediately"], ["next", "Next turn"], ["playable", "Next playable turn"]], r.Delay, v => change(r, "Delay", v)) : "", expandResult(r)),
      el("section", { class: "rule-summary" }, el("p", { id: "effect-summary" }),
        el("details", { open: $("how")?.open, id: "how" }, el("summary", {}, "How it works"), small(calculation(draft, shelf.Auras))),
        el("details", { open: $("edit-words")?.open, id: "edit-words" }, el("summary", {}, "Edit wording"),
          box("In-game description", el("textarea", { id: "effect-text", rows: 3, oninput: e => change(draft, "Text", e.target.value, false, true) }, draft.Text)),
          button("Use generated wording", () => change(draft, "Text", wording(), true)))),
      formSection("Attach", attachments()), looking(), el("div", { id: "effect-source" }));
  }

  // Visuals belong to the granting aura. Link only actual owners in this
  // workspace, even if another aura happens to have the effect's ID.
  function auraOwners() {
    if (!original || original.Quick || original.Status) return "";
    const owners = shelf.Entries.filter(e => e.Status?.Effects?.some(link => link.id === original.ID));
    return owners.length ? row(...owners.map(e => button("Open aura · " + e.Name, () => openEffect(space, e.ID)))) : "";
  }

  // Hidden statuses have no coin or motion. An effect may share its ID
  // with an aura, while the library entry itself uses the "aura:" prefix.
  function looking() {
    if (space === "game" && isAbility()) {
      const assigned = (shelf.Slots ?? []).filter(s => s.Current === original?.ID);
      return assigned.length ? el("div",{}, ...assigned.map(s => looks.section("ability",s.ID,"",s.Name))) :
        small("Save an assignment to edit the adventurer’s movement and visual effect.");
    }
    if (space !== "game" || !original?.Status || !draft.Status || draft.Status.Hidden) return "";
    return looks.section("aura", original.Status.ID);
  }

  function links(status,locked=false) {
    const options = effectChoices().filter(e => !e.consumesOwnStacks || e.id === status.ID);
    const section = auraEffects(locked ? {...status,EffectsLocked:true} : status, options,
      {change,numeric,open:id=>openEffect(space,id)});
    if (locked) section.querySelector("#effect-summary").textContent=auraSummary(status,options);
    return section;
  }

  // The compiled shelf includes the game when editing debug content,
  // never the reverse. A rule can also use a tag it has just defined.
  function tagChoices() {
    const choices = {...shelf.Tags};
    const type = draft.Status ? "aura" : "effect";
    const mine = (draft.Status ?? draft).Tags ?? [];
    choices[type] = [...new Set([...(choices[type] ?? []), ...mine])].sort();
    return choices;
  }

  function tagField(source, label = "Tags") {
    const selected = source.Tags ?? [];
    if (source !== status && original?.TagsLocked) {
      return el("div", {class:"definition-field"}, el("b", {}, label + " · " + selected.join(", ")),
        small("This tag list is computed or commented. Edit it in Lua."));
    }
    const names = [...new Set([...(shelf.Tags.aura ?? []), ...(shelf.Tags.effect ?? []), ...selected])].sort();
    const options = names.map(id => ({id, name:id}));
    const create = text => {
      const id = text.trim().toLowerCase().replace(/[\s-]+/g,"_");
      if (/^[a-z][a-z0-9_]{0,39}$/.test(id)) return {id, name:id, says:"Create tag"};
    };
    const tags = tagPicker(label, options, selected, {}, next => editList(() => { source.Tags = next; }), create);
    return el("div", {class:"definition-field"}, el("div",{class:"row"},el("b",{},label),
      small("Enter to add · Use letters, numbers and underscores.")),tags);
  }

  function drawAura(head, field) {
    const s = draft.Status;
    repaint($("form"), head, formSection("Aura",
      row(field("Name", "Name", "effect-name"), field("Lua ID", "ID", "effect-id", !!original, s)), tagField(s)),
      links(s),
      formSection("Visibility and duration",...auraSettings(s)),
      looking(), el("div", { id: "effect-source" }));
  }

  // The timer and stacking policy belong to the aura regardless of where
  // the designer creates it. Special Lua endings remain in the source.
  function auraSettings(s) {
    return [
      row(check("Hidden from players", s.Hidden, v => change(s, "Hidden", v, true))),
      small("Hidden auras appear in the builder and test fights only. They need no artwork."),
      row(numeric("Max stacks", s, "Max", 1, Math.max(99, s.Max)),
        numeric(s.Ends ? "Turns · 0 uses ending" : "Turns · 0 lasts all fight", s, "Turns", 0, Math.max(99, s.Turns))),
      s.Ends ? small("Also ends as defined in Lua · " + state.options.Endings[s.Ends]) : "",
      choice("When gained again", [
        ["", "Each grant expires separately", "Each set of stacks keeps its own timer."],
        ["starts_again", "Refresh all stacks", "The newest timer applies to all stacks."],
        ["lasts_longer", "Extend duration", "Add the durations and use the strongest grant."],
      ], s.More, more => change(s, "More", more)),
      combatRole(s.Role, v => change(s, "Role", v), true),
      small("Checks for an offensive or defensive aura use this role. It does not change what the aura does."),
    ];
  }

  // Action, status and duration describe one outcome. Other actions omit
  // both status fields, including from the keyboard navigation order.
  function outcome(r) {
    const action = fieldPicker("Action", trigger().Actions, r.Do, v => configure(r.When, v), hints.actions);
    return el("div", { class: "rule-row outcome", role: "group", "aria-label": "Action details" }, action,
      r.Aura ? picker("Status", shelf.Auras.map(statusChoice), r.Aura, v => change(r, "Aura", v)) : null,
      r.Aura ? numeric("Turns · 0 uses default", r, "Turns", 0, 99) : null);
  }

  // Keep the basis visible even when the optional arithmetic is collapsed.
  function amount(r) {
    return el("div", { class: "rule-amount" },
      fieldPicker("Amount based on", trigger().Values, r.Value, v => change(r, "Value", v, true), hints.values, valueGroups, shelf.Auras, state.options.Metrics, tagChoices()),
      el("details", { class: "calculation", open: $("form").querySelector(".calculation")?.open ?? false },
        el("summary", {}, "Adjust amount and limits"),
        row(numeric("Multiply by", r, "Times", 1, 1000), numeric("Divide by", r, "Divide", 1, 1000),
          check("Round up", r.RoundUp, v => change(r, "RoundUp", v))),
        row(numeric("Add", r, "Add", -10000), numeric("Minimum", r, "Minimum"), numeric("Cap", r, "Cap", 1))));
  }

  function conditions(r) {
    const update = (next, index) => changeRows(() => change(r, "Conditions", next, true),
      ".condition", index, ".picker > button", "#add-condition");
    const items = r.Conditions.map((c, i) => el("div", { class: "rule-row condition", "data-row": "condition-" + i, role: "group", "aria-label": "Condition " + (i + 1) },
      fieldPicker("Check", trigger().Values, c.Value, v => {
        const next = {...c,Value:v};
        if (isFlag(v) !== isFlag(c.Value)) {
          next.Op = isFlag(v) ? "=" : ">=";
          next.Number = 1;
        }
        change(r,"Conditions",r.Conditions.with(i,next),true);
      }, hints.values, valueGroups, shelf.Auras, state.options.Metrics, tagChoices()),
      presence(c.Value,c.Op,c.Number,v => change(c,"Number",v,true)) ??
        row(segments("Compare", comparisons, c.Op, v => change(c, "Op", v)),
          numeric("Number", c, "Number", 0, 1000000)),
      button("Remove", () => update(r.Conditions.toSpliced(i, 1), i))));
    const add = button("Add condition", () => update([...r.Conditions, { Value: "health", Op: "<=", Number: 20 }], r.Conditions.length));
    add.id = "add-condition";
    items.push(row(items.length < 8 ? add : null,
      items.length > 1 ? segments("Match", [[false, "All conditions"], [true, "Any condition"]], r.Any, v => change(r, "Any", v)) : null));
    return items;
  }

  function attachments() {
    const owners = shelf.Owners.filter(o => o.Kind === owner.Kind);
    const choices = kinds().filter(([k]) => acceptsCard(draft) || !["card", "fragment"].includes(k));
    const target = choice("Add to", [["", "Definition only", "Save a reusable effect without attaching it."],
      ["new_status", "New status", "Create a status that grants this effect."], ...choices], owner.Kind, kind => {
      undo = stateOfRule();
      status = { Max: 1, Turns: 0, More: "" };
      owner = { Kind: kind, ID: shelf.Owners.find(o => o.Kind === kind)?.id || "", Strength: 1 };
      dirty = true; refresh();
    });
    const strength = owner.Kind ? numeric("Strength", owner, "Strength", 1, 99) : null;
    if (owner.Kind !== "new_status") {
      return row(target, owner.Kind ? picker(words(owner.Kind), owners, owner.ID, id => change(owner, "ID", id)) : null, strength);
    }
    return el("div", {}, row(target, strength),
      small("Creates a status with this name and ID. Other effects can grant it after you save."),
      tagField(status, "New status tags"), ...auraSettings(status));
  }

  function restart(typing = false) { trial.Steps = []; schedule(typing); }

  function controls(state, ready = false) {
    const store = button(space === "debug" ? "Save in debug" : "Save to game", save, true);
    store.disabled = !ready;
    const back = button("Undo", undoChange);
    back.disabled = !undo;
    const destination = space === "debug" ? "Debug only" : "Game content";
    actionBar(destination + " · " + state, !original ? button("Discard", async () => { if (await safe()) discardEffect(); }) : "", back, button("Reset", reset), tagsOnly() ? "" : button("Try", () => schedule()), store);
  }

  // Author summaries always show what happened, even for silent grants.
  function summary() {
    const s = draft.Status;
    if (s) return auraSummary(s,effectChoices());
    return draft.Text.replaceAll("{n}", String(owner.Strength)) || (draft.Rule.When ? calculation(draft, shelf.Auras) : "No player wording");
  }

  function schedule(typing = false) {
    if (!active()) return;
    if (original?.Locked) {
      if (!tagsOnly()) return;
      if (!dirty) return controls(notice || "Tags");
      controls("Checking tags…");
      queue.run(preview);
      return;
    }
    $("effect-summary").textContent = summary();
    if ($("how")) $("how").querySelector("p").textContent = calculation(draft, shelf.Auras);
    if ($("effect-text") && $("effect-text").value !== draft.Text) $("effect-text").value = draft.Text;
    $("effect-source").replaceChildren();
    controls("Checking…");
    if (!$("trial-result")) mountTrial();
    $("trial-info").replaceChildren(small("Checking the test fight…"));
    $("trial-result").setAttribute("aria-busy", "true");
    $("trial-result").querySelectorAll("button").forEach(b => b.setAttribute("aria-disabled", "true"));
    queue.run(preview, typing);
  }

  async function preview(current) {
    if (!active() || !current()) return;
    const { result, error } = await ask({ do: "try effect", Workshop: request() });
    if (!active() || !current()) return;
    if (tagsOnly()) {
      // Script-backed definitions only stage a metadata patch. Running
      // a hook outside its real owner could give a misleading preview.
      const changes = result?.Changes ?? [];
      if (!error && !changes.length) dirty = false;
      controls(error ? "Check tags" : dirty ? "Unsaved" : "No changes", !error && dirty);
      repaint($("effect-source"), error ? el("p",{class:"problem"},error) : "",
        ...changes.map(c => el("details",{open:true},el("summary",{},c.file),difference(c.was,c.lua))));
      return;
    }
    $("trial-result").removeAttribute("aria-busy");
    if (error) {
      controls("Check the draft");
      $("trial-info").replaceChildren();
      repaint($("trial-result"), el("p", { class: "problem" }, error), button("Restart trial", () => restart()),
        button("Reload", reload));
      return;
    }
    const diffs = result.Changes ?? [];
    if (draft.Status?.Inline && result.AuraText) {
      $("effect-summary").append(el("p",{},result.AuraText));
    }
    if (original && !diffs.length) dirty = false;
    controls(diffs.length ? "Unsaved" : "No changes", !!diffs.length);
    $("effect-source").replaceChildren(el("details", {}, el("summary", {}, "Generated Lua"), el("pre", {}, result.Lua)),
      ...diffs.map(c => el("details", {}, el("summary", {}, c.file), difference(c.was, c.lua))),
      diffs.length ? "" : small("No file changes."),
      small("Conditional effects need playtesting. A fixed budget score may omit them."));
    showFight(result.Trial);
  }

  // Discarding a draft and removing a saved definition are distinct.
  // Recheck dirty state here too, since typing need not redraw the form.
  async function removeAbility() {
    if (dirty) return tell("Save or reset your changes first.");
    if (!(await sure("Remove " + original.Name + "?", "It will be removed from the " + space + " library. This can’t be undone.", "Remove it"))) return;
    const {error} = await ask({do:"save effect",Workshop:{...request(),RemoveAbility:true}});
    if (error) return tell(error);
    discardEffect();
  }

  async function save() {
    const slot = isAbility() && replacement();
    if (slot && space === "game" && looks.changed("ability",slot.ID)) {
      tell("Save or undo " + slot.Name + "’s animation changes before replacing the ability.");
      return;
    }
    if (slot && hasDraft(space,slot.Current)) {
      tell("Save or reset the draft for " + slot.Ability + " before replacing it on " + slot.Name + ".");
      return;
    }
    const warning = slot ? replacementText(slot) + "\n" : "";
    const shared = isAbility() && original?.Uses?.length > 1 ? "This changes the ability for " + original.Uses.join(", ") + ".\n" : "";
    const saved = space === "game" ? "This can affect saved fights." : "";
    if ((space === "game" || warning || shared) && !(await sure(space === "game" ? "Save to the game?" : "Save in debug?", warning + shared + saved, "Save changes"))) return;
    const token = ++revision;
    controls("Saving…");
    const { error } = await ask({ do: "save effect", Workshop: request() });
    if (error) {
      if (active() && token === revision) {
        controls("Save failed", true);
        $("result").prepend(el("p", { class: "problem" }, error));
      }
      return;
    }
    if (!active() || token !== revision) return;
    const label = draft.Quick?.Kind === "adventurer"
      ? ownerName({ Kind:"adventurer",ID:draft.Quick.Owner }) + " · " + draft.Quick.Name
      : draft.Quick?.Name ?? draft.Name;
    savedEffect(space, draft.ID, label);
  }

  // Refresh only the results. Replacing the setup would close a search or
  // take focus away from a field when a previous trial finishes.
  function mountTrial() {
    const set = key => value => { trial[key] = value; restart(); };
    const group = el("details", { id: "trial-setup" }, el("summary", {}, "Starting conditions"),
      row(numeric("Health", trial, "Health", 1, 50), numeric("Exertion", trial, "Exertion", 0, 9)),
      picker("Opponent", shelf.Opponents ?? [], trial.Enemy, set("Enemy")),
      numeric("Enemy health · up to its maximum", trial, "TargetHealth", 1, 100),
      !draft.Quick ? check("Test this status on the enemy",trial.EnemyHolder,set("EnemyHolder")) : null,
      row(picker("Starting status", [{ id: "", name: "None", says: "Start without an extra status." }, ...shelf.Auras.map(statusChoice)], trial.Status, set("Status")), numeric("Stacks", trial, "Stacks", 1, 99)),
      check("Give starting status to the enemy", trial.EnemyStatus, set("EnemyStatus")),
      isAbility() ? small("Two copies of each selection are shuffled together so you can draw extra cards.") : "",
      ...trial.Hand.map((v,i) => picker("Opening deck " + (i + 1), shelf.TrialCards ?? [], v, id => { trial.Hand[i] = id; restart(); })));
    $("result").replaceChildren(el("h2", {}, "Test fight"), el("div", { id: "trial-info" }),
      group, el("div", { id: "trial-result" }));
  }

  function trace(steps) {
    return (steps ?? []).map(s => {
      const hit = s.Action?.Hit ? "Hit #" + s.Action.Hit : "";
      // Hidden lifecycle entries already include the holder, the current
      // name and the event. Avoid repeating the original ID after a rename.
      if (s.Hidden && ["gained", "ended", "prevented"].includes(s.Stage)) {
        return small([hit, s.Detail].filter(Boolean).join(" · "));
      }
      const source = s.Source === "debug_effect_trial" ? draft.Name : words(s.Source);
      return small([hit, words(s.When), source, words(s.Stage), s.Detail].filter(Boolean).join(" · "));
    });
  }

  function showFight(v) {
    abilityKeys = v.AbilityKeys ?? [];
    const f = v.Facts;
    const count = (n, label) => n + " " + label + (n === 1 ? "" : "s");
    // Keep the ability under test within reach even with a full hand.
    const options = v.Options ?? [];
    if (v.Ability) options.sort((a,b) => b.Ability - a.Ability);
    const moves = options.map(o => {
      const play = button(o.Label + (o.Cost ? " · " + o.Cost + " exertion" : ""), () => { trial.Steps.push(o.Key); schedule(); });
      play.disabled = trial.Steps.length >= 50;
      // Surface the differences between moves without repeating every zero.
      const changes = [o.Damage && o.Damage + " damage", o.Block && o.Block + " block", o.Protection && o.Protection + " Protection"].filter(Boolean);
      if (v.Ability && o.ExtraCards) changes.push(count(o.ExtraCards,"extra card"));
      const after = o.Health !== v.Health || o.Exertion !== v.Exertion;
      return el("section", { class: "rule-move", "data-row": "move-" + o.Key }, play,
        changes.length ? el("p", { class: "small" }, changes.join(" · ")) : null,
        after ? small("Afterwards · " + o.Health + " health · " + o.Exertion + " exertion") : null,
        o.Details?.length || o.Trace?.length ? el("details", {}, el("summary", {}, "Why?"), ...(o.Details ?? []).map(small), ...trace(o.Trace)) : null);
    });
    const back = button("Back", () => { trial.Steps.pop(); schedule(); });
    back.disabled = trial.Steps.length === 0;
    $("trial-info").replaceChildren(notice ? el("p", { class: "fine" }, notice) : "",
      v.Ability ? el("div", { class:"rule-summary" },
        el("strong", {}, v.Ability + " · " + count(v.AbilityLeft, "use") + " left"),
        el("p", {}, v.AbilityText),
        small("Testing as " + v.Testing + " · " + (v.Targeted ? "Choose an enemy" : "No target needed"))) :
      small((draft.Status ? "Aura" : owner.Kind ? "Saving to " + (owner.Kind === "new_status" ? draft.Name : ownerName(owner)) : "Definition only") +
        " · Testing on " + v.Testing + " (debug)"),
    );
    repaint($("trial-result"),
      el("div", { class: "turn" },
        el("div", { class: "row" }, el("h3", {}, "Turn " + v.Round + " · " + v.Outcome), back, button("Restart", () => restart())),
        el("p", {}, v.Health + " health · " + v.Block + " block · " + v.Protection + " Protection"),
        el("p", {}, v.Enemy + " enemy health"),
        v.Ability ? el("p", {}, count(v.HandSize,"card") + " in hand · " + count(v.BonusCards,"bonus card")) : "",
        ...(v.Hidden ?? []).map(small),
        el("p", {}, v.Exertion + " on bar · " + (f.CardsPaid + f.DodgePaid) + " spent"),
        el("details", { id: "turn-stats", open: $("turn-stats")?.open }, el("summary", {}, "Turn statistics"),
          small(count(f.Plays, "play") + " · " + count(f.Attacks, "attack") + " · " + count(f.Hits, "hit")),
          small(f.Lost + " health lost · " + f.Healed + " healed · " + f.EnemyLost + " enemy health lost"))),
      v.Steps?.length ? el("details", {}, el("summary", {}, "History · " + v.Steps.length), small(v.Steps.join(" → "))) : "",
      v.Trace?.length ? el("details", { open: true }, el("summary", {}, "Last result"), ...trace(v.Trace)) : "",
      moves.length ? el("h3", {}, "Available moves") : null, ...moves);
    notice = "";
  }

  // The page fetches both revisioned catalogs. Mount synchronously so a
  // slow network response can never select a different document.
  function open(catalog, doc, saved, options = {}) {
    leave();
    space = doc.space;
    shelf = catalog;
    pending = saved;
    abilityKeys = [];
    original = draft = baseline = undo = null;
    dirty = false;
    notice = options.notice || "";
    if (options.copy) {
      applySnapshot(options.copy);
      return duplicate(options.copy.trial);
    }
    if (pending) return recover();
    const entry = shelf.Entries.find(e => e.ID === doc.id);
    const attachment = options.owner ?? noOwner();
    if (entry) return choose(entry,attachment,options.trial);
    if (doc.type === "auras") return createAura();
    if (doc.type === "abilities") return createAbility();
    create(attachment.Kind === "item" ? "jacket" : attachment.Kind === "card" ? "streak" : "guard",attachment);
  }

  return { open, leave, keep };
}
