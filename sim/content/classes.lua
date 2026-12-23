-- What each class does with each type of gear. "card" takes the place of one of
-- the gear's plain cards. All names and numbers are examples.

class {
  id = "guardian", name = "Guardian", text = "Attacks and defends with the same card",
  skills = {
    { type = "sword",  card = "guarded_slash" },
    { type = "hammer", card = "braced_blow" },
    { type = "shield", card = "cover" },
    { type = "torch",  card = "beacon" },
  },
}
card { id = "guarded_slash", name = "Guarded slash", cost = 2, damage = 4, block = 3 }
card { id = "braced_blow",   name = "Braced blow",   cost = 3, damage = 6, block = 5 }
card { id = "cover",         name = "Cover",         cost = 1, block = 4 }
card { id = "beacon",        name = "Beacon",        cost = 2, damage = 3, block = 4 }

class {
  id = "warlock", name = "Warlock", text = "Spends health, then steals it back",
  skills = {
    { type = "sword",  card = "drain" },
    { type = "hammer", card = "soul_crush" },
    { type = "shield", card = "bone_ward" },
    { type = "torch",  card = "hellfire" },
  },
}
card { id = "drain",      name = "Drain",      cost = 2, damage = 4, heal = 2 }
card { id = "soul_crush", name = "Soul crush", cost = 3, damage = 6, heal = 3 }
card { id = "bone_ward",  name = "Bone ward",  cost = 2, block = 5, heal = 2 }
card { id = "hellfire",   name = "Hellfire",   cost = 1, pay = 1, damage = 4, aura = "burning" }
