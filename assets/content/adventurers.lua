-- Who you play as. The first one is the default. "class" is the one they start as, and
-- "slots" is how many equipment slots they start a run with, which can be 0. "dice" is how many they roll each turn, or a
-- list of which. Their ability comes from their class. All names and numbers are examples.

adventurer {
  id = "marta", name = "Marta", class = "pugilist", dice = 4,
  slots = 0,
  effects = { marta = 1 },
}

effect {
  id = "marta", name = "Marta's passive", text = "your attacks do {n} more damage for each die you used before them this turn",
  before_attack = n * dice_used, signs = { "die > +n damage" },
}

adventurer {
  id = "pip", name = "Pip", class = "shaman",
  dice = { "spirit_die", "spirit_die", "spirit_die", "plain_die" },
  slots = 5,
  passive = "Starts with 5 equipment slots",
}
