-- Cards for testing with. Only tests and scenarios load this file, so you can't find any of these
-- in the game. Change the real cards as much as you like, because the tests use these.
--
-- Each is named after what it does. Don't change what one does, or everything that uses it will
-- need to change too. Add another instead. They don't need a class or "suits".

-- Attacks.

card {
  id = "debug_hit", name = "Debug Hit", cost = 2,
  description = "Deal {damage}.",
  critical = "Gain {block}.",
  on_use = { damage(6) },
  range = { 1, 2 }, in_range = { block(2) },
}

card {
  id = "debug_far_hit", name = "Debug Far Hit", cost = 2,
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(5) },
  range = { 3, 4 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_loud_hit", name = "Debug Loud Hit", cost = 4,
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(13) },
  on_play = { threat(1) },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_dear_hit", name = "Debug Dear Hit", cost = 5,
  description = "Deal {damage}.",
  on_use = { damage(17) },
}

card {
  id = "debug_three_hits", name = "Debug Three Hits", cost = 1,
  description = "Deal {damage}.",
  on_use = { damage(1, 3) },
}

card {
  id = "debug_sweep", name = "Debug Sweep", cost = 4,
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(7) },
}

card {
  id = "debug_small_sweep", name = "Debug Small Sweep", cost = 3,
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(5) },
}

-- Attacks that also do something to the enemy.

card {
  id = "debug_delay_hit", name = "Debug Delay Hit", cost = 1,
  description = "Deal {damage}. Delay the target's attack. Gain {block}.",
  on_use = { damage(3), delay(), block(3) },
}

card {
  id = "debug_stun_hit", name = "Debug Stun Hit", cost = 2,
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(3), apply("stunned") },
}

card {
  id = "debug_small_stun_hit", name = "Debug Small Stun Hit", cost = 2,
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(2), apply("stunned") },
}

card {
  id = "debug_weaken_hit", name = "Debug Weaken Hit", cost = 3,
  description = "Deal {damage}. Apply Vulnerability {vulnerability}.",
  critical = "Draw {draw}.",
  on_use = { damage(7), apply("vulnerability", 3, "hit") },
  range = { 1, 2 }, in_range = { draw(1) },
}

card {
  id = "debug_push_hit", name = "Debug Push Hit", cost = 1,
  description = "Deal {damage}.\nPush it back {push}.",
  on_use = { damage(2), push() },
}

card {
  id = "debug_near_push_hit", name = "Debug Near Push Hit", cost = 2,
  description = "Deal {damage}. Push it back {push}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(4), push() },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_push_block", name = "Debug Push Block", cost = 2,
  description = "Deal {damage}. Push it back {push}. Gain {block}.",
  on_use = { damage(3), push(), block(3) },
}

card {
  id = "debug_pull_hit", name = "Debug Pull Hit", cost = 1,
  description = "Deal {damage}. Pull it to rank 1.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(2), drag() },
  range = { 4, 6 }, in_range = { apply("vulnerability", 3, "hit") },
}

-- Two of the first in a row earn the second.

card {
  id = "debug_chain_hit", name = "Debug Chain Hit", cost = 2,
  description = "Deal {damage}.",
  critical = "Draw {bonus}.",
  on_use = { damage(4) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
}

card {
  id = "debug_finisher", name = "Debug Finisher", cost = 0,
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
  id = "debug_delay", name = "Debug Delay", cost = 1,
  description = "Delay the target's attack by 1 turn.",
  on_use = { delay() },
}

card {
  id = "debug_blind", name = "Debug Blind", cost = 1,
  description = "Blind an enemy that attacks this turn.",
  on_use = { apply("blinded", 1, 1) },
}

card {
  id = "debug_weaken", name = "Debug Weaken", cost = 1,
  description = "Apply Vulnerability {vulnerability}.",
  on_use = { apply("vulnerability", 3, "hit") },
}

card {
  id = "debug_swap", name = "Debug Swap", cost = 1,
  description = "Swap the target with the front enemy.",
  on_use = { step_past() },
}

-- Cards for you.

card {
  id = "debug_block", name = "Debug Block", cost = 1,
  description = "Gain {block}.",
  on_use = { block(4) },
}

card {
  id = "debug_big_block", name = "Debug Big Block", cost = 2,
  description = "Gain {block}.",
  on_use = { block(7) },
}

card {
  id = "debug_huge_block", name = "Debug Huge Block", cost = 3,
  description = "Gain {block}.",
  on_use = { block(11) },
}

card {
  id = "debug_protect", name = "Debug Protect", cost = 2,
  description = "Gain {block}.\nGain Protection {protection} for 2 turns.",
  on_use = { block(5), gain("protection", 1, 2) },
}

card {
  id = "debug_weave", name = "Debug Weave", cost = 0,
  description = "This turn, each attack you dodge costs at most {dodge_cost}.",
  on_use = { gain("debug_weaving") },
}

card {
  id = "debug_recover", name = "Debug Recover", cost = 0,
  description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.",
  on_use = { recover(1), gain("alacrity", 1, 2) },
}

card {
  id = "debug_recover_and_end", name = "Debug Recover And End", cost = 0,
  description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.\nEnd your turn.",
  on_use = { recover(4), gain("alacrity", 1, 2), end_turn() },
}

card {
  id = "debug_draw", name = "Debug Draw", cost = 1,
  description = "Draw {draw}.",
  on_use = { draw(2) },
}

card {
  id = "debug_set_up", name = "Debug Set Up", cost = 1,
  description = "Draw {bonus}. If it’s an attack, it costs {discount} less.",
  on_use = { set_up(1) },
}

card {
  id = "debug_heal", name = "Debug Heal", cost = 1,
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}

-- Cards you place in the line.

card {
  id = "debug_stand", name = "Debug Stand", cost = 2,
  description = "Each turn, deal {damage} to the enemy on each side.",
  on_turn = { damage(3) },
}

card {
  id = "debug_strike", name = "Debug Strike", cost = 2,
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

-- A Debug Stand that's still there after a fight, if an effect leaves it there.
delve_card {
  id = "debug_left_standing", name = "Debug Stand", kind = "event", stands_for = "debug_stand",
  on_reach = { catch_breath() },
  beside = { monster = { apply("vulnerability", 2) } },
}

-- Equipment. The auras are the real ones, unless they give you a card.

item {
  id = "debug_sword", name = "Debug Sword", cost = 2, charges = 1,
  auras = { cleaving = 3 },
  on_use = { add_to_hand("debug_sword_swing") },
}

card {
  id = "debug_sword_swing", name = "Debug Sword Swing", cost = 2, keywords = { "expend" },
  description = "Deal {damage} to ranks 1 and 2.",
  on_use = { damage_ranks(1, 2, 6) },
}

item {
  id = "debug_shield", name = "Debug Shield", cost = 1, charges = 2,
  auras = { deflecting = 3 },
  on_use = { block(5) },
}

item {
  id = "debug_boots", name = "Debug Boots", cost = 1, charges = 2,
  auras = { stomping = 3 },
  on_use = { push_one() },
}

item {
  id = "debug_hook", name = "Debug Hook", cost = 1, charges = 2,
  auras = { snagging = 3 },
  on_use = { pull_one() },
}

item {
  id = "debug_bell", name = "Debug Bell", cost = 1, charges = 1,
  auras = { resounding = 3 },
  on_use = { draw_bonus(1) },
}

item {
  id = "debug_knuckles", name = "Debug Knuckles", cost = 1,
  auras = { barbed = 1 },
}

item {
  id = "debug_gauntlet", name = "Debug Gauntlet", cost = 2,
  auras = { fierce = 1, debug_kindled = 1 },
}

effect {
  id = "debug_kindling", name = "Debug Kindling",
  text = "each turn, gain {n} Debug Fire for that turn",
  on_turn = { add_to_hand("debug_fire", n) },
}
aura { id = "debug_kindled", name = "Debug Kindled", max_stacks = 2, effects = { debug_kindling = 1 } }

card {
  id = "debug_fire", name = "Debug Fire", cost = 2, keywords = { "ethereal", "expend" },
  description = "Apply Burning {burning} to ranks 1 to 3 for 2 turns.",
  on_use = { apply_ranks(1, 3, "burning", 2, 2) },
}

item {
  id = "debug_axe", name = "Debug Axe", cost = 2,
  auras = { frenzied = 1, debug_rupturing = 1 },
}

effect {
  id = "debug_ruptures", name = "Debug Ruptures",
  text = "each turn, gain {n} Debug Rupture for that turn",
  on_turn = { add_to_hand("debug_rupture", n) },
}
aura { id = "debug_rupturing", name = "Debug Rupturing", max_stacks = 99, effects = { debug_ruptures = 1 } }

card {
  id = "debug_rupture", name = "Debug Rupture", cost = 1, targeted = true, keywords = { "ethereal", "expend" },
  description = "Increase the target's Bleeding by half and restart its timer.",
  text = "increase the target's Bleeding by half, rounded up, and restart its timer",
  signs = { "hurt > each_turn hurt" },
  on_use = function(game, target)
    game:apply(target, "bleeding", math.floor((game:stacks(target, "bleeding") + 1) / 2))
  end,
}

-- One card for each keyword, and effects that change the keywords on other cards.
card { id = "debug_retain", name = "Debug Retain", cost = 1, keywords = { "retain" }, on_use = { block(3) } }
card { id = "debug_innate", name = "Debug Innate", cost = 1, keywords = { "innate" }, on_use = { block(3) } }
card { id = "debug_expend", name = "Debug Expend", cost = 1, keywords = { "expend" }, on_use = { block(3) } }
card { id = "debug_ethereal", name = "Debug Ethereal", cost = 1, keywords = { "ethereal" }, on_use = { block(3) } }
card { id = "debug_purge", name = "Debug Purge", cost = 1, keywords = { "purge" }, on_use = { block(3) } }
card {
  id = "debug_unplayable", name = "Debug Unplayable", keywords = { "unplayable" },
  text = "if you have this when your turn ends, gain 4 block", signs = { "held > 4 block" }, on_wait = { block(4) },
}
card { id = "debug_locked", name = "Debug Locked", cost = 1, keywords = { "unplayable" }, on_use = { block(9) } }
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
  id = "debug_hit_ranks", name = "Debug Hit Ranks", cost = 1,
  description = "Deal {damage} to ranks 2 to 4.",
  on_use = { damage_ranks(2, 4, 3) },
}

card {
  id = "debug_weaken_rank", name = "Debug Weaken Rank", cost = 1,
  description = "Apply Vulnerability {vulnerability} to rank 5.",
  on_use = { apply_ranks(5, 5, "vulnerability", 2) },
}

card {
  id = "debug_hit_all", name = "Debug Hit All", cost = 1,
  description = "Deal {damage} to all enemies.",
  on_use = { damage_all(2) },
}

-- One that gives you a choice, works once, and stays in your deck until you use it.
card {
  id = "debug_well_rested", name = "Debug Well Rested", cost = 0, keywords = { "purge" },
  description = "Choose {find} from your draw pile, or heal {heal}.",
  choose = { find = 2, heal = 8 },
  on_fight_end = { keep() },
}

-- Finish an encounter without depending on the health of its current team.
card {
  id = "debug_finish", name = "Debug Finish", cost = 1,
  description = "Deal {damage} to all enemies.",
  on_use = { damage_ranks(1, 6, 200) },
}
