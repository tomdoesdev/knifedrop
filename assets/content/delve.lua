-- The dungeon as a row of cards: what they are, what they do to each other, and
-- which ones are in each dungeon. All names and numbers are examples.
--
-- A list of three numbers is for a card at levels 1, 2, and 3.

-- Monsters. "enemies" is who you fight, for each size of group. "gains" is what
-- levels 2 and 3 let them do, and "merged" is what two or three cards of them on top
-- of each other are called.

delve_card {
  id = "rats", name = "Rats", kind = "monster", grows = "round", becomes = "trinket",
  enemies = { { "rat", "rat" }, { "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat", "rat" } },
  gains = { { aura = "gnawing" }, { aura = "underfoot" } },
  merged = { "Pack of Rats", "Swarm of Rats" },
  loves_treasure = "greedy",
}
delve_card {
  id = "skeletons", name = "Skeletons", kind = "monster", grows = "round", becomes = "bones", tags = { "undead" },
  enemies = { { "skeleton" }, { "skeleton", "skeleton" }, { "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer", "archer" } },
  gains = { { aura = "knitting" }, { aura = "undying" } },
  merged = { "Skeleton Patrol", "Skeleton Legion" },
}
delve_card {
  id = "ogre", name = "Ogre", kind = "monster", becomes = "hoard",
  enemies = { { "ogre" }, { "ogre", "cutthroat" }, { "ogre", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer", "archer" } },
  gains = { { aura = "crushing" }, { aura = "furious" } },
  merged = { "Ogre Brothers", "Ogre Clan" },
}
delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", grows = "round", nasty = true, becomes = "collar",
  enemies = { { "hound" }, { "hound", "hound" }, { "hound", "hound", "hound" }, { "hound", "hound", "hound", "hound" }, { "hound", "hound", "hound", "hound", "hound" } },
  gains = { { aura = "calling", leader = true }, { aura = "harrying" } },
  merged = { "Hunting Hounds", "The Wild Hunt" },
}

-- What fighting two different kinds together does, and to which of them.

delve_pair { id = "rats_bones", name = "The rats drag the bones back", cards = { "rats", "skeletons" }, on = "skeletons", aura = "knitting" }
delve_pair { id = "rats_ogre", name = "The Ogre throws rats at you", cards = { "rats", "ogre" }, on = "ogre", aura = "supplied" }
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", aura = "led" }
delve_pair { id = "hound_bones", name = "The Hound leads the pack", cards = { "hound", "skeletons" }, on = "skeletons", aura = "led" }
delve_pair { id = "hound_ogre", name = "The Hound leads the pack", cards = { "hound", "ogre" }, on = "ogre", aura = "led" }

-- The Keepers. You can stack tools on one, like any other monster.

delve_card { id = "bone_king", name = "The Bone King", kind = "keeper", tags = { "undead" }, enemies = { { "bone_king" } } }
delve_card { id = "abbess", name = "The Drowned Abbess", kind = "keeper", tags = { "undead" }, enemies = { { "abbess" } } }
delve_card { id = "furnace", name = "The Furnace", kind = "keeper", enemies = { { "furnace" } } }

-- Obstacles.

delve_card { id = "chasm", name = "Chasm", kind = "obstacle", grows = "round", hurts = { 4, 6, 8 }, becomes = "chest", offers = { "rope", "kit", "potion", "map" } }
delve_card { id = "door", name = "Iron Door", kind = "obstacle", grows = "round", tags = { "lock" }, threat = { 6, 9, 13 }, becomes = "vault", offers = { "picks", "sword", "rope", "lure" } }
delve_card {
  id = "flood", name = "Flooded Room", kind = "obstacle", grows = "round", tags = { "water" },
  strain = { 1, 2, 3 }, beside_monsters = "soaked", offers = { "cache", "prayer", "map", "potion" },
}
delve_card {
  id = "scorched", name = "Scorched Hall", kind = "obstacle", grows = "round", tags = { "fire" },
  hurts = { 4, 6, 8 }, beside_monsters = "burning", spoils = 50, offers = { "prayer", "kit", "sword", "cache" },
}

-- The Keeper's own. Dealing with one lowers threat.

delve_card { id = "grave", name = "Open Grave", kind = "obstacle", grows = "round", tags = { "undead" }, nasty = true, relief = { 10, 15, 20 }, releases = "skeletons" }
delve_card { id = "rust", name = "Creeping Rust", kind = "obstacle", grows = "round", nasty = true, relief = { 10, 15, 20 }, aura = "hexed", spoils = 100 }
delve_card { id = "firetrap", name = "Fire Trap", kind = "obstacle", grows = "round", tags = { "fire" }, nasty = true, relief = { 10, 15, 20 }, hurts = { 7, 10, 13 }, beside_monsters = "burning", spoils = 50 }

-- Treasure lies in the row until the round ends. "items" is how many you find.
-- They go into your hand.

delve_card { id = "chest", name = "Chest", kind = "treasure", grows = "level", tags = { "lock" }, noisy = true, threat = { 6, 9, 14 }, gold = { 10, 25, 50 }, items = { 1, 2, 3 } }
delve_card { id = "cache", name = "Hidden Chest", kind = "treasure", grows = "level", tags = { "lock" }, noisy = true, threat = { 6, 9, 14 }, gold = { 10, 25, 50 }, items = { 1, 2, 3 } }
delve_card { id = "trinket", name = "Stolen Trinket", kind = "treasure", gold = { 15, 30, 50 }, items = { 1, 1, 2 } }
delve_card { id = "bones", name = "Pile of Bones", kind = "treasure", gold = { 15, 25, 40 }, matching = 15 }
delve_card { id = "hoard", name = "Ogre's Hoard", kind = "treasure", gold = { 30, 50, 80 }, items = { 1, 1, 2 } }
delve_card { id = "collar", name = "Keeper's Collar", kind = "treasure", collars = { 1, 1, 2 } }

delve_card { id = "vault", name = "Open Vault", kind = "room", conducts = true, raises = 1 }

-- Things that take a place in the row.

delve_card { id = "prayer", name = "Pray to the Goddess", kind = "event", grows = "level", favour = { 15, 20, 25 }, keepsake = { 40, 50, 60 } }
delve_card { id = "kit", name = "Camping Kit", kind = "item", grows = "level", clears = { 2, 3, 4 }, heals = { 4, 4, 4 }, by_fire = 6 }
delve_card { id = "map", name = "Treasure Map", kind = "item", conducts = true, enriches = 100 }

-- What something you left standing in a fight is here. "stands_for" says which card it
-- was. Only a talent puts one in the row.

delve_card { id = "standing_totem", name = "Totem", kind = "event", stands_for = "totem", beside_monsters = "watched" }

-- Tools, which you stack on something else, or keep on your belt. "on" is kinds or
-- tags of card. "in_fight" is the item it is if you use it from your belt in a
-- fight, or one for each level. Without that, it's only for the row.

delve_card { id = "rope", name = "Rope", kind = "tool", on = { "obstacle", "monster", "keeper" }, skips = true, monsters_get = "tangled", in_fight = { "rope" } }
delve_card { id = "potion", name = "Potion", kind = "tool", grows = "level", many = true, on = { "obstacle", "monster" }, heals = { 8, 14, 22 }, in_fight = { "potion", "strong_potion", "best_potion" } }
delve_card { id = "lure", name = "Lure", kind = "tool", on = { "monster", "obstacle", "lock" }, lures = true }
delve_card { id = "picks", name = "Lockpicks", kind = "tool", on = { "lock" }, quiets = true }
delve_card { id = "sword", name = "Fine Sword", kind = "tool", grows = "level", many = true, on = { "monster", "keeper" }, you_get = "well_armed", stacks = { 2, 3, 4 } }
delve_card { id = "cloak", name = "Ash Cloak", kind = "tool", on = { "fire", "water" }, skips = true }
delve_card { id = "holy", name = "Holy Symbol", kind = "tool", grows = "level", on = { "undead" }, skips = true, monsters_get = "hallowed", stacks = { 1, 2, 3 } }
delve_card { id = "fireball", name = "Scroll of Fireball", kind = "tool", on = { "monster", "keeper" }, monsters_get = "immolated", in_fight = { "fireball" } }
delve_card { id = "flash_powder", name = "Flash Powder", kind = "tool", on = { "monster", "keeper" }, monsters_get = "blinded", in_fight = { "flash_powder" } }
delve_card { id = "bomb", name = "Bomb", kind = "tool", on = { "obstacle" }, skips = true, in_fight = { "bomb" } }
delve_card { id = "oil", name = "Oil", kind = "tool", on = { "monster", "keeper" }, you_get = "well_armed", stacks = { 3, 3, 3 }, in_fight = { "oil" } }
delve_card { id = "knife", name = "Throwing Knife", kind = "tool", on = { "monster", "keeper" }, monsters_get = "bleeding", in_fight = { "knife" } }

-- Nobody starts with these. They're only in treasure.

delve_card { id = "bandage", name = "Bandage", kind = "tool", on = { "obstacle", "monster" }, heals = { 6, 6, 6 }, in_fight = { "bandage" } }
delve_card { id = "waterskin", name = "Waterskin", kind = "tool", on = { "obstacle", "monster" }, clears = { 1, 1, 1 }, in_fight = { "waterskin" } }
delve_card { id = "water_flask", name = "Flask of water", kind = "tool", on = { "fire", "monster", "keeper" }, skips = true, monsters_get = "soaked", in_fight = { "water_flask" } }
delve_card { id = "fused_bomb", name = "Fused bomb", kind = "tool", on = { "monster", "keeper" }, monsters_get = "fused", in_fight = { "fused_bomb" } }
delve_card { id = "healing_flask", name = "Healing flask", kind = "tool", many = true, on = { "obstacle", "monster" }, heals = { 5, 5, 5 }, in_fight = { "healing_flask" } }

-- What can be in the background of a place. The three numbers are for each level of
-- the dungeon, and are what happens if you leave the place empty. "fight" is what you
-- get if you put monsters there. "gold" is also added to any treasure there.

delve_ground { id = "spikes", name = "Spike Trap", kind = "bane", hurts = { 3, 5, 7 }, fight = "on_spikes" }
delve_ground { id = "floor", name = "Loose Floor", kind = "bane", aura = "off_balance", fight = "on_loose_floor" }
delve_ground { id = "wire", name = "Tripwire", kind = "bane", threat = { 4, 6, 8 }, fight = "on_tripwire" }
delve_ground { id = "shrine", name = "Shrine", kind = "boon", heals = { 6, 9, 12 }, fight = "on_holy_ground" }
delve_ground { id = "alcove", name = "Hidden Alcove", kind = "boon", gold = { 15, 25, 40 } }

-- Where the paths on a level's map lead. "threat" is for opening it, so without
-- any, what's there is yours when you arrive. "guard" waits at the end of the last
-- row. "quiet", "banes", and "boons" are for every row on the way.

delve_stop { id = "camp", name = "Camp", rest = true, quiet = true }
delve_stop { id = "vault", name = "Vault", threat = { 10, 14, 18 }, gold = { 40, 70, 100 }, items = { 2, 3, 3 }, boons = 20 }
delve_stop { id = "crypt", name = "Crypt", guard = "ogre", gold = { 40, 70, 100 }, items = { 2, 3, 3 }, banes = 20 }
delve_stop { id = "stairs", name = "Stairs", down = true }

-- The dungeons. Each level lists what's in its deck, what can be fixed in the
-- row, and how many are. There's one more in the second half of its map. "pack" is
-- what you bring, apart from your belt, which is in adventurers.lua. "finds" is the
-- tools you can find.

local pack = { "kit", "kit", "map", "map", "prayer", "cache" }
local finds = { "picks", "sword", "holy", "cloak", "lure", "potion", "rope", "knife", "bomb", "oil", "bandage", "flash_powder", "waterskin", "water_flask", "fused_bomb", "healing_flask", "fireball" }

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and open graves. He never stops raising the dead",
  keeper = "bone_king", nasty = { "grave", "grave", "hound" }, pack = pack, finds = finds,
  levels = {
    { fixed = 1, fixtures = { "rats", "skeletons", "chasm", "door", "skeletons" },
      deck = { "rats", "rats", "rats", "skeletons", "skeletons", "skeletons", "skeletons", "chasm", "door", "chest", "prayer", "flood" } },
    { fixed = 2, fixtures = { "rats", "skeletons", "chasm", "door", "skeletons", "ogre" },
      deck = { "rats", "ogre", "ogre", "skeletons", "skeletons", "skeletons", "skeletons", "chasm", "door", "chest", "prayer", "flood" } },
  },
}
delve {
  id = "chapel", name = "The Drowned Abbess", text = "Flooded rooms and rust. She fills your deck with Strain",
  keeper = "abbess", nasty = { "rust", "rust", "hound" }, pack = pack, finds = finds,
  levels = {
    { fixed = 1, fixtures = { "rats", "skeletons", "chasm", "door", "flood" },
      deck = { "rats", "rats", "rats", "skeletons", "skeletons", "flood", "flood", "chasm", "door", "chest", "prayer", "scorched" } },
    { fixed = 2, fixtures = { "rats", "skeletons", "chasm", "door", "flood", "ogre" },
      deck = { "rats", "ogre", "ogre", "skeletons", "skeletons", "flood", "flood", "chasm", "door", "chest", "prayer", "scorched" } },
  },
}
delve {
  id = "forge", name = "The Furnace", text = "Fire everywhere. One enormous attack, every three turns",
  keeper = "furnace", nasty = { "firetrap", "firetrap", "hound" }, pack = pack, finds = finds,
  levels = {
    { fixed = 1, fixtures = { "rats", "skeletons", "chasm", "door", "scorched" },
      deck = { "rats", "rats", "rats", "skeletons", "skeletons", "scorched", "scorched", "chasm", "door", "chest", "prayer", "flood" } },
    { fixed = 2, fixtures = { "rats", "skeletons", "chasm", "door", "scorched", "ogre" },
      deck = { "rats", "ogre", "ogre", "skeletons", "skeletons", "scorched", "scorched", "chasm", "door", "chest", "prayer", "flood" } },
  },
}
