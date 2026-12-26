-- Conditions that get in someone's way, or leave them open. They're shared words, like the
-- ones in harm.lua. The rules give out "vulnerability" themselves.

-- One stack for each attack that misses.
effect {
  id = "misses", name = "Blinded", bad = true,
  text = "the next attack misses",
  before_hurting = { stop(), use_up() },
  signs = { "miss" },
}
aura { id = "blinded", name = "Blinded", max_stacks = 9, effects = { misses = true } }

effect {
  id = "slower", name = "Slower", bad = true, only = "them",
  text = "slow attacks start with +{n} on their clock",
  adds = "extra_turns",
}
effect {
  id = "short_of_breath", name = "Short of breath", bad = true, only = "you",
  text = "you recover {n} less exertion a turn",
  adds = "breath_lost",
}
aura {
  id = "slow", name = "Slow", max_stacks = 9, more = "lasts_longer",
  effects = { slower = 1, short_of_breath = 1 },
}

-- One stack for each turn they lose.
effect {
  id = "helpless", name = "Helpless", bad = true,
  text = "its clock stops for a turn",
  before_act = { stop(), use_up() },
  signs = { "no end_turn" },
  before_applied = function(game, who) return not game:has(who, "unshaken") end,
}
aura {
  id = "stunned", name = "Stunned", max_stacks = 9,
  effects = { helpless = true },
}

effect {
  id = "pinned", name = "Pinned", bad = true,
  text = "can't move, dodge, or Sidestep",
  before_step = { stop() },
  signs = { "no step" },
  before_applied = function(game, who) return not game:has(who, "unshaken") end,
}
aura {
  id = "immobilized", name = "Immobilized", lasts = 1, more = "lasts_longer",
  effects = { pinned = true },
}

effect {
  id = "exposed", name = "Exposed", bad = true,
  text = "+{n} damage from hits",
  adds = "damage_taken",
}
aura { id = "vulnerability", name = "Vulnerability", max_stacks = 99, effects = { exposed = 1 } }
