-- What each class does with each type of gear. "card" takes the place of one of
-- the gear's plain cards. "techniques" are what they can learn to do with it.
-- All names and numbers are examples.

class {
  id = "guardian", name = "Guardian", text = "Attacks and defends with the same card",
  skills = {
    { type = "sword",  card = "guarded_slash", techniques = { "riposte", "judgement", "hold_the_line" } },
    { type = "hammer", card = "braced_blow", techniques = { "quake", "sunder", "counterweight" } },
    { type = "shield", card = "cover", techniques = { "wall", "shove", "rally" } },
    { type = "torch",  card = "beacon", techniques = { "ward_light", "dazzle", "purge" } },
  },
}
card { id = "guarded_slash", name = "Guarded slash", cost = 2, damage = 4, block = 3 }
card { id = "braced_blow",   name = "Braced blow",   cost = 3, damage = 6, block = 4 }
card { id = "cover",         name = "Cover",         cost = 1, block = 4 }
card { id = "beacon",        name = "Beacon",        cost = 2, damage = 3, block = 4 }

card { id = "riposte",       name = "Riposte",       cost = 1, damage = 4, block = 3 }
card { id = "judgement",     name = "Judgement",     cost = 3, damage = 9, aura = "off_balance" }
card { id = "hold_the_line", name = "Hold the line", cost = 2, block = 7, draw = 1 }
card { id = "quake",         name = "Quake",         cost = 4, damage = 5, sweeps = true, loud = true }
card { id = "sunder",        name = "Sunder",        cost = 3, damage = 7, aura = "off_balance" }
card { id = "counterweight", name = "Counterweight", cost = 2, damage = 5, block = 5 }
card { id = "wall",          name = "Wall",          cost = 3, block = 12 }
card { id = "shove",         name = "Shove",         cost = 2, damage = 3, push = true, block = 3 }
card { id = "rally",         name = "Rally",         cost = 1, block = 4, draw = 1 }
card { id = "ward_light",    name = "Ward light",    cost = 1, block = 4, heal = 1 }
card { id = "dazzle",        name = "Dazzle",        cost = 2, damage = 2, aura = "blinded" }
card { id = "purge",         name = "Purge",         cost = 3, damage = 3, sweeps = true, aura = "burning" }

class {
  id = "warlock", name = "Warlock", text = "Spends health, then steals it back",
  skills = {
    { type = "sword",  card = "drain", techniques = { "blood_price", "wither", "siphon" } },
    { type = "hammer", card = "soul_crush", techniques = { "grave_blow", "blood_smash", "marrow" } },
    { type = "shield", card = "bone_ward", techniques = { "pact", "life_tap", "dark_shell" } },
    { type = "torch",  card = "hellfire", techniques = { "immolate", "soul_fire", "ember_drain" } },
  },
}
card { id = "drain",      name = "Drain",      cost = 3, damage = 8, heal = 3 }
card { id = "soul_crush", name = "Soul crush", cost = 3, damage = 7, heal = 3 }
card { id = "bone_ward",  name = "Bone ward",  cost = 2, block = 6, heal = 2 }
card { id = "hellfire",   name = "Hellfire",   cost = 1, pay = 1, damage = 5, aura = "burning" }

card { id = "blood_price", name = "Blood price", cost = 1, pay = 2, damage = 9 }
card { id = "wither",      name = "Wither",      cost = 2, damage = 7, aura = "bleeding" }
card { id = "siphon",      name = "Siphon",      cost = 3, damage = 7, heal = 5 }
card { id = "grave_blow",  name = "Grave blow",  cost = 4, damage = 6, sweeps = true }
card { id = "blood_smash", name = "Blood smash", cost = 2, pay = 3, damage = 10 }
card { id = "marrow",      name = "Marrow",      cost = 3, damage = 8, heal = 5 }
card { id = "pact",        name = "Pact",        cost = 0, pay = 2, draw = 2 }
card { id = "life_tap",    name = "Life tap",    cost = 0, pay = 2, recover = 3 }
card { id = "dark_shell",  name = "Dark shell",  cost = 3, block = 11, heal = 3 }
card { id = "immolate",    name = "Immolate",    cost = 2, damage = 7, aura = "immolated" }
card { id = "soul_fire",   name = "Soul fire",   cost = 3, damage = 4, sweeps = true, aura = "burning" }
card { id = "ember_drain", name = "Ember drain", cost = 1, damage = 5, heal = 2 }
