-- Who you play as. The first one is the default. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta", class = "guardian", recovery = 1,
  belt = { "potion", "fireball", "flash_powder" },
  passive = "Attacks do 1 more damage for every 4 full pips",
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", recover = 4 },
}

adventurer {
  id = "pip", name = "Pip", class = "warlock", recovery = 2,
  belt = { "potion", "fireball", "flash_powder", "potion", "knife" },
  passive = "Five belt slots instead of three",
  ability = {
    name = "Light fingers",
    text = "The next item you take by rummaging is silent",
    play = function(game) game:quiet_next_rummage() end,
  },
}
