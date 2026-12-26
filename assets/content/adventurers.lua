-- Who you play as. The first one is the default. "tree" is the one they start with, and
-- "slots" is how many equipment slots they start a run with, which can be 0. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta", tree = "brawler", recovery = 1,
  slots = 0,
  effects = { marta = 1 },
  ability = { name = "Deep breath", description = "Recover {recover}.", on_use = { recover(4) } },
}

effect {
  id = "marta", name = "Marta's passive", text = "your attacks do {n} more damage for every 4 exertion you have used",
  before_attack = function(game, me, attack) return attack.amount * math.floor(game.exertion / 4) end, signs = { "exertion > +n damage" },
}

adventurer {
  id = "pip", name = "Pip", tree = "shaman", recovery = 2,
  slots = 5,
  passive = "Starts with 5 equipment slots",
  ability = { name = "Light fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}
