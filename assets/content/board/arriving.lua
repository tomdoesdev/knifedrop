-- Resting just before a fight triggers "on_rested".
-- "on_deeper" is for each level you've gone down, and "on_collar" is for each Keeper's Collar.
delve_rule {
  id = "arriving", name = "Arriving",
  on_rested = { gain("caught_breath") },
  on_deeper = { apply("fierce") },
  on_collar = { apply("vulnerability") },
}

aura {
  id = "caught_breath", name = "Rested arrival",
  text = "start the fight with 1 extra card",
  on_fight_start = { draw(1) },
}
