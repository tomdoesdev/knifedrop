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

-- An interrupt cuts off something they do for the others, and leaves their own turn alone. For now that's only guarding,
-- which is what a taunt does. To make it stop something else, add that moment to this effect.
effect {
  id = "cut_off", name = "Cut Off", bad = true,
  text = "it loses any guard it’s holding, and can’t guard anyone",
  before_guard = { stop() },
  signs = { "no others > block" },
}
aura { id = "interrupted", name = "Interrupted", lasts = 1, effects = { cut_off = true } }

-- Reapplying extends the time left. Stability prevents this status.
effect {
  id = "pinned", name = "Immobilized", bad = true,
  text = "can’t move, dodge or use actions that require movement. Blocks forced movement unless the action allows it",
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
  text = "takes {n} more damage from hits",
  adds = "damage_taken",
}
aura { id = "vulnerability", name = "Vulnerability", max_stacks = 99, effects = { exposed = 1 } }

-- The opposite of Fierce. It works on you too. Nothing can reduce true damage.
effect {
  id = "feeble", name = "Feeble", bad = true,
  text = "hits do {n} less damage, but always at least 1 damage",
  adds = "damage_lost",
}
aura { id = "weaken", name = "Weaken", max_stacks = 99, lasts = 1, effects = { feeble = 1 } }
