-- How each enemy does things, if it isn't as usual. attack is a hit. heavy is one it had to wind up
-- for, and it's the same as attack if it's left out. prepare is anything else it does. Each has moves,
-- target, self and between, which are the same as for a card.

enemy { id = "skeleton", attack = { moves = { "slash" } }, heavy = { moves = { "smash" }, target = "blade" } }
enemy { id = "skeleton_warrior", attack = { moves = { "slash" } }, heavy = { moves = { "smash" }, target = "blade" }, prepare = { moves = { "shout" }, self = "taunt" } }
enemy { id = "skeleton_brute", attack = { moves = { "strike" } }, heavy = { moves = { "smash" }, target = "crush" } }
enemy { id = "skeleton_mage", attack = { moves = { "cast" }, between = "cold_light", target = "shock", self = "none" }, prepare = { moves = { "call" }, self = "grave_sigil" } }
enemy { id = "archer", attack = { moves = { "shoot" } }, heavy = { moves = { "shoot" }, target = "pierce" } }
enemy { id = "drummer", attack = { moves = { "bonk" }, target = "impact" }, prepare = { moves = { "drum" } } }
enemy { id = "gravedigger", attack = { moves = { "bonk" } }, prepare = { moves = { "plant" }, self = "grave_sigil" } }

enemy { id = "rat", attack = { moves = { "bite" } } }
enemy { id = "giant_rat", attack = { moves = { "bite" } } }
enemy { id = "plague_rat", attack = { moves = { "bite" }, target = "venom" } }
enemy { id = "brood_rat", attack = { moves = { "bite" } }, prepare = { moves = { "shout" }, self = "squeal" } }
enemy { id = "hound", attack = { moves = { "bite" } } }
enemy { id = "whelp", attack = { moves = { "bite" } } }
enemy { id = "stalker", attack = { moves = { "claw" } }, prepare = { moves = { "shout" } } }
enemy { id = "ghoul", attack = { moves = { "claw" } } }
enemy { id = "crawler", attack = { moves = { "claw" } } }

enemy { id = "ogre", attack = { moves = { "smash" } } }
enemy { id = "goblin", attack = { moves = { "thrust" } } }
enemy { id = "goblin_slinger", attack = { moves = { "toss" }, target = "tap" }, heavy = { moves = { "toss" }, target = "impact" } }
enemy { id = "cutthroat", attack = { moves = { "slash" } } }

enemy { id = "champion", attack = { moves = { "slash" } }, heavy = { moves = { "smash" }, target = "crush" } }
enemy { id = "butcher", attack = { moves = { "slash" } }, heavy = { moves = { "smash" }, target = "blade" } }
enemy { id = "poacher", attack = { moves = { "shoot" } }, heavy = { moves = { "shoot" }, target = "pierce" }, prepare = { moves = { "plant" } } }
enemy { id = "stormcaller", attack = { moves = { "cast" }, target = "shock", self = "none" }, heavy = { moves = { "call" }, target = "lightning" }, prepare = { moves = { "call" }, self = "rain" } }

enemy { id = "bone_king", attack = { moves = { "slash" } }, heavy = { moves = { "smash" }, target = "quake" }, prepare = { moves = { "call" }, self = "grave_sigil" } }
enemy { id = "abbess", attack = { moves = { "cast" }, between = "water_bolt", target = "splash", self = "none" }, prepare = { moves = { "call" }, self = "splash" } }
enemy { id = "drowned", attack = { moves = { "claw" }, target = "splash" } }
enemy { id = "furnace", attack = { moves = { "shout" }, between = "fireball", target = "fire", self = "none" } }
enemy { id = "cinder", attack = { moves = { "tackle" }, target = "fire" } }
