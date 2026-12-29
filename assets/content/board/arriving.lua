-- Fighting again without a rest triggers "on_tired". Resting triggers "on_rested" instead.
-- "on_deeper" is for each level you've gone down, and "on_collar" is for each Keeper's Collar.
delve_rule {
  id = "arriving", name = "Arriving",
  on_tired = { gain("arriving_tired") },
  on_rested = { gain("caught_breath") },
  on_deeper = { apply("fierce") },
  on_collar = { apply("vulnerability") },
}

aura {
  id = "arriving_tired", name = "Tired arrival", bad = true, lasts = 1,
  text = "start with 3 exertion used for the first turn only. You get back any of those points still in use when turn 2 starts",
  signs = { "start > 3 exertion" },
  on_fight_start = function(game) game:tire_for_turn(3) end,
}

aura {
  id = "caught_breath", name = "Rested arrival",
  text = "start the fight with 1 extra card",
  on_fight_start = { draw(1) },
}
