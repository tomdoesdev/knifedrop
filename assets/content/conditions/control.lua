-- Conditions that get in someone's way, or leave them open. They're shared words, like the
-- ones in harm.lua.

-- One stack for each attack that misses.
effect {
  id = "misses", name = "Blinded", bad = true,
  text = "the next attack misses",
  before_hurting = { stop(), use_up() },
  signs = { "miss" },
}
aura { id = "blinded", name = "Blinded", max_stacks = 9, effects = { misses = true } }

-- One stack for each turn they lose.
effect {
  id = "helpless", name = "Helpless", bad = true,
  text = "it loses its next turn",
  before_act = { stop(), use_up() },
  signs = { "no end_turn" },
  before_applied = function(game, who) return not game:has(who, "unshaken") end,
}
aura {
  id = "stunned", name = "Stunned", max_stacks = 9,
  effects = { helpless = true },
}

effect {
  id = "exposed", name = "Exposed", bad = true,
  text = "takes {n} more damage from hits",
  adds = "damage_taken",
}
aura { id = "vulnerability", name = "Vulnerability", max_stacks = 99, effects = { exposed = 1 } }
