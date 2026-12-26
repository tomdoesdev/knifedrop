-- Conditions that help whoever has them. They're shared words, like the ones in harm.lua.
-- The rules give out "fierce" themselves.

effect { id = "fierce", name = "Fierce", text = "hits do {n} more damage", adds = "damage_dealt" }
aura { id = "fierce", name = "Fierce", max_stacks = 99, effects = { fierce = 1 } }

-- It heals last, so what hurts them each turn can still kill them.
effect {
  id = "mending", name = "Mending",
  text = "heals {n} a turn",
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
  text = "the next attack to hit does nothing",
  before_hurt = { stop(), use_up() },
  signs = { "no hurt" },
}
aura { id = "aegis", name = "Aegis", max_stacks = 9, effects = { aegis = true } }

effect {
  id = "quicker", name = "Quicker", only = "them",
  text = "slow attacks start with -{n} on their clock",
  adds = "fewer_turns",
}
effect {
  id = "fresh", name = "Fresh", only = "you",
  text = "you recover {n} more exertion a turn",
  adds = "breath_gained",
}
aura {
  id = "alacrity", name = "Alacrity", max_stacks = 9, more = "lasts_longer",
  effects = { quicker = 1, fresh = 1 },
}

effect {
  id = "protected", name = "Protected",
  text = "hits do {n} less damage, but always at least 1",
  adds = "damage_stopped",
}
aura { id = "protection", name = "Protection", max_stacks = 99, effects = { protected = 1 } }

effect {
  id = "unshaken", name = "Unshaken",
  text = "can't be pushed, dragged, Stunned, or Immobilized, and starts again straight away if you break its attack",
  before_moved = { stop() },
  before_reeling = { stop() },
  signs = { "break > no reeling" },
}
aura { id = "stability", name = "Stability", more = "lasts_longer", effects = { unshaken = true } }

effect {
  id = "leeching", name = "Leeching",
  text = "each hit that gets through heals up to {n}",
  on_hurting = { leech(n) },
  on_blow = { leech(n) },
}
aura { id = "leech", name = "Leech", max_stacks = 99, effects = { leeching = 1 } }

effect {
  id = "thorny", name = "Thorny",
  text = "whoever lands an attack takes {n} damage",
  adds = "damage_returned",
}
aura { id = "thorns", name = "Thorns", max_stacks = 99, effects = { thorny = 1 } }
