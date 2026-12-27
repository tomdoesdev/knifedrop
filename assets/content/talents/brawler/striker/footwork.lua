-- How a Striker doesn't get hurt: throwing punches, throwing sand, and moving past people.

card {
  id = "pocket_sand", name = "Pocket Sand", cost = 1,
  description = "Blind an enemy that attacks this turn.",
  on_use = { apply("blinded", 1, 1) },
}

card {
  id = "sidestep", name = "Sidestep", cost = 1,
  description = "Swap the target with the front enemy. Gain Protection {protection}.",
  on_use = { step_past(), gain("protection", 2, 1) },
}

-- Every Striker has this one, so attacking is also how you stay safe. It counts cards, not hits.
effect {
  id = "hard_to_hurt", name = "Hard to hurt",
  text = "each attack card you play gives you Protection {n} until your next turn",
  on_attack = { gain("protection", n, 1) },
}

-- The majors about it.

talent {
  id = "never_still", name = "Never still",
  cards = { "pocket_sand" },
  effects = { never_still = true },
}
effect {
  id = "never_still", name = "Never still",
  text = "you can throw Pocket Sand at an enemy preparing a slow attack. This delays the attack",
  on_blind_early = { delay() },
  signs = { "miss > delay" },
}

talent { id = "untouchable", name = "Untouchable", effects = { untouchable = true } }
effect {
  id = "untouchable", name = "Untouchable",
  text = "when an attack misses you, your next attack happens twice",
  on_dodge = { gain("untouched") },
}
effect {
  id = "twice", name = "Twice",
  text = "your attack happens twice",
  before_repeat = function() return 1 end,
  signs = { "twice" },
}
aura { id = "untouched", name = "Untouched", ends = "attack", effects = { twice = true } }
