-- The rules give you one of these if you go from one fight to the next without a gap, or
-- leave one just before a fight.

aura {
  id = "arriving_tired", name = "Tired arrival", bad = true,
  text = "start with 3 exertion",
  on_fight_start = { tire(3) },
}

aura {
  id = "caught_breath", name = "Rested arrival",
  text = "start with an extra card",
  on_fight_start = { draw(1) },
}
