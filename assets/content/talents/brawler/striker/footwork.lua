-- How a Striker doesn't get hit: dodging, throwing sand, and moving past people.

card {
  id = "pocket_sand", name = "Pocket Sand", cost = 1,
  description = "Blind an enemy that attacks this turn.",
  on_use = { apply("blinded", 1, 1) },
}

card {
  id = "sidestep", name = "Sidestep", cost = 1,
  description = "Swap the target with the front enemy.",
  on_use = { step_past() },
}

-- Every Striker has this one. It starts you off fleet-footed.
effect {
  id = "fleet_footwork", name = "Fleet Footwork",
  text = "you can use up to 3 exertion to dodge each turn. Each attack card you play lowers that limit by 1. If you overexert, you can't dodge until you Blind an enemy",
  signs = { "start > dodge" },
  on_fight_start = { gain("fleet_footed") },
}

-- You have one or the other of these for the whole fight. Overexerting costs you the first,
-- and gives you the card that gets it back.
effect {
  id = "dodges", name = "Dodges",
  text = "you dodge attacks. Each {n} damage you dodge uses 1 exertion",
  before_dodge = function(game, me, dodge) return dodge.amount end,
  signs = { "dodge" },
}
effect {
  id = "footwork", name = "Footwork",
  text = "you can use up to {n} exertion to dodge each turn, minus 1 for each attack card you play",
  before_dodge_room = function(game, me, dodge) return math.max(0, dodge.amount - game.attacks) end,
  signs = { "dodge > n exertion" },
}
aura {
  id = "fleet_footed", name = "Fleet-footed", effects = { dodges = 3, footwork = 3 },
  text = "until you overexert", on_overexert = { use_up(), gain("flat_footed"), add_to_hand("pocket_sand") },
}

effect {
  id = "flat_footed", name = "Flat-footed", bad = true, marker = true,
  text = "you can't dodge",
  signs = { "no dodge" },
}
aura {
  id = "flat_footed", name = "Flat-footed", effects = { flat_footed = true },
  text = "until you Blind an enemy", on_blind = { use_up(), gain("fleet_footed") },
}

-- Cheaper dodges, for a turn.
card {
  id = "weave", name = "Weave", cost = 0,
  description = "This turn, each attack you dodge costs at most {dodge_cost}.",
  on_use = { gain("weaving") },
}

effect {
  id = "weaving", name = "Weaving",
  text = "dodging an attack costs at most {n} exertion",
  before_dodge_cost = function(game, me, dodge) return dodge.amount end,
  signs = { "dodge > n exertion" },
}
aura { id = "weaving", name = "Weaving", lasts = 1, effects = { weaving = 1 } }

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
