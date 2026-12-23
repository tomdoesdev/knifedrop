-- Who you play as. The first one is the default. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta", class = "guardian", recovery = 1,
  belt = { "potion", "rope", "fireball" },
  passive = "Attacks do 1 more damage for every 4 full pips",
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", recover = 4 },
}

adventurer {
  id = "pip", name = "Pip", class = "warlock", recovery = 2,
  belt = { "potion", "rope", "flash_powder", "knife", "picks" },
  passive = "Five belt slots instead of three",
  ability = {
    name = "Light fingers",
    text = "Until your turn ends, using your belt doesn't need your quick action",
    play = function(game) game:free_belt() end,
  },
}
