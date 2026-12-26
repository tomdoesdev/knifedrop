-- Conditions that hurt whoever has them, a turn at a time. They're shared words, which mean
-- the same on anyone, so use one of these before writing a new one. Each stack is 1 of
-- whatever it does, so apply("burning", 3) is Burning 3.
--
-- An effect says what happens. An aura says which effects go together, and how it stacks.
-- docs/content.md#auras has every field of both.

effect {
  id = "bleeding", name = "Bleeding", bad = true,
  text = "{n} damage each turn",
  on_turn = { hurt(n) },
}
aura {
  id = "bleeding", name = "Bleeding", max_stacks = 99, lasts = 2, more = "starts_again",
  effects = { bleeding = 1 },
}

effect {
  id = "burning", name = "Burning", bad = true, text = "{n} fire damage each turn", on_turn = { hurt(n, "fire") },
  -- Nothing that's soaked can set fire to anyone.
  before_applied = function(game, who, aura) return aura.from == nil or not game:has(aura.from, "wet") end,
}
aura {
  id = "burning", name = "Burning", max_stacks = 99, lasts = 3, more = "starts_again",
  effects = { burning = 1 },
}

effect {
  id = "poison", name = "Poison", bad = true,
  text = "{n} poison damage each turn",
  on_turn = { hurt(n, "poison") },
}
effect {
  id = "sickly", name = "Sickly", bad = true,
  text = "healing restores half as much health",
  before_heal = function(game, me, healing) return math.floor(healing.size / 2) end,
  signs = { "heal > no" },
}
aura {
  id = "poison", name = "Poison", max_stacks = 12, lasts = 1, more = "starts_again",
  effects = { poison = 1, sickly = true },
}

effect {
  id = "torment", name = "Torment", bad = true,
  text = "{n} damage each turn. Nothing can reduce this",
  on_turn = { hurt(n, "true") },
}
aura {
  id = "torment", name = "Torment", max_stacks = 99, lasts = 2, more = "starts_again",
  effects = { torment = 1 },
}

-- These two only come from one place.

-- Only if the time runs out, so it's no use on someone who's about to die.
effect {
  id = "explosive", name = "Explosion", bad = true,
  text = "{n} damage when the time runs out",
  on_time_up = { hurt(n) },
}
aura { id = "fused", name = "Fused", lasts = 2, effects = { explosive = 12 } }

effect {
  id = "wet", name = "Wet", bad = true, marker = true,
  text = "its attacks can't cause Burning",
  signs = { "no hurt" },
}
aura { id = "soaked", name = "Soaked", effects = { wet = true } }
