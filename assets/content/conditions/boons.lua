-- Conditions that help whoever has them. They're shared words, like the ones in harm.lua.

effect { id = "fierce", name = "Fierce", text = "hits do {n} more damage", adds = "damage_dealt" }
aura { id = "fierce", name = "Fierce", max_stacks = 99, effects = { fierce = 1 } }

-- It heals last, so what hurts them each turn can still kill them.
effect {
  id = "mending", name = "Mending",
  text = "heals {n} health each turn",
  on_turn = { mend(n) },
  after = { "bleeding", "burning", "poison", "torment" },
}
aura {
  id = "mending", name = "Mending", max_stacks = 99, more = "lasts_longer",
  effects = { mending = 1 },
}

-- One stack for each attack it stops.
effect {
  id = "aegis", name = "Aegis",
  text = "the next attack that hits has no effect",
  before_hurt = { stop(), use_up() },
  signs = { "no hurt" },
}
aura { id = "aegis", name = "Aegis", max_stacks = 9, effects = { aegis = true } }

effect {
  id = "quicker", name = "Quicker", only = "them",
  text = "slow attacks land sooner (turns removed: {n})",
  adds = "fewer_turns",
}
effect {
  id = "fresh", name = "Fresh", only = "you",
  text = "you recover {n} more exertion each turn",
  adds = "breath_gained",
}
aura {
  id = "alacrity", name = "Alacrity", max_stacks = 9, more = "lasts_longer",
  effects = { quicker = 1, fresh = 1 },
}

effect {
  id = "protected", name = "Protected",
  text = "hits do {n} less damage, but always at least 1 damage",
  adds = "damage_stopped",
}
aura { id = "protection", name = "Protection", max_stacks = 99, effects = { protected = 1 } }

effect {
  id = "unshaken", name = "Unshaken",
  text = "can't be pushed, dragged, Stunned, or Immobilized. If you break its attack, it starts its next move at once",
  before_moved = { stop() },
  before_reeling = { stop() },
  signs = { "break > no reeling" },
}
aura { id = "stability", name = "Stability", more = "lasts_longer", effects = { unshaken = true } }

effect {
  id = "leeching", name = "Leeching",
  text = "when a hit gets past block, heals up to {n} health",
  on_hurting = { leech(n) },
  on_blow = { leech(n) },
}
aura { id = "leech", name = "Leech", max_stacks = 99, effects = { leeching = 1 } }

effect {
  id = "thorny", name = "Thorny",
  text = "anyone who lands an attack on it takes {n} damage",
  adds = "damage_returned",
}
aura { id = "thorns", name = "Thorns", max_stacks = 99, effects = { thorny = 1 } }
