-- Auras for testing with, and who has them. Only tests and scenarios load this file, so you can't
-- have any of these in the game.
--
-- They're here to test what the rules let an aura do for you. A scenario gives you one for the
-- whole run with "always". Don't change what one does, or everything that uses it will need to
-- change too. Add another instead.

-- Who has them.

adventurer {
  id = "debug_marta", name = "Debug Marta", class = "debug_first", recovery = 1,
  slots = 0,
  effects = { debug_marta = 1 },
  ability = { name = "Debug breath", description = "Recover {recover}.", on_use = { recover(4) } },
}

effect {
  id = "debug_marta", name = "Debug Marta's passive", text = "your attacks do {n} more damage for every 4 exertion you have used",
  before_attack = n * (exertion / 4), signs = { "exertion > +n damage" },
}

adventurer {
  id = "debug_pip", name = "Debug Pip", class = "debug_second_start", recovery = 2,
  slots = 5,
  passive = "Starts with 5 equipment slots",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

aura { id = "debug_striker", name = "Debug Striker", max_stacks = 1, effects = { debug_fleet_footwork = true, debug_relentless = 2 } }
effect {
  id = "debug_relentless", name = "Debug Relentless",
  text = "each of your hits counts as {n} more damage towards breaking an attack",
  before_break = n, signs = { "+n break" },
}

-- Dodging.

effect {
  id = "debug_fleet_footwork", name = "Debug Fleet Footwork",
  text = "you can use up to 3 exertion to dodge each turn. Each attack card you play lowers that limit by 1. If you overexert, you can't dodge until you Blind an enemy",
  signs = { "start > dodge" },
  on_fight_start = { gain("debug_fleet_footed") },
}
effect {
  id = "debug_dodges", name = "Debug Dodges",
  text = "you dodge attacks. Each {n} damage you dodge uses 1 exertion",
  before_dodge = n,
  signs = { "dodge" },
}

effect {
  id = "debug_footwork", name = "Debug Footwork",
  text = "you can use up to {n} exertion to dodge each turn, minus 1 for each attack card you play",
  before_dodge_room = function(game, me, dodge) return math.max(0, dodge.amount - game.attacks) end,
  signs = { "dodge > n exertion" },
}

aura {
  id = "debug_fleet_footed", name = "Debug Fleet-footed", effects = { debug_dodges = 3, debug_footwork = 3 },
  text = "until you overexert", on_overexert = { use_up(), gain("debug_flat_footed"), add_to_hand("debug_blind") },
}

-- Keep a zero dodge allowance until Blind restores the active form.
effect {
  id = "debug_no_dodge", name = "Flat-footed", bad = true,
  before_dodge = 0,
  text = "you can't dodge",
  signs = { "no dodge" },
}
aura {
  id = "debug_flat_footed", name = "Debug Flat-footed", effects = { debug_no_dodge = true },
  text = "until you Blind an enemy", on_blind = { use_up(), gain("debug_fleet_footed") },
}

effect {
  id = "debug_weaving", name = "Debug Weaving",
  text = "dodging an attack costs at most {n} exertion",
  before_dodge_cost = n,
  signs = { "dodge > n exertion" },
}

aura { id = "debug_weaving", name = "Debug Weaving", lasts = 1, effects = { debug_weaving = 1 } }

aura { id = "debug_never_still", name = "Debug Never still", max_stacks = 1, effects = { debug_never_still = true } }
effect {
  id = "debug_never_still", name = "Debug Never still",
  text = "you can throw Debug Blind at an enemy preparing a slow attack. This delays the attack",
  on_blind_early = { delay() },
  signs = { "miss > delay" },
}

aura { id = "debug_untouchable", name = "Debug Untouchable", max_stacks = 1, effects = { debug_untouchable = true } }
effect {
  id = "debug_untouchable", name = "Debug Untouchable",
  text = "when an attack misses you, your next attack happens twice",
  on_dodge = { gain("debug_untouched") },
}

effect {
  id = "debug_twice", name = "Debug Twice",
  text = "your attack happens twice",
  before_repeat = 1,
  signs = { "twice" },
}

aura { id = "debug_untouched", name = "Debug Untouched", ends = "attack", effects = { debug_twice = true } }

-- Chains.

aura { id = "debug_combination", name = "Debug Boxer", max_stacks = 1, effects = { debug_combination = true } }
effect {
  id = "debug_combination", name = "Debug Combination", once_a_turn = true,
  text = "play 2 Debug Chain Hits in a row to earn a Debug Finisher. Your first chain each turn also draws a card",
  on_chain = { draw(1) },
}

aura { id = "debug_keep_going", name = "Debug Keep going", max_stacks = 1, effects = { debug_keep_going = true } }
effect {
  id = "debug_keep_going", name = "Debug Keep going",
  text = "when you play Debug Finisher, your next turn starts as if you had already played 1 Debug Chain Hit",
  on_finisher = { gain("debug_rhythm") },
}

effect {
  id = "debug_in_rhythm", name = "Debug In rhythm",
  text = "your next turn starts as if you had already played 1 Debug Chain Hit",
  signs = { "later > chain" },
  on_turn = { start_chains() },
}

aura { id = "debug_rhythm", name = "Debug Rhythm", lasts = 1, effects = { debug_in_rhythm = true } }

aura { id = "debug_whos_next", name = "Debug Who's next?", max_stacks = 1, effects = { debug_whos_next = 2 } }
effect {
  id = "debug_whos_next", name = "Debug Who's next?", once_a_turn = true,
  text = "the first time you defeat an enemy each turn, recover {n} exertion",
  on_kill = { recover(n) },
}

aura { id = "debug_knockout", name = "Debug Knockout", max_stacks = 1, effects = { debug_knockout = true } }
effect {
  id = "debug_knockout", name = "Debug Knockout",
  text = "when you break an attack, the enemy takes the damage it would have done to you",
  on_break = { damage(size) },
  after = { "debug_second_wind", "debug_openings" },
}

-- Many small hits.

aura { id = "debug_monk", name = "Debug Monk", max_stacks = 1, effects = { debug_death_touch = 1 } }

aura { id = "debug_wither", name = "Debug Wither", max_stacks = 1, effects = { debug_death_touch = 1 } }
effect {
  id = "debug_death_touch", name = "Debug Death touch",
  text = "each hit gives the enemy Poison {n} for 1 turn, up to 12",
  on_blow = { apply("poison", n) },
}

aura { id = "debug_toe_to_toe", name = "Debug Toe to toe", max_stacks = 1, effects = { debug_toe_to_toe = true } }
effect {
  id = "debug_toe_to_toe", name = "Debug Toe to toe",
  text = "you can also break quick attacks. Do as much damage as the attack would do to you",
  before_unbreakable = size,
  signs = { "end_turn damage > break" },
}

-- Effects that suit more than 1 way of fighting.

aura { id = "debug_worked_up", name = "Debug Worked up", max_stacks = 1, effects = { debug_worked_up = 1 } }
effect {
  id = "debug_worked_up", name = "Debug Worked up",
  text = "your attacks do {n} more damage for every 2 exertion you have used",
  before_attack = n * (exertion / 2), signs = { "exertion > +n damage" },
}

aura { id = "debug_second_wind", name = "Debug Second wind", max_stacks = 1, effects = { debug_second_wind = 4 } }
effect {
  id = "debug_second_wind", name = "Debug Second wind",
  text = "when you break an attack, recover {n} exertion",
  on_break = { recover(n) },
}

aura { id = "debug_patience", name = "Debug Patience", max_stacks = 1, effects = { debug_patient = 2 } }
effect {
  id = "debug_patient", name = "Debug Patient",
  text = "for each of your own cards you leave unplayed, your next attack does {n} more damage",
  on_wait = { gain("fierce", n * size, "attack") },
}

card { id = "debug_toss", name = "Debug Toss", cost = 1, description = "Deal {damage}.", on_use = { damage(7) } }
aura { id = "debug_bad_habits", name = "Debug Bad habits", max_stacks = 1, effects = { debug_bad_habits = 7 } }
effect {
  id = "debug_bad_habits", name = "Debug Bad habits",
  text = "you can play negative cards, such as Strain, as attacks that do {n} damage. They stay in your deck",
  play_as = { debug_toss = "junk" },
  signs = { "bad_card > n damage" },
}

effect {
  id = "debug_all_in", name = "Debug All in", aura = { max_stacks = 1 },
  text = "when an attack overexerts you, it happens again to every enemy",
  before_again = { stop(), at_everyone() },
  signs = { "overexert > others damage" },
}

aura { id = "debug_pain_is_fuel", name = "Debug Pain is fuel", max_stacks = 1, effects = { debug_fuelled = 2 } }
effect {
  id = "debug_fuelled", name = "Debug Fuelled",
  text = "when a hit hurts you, recover {n} exertion",
  on_hurt = { recover(n) },
}

aura { id = "debug_tireless", name = "Debug Tireless", max_stacks = 1, effects = { debug_tireless = true } }
effect {
  id = "debug_tireless", name = "Debug Tireless",
  text = "overexerting doesn't lock any of your exertion",
  before_lock = { stop() },
  signs = { "overexert > no lock" },
}

aura { id = "debug_avalanche", name = "Debug Avalanche", max_stacks = 1, effects = { debug_avalanche = 1 } }
effect {
  id = "debug_avalanche", name = "Debug Avalanche",
  text = "each attack costs {n} less for every attack you have already played this turn",
  only_if = function(game, me, card) return card.is_attack end,
  before_cost = n * attacks, signs = { "attack_card > -n exertion" },
}

aura { id = "debug_titan", name = "Debug Titan", max_stacks = 1, effects = { debug_titan = 5 } }
effect {
  id = "debug_titan", name = "Debug Titan",
  text = "your attacks push the target back and do {n} damage to every enemy behind it",
  on_attack = { damage_behind(n), push() },
}

-- Minors.

aura { id = "debug_warmed_up", name = "Debug Warmed up", max_stacks = 1, effects = { debug_warmed_up = 4 } }
effect {
  id = "debug_warmed_up", name = "Debug Warmed up",
  text = "start each fight with {n} exertion already used, and 1 extra card",
  on_fight_start = { tire(n), draw(1) },
}

aura { id = "debug_grudge", name = "Debug Grudge", max_stacks = 1, effects = { debug_grudge = true } }
effect {
  id = "debug_grudge", name = "Debug Grudge",
  text = "if an attack lands before you break it, your damage still counts towards breaking the next one",
  on_landing = { carry_over() },
  signs = { "break > each_turn" },
}

aura { id = "debug_stubborn", name = "Debug Stubborn", max_stacks = 1, effects = { debug_stubborn = true } }
effect {
  id = "debug_stubborn", name = "Debug Stubborn", once_a_turn = true,
  text = "the first time an attack hurts you each turn, draw a card",
  on_hurt = { draw(1) },
}

aura { id = "debug_shake_it_off", name = "Debug Shake it off", max_stacks = 1, effects = { debug_shake_off = true } }
effect {
  id = "debug_shake_off", name = "Debug Shake it off",
  text = "when you clear a negative card, draw a card",
  on_clear = { draw(1) },
}

aura { id = "debug_openings", name = "Debug Openings", max_stacks = 1, effects = { debug_openings = true } }
effect {
  id = "debug_openings", name = "Debug Openings", once_a_turn = true,
  text = "the first time each turn that you break an attack, or an attack misses you, draw a card",
  on_break = { draw(1) },
  on_dodge = { draw(1) },
}

aura { id = "debug_follow_through", name = "Debug Follow through", max_stacks = 1, effects = { debug_follow_through = 3 } }
effect {
  id = "debug_follow_through", name = "Debug Follow through",
  text = "when you defeat an enemy, up to {n} leftover damage hits the next enemy behind it",
  on_kill = { spill(n) },
  after = { "debug_whos_next" },
}

aura { id = "debug_pile_up", name = "Debug Pile-up", max_stacks = 1, effects = { debug_pile_up = 3 } }
effect {
  id = "debug_pile_up", name = "Debug Pile-up",
  text = "when you push one enemy into another, both take {n} damage",
  on_collide = { damage(n) },
}

aura { id = "debug_cover_up", name = "Debug Cover up", max_stacks = 1, effects = { debug_cover_up = 6 } }
effect {
  id = "debug_cover_up", name = "Debug Cover up",
  text = "when you overexert, gain {n} block",
  on_overexert = { block(n) },
}

-- For cards you place in the line.

-- Its majors.

aura { id = "debug_chain", name = "Debug Chain", max_stacks = 1, effects = { debug_chaining = 50 } }
effect {
  id = "debug_chaining", name = "Debug Chaining",
  text = "{n}% of the damage you do to an enemy also hits the enemies next to it",
  on_hit = { damage_beside(n) },
}

aura { id = "debug_gathering_storm", name = "Debug Gathering storm", max_stacks = 1, effects = { debug_gathering = 3 } }
effect {
  id = "debug_gathering", name = "Debug Gathering",
  text = "each Debug Strike that lands makes your later Debug Strike do {n} more damage",
  on_strike = { gain("debug_charged", n) },
}

effect {
  id = "debug_charge", name = "Debug Charge",
  text = "Debug Strike does {n} more damage",
  before_strike = n, signs = { "later > +n damage" },
}

aura { id = "debug_charged", name = "Debug Charged", max_stacks = 30, effects = { debug_charge = 1 } }

aura { id = "debug_eye_of_the_storm", name = "Debug Eye of the storm", max_stacks = 1, effects = { debug_eye_of_storm = 5 } }
effect {
  id = "debug_eye_of_storm", name = "Debug Eye of the storm",
  text = "you can use Debug Strike on yourself to recover up to {n} exertion",
  before_absorb = n,
  signs = { "later > n breath" },
}

aura { id = "debug_endless_storm", name = "Debug Endless storm", max_stacks = 1, effects = { debug_endless = true } }
effect {
  id = "debug_endless", name = "Debug Endless",
  text = "Debug Stands and Debug Strikes you have placed stay for the next fight",
  on_fight_end = { keep_line() },
  signs = { "death > held" },
}

aura { id = "debug_thunderhead", name = "Debug Thunderhead", max_stacks = 1, effects = { debug_thunderhead = true } }
effect {
  id = "debug_thunderhead", name = "Debug Thunderhead",
  text = "Debug Strike lands at once",
  before_waiting = { stop() },
  signs = { "no later" },
}

aura { id = "debug_shifting_ground", name = "Debug Shifting ground", max_stacks = 1, effects = { debug_shifting = true } }
effect {
  id = "debug_shifting", name = "Debug Shifting",
  text = "instead of your ability, you can move something you have placed",
  before_shift = 5,
  signs = { "quick > step" },
}

aura { id = "debug_rooted", name = "Debug Rooted", max_stacks = 1, effects = { debug_rooted = true } }
effect {
  id = "debug_rooted", name = "Debug Rooted",
  text = "if a Debug Stand survives a fight, you start the next one rested, and its enemies start with Vulnerability 2",
  on_fight_end = { leave_standing() },
  signs = { "later > held" },
}

aura { id = "debug_grounded", name = "Debug Grounded", max_stacks = 1, effects = { debug_grounded = true } }
effect {
  id = "debug_grounded", name = "Debug Grounded",
  text = "enemies can't step into a rank where you have placed something",
  before_trampled = { stop() },
  signs = { "them > no step" },
}

aura { id = "debug_circle", name = "Debug Circle", max_stacks = 1, effects = { debug_circle = true } }
effect {
  id = "debug_circle", name = "Debug Circle",
  text = "when one thing you have placed acts, everything you have placed acts",
  on_act = { others_act() },
  signs = { "later > twice" },
}

-- Attacking makes you harder to hurt.
effect {
  id = "debug_protect_on_attack", name = "Debug protect on attack",
  text = "each attack card you play gives you Protection {n} until your next turn",
  on_attack = { gain("protection", n, 1) },
}
aura { id = "debug_protect_on_attack", name = "Debug protect on attack", effects = { debug_protect_on_attack = 2 } }

-- Something that happens to everyone, but isn't you hitting them.
effect {
  id = "debug_shake_all", name = "Debug shake all",
  text = "when you attack, every enemy takes {n} damage",
  on_attack = { damage_all(n) },
}
aura { id = "debug_shake_all", name = "Debug shake all", effects = { debug_shake_all = 1 } }

-- Says how many times you've hit someone, because each one is 1 block.
effect { id = "debug_block_on_hit", name = "Debug block on hit", text = "each time you hit an enemy, gain {n} block", on_hit = { block(n) } }
aura { id = "debug_block_on_hit", name = "Debug block on hit", effects = { debug_block_on_hit = 1 } }

-- Isolated conditions exercise timing, movement and expiry without adding them to dungeon rewards.
effect {
  id = "slower", name = "Slower", bad = true, only = "them",
  text = "slow attacks land later (turns added: {n})",
  adds = "extra_turns",
}
effect {
  id = "short_of_breath", name = "Short of breath", bad = true, only = "you",
  text = "you recover {n} less exertion each turn",
  adds = "breath_lost",
}
aura {
  id = "slow", name = "Slow", max_stacks = 9, more = "lasts_longer",
  effects = { slower = 1, short_of_breath = 1 },
}

-- Only if the time runs out, so it's no use on someone who's about to die.
effect {
  id = "explosive", name = "Explosion", bad = true,
  text = "{n} damage when the time runs out",
  on_time_up = { hurt(n) },
}
aura { id = "fused", name = "Fused", lasts = 2, effects = { explosive = 12 } }

effect {
  id = "wet", name = "Wet", bad = true, marker = true,
  text = "its attacks can't cause Burning",
  signs = { "no hurt" },
}
aura { id = "soaked", name = "Soaked", effects = { wet = true } }

-- The test version of Burning lets a source marker veto an application.
effect {
  id = "debug_cinder_burn", name = "Debug Burning", bad = true,
  text = "{n} fire damage each turn", on_turn = { hurt(n, "fire") },
  before_applied = function(game, who, aura) return aura.from == nil or not game:has(aura.from, "wet") end,
}
aura {
  id = "debug_cinder_burn", name = "Debug Burning", max_stacks = 99, lasts = 3, more = "starts_again",
  effects = { debug_cinder_burn = 1 },
}

-- Guarding, and the kind of taunting that covers everyone behind.

effect {
  id = "debug_guarded", name = "Debug Guarded", text = "hits on it do {n}% less damage",
  before_hit = n * size / 100, signs = { "hurt > block" },
}
aura { id = "debug_guarded", name = "Debug Guarded", lasts = 3, ends = "guard", effects = { debug_guarded = 75 } }

-- Nobody can protect anyone while they're off balance or losing a turn. So break its move or Stun it,
-- and you open up everyone behind.
effect {
  id = "sheltering", name = "Sheltering",
  text = "hits on anyone behind it do {n}% less damage, unless it's off balance or Stunned",
  before_hit_behind = n * size / 100,
  signs = { "others > block" },
}
aura { id = "taunting", name = "Taunting", effects = { sheltering = 75 } }

-- An interrupt stops someone from guarding or taunting. Unlike Stun, it leaves their turn and their attack alone.
effect {
  id = "debug_cut_off", name = "Cut Off", bad = true, text = "it can't guard anyone", signs = { "no others > block" },
  before_guard = { stop() },
}
aura { id = "debug_interrupted", name = "Debug Interrupted", lasts = 1, effects = { debug_cut_off = true } }
card {
  id = "debug_interrupt", name = "Debug Interrupt", cost = 1, on_use = { damage(1), apply("debug_interrupted") },
}
card {
  id = "debug_interrupt_all", name = "Debug Interrupt All", cost = 1, on_use = { apply_all("debug_interrupted"), damage(8) },
}

-- How tough a fight is. The debug dungeon called debug_uneven gives these out.
effect { id = "debug_hardy", name = "Debug Hardy", text = "{n}% more health", only = "them", adds = "max_health_gained" }
effect { id = "debug_sickly", name = "Debug Sickly", bad = true, text = "{n}% less health", only = "them", adds = "max_health_lost" }
effect {
  id = "debug_savage", name = "Debug Savage", text = "attacks do {n}% more damage", only = "them",
  before_scale = n, signs = { "damage > n grow" },
}
aura { id = "debug_small", name = "Debug Small", effects = { debug_hardy = 50, debug_savage = 100 } }
aura { id = "debug_big", name = "Debug Big", effects = { debug_sickly = 50 } }
aura { id = "debug_boss", name = "Debug Boss", effects = { debug_hardy = 25, debug_savage = 50 } }

-- The opposite of Fierce. It works on you and on enemies.
effect { id = "debug_feeble", name = "Debug Feeble", bad = true, text = "hits do {n} less damage, but always at least 1 damage", adds = "damage_lost" }
aura { id = "debug_feeble", name = "Debug Feeble", max_stacks = 99, lasts = 1, effects = { debug_feeble = 1 } }

-- A script can say how long a condition lasts.
card {
  id = "debug_long_weaken", name = "Debug Long Weaken", cost = 1, targeted = true,
  text = "the target gets Weaken 3 for 2 turns", signs = { "-3 damage 2 later" },
  on_use = function(game, target) game:apply(target, "weaken", 3, 2) end,
}

-- What overexerting costs in a test. The game has its own numbers, and changing those can't break a scenario.
overexertion { id = "debug_overexertion", name = "Debug Overexertion", locks = 3, leaves = 4 }

-- Something that lasts for the whole run. It takes some of your health, and puts a card in your way in every fight.
effect { id = "debug_frail", name = "Debug Frail", bad = true, text = "your maximum health is {n}% lower", adds = "max_health_lost" }
aura {
  id = "debug_worn_down", name = "Debug Worn Down", max_stacks = 5, ends = "run", effects = { debug_frail = 20 },
  before_fight = { shuffle_in("debug_burden") },
  text = "you have a Debug Burden card in your deck",
}
card {
  id = "debug_burden", name = "Debug Burden", keywords = { "retain" },
  description = "Unplayed cards don't help you recover. Discard 2 cards to clear this.",
  clear = { cards = 2 },
  before_breath = 0, signs = { "no breath" },
  text = "unplayed cards don't help you recover exertion. Discard 2 cards to clear this",
}

-- For anyone who uses exertion. The real Alacrity and Harrying are about dice.
effect { id = "debug_quicker", name = "Quicker", only = "them", text = "slow attacks land sooner (turns removed: {n})", adds = "fewer_turns" }
effect { id = "debug_fresh", name = "Fresh", only = "you", text = "you recover {n} more exertion each turn", adds = "breath_gained" }
aura { id = "debug_alacrity", name = "Alacrity", max_stacks = 9, more = "lasts_longer", effects = { debug_quicker = 1, debug_fresh = 1 } }
effect { id = "debug_tiring", name = "Tiring", text = "if its attack gets past your block, it adds {n} to your exertion", on_hurting = { tire(n) } }
aura { id = "debug_harrying", name = "Harrying", max_stacks = 2, effects = { debug_tiring = 1 } }
