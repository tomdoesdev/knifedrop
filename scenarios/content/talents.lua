-- Talents for testing with. Only tests and scenarios load this file, so you can't have any of
-- these in the game. Change the real talents as much as you like, because the tests use these.
--
-- They do what the real ones did when this was written, and they don't need to keep up with them.
-- They're here to test what the rules let a talent do. Don't change what one does, or everything
-- that uses it will need to change too. Add another instead.
--
-- No keystone here swaps or takes out a card that everyone starts with, so that you can change
-- those as well. sim/talents_test.go tests that, with cards of its own.

-- Who has them.

adventurer {
  id = "debug_marta", name = "Debug Marta", tree = "debug_brawler", recovery = 1,
  slots = 0,
  effects = { debug_marta = 1 },
  ability = { name = "Debug breath", description = "Recover {recover}.", on_use = { recover(4) } },
}

effect {
  id = "debug_marta", name = "Debug Marta's passive", text = "your attacks do {n} more damage for every 4 exertion you have used",
  before_attack = function(game, me, attack) return attack.amount * math.floor(game.exertion / 4) end, signs = { "exertion > +n damage" },
}

adventurer {
  id = "debug_pip", name = "Debug Pip", tree = "debug_shaman", recovery = 2,
  slots = 5,
  passive = "Starts with 5 equipment slots",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

-- The first tree, and its keystones.

tree {
  id = "debug_brawler", name = "Debug Brawler", text = "The more exertion you use, the more dangerous you get",
  keystones = { "debug_striker", "debug_heavy_hands", "debug_grappler" },
  minors = { "debug_warmed_up", "debug_grudge", "debug_stubborn", "debug_shake_it_off", "debug_openings", "debug_follow_through", "debug_pile_up", "debug_cover_up" },
}

talent {
  id = "debug_striker", name = "Debug Striker",
  cards = { "debug_three_hits", "debug_three_hits", "debug_push_hit", "debug_chain_hit", "debug_recover_and_end" },
  effects = { debug_fleet_footwork = true, debug_relentless = 2 },
  majors = { "debug_combination", "debug_monk" },
  paths = {
    debug_combination = { "debug_keep_going", "debug_never_still" },
    debug_monk        = { "debug_toe_to_toe", "debug_wither" },

    debug_keep_going  = { "debug_untouchable", "debug_whos_next" },
    debug_never_still = { "debug_untouchable", "debug_knockout" },
    debug_toe_to_toe  = { "debug_knockout", "debug_tireless" },
    debug_wither      = { "debug_knockout", "debug_tireless" },
  },
}
effect {
  id = "debug_relentless", name = "Debug Relentless",
  text = "each of your hits counts as {n} more damage towards breaking an attack",
  before_break = function(game, me, blow) return blow.amount end, signs = { "+n break" },
}

-- What each major leads to is the same for both of these.
local fighter_second = { "debug_bad_habits", "debug_all_in", "debug_pain_is_fuel" }
local fighter_third = { "debug_tireless", "debug_avalanche", "debug_titan" }

talent {
  id = "debug_heavy_hands", name = "Debug Heavy hands", cards = { "debug_loud_hit", "debug_loud_hit", "debug_weaken_hit" },
  majors = { "debug_worked_up", "debug_second_wind", "debug_patience" },
  paths = {
    debug_worked_up = fighter_second, debug_second_wind = fighter_second, debug_patience = fighter_second,
    debug_bad_habits = fighter_third, debug_all_in = fighter_third, debug_pain_is_fuel = fighter_third,
  },
}

talent {
  id = "debug_grappler", name = "Debug Grappler", cards = { "debug_near_push_hit", "debug_near_push_hit", "debug_push_block", "debug_pull_hit" },
  majors = { "debug_worked_up", "debug_second_wind", "debug_patience" },
  paths = {
    debug_worked_up = fighter_second, debug_second_wind = fighter_second, debug_patience = fighter_second,
    debug_bad_habits = fighter_third, debug_all_in = fighter_third, debug_pain_is_fuel = fighter_third,
  },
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
  before_dodge = function(game, me, dodge) return dodge.amount end,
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

-- The rules look for an effect with this name, to say that you've lost your footing. Nothing in
-- the game dodges like this any more, so it's only here.
effect {
  id = "flat_footed", name = "Flat-footed", bad = true, marker = true,
  text = "you can't dodge",
  signs = { "no dodge" },
}
aura {
  id = "debug_flat_footed", name = "Debug Flat-footed", effects = { flat_footed = true },
  text = "until you Blind an enemy", on_blind = { use_up(), gain("debug_fleet_footed") },
}

effect {
  id = "debug_weaving", name = "Debug Weaving",
  text = "dodging an attack costs at most {n} exertion",
  before_dodge_cost = function(game, me, dodge) return dodge.amount end,
  signs = { "dodge > n exertion" },
}

aura { id = "debug_weaving", name = "Debug Weaving", lasts = 1, effects = { debug_weaving = 1 } }

talent {
  id = "debug_never_still", name = "Debug Never still",
  cards = { "debug_blind" },
  effects = { debug_never_still = true },
}
effect {
  id = "debug_never_still", name = "Debug Never still",
  text = "you can throw Debug Blind at an enemy preparing a slow attack. This delays the attack",
  on_blind_early = { delay() },
  signs = { "miss > delay" },
}

talent { id = "debug_untouchable", name = "Debug Untouchable", effects = { debug_untouchable = true } }
effect {
  id = "debug_untouchable", name = "Debug Untouchable",
  text = "when an attack misses you, your next attack happens twice",
  on_dodge = { gain("debug_untouched") },
}

effect {
  id = "debug_twice", name = "Debug Twice",
  text = "your attack happens twice",
  before_repeat = function() return 1 end,
  signs = { "twice" },
}

aura { id = "debug_untouched", name = "Debug Untouched", ends = "attack", effects = { debug_twice = true } }

-- Chains.

talent {
  id = "debug_combination", name = "Debug Boxer",
  swaps = { debug_three_hits = "debug_chain_hit" },
  effects = { debug_combination = true },
}
effect {
  id = "debug_combination", name = "Debug Combination", once_a_turn = true,
  text = "play 2 Debug Chain Hits in a row to earn a Debug Finisher. Your first chain each turn also draws a card",
  on_chain = { draw(1) },
}

talent {
  id = "debug_keep_going", name = "Debug Keep going",
  loses = { "debug_recover_and_end" },
  effects = { debug_keep_going = true },
}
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

talent {
  id = "debug_whos_next", name = "Debug Who's next?",
  replace_with = "debug_weaken_hit",
  effects = { debug_whos_next = 2 },
}
effect {
  id = "debug_whos_next", name = "Debug Who's next?", once_a_turn = true,
  text = "the first time you defeat an enemy each turn, recover {n} exertion",
  on_kill = { recover(n) },
}

talent { id = "debug_knockout", name = "Debug Knockout", effects = { debug_knockout = true } }
effect {
  id = "debug_knockout", name = "Debug Knockout",
  text = "when you break an attack, the enemy takes the damage it would have done to you",
  on_break = { damage(size) },
  after = { "debug_second_wind", "debug_openings" },
}

-- Many small hits.

talent {
  id = "debug_monk", name = "Debug Monk",
  swaps = { debug_chain_hit = "debug_three_hits" },
  effects = { debug_death_touch = 1 },
}

talent { id = "debug_wither", name = "Debug Wither", loses = { "debug_push_hit" }, effects = { debug_death_touch = 1 } }
effect {
  id = "debug_death_touch", name = "Debug Death touch",
  text = "each hit gives the enemy Poison {n} for 1 turn, up to 12",
  on_blow = { apply("poison", n) },
}

talent {
  id = "debug_toe_to_toe", name = "Debug Toe to toe",
  replace_with = "debug_stun_hit",
  effects = { debug_toe_to_toe = true },
}
effect {
  id = "debug_toe_to_toe", name = "Debug Toe to toe",
  text = "you can also break quick attacks. Do as much damage as the attack would do to you",
  before_unbreakable = function(game, me, attack) return attack.size end,
  signs = { "end_turn damage > break" },
}

-- Majors that 2 keystones lead to.

talent { id = "debug_worked_up", name = "Debug Worked up", effects = { debug_worked_up = 1 } }
effect {
  id = "debug_worked_up", name = "Debug Worked up",
  text = "your attacks do {n} more damage for every 2 exertion you have used",
  before_attack = function(game, me, attack) return attack.amount * math.floor(game.exertion / 2) end, signs = { "exertion > +n damage" },
}

talent { id = "debug_second_wind", name = "Debug Second wind", effects = { debug_second_wind = 4 } }
effect {
  id = "debug_second_wind", name = "Debug Second wind",
  text = "when you break an attack, recover {n} exertion",
  on_break = { recover(n) },
}

talent { id = "debug_patience", name = "Debug Patience", effects = { debug_patient = 2 } }
effect {
  id = "debug_patient", name = "Debug Patient",
  text = "for each of your own cards you leave unplayed, your next attack does {n} more damage",
  on_wait = { gain("fierce", n * size, "attack") },
}

talent { id = "debug_bad_habits", name = "Debug Bad habits", effects = { debug_bad_habits = 7 } }
effect {
  id = "debug_bad_habits", name = "Debug Bad habits",
  text = "you can play negative cards, such as Strain, as attacks that do {n} damage. They stay in your deck",
  before_stuck = function(game, me, card) return card.amount end,
  signs = { "bad_card > n damage" },
}

talent { id = "debug_all_in", name = "Debug All in", effects = { debug_all_in = true } }
effect {
  id = "debug_all_in", name = "Debug All in",
  text = "when an attack overexerts you, it happens again to every enemy",
  before_again = { stop(), at_everyone() },
  signs = { "overexert > others damage" },
}

talent { id = "debug_pain_is_fuel", name = "Debug Pain is fuel", effects = { debug_fuelled = 2 } }
effect {
  id = "debug_fuelled", name = "Debug Fuelled",
  text = "when a hit hurts you, recover {n} exertion",
  on_hurt = { recover(n) },
}

talent { id = "debug_tireless", name = "Debug Tireless", effects = { debug_tireless = true } }
effect {
  id = "debug_tireless", name = "Debug Tireless",
  text = "overexerting doesn't lock any of your exertion",
  before_lock = { stop() },
  signs = { "overexert > no lock" },
}

talent { id = "debug_avalanche", name = "Debug Avalanche", effects = { debug_avalanche = 1 } }
effect {
  id = "debug_avalanche", name = "Debug Avalanche",
  text = "each attack costs {n} less for every attack you have already played this turn",
  only_if = function(game, me, card) return card.is_attack end,
  before_cost = function(game, me, card) return card.amount * game.attacks end, signs = { "attack_card > -n exertion" },
}

talent { id = "debug_titan", name = "Debug Titan", effects = { debug_titan = 5 } }
effect {
  id = "debug_titan", name = "Debug Titan",
  text = "your attacks push the target back and do {n} damage to every enemy behind it",
  on_attack = { damage_behind(n), push() },
}

-- Minors.

talent { id = "debug_warmed_up", name = "Debug Warmed up", effects = { debug_warmed_up = 4 } }
effect {
  id = "debug_warmed_up", name = "Debug Warmed up",
  text = "start each fight with {n} exertion already used, and 1 extra card",
  on_fight_start = { tire(n), draw(1) },
}

talent { id = "debug_grudge", name = "Debug Grudge", effects = { debug_grudge = true } }
effect {
  id = "debug_grudge", name = "Debug Grudge",
  text = "if an attack lands before you break it, your damage still counts towards breaking the next one",
  on_landing = { carry_over() },
  signs = { "break > each_turn" },
}

talent { id = "debug_stubborn", name = "Debug Stubborn", effects = { debug_stubborn = true } }
effect {
  id = "debug_stubborn", name = "Debug Stubborn", once_a_turn = true,
  text = "the first time an attack hurts you each turn, draw a card",
  on_hurt = { draw(1) },
}

talent { id = "debug_shake_it_off", name = "Debug Shake it off", effects = { debug_shake_off = true } }
effect {
  id = "debug_shake_off", name = "Debug Shake it off",
  text = "when you clear a negative card, draw a card",
  on_clear = { draw(1) },
}

talent { id = "debug_openings", name = "Debug Openings", effects = { debug_openings = true } }
effect {
  id = "debug_openings", name = "Debug Openings", once_a_turn = true,
  text = "the first time each turn that you break an attack, or an attack misses you, draw a card",
  on_break = { draw(1) },
  on_dodge = { draw(1) },
}

talent { id = "debug_follow_through", name = "Debug Follow through", effects = { debug_follow_through = 3 } }
effect {
  id = "debug_follow_through", name = "Debug Follow through",
  text = "when you defeat an enemy, up to {n} leftover damage hits the next enemy behind it",
  on_kill = { spill(n) },
  after = { "bloodlust", "debug_whos_next" },
}

talent { id = "debug_pile_up", name = "Debug Pile-up", effects = { debug_pile_up = 3 } }
effect {
  id = "debug_pile_up", name = "Debug Pile-up",
  text = "when you push one enemy into another, both take {n} damage",
  on_collide = { damage(n) },
}

talent { id = "debug_cover_up", name = "Debug Cover up", effects = { debug_cover_up = 6 } }
effect {
  id = "debug_cover_up", name = "Debug Cover up",
  text = "when you overexert, gain {n} block",
  on_overexert = { block(n) },
}

-- The second tree, for cards you place in the line.

tree {
  id = "debug_shaman", name = "Debug Shaman", text = "You place magic in the enemy line, then move enemies into it",
  keystones = { "debug_lightning", "debug_totem", "debug_rain" },
}

local placer_second = { "debug_rooted", "debug_grounded", "debug_eye_of_the_storm" }
local placer_third = { "debug_endless_storm", "debug_circle", "debug_thunderhead" }

talent {
  id = "debug_lightning", name = "Debug Lightning", cards = { "debug_strike", "debug_strike", "debug_strike" },
  majors = { "debug_chain", "debug_shifting_ground", "debug_gathering_storm" },
  paths = {
    debug_chain = placer_second, debug_shifting_ground = placer_second, debug_gathering_storm = placer_second,
    debug_rooted = placer_third, debug_grounded = placer_third, debug_eye_of_the_storm = placer_third,
  },
}

talent {
  id = "debug_totem", name = "Debug Totem", cards = { "debug_stand", "debug_stand" },
  majors = { "debug_chain", "debug_shifting_ground", "debug_gathering_storm" },
  paths = {
    debug_chain = placer_second, debug_shifting_ground = placer_second, debug_gathering_storm = placer_second,
    debug_rooted = placer_third, debug_grounded = placer_third, debug_eye_of_the_storm = placer_third,
  },
}

talent {
  id = "debug_rain", name = "Debug Rain", cards = { "debug_heal", "debug_heal" },
  majors = { "debug_chain", "debug_shifting_ground", "debug_gathering_storm" },
  paths = {
    debug_chain = placer_second, debug_shifting_ground = placer_second, debug_gathering_storm = placer_second,
    debug_rooted = placer_third, debug_grounded = placer_third, debug_eye_of_the_storm = placer_third,
  },
}

-- Its majors.

talent { id = "debug_chain", name = "Debug Chain", effects = { debug_chaining = 50 } }
effect {
  id = "debug_chaining", name = "Debug Chaining",
  text = "{n}% of the damage you do to an enemy also hits the enemies next to it",
  on_hit = { damage_beside(n) },
}

talent {
  id = "debug_gathering_storm", name = "Debug Gathering storm",
  cards = { "debug_strike" },
  effects = { debug_gathering = 3 },
}
effect {
  id = "debug_gathering", name = "Debug Gathering",
  text = "each Debug Strike that lands makes your later Debug Strike do {n} more damage",
  on_strike = { gain("debug_charged", n) },
}

effect {
  id = "debug_charge", name = "Debug Charge",
  text = "Debug Strike does {n} more damage",
  before_strike = function(game, me, strike) return strike.amount end, signs = { "later > +n damage" },
}

aura { id = "debug_charged", name = "Debug Charged", max_stacks = 30, effects = { debug_charge = 1 } }

talent {
  id = "debug_eye_of_the_storm", name = "Debug Eye of the storm",
  cards = { "debug_strike" },
  effects = { debug_eye_of_storm = 5 },
}
effect {
  id = "debug_eye_of_storm", name = "Debug Eye of the storm",
  text = "you can use Debug Strike on yourself to recover up to {n} exertion",
  before_absorb = function(game, me, strike) return strike.amount end,
  signs = { "later > n breath" },
}

talent {
  id = "debug_endless_storm", name = "Debug Endless storm",
  cards = { "debug_strike" },
  effects = { debug_endless = true },
}
effect {
  id = "debug_endless", name = "Debug Endless",
  text = "Debug Stands and Debug Strikes you have placed stay for the next fight",
  on_fight_end = { keep_line() },
  signs = { "death > held" },
}

talent {
  id = "debug_thunderhead", name = "Debug Thunderhead",
  cards = { "debug_strike" },
  effects = { debug_thunderhead = true },
}
effect {
  id = "debug_thunderhead", name = "Debug Thunderhead",
  text = "Debug Strike lands at once",
  before_waiting = { stop() },
  signs = { "no later" },
}

talent {
  id = "debug_shifting_ground", name = "Debug Shifting ground",
  cards = { "debug_stand" },
  effects = { debug_shifting = true },
}
effect {
  id = "debug_shifting", name = "Debug Shifting",
  text = "you can use your quick action to move something you have placed",
  before_shift = function() return 5 end,
  signs = { "quick > step" },
}

talent { id = "debug_rooted", name = "Debug Rooted", cards = { "debug_stand" }, effects = { debug_rooted = true } }
effect {
  id = "debug_rooted", name = "Debug Rooted",
  text = "if a Debug Stand survives a fight, you start the next one rested, and its enemies start with Vulnerability 2",
  on_fight_end = { leave_standing() },
  signs = { "later > held" },
}

talent { id = "debug_grounded", name = "Debug Grounded", cards = { "debug_stand" }, effects = { debug_grounded = true } }
effect {
  id = "debug_grounded", name = "Debug Grounded",
  text = "enemies can't step into a rank where you have placed something",
  before_trampled = { stop() },
  signs = { "them > no step" },
}

talent { id = "debug_circle", name = "Debug Circle", cards = { "debug_stand" }, effects = { debug_circle = true } }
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
