// Keep the picker labels, generated sentences and optional calculation in sync.
const labels = {
  on_play: "After playing a card", on_attack: "Each attack resolution", on_blow: "Each direct blow",
  on_hit: "Any hit", on_turn: "Turn starts", on_wait: "Player ends turn", on_item: "Item activated",
  on_ability: "Ability used", on_enemy_move: "Enemy move resolves", on_health_loss: "You lose health",
  on_enemy_loss: "Enemy loses health", on_fight_end: "Fight won", on_unhurt: "No attack got through",
  before_hit: "Prevent damage to this enemy", before_hit_behind: "Prevent damage to enemies behind",
  before_strike: "Add damage to a strike", before_break: "Add damage toward breaking an attack",
  before_unbreakable: "Set threshold for an unbreakable attack", before_heal: "Reduce healing",
  before_dodge: "Damage dodged per exertion", before_dodge_room: "Dodge budget for the turn", before_dodge_cost: "Dodge cost limit per attack",
  before_shift: "Move a placed card", before_absorb: "Recover exertion by absorbing a strike",
  before_hurt: "Prevent incoming hit", before_hurting: "Make enemy miss", before_act: "Stop enemy clock",
  before_step: "Stop enemy step", before_moved: "Prevent displacement", before_guard: "Stop enemy guarding others", before_reeling: "Prevent reeling",
  before_lock: "Prevent locked exertion", before_again: "Replace overexertion repeat",
  before_waiting: "Skip strike delay", before_fade: "Keep block", before_trampled: "Prevent trampling",
  before_attack: "Calculate attack damage", before_scale: "Add a percentage to attack damage", on_guarded: "Block or Protection stops damage", on_moved: "A card moves an enemy", before_blow: "Calculate a hit", before_cost: "Calculate card cost",
  from_aura: "Status or reflected damage (1 or 0)", preparation: "Preparation move (1 or 0)",
  interrupted: "Other action since last play (1 or 0)", last_action_lost: "Health lost during previous action",
  last_action_enemy_loss: "Enemy health lost during previous action", pips_locked: "Pips locked this round",
  aura_loss: "Health lost to statuses and reflection", enemy_aura_loss: "Enemy loss to statuses and reflection",
  hand: "Cards in hand excluding this play", repeat: "Automatic repeat (1 or 0)", blow_number: "Blow number in this play",
  health_before: "Health before this loss", health_after: "Health after this loss",
  same: "Prior plays of this name in a row", same_copy: "Prior plays of this exact copy in a row",
  attack_streak: "Prior attacks in a row", same_target: "Prior plays at this target in a row",
  dice_used: "Dice used this turn", die_shows: "What this card’s dice show",
  spent: "Exertion spent this round", exertion: "Exertion on the bar", room: "Unused capacity",
  cards_paid: "Spent playing cards", dodge_paid: "Spent dodging", forced: "Forced exertion",
  lost: "Health lost this round", enemy_loss: "Health lost by all enemies", target_loss: "Health lost by this target",
  front_loss: "Health lost by enemy in rank 1", previous_end: "Bar at last turn end", previous_spent: "Spent last round",
  strength: "Effect strength × stacks", one: "Constant 1", size: "Event amount", missing: "Missing health",
  is_attack: "Is offensive", is_defensive: "Is defensive", damage: "Add damage to each blow", percent: "Add a percentage to each blow", first_hit: "Add damage to first blow",
  hit_damage: "Add damage against this target", discount: "Reduce cost", surcharge: "Increase cost",
  before_repeat:"Before repeating an attack",repeat_attack:"Repeat the whole attack",gain: "Gain a status", apply: "Give target a status", block: "Gain block", tire: "Add exertion",
  recover: "Recover exertion", next: "Next turn", playable: "Next playable turn", item: "Equipment",
};
export const words = key => labels[key] ?? key.replace(/^on_/, "").replaceAll("_", " ").replace(/^./, c => c.toUpperCase());

// Name the subject explicitly. A false "every enemy" test means at
// least one enemy lacks the status, which differs from "no enemy".
export function conditionWords(key, op, n, auras) {
  if (/^(has|offensive|defensive|has_aura_tag|has_effect_tag):/.test(key) && op === "=" && (n === 0 || n === 1)) {
    const [kind, subject, aura] = key.split(":");
    const yes = {you:"you have",target:"the target has",any:"at least one enemy has",all:"every enemy has"};
    const no = {you:"you lack",target:"the target lacks",any:"no enemy has",all:"not every enemy has"};
    if (kind.endsWith("_tag")) return (n ? yes : no)[subject] + " an " + (kind === "has_aura_tag" ? "aura" : "effect") + " tagged " + aura;
    return (n ? yes : no)[subject] + " " + (aura ? auraName(aura, auras) : kind === "offensive" ? "an offensive aura" : "a defensive aura");
  }
  if (["is_attack", "is_defensive"].includes(key) && op === "=" && [0,1].includes(n)) {
    return "the action is " + (n ? "" : "not ") + (key === "is_attack" ? "offensive" : "defensive");
  }
  return measure(key, auras).toLowerCase() + " is " + comparisons.find(([id]) => op === id)[2].toLowerCase() + " " + n;
}

// The author calculation should follow renames even though the stored
// condition uses a stable ID. Generated player wording omits hidden keys.
const auraName = (id, auras) => auras?.find(a => a.id === id)?.name ?? words(id);

export function measure(key, auras) {
  if (!key.includes(":")) return key === "block" ? "Current block" : words(key);
  const [fact, subject, id] = key.split(":");
  if (["has","offensive","defensive","has_aura_tag","has_effect_tag"].includes(fact)) return conditionWords(key, "=", 1, auras) + " (1 or 0)";
  const at = {you:"you",target:"the target",all:"all enemies"}[subject] ?? "rank " + subject;
  if (fact === "aura_tag_stacks") return "Stacks of auras tagged " + id + " on " + at;
  if (fact === "effect_tag_strength") return "Strength of effects tagged " + id + " on " + at;
  return (id ? auraName(id, auras) + " stacks on " : fact === "lost" ? "Health lost by " : "Health of ") + at;
}

export const comparisons = [
  ["<", "<", "Less than"], ["<=", "≤", "At most"], ["=", "=", "Equal to"],
  ["!=", "≠", "Different from"], [">=", "≥", "At least"], [">", ">", "Greater than"],
];

// These are sentence openings, distinct from the short labels in the menu.
export const timing = {
  before_repeat:"When you play an attack",
  on_attack: "Each time you attack", on_play: "After you play a card", on_wait: "At the end of your turn",
  on_turn: "At the start of your turn", before_attack: "When you attack", before_scale: "When you attack", on_guarded: "When your block or Protection stops damage", on_moved: "When your card moves an enemy", before_blow: "Before each hit",
  before_cost: "When you play a card", on_item: "When you activate equipment", on_ability: "When you use your ability",
  on_enemy_move: "After an enemy acts", on_health_loss: "When you lose health", on_enemy_loss: "When an enemy loses health",
  on_fight_start: "When the fight starts", on_fight_end: "When you win", on_hit: "When you hit an enemy",
  on_blow: "Each time your attack hits", on_hurt: "When an attack gets past your block",
  on_unhurt: "If no attack gets past your block", on_chain: "When you complete a chain",
  on_finisher: "When you play a finisher", on_clear: "When you clear a negative card",
  on_overexert: "When you overexert", on_kill: "When an enemy dies", on_break: "When you break an attack",
  on_blind: "When you Blind an enemy", on_blind_early: "When you Blind an enemy winding up an attack",
  on_dodge: "When a Blinded enemy misses", on_push: "When you push an enemy back",
  on_collide: "For each enemy in a collision", on_strike: "When a strike lands",
  on_die_rolled: "When you roll a die", on_die_spent: "When you spend a die", on_die_turned: "When something turns a die",
  on_die_unused: "For each die you didn’t use",
  on_act: "When something you placed in the line acts", on_landing: "Just before an enemy acts",
};

function duration(r) {
  return r.Turns ? " for " + r.Turns + (r.Turns === 1 ? " turn" : " turns") : "";
}

// The editor and trial show the actual key. Public prose must not
// expose it through either the condition or the amount calculation.
export function hiddenMetric(key, auras) {
  // A category may acquire hidden members at any time. Keep the tag in
  // author diagnostics and never bake its ID into a player description.
  if (/^(has_aura_tag|has_effect_tag|aura_tag_stacks|effect_tag_strength):/.test(key)) return true;
  const id = key?.split(":")[2];
  return id && auras?.some(a => a.id === id && a.hidden);
}

// Leave the strength placeholder in the saved description. A particular
// attachment supplies its own strength when the game displays it.
export function amountWords(r, auras) {
  if (hiddenMetric(r.Value, auras)) return "a variable amount";
  const amount = r.Value === "strength" ? "{n}" : r.Value === "one" ? "1" : measure(r.Value).toLowerCase();
  let n = (r.Times === 1 ? "" : r.Times + " times ") + amount;
  if (r.Divide !== 1) n += " divided by " + r.Divide + (r.RoundUp ? " rounded up" : " rounded down");
  if (r.Add) n += (r.Add > 0 ? " plus " : " minus ") + Math.abs(r.Add);
  return n;
}

function result(r, status, auras) {
  const fixed = ["strength", "one"].includes(r.Value) && r.Divide === 1 && !r.Add;
  const n = amountWords(r, auras);
  const quantity = noun => fixed ? n + " " + noun : noun + " equal to " + n;
  const bonus = r.Value === "same" && r.Times === 1 && r.Divide === 1 && !r.Add ?
    "1 for each consecutive prior play of this card" : n;
  return {
    repeat_attack:n === "1" ? "repeat this attack once" : "repeat once if " + n + " is positive",
    gain: "gain " + quantity(status), apply: "give the target " + quantity(status),
    block: "gain " + quantity("block"), heal: "restore " + quantity("health"),
    roll: "roll " + quantity("more dice"), roll_fewer: "lose " + quantity("dice") + " next turn", recover: "recover " + quantity("exertion"), tire: "add " + quantity("exertion"),
    draw: fixed ? "draw " + n + (n === "1" ? " card" : " cards") : "draw cards equal to " + n,
    damage: "increase damage on each hit by " + bonus, first_hit: "increase damage on the first hit by " + bonus,
    percent: "increase damage on each hit by " + n + "%",
    hit_damage: "increase damage against this target by " + bonus,
    discount: "reduce the card’s cost by " + bonus, surcharge: "increase the card’s cost by " + bonus,
  }[r.Do] ?? words(r.Do);
}

export function describe({ Rule: r, Once }, auras) {
  const status = auras.find(a => a.id === r.Aura);
  if (status?.hidden) return "";
  const visible = r.Conditions.filter(c => !hiddenMetric(c.Value, auras));
  const conditional = visible.length !== r.Conditions.length;
  // An omitted alternative can satisfy Any by itself. Don't claim the
  // remaining checks are necessary, or promise an unconditional bonus.
  const tests = conditional && r.Any ? [] : visible.map(c => conditionWords(c.Value,c.Op,c.Number));
  const limits = (r.Minimum ? ", at least " + r.Minimum : "") + (r.Cap < 10000 ? ", up to " + r.Cap : "");
  return (timing[r.When] ?? words(r.When)) + (tests.length ? ", if " + tests.join(r.Any ? " or " : " and ") : "") +
    (conditional ? ", you may " : ", ") + result(r, status?.name ?? r.Aura, auras) + duration(r) + limits + (r.Delay ? " on your " + words(r.Delay).toLowerCase() : "") + "." +
    (Once ? " Once per turn." : "");
}

// Keep the exact arithmetic available even for a hand-written description.
export function calculation({ Rule: r, Once }, auras) {
  const action = r.Aura ? (r.Do === "gain" ? "Gain " : "Give target ") + auraName(r.Aura, auras) : words(r.Do);
  const conditions = r.Conditions.map(c => conditionWords(c.Value, c.Op, c.Number, auras));
  const test = conditions.length ? " if " + conditions.join(r.Any ? " or " : " and ") : "";
  const amount = measure(r.Value, auras) + (r.Times !== 1 ? " × " + r.Times : "") +
    (r.Divide !== 1 ? " ÷ " + r.Divide + (r.RoundUp ? " rounded up" : " rounded down") : "") +
    (r.Add ? " + (" + r.Add + ")" : "");
  return words(r.When) + test + " → " + action + duration(r) + " · " + amount + " (range " + r.Minimum + "–" + r.Cap + ")" +
    (r.Delay ? " · " + words(r.Delay) : "") + (Once ? " · Once per turn" : "");
}
