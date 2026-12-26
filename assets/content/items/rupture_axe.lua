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

-- What their Bleeding would still do to them, if nothing changed. It's left as it is.
-- Bleeding that time doesn't end only counts for one turn.
local function still_to_bleed(game, target)
  return game:stacks(target, "bleeding") * math.max(1, game:turns_left(target, "bleeding"))
end

card {
  id = "rupture", name = "Rupture", cost = 1, targeted = true,
  description = "Deal a third of the damage their Bleeding has left to do. Gone at turn end.",
  text = "a third of the damage their Bleeding has left to do, rounded up",
  signs = { "hurt > damage" },
  on_use = function(game, target)
    game:damage(target, math.floor((still_to_bleed(game, target) + 2) / 3))
  end,
  on_play = { use_up() },
  on_wait = { vanish() },
}
