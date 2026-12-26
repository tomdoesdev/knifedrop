-- All it does to a fight is Slow, which is in conditions/control.lua.
delve_card {
  id = "thin_air", name = "Thin air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("slow", { 1, 2, 3 }), apply("slow") },
  challenge = {
    text = "don't overexert",
    kept = function(fight) return fight.overexerted == 0 end,
    on_kept = { gain("full_of_breath") },
    on_broken = { strain(1) },
  },
}

-- What you get for keeping to its challenge, until you go down a level.
effect {
  id = "long_winded", name = "Long-winded",
  text = "you can use {n} more exertion before you overexert",
  adds = "extra_pips",
}
aura {
  id = "full_of_breath", name = "Full of breath", max_stacks = 3, ends = "level",
  effects = { long_winded = 1 },
}
