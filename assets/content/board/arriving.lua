-- What every fight on the board starts with, however you got there. "on_tired" is going from one
-- fight to the next without a gap, and "on_rested" is leaving one just before a fight.
-- "on_deeper" is for each level you've gone down, and "on_collar" is for each Keeper's Collar.
delve_rule {
  id = "arriving", name = "Arriving",
  on_tired = { gain("arriving_tired") },
  on_rested = { gain("caught_breath") },
  on_deeper = { apply("fierce") },
  on_collar = { apply("vulnerability") },
}

aura {
  id = "arriving_tired", name = "Tired arrival", bad = true,
  text = "start the fight with 3 exertion already used",
  on_fight_start = { tire(3) },
}

aura {
  id = "caught_breath", name = "Rested arrival",
  text = "start the fight with 1 extra card",
  on_fight_start = { draw(1) },
}
