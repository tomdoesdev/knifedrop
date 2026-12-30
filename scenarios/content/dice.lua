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

-- One card for each kind of socket.
card { id = "debug_six", name = "Debug Six", cost = "6", description = "Deal {damage}.", on_use = { damage(6) } }
card { id = "debug_high", name = "Debug High", cost = "3+", description = "Deal {damage}.", on_use = { damage(3) } }
card { id = "debug_range", name = "Debug Range", cost = "1-3", description = "Gain {block}.", on_use = { block(3) } }
card { id = "debug_odd", name = "Debug Odd", cost = "odd", description = "Gain {block}.", on_use = { block(4) } }
card { id = "debug_even", name = "Debug Even", cost = "even", description = "Gain {block}.", on_use = { block(5) } }
card { id = "debug_odd_even", name = "Debug Odd Even", cost = "odd and even", description = "Deal {damage}.", on_use = { damage(7) } }
card { id = "debug_evens", name = "Debug Evens", cost = "even and even", description = "Deal {damage}.", on_use = { damage(8) } }
card { id = "debug_charged", name = "Debug Charged", cost = "charge 12", description = "Deal {damage}.", on_use = { damage(9) } }

-- These have no dice cost of their own, so they take one from their exertion.
card { id = "debug_costly", name = "Debug Costly", cost = 5, description = "Gain {block}.", on_use = { block(9) } }
card { id = "debug_no_cost", name = "Debug No Cost", cost = 0, description = "Gain {block}.", on_use = { block(1) } }

-- Cards and auras that change how many dice you have.
card { id = "debug_any", name = "Debug Any", cost = "1-6", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_exact", name = "Debug Exact", cost = "3", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_free", name = "Debug Free", cost = "free", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_roll", name = "Debug Roll", cost = "1-6", description = "Roll {roll}.", on_use = { roll(2) } }
card { id = "debug_stars", name = "Debug Stars", cost = "odd and even", description = "Gain {block}.", on_use = { block(1) }, stars = { { cost = "charge 5" }, { cost = "free" } } }
card { id = "debug_counted", name = "Debug Counted", cost = "1-6", description = "Deal {damage}.", on_use = { damage(1) }, while_used = { text = "it does 2 more damage for each die you used before it", before_attack = 2 * dice_used, signs = { "die > +2 damage" } } }
card { id = "debug_debtor", name = "Debug Debtor", cost = "free", description = "Gain {block}.", on_use = { block(1) }, on_play = function(game) if game.borrowed then game:gain_block(10) end end }
effect { id = "debug_more_dice", name = "More Dice", text = "roll {n} more dice each turn", adds = "more_dice", aura = { max_stacks = 9 } }
effect { id = "debug_fewer_dice", name = "Fewer Dice", text = "roll {n} fewer dice each turn", adds = "fewer_dice", aura = { max_stacks = 9 } }
effect { id = "debug_dice_thief", name = "Dice Thief", text = "if its attack gets past your block, you roll {n} fewer dice next turn", on_hurting = { roll_fewer(n) }, aura = { max_stacks = 9 } }
effect { id = "debug_dice_gift", name = "Dice Gift", text = "when an attack hurts you, roll 1 more die next turn", on_hurt = { roll(1) }, aura = { max_stacks = 1 } }

-- Dice of your own, and what can be on them.
die { id = "debug_low_die", name = "Debug Low Die", numbers = { 1, 1, 2, 5, 3, 4 } } -- a 1 is opposite a 4 or a 3, and a 2 is opposite the 5
die { id = "debug_spirit_die", name = "Debug Spirit Die", numbers = { 1, 2, 3, 4, 5, 6 }, enchantments = { "debug_spirit" } }
die { id = "debug_same_die", name = "Debug Same Die", numbers = { 4, 4, 4, 4, 4, 4 } } -- it can't roll anything else

enchantment { id = "debug_jagged", name = "Debug Jagged", symbol = "damage", text = "each hit does 2 more damage", signs = { "+2 damage" }, goes_on = "either", before_attack = 2 }
enchantment { id = "debug_padded", name = "Debug Padded", symbol = "block", text = "when you spend this die, gain 2 block", on_die_spent = { block(2) } }
enchantment { id = "debug_lively", name = "Debug Lively", text = "when you roll this die, gain 1 block", on_die_rolled = { block(1) } }
enchantment { id = "debug_noisy", name = "Debug Noisy", text = "when you roll this die, gain 1 threat", on_die_rolled = { threat(1) } }
enchantment { id = "debug_thorny", name = "Debug Thorny", symbol = "hurt", bad = true, text = "when you roll this die, lose 2 health", on_die_rolled = { hurt(2) } }
enchantment { id = "debug_spiky", name = "Debug Spiky", text = "when you roll this die, deal 1 damage to every enemy", on_die_rolled = { damage_all(1) } }
enchantment { id = "debug_restless", name = "Debug Restless", text = "when something turns this die, gain 3 block", goes_on = "either", on_die_turned = { block(3) } }
enchantment { id = "debug_patient", name = "Debug Patient", text = "if you don't use this die, gain 4 block", on_die_unused = { block(4) } }
enchantment { id = "debug_cracked", name = "Debug Cracked", symbol = "hurt", bad = true, text = "when you spend this die, lose 1 health", on_die_spent = { hurt(1) } }
enchantment { id = "debug_grim", name = "Debug Grim", symbol = "heal", text = "when you defeat an enemy, heal 2", on_kill = { heal(2) } }
enchantment { id = "debug_weighted", name = "Debug Weighted", goes_on = "side", shows = 6 }
enchantment { id = "debug_shaved", name = "Debug Shaved", goes_on = "side", shows = 2 }
enchantment { id = "debug_wolf", name = "Debug Wolf", goes_on = "either" }
enchantment { id = "debug_hawk", name = "Debug Hawk", goes_on = "side" }
enchantment { id = "debug_spirit", name = "Debug Spirit", sides = { "debug_wolf", "debug_wolf", false, false, "debug_hawk", "debug_hawk" } }

-- Cards that ask what you paid with.
card { id = "debug_wolf_card", name = "Debug Wolf Card", cost = "debug_wolf", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_high_wolf", name = "Debug High Wolf", cost = "debug_wolf 4+", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_wolf_and_high", name = "Debug Wolf and High", cost = "debug_wolf and 4+", description = "Gain {block}.", on_use = { block(1) } }
card { id = "debug_shows", name = "Debug Shows", cost = "1-6", description = "Deal {damage}.", on_use = { damage(1) }, while_used = { text = "it does more damage by what your dice show", before_attack = die_shows, signs = { "die > damage" } } }
card { id = "debug_shows_charge", name = "Debug Shows Charge", cost = "charge 8", description = "Deal {damage}.", on_use = { damage(1) }, while_used = { text = "it does more damage by what your dice show", before_attack = die_shows, signs = { "die > damage" } } }
card { id = "debug_asks", name = "Debug Asks", cost = "1-6", description = "Gain {block}.", on_use = { block(1) }, on_play = function(game) if game:paid_with("debug_jagged") then game:gain_block(10) end end }
card { id = "debug_twice", name = "Debug Twice", cost = "1-6", description = "Deal {damage} twice.", on_use = { damage(1), damage(1) } }
effect { id = "debug_watches_dice", name = "Watches Dice", text = "when you spend a die, gain {n} block", on_die_spent = { block(n) }, aura = { max_stacks = 9 } }

-- What puts enchantments on dice during a fight.
card { id = "debug_sharpen", name = "Debug Sharpen", cost = "1-6", description = "Put Debug Jagged on a die for 2 turns.", on_use = { enchant("debug_jagged", { turns = 2 }) } }
card { id = "debug_free_sharpen", name = "Debug Free Sharpen", cost = "free", description = "Put Debug Jagged on a die this turn.", on_use = { enchant("debug_jagged", { turns = 1 }) } }
card { id = "debug_pay_wolf", name = "Debug Pay Wolf", cost = "1-6", description = "Put Debug Wolf on the die you pay with.", on_use = { enchant("debug_wolf", { dice = "paid" }) } }
card { id = "debug_low_padding", name = "Debug Low Padding", cost = "free", description = "Put Debug Padded on your lowest die.", on_use = { enchant("debug_padded", { dice = "lowest", turns = 1 }) } }
card { id = "debug_side_up", name = "Debug Side Up", cost = "free", description = "Your highest die shows 2.", on_use = { enchant("debug_shaved", { dice = "highest" }) } }
ability { id = "debug_etch", name = "Debug Etch", charges = 4, description = "Put Debug Wolf on one side of a die.", on_use = { enchant("debug_wolf", { side = true }) } }
class { id = "debug_etcher", name = "Debug Etcher", text = "Enchants dice in a test", ability = "debug_etch", deck = { "debug_high" } }
item { id = "debug_whetstone", name = "Debug Whetstone", charges = 2, auras = { debug_deflecting = 1 }, on_use = { enchant("debug_padded", { dice = "all", turns = 1 }) } }
enemy {
  id = "debug_cracker", name = "Debug Cracker", health = 40,
  plan = {
    { prepare = "cracks its knuckles", on_land = { enchant("debug_cracked", { dice = "highest", turns = 2 }) } },
    { damage = 1, on_hurting = { enchant("debug_cracked", { dice = "all", turns = 1 }) } },
  },
}
effect { id = "debug_hones", name = "Hones", text = "each turn, your lowest die gets Debug Jagged", on_turn = { enchant("debug_jagged", { dice = "lowest", turns = 1 }) }, aura = {} }

-- What the board can do to your dice.
enchantment { id = "debug_fragile", name = "Debug Fragile", bad = true, text = "when you spend this die, lose 1 health", goes_on = "side", on_die_spent = { hurt(1) } }
die { id = "debug_loaded_die", name = "Debug Loaded Die", numbers = { 1, 1, 1, 6, 6, 6 }, holds = 1 }

delve_stop {
  id = "debug_carver", name = "Debug Carver", merchant = true, text = "Something here is good with a knife",
  offers = {
    { name = "Debug Notch", most = 5, does = { enchant("debug_jagged") } },
    { name = "Debug Weigh", most = 5, does = { enchant("debug_weighted") } },
    { name = "Debug Carve", most = 5, does = { enchant("debug_wolf", { side = true }) } },
    { name = "Debug Bargain", price = 2, does = { enchant("debug_weighted"), enchant("debug_fragile", { opposite = true }) } },
    { name = "Debug Trade", most = 5, does = { swap_die("debug_loaded_die") } },
  },
}
