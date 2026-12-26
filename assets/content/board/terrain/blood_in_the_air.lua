delve_card {
  id = "blood_in_the_air", name = "Blood in the air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("stoked", { 1, 2, 3 }), apply("stoked", { 1, 2, 3 }) },
  challenge = {
    text = "beat someone with at least 12 health in one turn, from full",
    kept = function(fight) return fight.felled_in_a_turn >= 12 end,
    on_kept = { gain("bloodthirsty") },
    on_broken = { hurt { 4, 6, 8 } },
  },
}

-- What it does to a fight. A Keeper can have this too, so it goes as high as two level 3
-- terrains and him.
effect {
  id = "bloodied", name = "Bloodied",
  text = "attacks hit {n} harder per quarter of health lost",
  only_if = function(game, me, attack) return attack.health < attack.max_health end,
  before_attack = function(game, me, attack)
    local lost = attack.max_health - attack.health
    return attack.amount * math.floor(4 * lost / attack.max_health)
  end,
  signs = { "hurt > +n damage" },
}
aura { id = "stoked", name = "Stoked", max_stacks = 9, effects = { bloodied = 1 } }

-- What you get for keeping to its challenge, until you go down a level. It rewards every
-- kill, unlike Who's next?
effect {
  id = "bloodlust", name = "Bloodlust",
  text = "beating someone lowers your exertion by {n}",
  on_kill = { recover(n) },
}
aura {
  id = "bloodthirsty", name = "Bloodthirsty", max_stacks = 3, ends = "level",
  effects = { bloodlust = 1 },
}
