-- What a Shaman elite can teach you: storms, spirits, and hurting more than one enemy.
--
-- A fragment only works while you use the card it's in. Leave out "fits" if it works on any card.
-- All names and numbers are examples.

fragment {
  id = "chain_lightning", class = "shaman", name = "Chain Lightning", fits = "attack",
  text = "50% of the damage this card does to an enemy also hits the enemies next to it",
  on_hit = { damage_beside(50) },
}

fragment {
  id = "ember", class = "shaman", name = "Ember", fits = "attack",
  text = "each hit gives the enemy Burning 1",
  on_blow = { apply("burning", 1) },
}

fragment {
  id = "thunderclap", class = "shaman", name = "Thunderclap", fits = "attack",
  text = "when this card defeats an enemy, every other enemy takes 6 damage",
  on_kill = { damage_all(6) },
}

fragment {
  id = "vision", class = "shaman", name = "Vision",
  text = "when you play this card, draw 1 card", signs = { "+1 draw" },
  on_play = { draw(1) },
}

fragment {
  id = "spirit_ward", class = "shaman", name = "Spirit Ward",
  text = "when you play this card, gain Protection 3 until your next turn",
  on_play = { gain("protection", 3, 1) },
}

fragment {
  id = "soul_drinker", class = "shaman", name = "Soul Drinker", fits = "attack",
  text = "when this card defeats an enemy, heal 4 health",
  on_kill = { heal(4) },
}
