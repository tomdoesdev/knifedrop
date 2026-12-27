-- Terrain changes every fight it touches, for both sides. "on_won" is when you win one of
-- them. A "challenge" is judged as you walk across, by the fights you've already had in
-- it. "kept" is asked about each of them, and it has to be true of them all.

delve_card {
  id = "heavy_silence", name = "Heavy silence", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("heavy_silence", { 1, 2, 3 }), apply("looming", { 3, 5, 7 }), apply("on_edge", { 1, 2, 3 }) },
  challenge = {
    text = "win the fight with a card you have held for 2 or more turns",
    kept = function(fight) return fight.last_card_held >= 2 end,
    on_kept = { gain("patient") },
    on_broken = { threat { 4, 6, 8 } },
  },
}

-- What it does to a fight. The Keepers can have the last two as well, so they go as high as
-- two level 3 terrains and him.

effect {
  id = "patience_damage", name = "Patience",
  text = "your attacks do {n} more damage for each turn you held the card",
  before_attack = function(game, me, attack) return attack.amount * attack.held end, signs = { "held > +n damage" },
}
-- You discard your hand each turn, so without this there'd be nothing to hold.
effect {
  id = "hushed", name = "Hushed", only = "you",
  text = "you keep your attacks when your turn ends",
  give_keywords = { retain = "attack" },
}
aura {
  id = "heavy_silence", name = "Heavy silence", max_stacks = 6,
  effects = { patience_damage = 1, hushed = true },
}

effect {
  id = "windup_damage", name = "Wind-up",
  text = "slow attacks do {n} more damage for each turn they take to land",
  before_attack = function(game, me, attack) return attack.amount * attack.windup end, signs = { "later > +n damage" },
}
aura { id = "looming", name = "Looming", max_stacks = 20, effects = { windup_damage = 1 } }

effect {
  id = "drawn_out", name = "Drawn out",
  text = "quick attacks do {n} more damage for each turn of the fight so far",
  only_if = function(game, me, attack) return not attack.slow end,
  before_attack = function(game, me, attack) return attack.amount * attack.rounds end, signs = { "each_turn > +n damage" },
}
aura { id = "on_edge", name = "On edge", max_stacks = 7, effects = { drawn_out = 1 } }

-- What you get for keeping to its challenge, until you go down a level.
effect {
  id = "roomy", name = "Roomy",
  text = "you draw {n} more cards at the start of your turn",
  adds = "hand_size",
}
aura { id = "patient", name = "Patient", max_stacks = 2, ends = "level", effects = { roomy = 1 } }
