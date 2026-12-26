-- Equipment that's worth more the more your enemies are bleeding.

item {
  id = "rupture_axe", name = "Rupture Axe", cost = 2,
  auras = { frenzied = 1, rupturing = 1 },
}

-- It counts every enemy, and goes down again as they stop bleeding, or die.
effect {
  id = "frenzy", name = "Frenzy",
  text = "Fierce {n} for every 4 Bleeding on your enemies", signs = { "4 hurt > +n damage" },
  keeps_up = "fierce",
  how_much = function(game, me, aura) return aura.amount * math.floor(game:enemy_stacks("bleeding") / 4) end,
}
aura { id = "frenzied", name = "Frenzied", max_stacks = 99, effects = { frenzy = 1 } }

effect {
  id = "ruptures", name = "Ruptures",
  text = "each turn, gain {n} Rupture until turn end",
  on_turn = { add_to_hand("rupture", n) },
}
aura { id = "rupturing", name = "Rupturing", max_stacks = 99, effects = { ruptures = 1 } }

-- More Bleeding starts all of it again, so this makes it worse and makes it last.
card {
  id = "rupture", name = "Rupture", cost = 1, targeted = true,
  description = "Increase their Bleeding by half and restart its timer. Gone at turn end.",
  text = "half as much Bleeding again, rounded up, and all of it starts again",
  signs = { "hurt > each_turn hurt" },
  on_use = function(game, target)
    game:apply(target, "bleeding", math.floor((game:stacks(target, "bleeding") + 1) / 2))
  end,
  on_play = { use_up() },
  on_wait = { vanish() },
}
