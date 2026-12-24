-- The dungeon as a row of cards: what they are, what they do to each other, and
-- which ones are in each dungeon. All names and numbers are examples.
--
-- Three numbers are for a card at levels 1, 2, and 3. One is the same at every level.
--
-- What a card does is in lists, for when it happens: "on_reach" and "on_past" are for you
-- walking the row, "beside" is what it does to its neighbours, and "for_each_beside" is
-- what it gets from them. docs/content.md has all of them, and everything that can go in
-- one.

-- Monsters. "enemies" is who you fight, for each size of group. "gains" is what
-- levels 2 and 3 let them do, and "merged" is what two or three cards of them on top
-- of each other are called.

delve_card {
  id = "rats", name = "Rats", kind = "monster", grows = "round", becomes = "trinket",
  enemies = { { "rat", "rat" }, { "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat", "rat" } },
  gains = { { apply("gnawing") }, { apply("underfoot") } },
  merged = { "Pack of Rats", "Swarm of Rats" },
  for_each_beside = { treasure = { apply("greedy") } },
}
delve_card {
  id = "skeletons", name = "Skeletons", kind = "monster", grows = "round", becomes = "bones", tags = { "undead" },
  enemies = { { "skeleton" }, { "skeleton", "skeleton" }, { "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer", "archer" } },
  gains = { { apply("knitting") }, { apply("undying") } },
  merged = { "Skeleton Patrol", "Skeleton Legion" },
}
delve_card {
  id = "ogre", name = "Ogre", kind = "monster", becomes = "hoard",
  enemies = { { "ogre" }, { "ogre", "cutthroat" }, { "ogre", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer", "archer" } },
  gains = { { apply("crushing") }, { apply("furious") } },
  merged = { "Ogre Brothers", "Ogre Clan" },
}
delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", grows = "round", nasty = true, becomes = "collar",
  enemies = { { "hound" }, { "hound", "hound" }, { "hound", "hound", "hound" }, { "hound", "hound", "hound", "hound" }, { "hound", "hound", "hound", "hound", "hound" } },
  gains = { { apply_one("calling") }, { apply("harrying") } },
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

delve_card { id = "chasm", name = "Chasm", kind = "obstacle", grows = "round", on_reach = { hurt { 4, 6, 8 } }, becomes = "chest", offers = { "rope", "kit", "potion", "map" } }
delve_card { id = "door", name = "Iron Door", kind = "obstacle", grows = "round", tags = { "lock" }, on_reach = { threat { 6, 9, 13 } }, becomes = "vault", offers = { "picks", "sword", "rope", "lure" } }
delve_card {
  id = "flood", name = "Flooded Room", kind = "obstacle", grows = "round", tags = { "water" },
  on_reach = { strain(1) }, beside = { monster = { apply("soaked") } }, offers = { "cache", "prayer", "map", "potion" },
}
delve_card {
  id = "scorched", name = "Scorched Hall", kind = "obstacle", grows = "round", tags = { "fire" },
  on_reach = { hurt { 4, 6, 8 } }, beside = { monster = { apply("burning") }, treasure = { worth_less(50) } }, offers = { "prayer", "kit", "sword", "cache" },
}

-- The Keeper's own. Dealing with one lowers threat.

delve_card { id = "grave", name = "Open Grave", kind = "obstacle", grows = "round", tags = { "undead" }, nasty = true, on_past = { lower_threat { 10, 15, 20 } }, releases = "skeletons" }
delve_card { id = "rust", name = "Creeping Rust", kind = "obstacle", grows = "round", nasty = true, on_reach = { gain("hexed") }, on_past = { lower_threat { 10, 15, 20 } }, beside = { treasure = { worth_less(100) } } }
delve_card { id = "firetrap", name = "Fire Trap", kind = "obstacle", grows = "round", tags = { "fire" }, nasty = true, on_reach = { hurt { 7, 10, 13 } }, on_past = { lower_threat { 10, 15, 20 } }, beside = { monster = { apply("burning") }, treasure = { worth_less(50) } } }

-- Treasure lies in the row until the round ends. "items" is how many you find.
-- They go into your hand.

delve_card { id = "chest", name = "Chest", kind = "treasure", grows = "level", tags = { "lock" }, beside = { monster = { disturb() } }, on_reach = { threat { 6, 9, 14 } }, gold = { 10, 25, 50 }, items = { 1, 2, 3 } }
delve_card { id = "cache", name = "Hidden Chest", kind = "treasure", grows = "level", tags = { "lock" }, beside = { monster = { disturb() } }, on_reach = { threat { 6, 9, 14 } }, gold = { 10, 25, 50 }, items = { 1, 2, 3 } }
delve_card { id = "trinket", name = "Stolen Trinket", kind = "treasure", gold = { 15, 30, 50 }, items = { 1, 1, 2 } }
delve_card { id = "bones", name = "Pile of Bones", kind = "treasure", gold = { 15, 25, 40 }, for_each_beside = { bones = { gold(15) } } }
delve_card { id = "hoard", name = "Ogre's Hoard", kind = "treasure", gold = { 30, 50, 80 }, items = { 1, 1, 2 } }
delve_card { id = "collar", name = "Keeper's Collar", kind = "treasure", collars = { 1, 1, 2 } }

delve_card { id = "vault", name = "Open Vault", kind = "room", conducts = true, beside = { treasure = { level(1) } } }

-- Things that take a place in the row.

delve_card { id = "prayer", name = "Pray to the Goddess", kind = "event", grows = "level", on_reach = { favour { 15, 20, 25 }, keepsake { 40, 50, 60 } } }
delve_card { id = "kit", name = "Camping Kit", kind = "item", grows = "level", on_reach = { clear_strain { 2, 3, 4 }, heal(4) }, for_each_beside = { fire = { heal(6) } } }
delve_card { id = "map", name = "Treasure Map", kind = "item", conducts = true, beside = { treasure = { worth(100) } } }

-- What something you left standing in a fight is here. "stands_for" says which card it
-- was. Only a talent puts one in the row.

delve_card { id = "standing_totem", name = "Totem", kind = "event", stands_for = "totem", beside = { monster = { apply("watched") } } }

-- Tools, which you stack on something else, or keep on your belt. "on" is kinds or
-- tags of card. "while_on" is what it does to that card, "on_fight" is what everyone
-- starts with if you fight there, and "on_past" is once you're past it. "in_fight" is the item it is if you use it from your belt in a
-- fight, or one for each level. Without that, it's only for the row.

delve_card { id = "rope", name = "Rope", kind = "tool", on = { "obstacle", "monster", "keeper" }, while_on = { skip() }, on_fight = { apply("tangled") }, in_fight = { "rope" } }
delve_card { id = "potion", name = "Potion", kind = "tool", grows = "level", many = true, on = { "obstacle", "monster" }, on_past = { heal { 8, 14, 22 } }, in_fight = { "potion", "strong_potion", "best_potion" } }
delve_card { id = "lure", name = "Lure", kind = "tool", on = { "monster", "obstacle", "lock" }, while_on = { level(1) } }
delve_card { id = "picks", name = "Lockpicks", kind = "tool", on = { "lock" }, while_on = { hush() } }
delve_card { id = "sword", name = "Fine Sword", kind = "tool", grows = "level", many = true, on = { "monster", "keeper" }, on_fight = { gain("well_armed", { 2, 3, 4 }) } }
delve_card { id = "cloak", name = "Ash Cloak", kind = "tool", on = { "fire", "water" }, while_on = { skip() } }
delve_card { id = "holy", name = "Holy Symbol", kind = "tool", grows = "level", on = { "undead" }, while_on = { skip() }, on_fight = { apply("hallowed", { 1, 2, 3 }) } }
delve_card { id = "fireball", name = "Scroll of Fireball", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("immolated") }, in_fight = { "fireball" } }
delve_card { id = "flash_powder", name = "Flash Powder", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("blinded") }, in_fight = { "flash_powder" } }
delve_card { id = "bomb", name = "Bomb", kind = "tool", on = { "obstacle" }, while_on = { skip() }, in_fight = { "bomb" } }
delve_card { id = "oil", name = "Oil", kind = "tool", on = { "monster", "keeper" }, on_fight = { gain("well_armed", 3) }, in_fight = { "oil" } }
delve_card { id = "knife", name = "Throwing Knife", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("bleeding") }, in_fight = { "knife" } }

-- Nobody starts with these. They're only in treasure.

delve_card { id = "bandage", name = "Bandage", kind = "tool", on = { "obstacle", "monster" }, on_past = { heal(6) }, in_fight = { "bandage" } }
delve_card { id = "waterskin", name = "Waterskin", kind = "tool", on = { "obstacle", "monster" }, on_past = { clear_strain(1) }, in_fight = { "waterskin" } }
delve_card { id = "water_flask", name = "Flask of water", kind = "tool", on = { "fire", "monster", "keeper" }, while_on = { skip() }, on_fight = { apply("soaked") }, in_fight = { "water_flask" } }
delve_card { id = "fused_bomb", name = "Fused bomb", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("fused") }, in_fight = { "fused_bomb" } }
delve_card { id = "healing_flask", name = "Healing flask", kind = "tool", many = true, on = { "obstacle", "monster" }, on_past = { heal(5) }, in_fight = { "healing_flask" } }

-- What can be in the background of a place. The three numbers are for each level of
-- the dungeon, and are what happens if you leave the place empty. "on_fight" is
-- what you get if you put monsters there. "gold" is also added to any treasure there.

delve_ground { id = "spikes", name = "Spike Trap", kind = "bane", on_tread = { hurt { 3, 5, 7 } }, on_fight = { gain("on_spikes") } }
delve_ground { id = "floor", name = "Loose Floor", kind = "bane", on_tread = { gain("off_balance") }, on_fight = { gain("on_loose_floor") } }
delve_ground { id = "wire", name = "Tripwire", kind = "bane", on_tread = { threat { 4, 6, 8 } }, on_fight = { gain("on_tripwire") } }
delve_ground { id = "shrine", name = "Shrine", kind = "boon", on_tread = { heal { 6, 9, 12 } }, on_fight = { gain("on_holy_ground") } }
delve_ground { id = "alcove", name = "Hidden Alcove", kind = "boon", gold = { 15, 25, 40 } }

-- Where the paths on a level's map lead. What's in "on_arrive" is yours when you get
-- there, and "on_open" is only if you choose to open it. "guard" waits at the end of the last
-- row. "quiet", "banes", and "boons" are for every row on the way.

delve_stop { id = "camp", name = "Camp", rest = true, quiet = true }
delve_stop { id = "vault", name = "Vault", on_open = { gold { 40, 70, 100 }, items { 2, 3, 3 }, threat { 10, 14, 18 } }, boons = 20 }
delve_stop { id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { gold { 40, 70, 100 }, items { 2, 3, 3 } }, banes = 20 }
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

-- The Trial has no packed cards, random fixtures or background effects. Each
-- terrain changes both adjacent fights, and a prize pays for both victories.
delve_card { id = "heavy_silence", name = "Heavy silence", kind = "terrain", grows = "round",
  on_fight = { gain("heavy_silence", { 1, 2, 3 }), apply("long_windup", { 3, 5, 7 }), apply("on_edge", { 1, 2, 3 }) } }
delve_card { id = "blood_in_the_air", name = "Blood in the air", kind = "terrain", grows = "round",
  on_fight = { gain("blood_in_the_air", { 1, 2, 3 }), apply("blood_in_the_air", { 1, 2, 3 }) } }
delve_card { id = "thin_air", name = "Thin air", kind = "terrain", grows = "round",
  on_fight = { gain("thin_air", { 1, 2, 3 }), apply("slowed", 1) } }
delve_card { id = "prize", name = "Memory prize", kind = "prize", pays = { 3, 5, 7 } }
-- For a board, where more fights can touch it.
delve_card { id = "deep_prize", name = "Memory prize", kind = "prize", pays = { 6, 9, 12 } }

delve {
  id = "trial", name = "The Trial", text = "Build fights on terrain. Risk more danger for more memories. Leave a gap to catch your breath.",
  build_fights = true, keeper = "bone_king", nasty = { "hound" }, finds = finds,
  levels = {
    { deck = { "rats", "rats", "rats", "skeletons", "skeletons", "ogre", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "blood_in_the_air", "thin_air", "thin_air",
               "prize", "prize", "prize", "prize", "prize" } },
  },
}

-- The Trial's cards, on three floors. The dungeon brings its own monsters, so there are
-- fewer in the deck.
delve {
  id = "descent", name = "The Descent", text = "Build fights over three floors. Win one, and the terrain it touches grows. You can't leave out the dungeon's own monsters.",
  build_fights = true, wide = 3, floors = 3, terrain_grows = true, keeper = "bone_king", nasty = { "hound" }, finds = finds,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "blood_in_the_air", "thin_air", "thin_air",
               "deep_prize", "deep_prize", "deep_prize", "deep_prize", "deep_prize" },
      added = 2, adds = { "rats", "skeletons", "ogre" } },
  },
}
