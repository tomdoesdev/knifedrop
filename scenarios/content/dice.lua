-- Dice for testing with. Only tests and scenarios load this file.
--
-- Don't change what one does, or everything that uses it will need to change too. Add another instead.

adventurer {
  id = "debug_roller", name = "Debug Roller", class = "debug_flipper", dice = 4, slots = 0, passive = "No passive",
}

ability { id = "debug_match", name = "Debug Match", charges = 4, description = "Make one die match another.", on_use = { match_die() } }
ability { id = "debug_flip", name = "Debug Flip", charges = 4, description = "Flip a die over.", on_use = { flip_die() } }
ability { id = "debug_raise", name = "Debug Raise", charges = 4, description = "Raise a die. Lose 1 health for each number.", on_use = { raise_die(1) } }
ability { id = "debug_keep", name = "Debug Keep", charges = 4, description = "Keep a die, with its number, for next turn.", on_use = { keep_die() } }

class {
  id = "debug_flipper", name = "Debug Flipper", text = "Flips dice in a test", ability = "debug_flip",
  deck = { "debug_high", "debug_high", "debug_odd", "debug_even", "debug_odd_even", "debug_charged", "debug_charged", "debug_costly", "debug_block", "debug_block" },
}
class { id = "debug_matcher", name = "Debug Matcher", text = "Matches dice in a test", ability = "debug_match", deck = { "debug_high" } }
class { id = "debug_raiser", name = "Debug Raiser", text = "Raises dice in a test", ability = "debug_raise", deck = { "debug_high" } }
class { id = "debug_keeper", name = "Debug Keeper", text = "Keeps dice in a test", ability = "debug_keep", deck = { "debug_high" } }

-- One card for each kind of socket. The cost is for anyone who uses exertion.
card { id = "debug_six", name = "Debug Six", cost = 3, sockets = { 6 }, description = "Deal {damage}.", on_use = { damage(6) } }
card { id = "debug_high", name = "Debug High", cost = 2, sockets = { 3 }, description = "Deal {damage}.", on_use = { damage(3) } }
card { id = "debug_range", name = "Debug Range", cost = 1, sockets = { { 1, 3 } }, description = "Gain {block}.", on_use = { block(3) } }
card { id = "debug_odd", name = "Debug Odd", cost = 1, sockets = { "odd" }, description = "Gain {block}.", on_use = { block(4) } }
card { id = "debug_even", name = "Debug Even", cost = 1, sockets = { "even" }, description = "Gain {block}.", on_use = { block(5) } }
card { id = "debug_odd_even", name = "Debug Odd Even", cost = 3, sockets = { "odd", "even" }, description = "Deal {damage}.", on_use = { damage(7) } }
card { id = "debug_evens", name = "Debug Evens", cost = 3, sockets = { "even", "even" }, description = "Deal {damage}.", on_use = { damage(8) } }
card { id = "debug_charged", name = "Debug Charged", cost = 4, charge = 12, description = "Deal {damage}.", on_use = { damage(9) } }

-- These have no dice cost of their own, so they take one from their exertion.
card { id = "debug_costly", name = "Debug Costly", cost = 5, description = "Gain {block}.", on_use = { block(9) } }
card { id = "debug_no_cost", name = "Debug No Cost", cost = 0, description = "Gain {block}.", on_use = { block(1) } }
