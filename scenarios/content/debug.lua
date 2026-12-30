-- Cards for testing with. Only tests and scenarios load this file, so you can't find any of these
-- in the game. Change the real cards as much as you like, because the tests use these.
--
-- Each is named after what it does. Don't change what one does, or everything that uses it will
-- need to change too. Add another instead. They don't need a class or "suits".

-- Attacks.

card {
  id = "debug_hit", name = "Debug Hit", cost = "2+",
  description = "Deal {damage}.",
  critical = "Gain {block}.",
  on_use = { damage(6) },
  range = { 1, 2 }, in_range = { block(2) },
}

card {
  id = "debug_far_hit", name = "Debug Far Hit", cost = "2+",
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(5) },
  range = { 3, 4 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_loud_hit", name = "Debug Loud Hit", cost = "4+",
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(13) },
  on_play = { threat(1) },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_dear_hit", name = "Debug Dear Hit", cost = "3+ and 2+",
  description = "Deal {damage}.",
  on_use = { damage(17) },
}

card {
  id = "debug_three_hits", name = "Debug Three Hits", cost = "1-6",
  description = "Deal {damage}.",
  on_use = { damage(1, 3) },
}

card {
  id = "debug_sweep", name = "Debug Sweep", cost = "4+",
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(7) },
}

card {
  id = "debug_small_sweep", name = "Debug Small Sweep", cost = "2+ and 1-6",
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(5) },
}

-- Attacks that also do something to the enemy.

card {
  id = "debug_delay_hit", name = "Debug Delay Hit", cost = "1-6",
  description = "Deal {damage}. Delay the target's attack. Gain {block}.",
  on_use = { damage(3), delay(), block(3) },
}

card {
  id = "debug_stun_hit", name = "Debug Stun Hit", cost = "2+",
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(3), apply("stunned") },
}

card {
  id = "debug_small_stun_hit", name = "Debug Small Stun Hit", cost = "2+",
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(2), apply("stunned") },
}

card {
  id = "debug_weaken_hit", name = "Debug Weaken Hit", cost = "3+",
  description = "Deal {damage}. Apply Vulnerability {vulnerability}.",
  critical = "Draw {draw}.",
  on_use = { damage(7), apply("vulnerability", 3, "hit") },
  range = { 1, 2 }, in_range = { draw(1) },
}

card {
  id = "debug_push_hit", name = "Debug Push Hit", cost = "1-6",
  description = "Deal {damage}.\nPush it back {push}.",
  on_use = { damage(2), push() },
}

card {
  id = "debug_near_push_hit", name = "Debug Near Push Hit", cost = "2+",
  description = "Deal {damage}. Push it back {push}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(4), push() },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_push_block", name = "Debug Push Block", cost = "2+",
  description = "Deal {damage}. Push it back {push}. Gain {block}.",
  on_use = { damage(3), push(), block(3) },
}

card {
  id = "debug_pull_hit", name = "Debug Pull Hit", cost = "1-6",
  description = "Deal {damage}. Pull it to rank 1.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(2), drag() },
  range = { 4, 6 }, in_range = { apply("vulnerability", 3, "hit") },
}

-- Two of the first in a row earn the second.

card {
  id = "debug_chain_hit", name = "Debug Chain Hit", cost = "2+",
  description = "Deal {damage}.",
  critical = "Draw {bonus}.",
  on_use = { damage(4) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
}

card {
  id = "debug_finisher", name = "Debug Finisher", cost = "free",
  description = "Deal {damage}.",
  on_use = { damage(10) },
}

chain {
  id = "debug_chain", name = "Debug Chain", consecutive = true,
  cards = { "debug_chain_hit", "debug_chain_hit" },
  earns = "debug_finisher",
}

-- Cards that only do something to the enemy.

card {
  id = "debug_delay", name = "Debug Delay", cost = "1-6",
  description = "Delay the target's attack by 1 turn.",
  on_use = { delay() },
}

card {
  id = "debug_blind", name = "Debug Blind", cost = "1-6",
  description = "Blind an enemy that attacks this turn.",
  on_use = { apply("blinded", 1, 1) },
}

card {
  id = "debug_weaken", name = "Debug Weaken", cost = "1-6",
  description = "Apply Vulnerability {vulnerability}.",
  on_use = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_swap", name = "Debug Swap", cost = "1-6",
  description = "Swap the target with the front enemy.",
  on_use = { step_past() },
}

-- Cards for you.

card {
  id = "debug_block", name = "Debug Block", cost = "1-6",
  description = "Gain {block}.",
  on_use = { block(4) },
}

card {
  id = "debug_big_block", name = "Debug Big Block", cost = "2+",
  description = "Gain {block}.",
  on_use = { block(7) },
}

card {
  id = "debug_huge_block", name = "Debug Huge Block", cost = "3+",
  description = "Gain {block}.",
  on_use = { block(11) },
}

card {
  id = "debug_protect", name = "Debug Protect", cost = "2+",
  description = "Gain {block}.\nGain Protection {protection} for 2 turns.",
  on_use = { block(5), gain("protection", 1, 2) },
}

-- Hits, and then ends your turn.
card {
  id = "debug_stop_hit", name = "Debug Stop Hit", cost = "1-6",
  description = "Deal {damage}. End your turn.",
  on_use = { damage(6), end_turn() },
}

card {
  id = "debug_quicken", name = "Debug Quicken", cost = "free",
  description = "Gain Alacrity {debug_alacrity} for 2 turns.",
  on_use = { gain("debug_alacrity", 1, 2) },
}

card {
  id = "debug_quicken_and_end", name = "Debug Quicken And End", cost = "free",
  description = "Gain Alacrity {debug_alacrity} for 2 turns.\nEnd your turn.",
  on_use = { gain("debug_alacrity", 1, 2), end_turn() },
}

card {
  id = "debug_draw", name = "Debug Draw", cost = "1-6",
  description = "Draw {draw}.",
  on_use = { draw(2) },
}

card {
  id = "debug_set_up", name = "Debug Set Up", cost = "1-6",
  description = "Draw {bonus}. If it’s an attack, it costs {discount} less.",
  on_use = { set_up(1) },
}

card {
  id = "debug_heal", name = "Debug Heal", cost = "1-6",
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}

-- Cards you place in the line.

card {
  id = "debug_stand", name = "Debug Stand", cost = "2+",
  description = "Each turn, deal {damage} to the enemy on each side.",
  on_turn = { damage(3) },
}

card {
  id = "debug_strike", name = "Debug Strike", cost = "2+",
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

-- A Debug Stand that's still there after a fight, if an effect leaves it there.
delve_card {
  id = "debug_left_standing", name = "Debug Stand", kind = "event", stands_for = "debug_stand",
  on_reach = { catch_breath() },
  on_next_fight = { apply("vulnerability", 2) },
}

-- Equipment, and the auras it gives you.

effect {
  id = "debug_cleaving", name = "Debug Cleaving", text = "each turn, your first hit on rank 1 or 2 also does {n} to the enemy behind", signs = { "damage > n damage step" },
  only_if = function(game, me, hit) return hit.in_front end,
  on_blow = function(game, me, hit) game:damage(hit.behind, hit.amount) end, once_a_turn = true,
}
aura { id = "debug_cleaving", name = "Debug Cleaving", max_stacks = 99, effects = { debug_cleaving = 1 } }

effect {
  id = "debug_deflecting", name = "Debug Deflecting", text = "the first time an attack misses you each turn, gain {n} block",
  on_dodge = { block(n) }, once_a_turn = true,
}
aura { id = "debug_deflecting", name = "Debug Deflecting", max_stacks = 99, effects = { debug_deflecting = 1 } }

effect {
  id = "debug_stomping", name = "Debug Stomping", text = "each turn, the first enemy you push takes {n} damage",
  on_push = { damage(n) }, once_a_turn = true,
}
aura { id = "debug_stomping", name = "Debug Stomping", max_stacks = 99, effects = { debug_stomping = 1 } }

effect {
  id = "debug_snagging", name = "Debug Snagging", text = "each turn, your first hit on an enemy you moved does {n} more damage", signs = { "drag > +n damage" },
  only_if = function(game, me, hit) return hit.moved end,
  before_blow = n, once_a_turn = true,
}
aura { id = "debug_snagging", name = "Debug Snagging", max_stacks = 99, effects = { debug_snagging = 1 } }

effect {
  id = "debug_resounding", name = "Debug Resounding", text = "the first time you break an attack each turn, gain {n} block",
  on_break = { block(n) }, once_a_turn = true,
}
aura { id = "debug_resounding", name = "Debug Resounding", max_stacks = 99, effects = { debug_resounding = 1 } }

effect {
  id = "debug_frenzied", name = "Debug Frenzied",
  text = "Fierce {n} for every 4 Bleeding on your enemies", signs = { "4 hurt > +n damage" },
  keeps_up = "fierce",
  how_much = function(game, me, aura) return aura.amount * math.floor(game:enemy_stacks("bleeding") / 4) end,
}
aura { id = "debug_frenzied", name = "Debug Frenzied", max_stacks = 99, effects = { debug_frenzied = 1 } }

-- The same boon, kept up for 2 reasons.
effect { id = "debug_braced", name = "Debug Braced", text = "Protection {n}", signs = { "-n hurt" }, keeps_up = "protection", how_much = n }
effect { id = "debug_braced_too", name = "Debug Braced Too", text = "Protection {n} more", signs = { "-n hurt" }, keeps_up = "protection", how_much = n }
aura { id = "debug_twice_braced", name = "Debug Twice Braced", effects = { debug_braced = 1, debug_braced_too = 2 } }

effect { id = "debug_barbed", name = "Debug Barbed", text = "each hit of your attacks gives Bleeding {n}", on_blow = { apply("bleeding", n) } }
aura { id = "debug_barbed", name = "Debug Barbed", max_stacks = 99, effects = { debug_barbed = 1 } }

item {
  id = "debug_sword", name = "Debug Sword", charges = 1,
  auras = { debug_cleaving = 3 },
  on_use = { add_to_hand("debug_sword_swing") },
}

card {
  id = "debug_sword_swing", name = "Debug Sword Swing", cost = "2+", keywords = { "expend" },
  description = "Deal {damage} to ranks 1 and 2.",
  on_use = { damage_ranks(1, 2, 6) },
}

item {
  id = "debug_shield", name = "Debug Shield", charges = 2,
  auras = { debug_deflecting = 3 },
  on_use = { block(5) },
  stars = {
    { auras = { debug_deflecting = 5 } },
    { auras = { debug_deflecting = 7 }, charges = 3, on_use = { block(9) } },
  },
}

item {
  id = "debug_boots", name = "Debug Boots", charges = 2,
  auras = { debug_stomping = 3 },
  on_use = { push_one() },
}

-- The same as the boots, but a different piece. It has no stars of its own.
item {
  id = "debug_spurs", name = "Debug Spurs",
  auras = { debug_stomping = 3 },
}

item {
  id = "debug_hook", name = "Debug Hook", charges = 2,
  auras = { debug_snagging = 3 },
  on_use = { pull_one() },
}

item {
  id = "debug_bell", name = "Debug Bell", charges = 1,
  auras = { debug_resounding = 3 },
  on_use = { draw_bonus(1) },
}

item {
  id = "debug_knuckles", name = "Debug Knuckles",
  auras = { debug_barbed = 1 },
  stars = {
    { auras = { debug_barbed = 2 } },
    {
      charges = 1, targeted = true,
      text = "deal all of the target's Bleeding damage now",
      signs = { "hurt > damage" },
      on_use = function(game, target)
        local left = game:stacks(target, "bleeding")
        if left > 0 then
          game:spend(target, "bleeding", left)
          game:damage(target, left)
        end
      end,
    },
  },
}

-- Block for what you've spent, as your turn ends. With 3 stars, you can keep it.
item {
  id = "debug_cloak", name = "Debug Cloak",
  auras = { debug_weathered = 50 },
  stars = {
    { auras = { debug_weathered = 100 } },
    { charges = 1, on_use = { gain("debug_steadfast") } },
  },
}
effect {
  id = "debug_weathered", name = "Debug Weathered", text = "when your turn ends, gain {n}% as much block as the attacks you played", signs = { "end_turn > block" },
  on_wait = function(game, me, turn) game:gain_block(math.ceil(game.attacks * turn.amount / 100)) end,
}
aura { id = "debug_weathered", name = "Debug Weathered", max_stacks = 100, effects = { debug_weathered = 1 } }
effect { id = "debug_steadfast", name = "Debug Steadfast", text = "when your next turn starts, the block you have left becomes permanent", signs = { "later > held block" }, before_fade = { stop() } }
aura { id = "debug_steadfast", name = "Debug Steadfast", lasts = 1, effects = { debug_steadfast = true } }

-- Breaking a move leaves them open. With 3 stars, it's whoever's next to them too.
item {
  id = "debug_horn", name = "Debug Horn",
  auras = { debug_dread = 2 },
  stars = { { auras = { debug_dread = 4 } }, { auras = { debug_dread = 4, debug_panic = 4 } } },
}
effect { id = "debug_dread", name = "Debug Dread", text = "when you break a move, that enemy gets Vulnerability {n} for 2 turns", on_break = { apply("vulnerability", n, 2) } }
aura { id = "debug_dread", name = "Debug Dread", max_stacks = 99, effects = { debug_dread = 1 } }
effect { id = "debug_panic", name = "Debug Panic", text = "when you break a move, the enemies next to it get Vulnerability {n} for 2 turns", on_break = { apply("vulnerability", n, 2, { target = "neighbours" }) } }
aura { id = "debug_panic", name = "Debug Panic", max_stacks = 99, effects = { debug_panic = 1 } }

-- A percentage more, for attacks that cost enough.
item {
  id = "debug_bracers", name = "Debug Bracers",
  auras = { debug_weighty = 25 },
  stars = { { auras = { debug_weighty = 50 } } },
}
effect {
  id = "debug_weighty", name = "Debug Weighty", text = "attacks that normally take 2 dice or more do {n}% more damage", signs = { "2 die attack_card > n grow" },
  rule = { when = "before_scale", action = "percent", value = "strength", times = 1, divide = 1, cap = 1000, conditions = { { value = "printed_cost", op = ">=", number = 2 } } },
}
aura { id = "debug_weighty", name = "Debug Weighty", max_stacks = 100, effects = { debug_weighty = 1 } }

-- What you stop goes into your next attack. With 3 stars, you choose when to let it out.
item {
  id = "debug_plate", name = "Debug Plate",
  auras = { debug_spiteful = 50 },
  stars = {
    { auras = { debug_spiteful = 100 } },
    {
      auras = { debug_hoarding = 100 }, charges = 3, targeted = true,
      text = "deal all of your stored damage", signs = { "damage" },
      on_use = function(game, target)
        local stored = game:stacks(game.you, "debug_hoard")
        if stored > 0 then game:damage(target, stored) end
      end,
    },
  },
}
effect {
  id = "debug_spiteful", name = "Debug Spiteful", text = "{n}% of the damage you stop goes into the first hit of your next attack", signs = { "block > damage" },
  on_guarded = function(game, me, hit) game:apply(me, "debug_spite", math.ceil(hit.size * hit.amount / 100)) end,
}
aura { id = "debug_spiteful", name = "Debug Spiteful", max_stacks = 100, effects = { debug_spiteful = 1 } }
effect { id = "debug_spite", name = "Debug Spite", text = "your next attack's first hit does {n} more damage", adds = "damage_dealt" }
aura { id = "debug_spite", name = "Debug Spite", max_stacks = 999, ends = "attack", effects = { debug_spite = 1 } }
effect {
  id = "debug_hoarding", name = "Debug Hoarding", text = "store {n}% of the damage you stop", signs = { "block > held damage" },
  on_guarded = function(game, me, hit) game:apply(me, "debug_hoard", math.ceil(hit.size * hit.amount / 100)) end,
}
aura { id = "debug_hoarding", name = "Debug Hoarding", max_stacks = 100, effects = { debug_hoarding = 1 } }
effect {
  id = "debug_hoard", name = "Debug Hoard", text = "damage stored: {n}", signs = { "held n damage" },
  only_if = function(game, me, used) return used.item == "debug_plate" end,
  on_item = function(game, me, used) game:spend(me, "debug_hoard", used.stacks) end,
}
aura { id = "debug_hoard", name = "Debug Hoard", max_stacks = 999, effects = { debug_hoard = 1 } }

-- Block for moving people. With 3 stars, the next card that does it Stuns them.
item {
  id = "debug_crook", name = "Debug Crook",
  auras = { debug_herding = 1 },
  stars = { { auras = { debug_herding = 2 } }, { charges = 1, on_use = { gain("debug_whistle") } } },
}
effect { id = "debug_herding", name = "Debug Herding", text = "when a card moves an enemy, gain {n} block", on_moved = { block(n) } }
aura { id = "debug_herding", name = "Debug Herding", max_stacks = 99, effects = { debug_herding = 1 } }
effect {
  id = "debug_whistle", name = "Debug Whistle", text = "your next card that moves an enemy also Stuns everyone it moves",
  on_moved = { apply("stunned", 1, { target = "moved" }), use_up() },
}
aura { id = "debug_whistle", name = "Debug Whistle", effects = { debug_whistle = true } }
effect {
  id = "debug_recoil", name = "Debug Recoil", text = "when a card moves an enemy, deal 3 damage to each enemy it moves",
  on_moved = { damage(3, { target = "moved" }) },
}
aura { id = "debug_recoil", name = "Debug Recoil", effects = { debug_recoil = true } }

item {
  id = "debug_gauntlet", name = "Debug Gauntlet",
  auras = { fierce = 1, debug_kindled = 1 },
  stars = { { auras = { fierce = 2, debug_kindled = 2 } } },
}

effect {
  id = "debug_kindling", name = "Debug Kindling",
  text = "each turn, gain {n} Debug Fire for that turn",
  on_turn = { add_to_hand("debug_fire", n) },
}
aura { id = "debug_kindled", name = "Debug Kindled", max_stacks = 2, effects = { debug_kindling = 1 } }

card {
  id = "debug_fire", name = "Debug Fire", cost = "2+", keywords = { "ethereal", "expend" },
  description = "Apply Burning {burning} to ranks 1 to 3 for 2 turns.",
  on_use = { apply_ranks(1, 3, "burning", 2, 2) },
}

item {
  id = "debug_axe", name = "Debug Axe",
  auras = { debug_frenzied = 1, debug_rupturing = 1 },
  stars = { { auras = { debug_frenzied = 2, debug_rupturing = 2 } } },
}

effect {
  id = "debug_ruptures", name = "Debug Ruptures",
  text = "each turn, gain {n} Debug Rupture for that turn",
  on_turn = { add_to_hand("debug_rupture", n) },
}
aura { id = "debug_rupturing", name = "Debug Rupturing", max_stacks = 99, effects = { debug_ruptures = 1 } }

card {
  id = "debug_rupture", name = "Debug Rupture", cost = "1-6", targeted = true, keywords = { "ethereal", "expend" },
  description = "Increase the target's Bleeding by half.",
  text = "increase the target's Bleeding by half, rounded up",
  signs = { "hurt > grow" },
  on_use = function(game, target)
    game:apply(target, "bleeding", math.floor((game:stacks(target, "bleeding") + 1) / 2))
  end,
}

-- One card for each keyword, and effects that change the keywords on other cards.
card { id = "debug_retain", name = "Debug Retain", cost = "1-6", keywords = { "retain" }, on_use = { block(3) } }
card { id = "debug_innate", name = "Debug Innate", cost = "1-6", keywords = { "innate" }, on_use = { block(3) } }
card { id = "debug_expend", name = "Debug Expend", cost = "1-6", keywords = { "expend" }, on_use = { block(3) } }
card { id = "debug_ethereal", name = "Debug Ethereal", cost = "1-6", keywords = { "ethereal" }, on_use = { block(3) } }
card { id = "debug_purge", name = "Debug Purge", cost = "1-6", keywords = { "purge" }, on_use = { block(3) } }
card {
  id = "debug_unplayable", name = "Debug Unplayable", keywords = { "unplayable" },
  text = "if you have this when your turn ends, gain 4 block", signs = { "held > 4 block" }, on_wait = { block(4) },
}
card { id = "debug_locked", name = "Debug Locked", cost = "1-6", keywords = { "unplayable" }, on_use = { block(9) } }
effect {
  id = "debug_unlocking", name = "Debug Unlocking", text = "you can play Debug Locked",
  take_keywords = { unplayable = "debug_locked" },
}
aura { id = "debug_unlocked", name = "Debug Unlocked", effects = { debug_unlocking = true } }

effect {
  id = "debug_steadiness", name = "Debug Steadiness", text = "your block cards have Retain",
  give_keywords = { retain = "defend" },
}
aura { id = "debug_steady", name = "Debug Steady", effects = { debug_steadiness = true } }
effect {
  id = "debug_letting_go", name = "Debug Letting Go", text = "nothing has Retain",
  take_keywords = { retain = "all" },
}
aura { id = "debug_loose", name = "Debug Loose", effects = { debug_letting_go = true } }

-- Cards that reach ranks you choose, or everyone.

card {
  id = "debug_hit_ranks", name = "Debug Hit Ranks", cost = "1-6",
  description = "Deal {damage} to ranks 2 to 4.",
  on_use = { damage_ranks(2, 4, 3) },
}

card {
  id = "debug_weaken_rank", name = "Debug Weaken Rank", cost = "1-6",
  description = "Apply Vulnerability {vulnerability} to rank 5.",
  on_use = { apply_ranks(5, 5, "vulnerability", 2) },
}

card {
  id = "debug_hit_all", name = "Debug Hit All", cost = "1-6",
  description = "Deal {damage} to all enemies.",
  on_use = { damage_all(2) },
}

-- One that gives you a choice, works once, and stays in your deck until you use it.
card {
  id = "debug_well_rested", name = "Debug Well Rested", cost = "free", keywords = { "purge" },
  description = "Choose {find} from your draw pile, or heal {heal}.",
  choose = { find = 2, heal = 8 },
  on_fight_end = { keep() },
}

-- Finish an encounter without depending on the health of its current team.
card {
  id = "debug_finish", name = "Debug Finish", cost = "1-6",
  description = "Deal {damage} to all enemies.",
  on_use = { damage_ranks(1, 6, 200) },
}

-- Leaves an enemy open, and makes it hit for less.
card {
  id = "debug_daze_and_expose", name = "Debug Daze and Expose", cost = "1-6",
  description = "Apply Vulnerability {vulnerability}. Apply Debug Feeble {debug_feeble}.",
  on_use = { apply("vulnerability", 2, "attack"), apply("debug_feeble", 4) },
}
card {
  id = "debug_two_blows", name = "Debug Two Blows", cost = "1-6",
  description = "Deal {damage}.", on_use = { damage(5, 2) },
}
card {
  id = "debug_true_blow", name = "Debug True Blow", cost = "1-6",
  description = "Deal {damage} (true).", on_use = { damage(5, 1, "true") },
}

-- You have to be close to use this. It can push them out of its own reach.
card {
  id = "debug_close_shove", name = "Debug Close Shove", cost = "1-6",
  description = "Only {only_ranks}. Deal {damage}. Push it back {push}.",
  only_ranks = { 1, 2 }, on_use = { damage(3), push() },
}
