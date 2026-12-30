-- Isolated opponents and actions for the effect editor. No class reward pool
-- includes these cards, so adding a workshop case cannot change other deals.
ability { id = "debug_focus", name = "Test focus", description = "Gain {block}.", on_use = { block(1) } }
class {
  id = "debug_workshop", name = "Debug Workshop", text = "Try an effect", ability = "debug_focus",
  deck = { "debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_pause" },
}
card {
  id = "debug_tap", name = "Test tap", cost = "2+",
  description = "Deal {damage}.", on_use = { damage(3) },
}
card {
  id = "debug_volley", name = "Test volley", cost = "2+",
  description = "Deal {damage}.", on_use = { damage(1, 3) },
}
card {
  id = "debug_pause", name = "Test pause", cost = "free",
  description = "Gain {block}.", on_use = { block(2) },
}
adventurer {
  id = "debug_tester", name = "Debug Tester", class = "debug_workshop",
  passive = "No passive",
  slots = 1,
}
enemy { id = "debug_target", name = "Test target", health = 100, plan = { { damage = 8, front = true } } }
effect {
  id = "debug_coat", name = "Test coat", text = "when you break an attack, gain {n} block",
  on_break = { block(n) },
}
aura { id = "debug_coat", name = "Test coat", max_stacks = 99, effects = { debug_coat = 1 } }
item {
  id = "debug_jacket", name = "Test jacket", charges = 2,
  auras = { debug_coat = 1 }, on_use = { block(2) },
}

-- The same numeric rules can be attached by a class, an item or a card.
effect {
  id = "debug_crescendo", name = "Debug Crescendo", text = "deal up to 2 more damage for consecutive copies",
  rule = { when = "before_attack", action = "damage", value = "same", times = 1, divide = 1, cap = 2 },
}
aura { id = "debug_crescendo", name = "Debug Crescendo", effects = { debug_crescendo = 1 } }
effect {
  id = "debug_saving", name = "Debug Saving", text = "the next copy costs 1 less",
  rule = { when = "before_cost", action = "discount", value = "one", times = 1, divide = 1, cap = 1,
    conditions = { { value = "same", op = ">=", number = 1 } } },
}
aura { id = "debug_saving", name = "Debug Saving", effects = { debug_saving = 1 } }
effect {
  id = "debug_reserve", name = "Debug Reserve", text = "gain Protection next turn for each card you play",
  rule = { when = "on_wait", action = "gain", aura = "protection", turns = 1, value = "plays", times = 1, divide = 1, cap = 10, delay = "next" },
}
aura { id = "debug_reserve", name = "Debug Reserve", effects = { debug_reserve = 1 } }
effect {
  id = "debug_guard", name = "Debug Guard", text = "gain {n} Protection each attack",
  rule = { when = "on_attack", action = "gain", aura = "protection", turns = 1, value = "strength", times = 1, divide = 1, cap = 99 },
}
aura { id = "debug_guard", name = "Debug Guard", effects = { debug_guard = 1 }, max_stacks = 99 }


-- A control for the editable version. These two definitions must keep the
-- same timing even when one play resolves twice.
effect { id = "debug_guard_control", name = "Test guard control", text = "gain {n} Protection each attack", on_attack = { gain("protection", n, 1) } }
aura { id = "debug_guard_control", name = "Test guard control", effects = { debug_guard_control = 1 } }
effect {
  id = "debug_bank", name = "Test bank", text = "each play stores {n} block for next turn",
  rule = { when = "on_play", action = "block", value = "strength", times = 1, divide = 1, cap = 99, delay = "next" },
}
aura { id = "debug_bank", name = "Test bank", effects = { debug_bank = 1 } }
effect {
  id = "debug_first_blow", name = "Test first blow", text = "deal {n} more damage on the first blow",
  rule = { when = "before_blow", action = "first_hit", value = "strength", times = 1, divide = 1, cap = 99 },
}
aura { id = "debug_first_blow", name = "Test first blow", effects = { debug_first_blow = 1 } }
effect {
  id = "debug_sleeve", name = "Test sleeve", text = "gain {n} block on activation",
  rule = { when = "on_item", action = "block", value = "strength", times = 1, divide = 1, cap = 99 },
}
item {
  id = "debug_sleeved", name = "Test sleeved jacket", charges = 1,
  auras = { debug_coat = 1 }, on_use = { block(2) },
  while_worn = { effects = { debug_sleeve = 1 } },
}

-- An ability for targeting and charge replay. The workshop's
-- default adventurer stays untargeted so old trials have the same commands.
adventurer {
  id = "debug_marksman", name = "Test Marksman", class = "debug_marksman",
  passive = "No passive", slots = 1,
}
class {
  id = "debug_marksman", name = "Test Marksman", text = "Try an ability that needs a target", ability = "debug_flare",
  deck = { "debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_pause" },
}
ability {
  id = "debug_flare", name = "Test flare", charges = 2, description = "Deal {damage} (fire). Delay that attack by two turns.",
  on_use = { damage(2, 2, "fire"), delay({turns = 2, move = "attack"}) },
}
