-- Who you play as. The first one is the default. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta",
  belt = { "potion", "fireball", "flash_powder" },
  passive = "Attacks do 1 more damage for every 3 full pips",
  attack_bonus = function(game) return math.floor(game.exertion / 3) end,
  ability = { name = "Deep breath", recover = 4 },
}

adventurer {
  id = "pip", name = "Pip",
  belt = { "potion", "fireball", "flash_powder", "potion", "knife" },
  passive = "Five belt slots instead of three",
  ability = {
    name = "Light fingers",
    text = "From next turn, the next item you take is silent and goes straight to your hand",
    play = function(game) game:snatch_next_item() end,
  },
}
