-- Who you play as. The first one is the default. "tree" is the one they start with, and "slots" is what their belt holds. It starts empty. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta", tree = "brawler", recovery = 1,
  slots = 3,
  passive = "Attacks do 1 more damage for every 4 full pips",
  attack_bonus = function(game) return math.floor(game.exertion / 4) end,
  ability = { name = "Deep breath", description = "Recover {recover}.", on_use = { recover(4) } },
}

adventurer {
  id = "pip", name = "Pip", tree = "shaman", recovery = 2,
  slots = 5,
  passive = "Five belt slots instead of three",
  ability = { name = "Light fingers", description = "Belt uses are free this turn.", on_use = { free_belt() } },
}
