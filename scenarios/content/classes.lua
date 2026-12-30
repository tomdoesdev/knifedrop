-- Classes, memory fragments and stars for testing with. Only tests and scenarios load this file.
--
-- Don't change what one does, or everything that uses it will need to change too. Add another instead.

ability { id = "debug_brace", name = "Debug Brace", description = "Gain {block}.", on_use = { block(4) } }
ability { id = "debug_fingers", name = "Debug Fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } }

class {
  id = "debug_first", name = "Debug First", text = "Who you start as in a test", ability = "debug_brace",
  deck = { "debug_hit", "debug_hit", "debug_hit", "debug_hit", "debug_block", "debug_block", "debug_block", "debug_star_hit", "debug_star_hit", "debug_block" },
}

class {
  id = "debug_always", name = "Debug Always", text = "Blocks as it attacks",
  deck = { "debug_hit", "debug_hit", "debug_hit", "debug_block", "debug_block" },
  always = { text = "each attack gives you 1 block", on_attack = { block(1) } },
}

class {
  id = "debug_second_start", name = "Debug Second Start", text = "Somebody else you could start as", ability = "debug_fingers",
  deck = { "debug_hit", "debug_hit", "debug_block" },
}

class { id = "debug_second", name = "Debug Second", text = "Who else you could be" }
class { id = "debug_third", name = "Debug Third", text = "Somebody else you could be" }

-- Cards that a class can offer you.
card { id = "debug_first_a", name = "Debug First A", class = "debug_first", cost = "1-6", description = "Deal {damage}.", on_use = { damage(4) } }
card { id = "debug_first_b", name = "Debug First B", class = "debug_first", cost = "1-6", description = "Gain {block}.", on_use = { block(5) } }
card { id = "debug_first_c", name = "Debug First C", class = "debug_first", cost = "1-6", description = "Draw {draw}.", on_use = { draw(2) } }
card { id = "debug_first_d", name = "Debug First D", class = "debug_first", cost = "2+", description = "Deal {damage}.", on_use = { damage(7) } }
card { id = "debug_second_a", name = "Debug Second A", class = "debug_second", cost = "1-6", description = "Deal {damage}.", on_use = { damage(5) } }
card { id = "debug_second_b", name = "Debug Second B", class = "debug_second", cost = "1-6", description = "Gain {block}.", on_use = { block(6) } }

-- A card with all 3 stars. The second does more of the same, and the third does something else.
card {
  id = "debug_star_hit", name = "Debug Star Hit", cost = "1-6",
  description = "Deal {damage}.",
  on_use = { damage(2, 2) },
  stars = {
    { on_use = { damage(2, 3) } },
    { description = "Deal {damage}. Each hit gives you 1 block.", while_used = { text = "each hit gives you 1 block", on_blow = { block(1) } } },
  },
}

-- Fragments. Each reacts to something different.
fragment { id = "debug_burning", class = "debug_first", name = "Debug Burning", fits = "attack", text = "each hit applies Burning 2 for 2 turns", on_blow = { apply("burning", 2, 2) } }
fragment { id = "debug_reaping", class = "debug_first", name = "Debug Reaping", fits = "attack", text = "when this card kills an enemy, draw 2 cards", on_kill = { draw(2) } }
fragment { id = "debug_cheap", class = "debug_first", name = "Debug Cheap", text = "this card costs 1 less", signs = { "-1 die" }, before_cost = 1 }
fragment { id = "debug_heavy", class = "debug_second", name = "Debug Heavy", fits = "attack", text = "each hit does 3 more damage", signs = { "+3 damage" }, before_attack = 3 }
fragment { id = "debug_steadying", class = "debug_second", name = "Debug Steadying", text = "when you play this card, gain 2 block", on_play = { block(2) } }
fragment { id = "debug_keeping", class = "debug_second", name = "Debug Keeping", keywords = { "retain" } }
fragment { id = "debug_again", class = "debug_third", name = "Debug Again", fits = "attack", text = "this card happens twice", signs = { "twice" }, before_repeat = 1 }
