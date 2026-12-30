-- Someone to try dice with. This isn't in the real game. Play it with: mise run dice
--
-- docs/dice-plan.md says what this is for. All names and numbers are examples, so change any of them.
-- "cost" is what a card would cost in exertion. Nothing here uses it, but every card needs one.

adventurer {
  id = "roller", name = "Roller", class = "bruiser", dice = 4, slots = 0, passive = "Rolls 4 dice each turn",
}

-- Each of these belongs to one class. To compare them, change "ability" in the class below, then play the same seed again.
ability { id = "dice_one_two", name = "One-two", charges = 4, description = "Make one die match another.", on_use = { match_die() } }
ability { id = "dice_other_side", name = "Other side", charges = 4, description = "Flip a die over. 1 becomes 6, 2 becomes 5, and 3 becomes 4.", on_use = { flip_die() } }
ability { id = "dice_blood_for_it", name = "Blood for it", charges = 4, description = "Raise a die by as much as you like. Lose 1 health for each number.", on_use = { raise_die(1) } }
ability { id = "dice_lie_in_wait", name = "Lie in wait", charges = 4, description = "Keep a die, with its number, for next turn.", on_use = { keep_die() } }

class {
  id = "bruiser", name = "Bruiser", text = "You make your own luck", ability = "dice_one_two",
  deck = {
    "dice_jab", "dice_jab", "dice_low_guard", "dice_slip", "dice_counter", "dice_odd_pair", "dice_give_and_take",
    "dice_knockout", "dice_wind_up", "dice_dig_in",
  },
}

-- One die.

card { id = "dice_jab", class = "bruiser", name = "Quick Jab", cost = 2, sockets = { 3 }, description = "Deal {damage}.", on_use = { damage(6) } }
card { id = "dice_low_guard", class = "bruiser", name = "Low Guard", cost = 2, sockets = { { 1, 3 } }, description = "Gain {block}.", on_use = { block(7) } }
card { id = "dice_slip", class = "bruiser", name = "Slip Away", cost = 2, sockets = { "odd" }, description = "Gain {block}. Draw {draw}.", on_use = { block(4), draw(1) } }
card { id = "dice_counter", class = "bruiser", name = "Hit Back", cost = 2, sockets = { "even" }, description = "Deal {damage}. Gain {block}.", on_use = { damage(5), block(3) } }
card { id = "dice_knockout", class = "bruiser", name = "Knockout", cost = 4, sockets = { 6 }, description = "Deal {damage}.", on_use = { damage(14) } }

-- Two dice at once. The harder the pair is to roll, the more it does.

card { id = "dice_odd_pair", class = "bruiser", name = "Left and Right", cost = 5, sockets = { "odd", "odd" }, description = "Deal {damage}.", on_use = { damage(8, 2) } }
card { id = "dice_give_and_take", class = "bruiser", name = "Give and Take", cost = 5, sockets = { "odd", "even" }, description = "Deal {damage}. Gain {block}.", on_use = { damage(7), block(7) } }

-- Any dice, over as many turns as you like.

card { id = "dice_wind_up", class = "bruiser", name = "Big Wind-up", cost = 5, charge = 12, description = "Deal {damage}.", on_use = { damage(24) } }
card { id = "dice_dig_in", class = "bruiser", name = "Dig In", cost = 4, charge = 8, description = "Gain {block}.", on_use = { block(16) } }

-- These are only rewards.

card { id = "dice_big_swing", class = "bruiser", name = "Big Swing", cost = 5, sockets = { 5, 5 }, description = "Deal {damage}.", on_use = { damage(22) } }
card { id = "dice_clear_out", class = "bruiser", name = "Clear Out", cost = 5, sockets = { "even", "even" }, description = "Deal {damage} to the target and the enemies next to it.", on_use = { sweep(12) } }
card { id = "dice_stall", class = "bruiser", name = "Stall", cost = 3, sockets = { { 4, 6 } }, description = "Delay the target's attack by 1 turn.", on_use = { delay() } }
card { id = "dice_catch_up", class = "bruiser", name = "Catch Up", cost = 0, description = "Draw {draw}.", on_use = { draw(1) } }
card { id = "dice_recover", class = "bruiser", name = "Patch Up", cost = 4, charge = 10, keywords = { "expend" }, description = "Heal {heal}.", on_use = { heal(8) } }

fragment { id = "dice_heavy", class = "bruiser", name = "Heavy Hands", fits = "attack", text = "each hit does 2 more damage", signs = { "+2 damage" }, before_attack = 2 }
fragment { id = "dice_light", class = "bruiser", name = "Light Touch", text = "this card takes a die that shows 1 less, or 1 less charge", signs = { "+1 breath" }, before_cost = 1 }
fragment { id = "dice_covered", class = "bruiser", name = "Covered", text = "when you play this card, gain 4 block", on_play = { block(4) } }
