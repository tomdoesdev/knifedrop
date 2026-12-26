-- Majors that several Brawler keystones lead to. The ones only a Striker can have are in
-- striker/.

-- The first ones they offer.

talent { id = "worked_up", name = "Worked up", effects = { worked_up = 1 } }
effect {
  id = "worked_up", name = "Worked up",
  text = "your attacks do {n} more damage for every 2 full pips",
  before_attack = function(game, me, attack) return attack.amount * math.floor(game.exertion / 2) end, signs = { "exertion > +n damage" },
}

talent { id = "second_wind", name = "Second wind", effects = { second_wind = 4 } }
effect {
  id = "second_wind", name = "Second wind",
  text = "breaking an attack lowers your exertion by {n}",
  on_break = { recover(n) },
}

talent { id = "patience", name = "Patience", effects = { patient = 2 } }
effect {
  id = "patient", name = "Patient",
  text = "each card of yours you leave unplayed makes your next attack do {n} more damage",
  on_wait = { gain("fierce", n * size, "attack") },
}

-- Then these.

talent { id = "bad_habits", name = "Bad habits", effects = { bad_habits = 7 } }
effect {
  id = "bad_habits", name = "Bad habits",
  text = "you can play the cards that get in your way as attacks, for {n} damage. They stay in your deck",
  before_stuck = function(game, me, card) return card.amount end,
  signs = { "bad_card > n damage" },
}

talent { id = "all_in", name = "All in", effects = { all_in = true } }
effect {
  id = "all_in", name = "All in",
  text = "when you overexert on an attack, the second time is at everyone in the line",
  before_again = { stop(), at_everyone() },
  signs = { "overexert > others damage" },
}

talent { id = "pain_is_fuel", name = "Pain is fuel", effects = { fuelled = 2 } }
effect {
  id = "fuelled", name = "Fuelled",
  text = "whenever a hit hurts you, lower your exertion by {n}",
  on_hurt = { recover(n) },
}

-- And these last.

talent { id = "tireless", name = "Tireless", effects = { tireless = true } }
effect {
  id = "tireless", name = "Tireless",
  text = "overexerting doesn't lock any of your pips",
  before_lock = { stop() },
  signs = { "overexert > no lock" },
}

talent { id = "avalanche", name = "Avalanche", effects = { avalanche = 1 } }
effect {
  id = "avalanche", name = "Avalanche",
  text = "each attack costs {n} less for every one you've already played this turn",
  only_if = function(game, me, card) return card.is_attack end,
  before_cost = function(game, me, card) return card.amount * game.attacks end, signs = { "attack_card > -n exertion" },
}

talent { id = "titan", name = "Titan", effects = { titan = 5 } }
effect {
  id = "titan", name = "Titan",
  text = "whoever you attack is thrown back, and everyone behind them takes {n} damage",
  on_attack = { damage_behind(n), push() },
}
