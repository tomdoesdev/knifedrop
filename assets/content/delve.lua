-- The cards you build a board with, and which ones are in each dungeon. All names and
-- numbers are examples.
--
-- Three numbers are for a card at levels 1, 2, and 3. One is the same at every level.
--
-- Nothing here is a switch. Everything a card does is a hook: "on_" and the moment it
-- happens. Most hooks are lists of what happens, and the card's text is written from them.
-- One that has to work something out is a function, and needs its own text.
-- docs/content.md has every hook, and everything that can go in one.

-- Monsters. "enemies" is who you fight, for each size of group. "gains" is what
-- levels 2 and 3 let them do, and "merged" is what two or three cards of them on top
-- of each other are called. "appears" is whether you could meet them yet.

delve_card {
  id = "rats", name = "Rats", kind = "monster", becomes = "trinket", on_held = { grow() },
  enemies = { { "rat", "rat" }, { "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat" }, { "rat", "rat", "rat", "rat", "rat", "rat" } },
  gains = { { apply("gnawing") }, { apply("underfoot") } },
  merged = { "Pack of Rats", "Swarm of Rats" },
  for_each_beside = { treasure = { apply("greedy") } },
}
delve_card {
  id = "skeletons", name = "Skeletons", kind = "monster", becomes = "bones", tags = { "undead" }, on_held = { grow() },
  enemies = { { "skeleton" }, { "skeleton", "skeleton" }, { "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer" }, { "skeleton", "skeleton", "skeleton", "archer", "archer" } },
  gains = { { apply("knitting") }, { apply("undying") } },
  merged = { "Skeleton Patrol", "Skeleton Legion" },
}
delve_card {
  id = "ogre", name = "Ogre", kind = "monster", becomes = "hoard",
  appears = function(threat_level) return threat_level >= 1 end,
  enemies = { { "ogre" }, { "ogre", "cutthroat" }, { "ogre", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer" }, { "ogre", "cutthroat", "cutthroat", "archer", "archer" } },
  gains = { { apply("crushing") }, { apply("furious") } },
  merged = { "Ogre Brothers", "Ogre Clan" },
}
delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", becomes = "collar", on_held = { grow() },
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

-- Terrain changes every fight it touches, for both sides. "on_won" is when you win one of
-- them. A "challenge" is judged as you walk across, by the fights you've already had in
-- it. "kept" is asked about each of them, and it has to be true of them all.

delve_card {
  id = "heavy_silence", name = "Heavy silence", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("heavy_silence", { 1, 2, 3 }), apply("long_windup", { 3, 5, 7 }), apply("on_edge", { 1, 2, 3 }) },
  challenge = {
    text = "win with a card you've held for 2 turns",
    kept = function(fight) return fight.last_card_held >= 2 end,
    on_kept = { gain("patient") },
    on_broken = { threat { 4, 6, 8 } },
  },
}
delve_card {
  id = "blood_in_the_air", name = "Blood in the air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("blood_in_the_air", { 1, 2, 3 }), apply("blood_in_the_air", { 1, 2, 3 }) },
  challenge = {
    text = "beat someone with at least 12 health in one turn, from full",
    kept = function(fight) return fight.felled_in_a_turn >= 12 end,
    on_kept = { gain("bloodthirsty") },
    on_broken = { hurt { 4, 6, 8 } },
  },
}
delve_card {
  id = "thin_air", name = "Thin air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("thin_air", { 1, 2, 3 }), apply("slowed") },
  challenge = {
    text = "don't overexert",
    kept = function(fight) return fight.overexerted == 0 end,
    on_kept = { gain("full_of_breath") },
    on_broken = { strain(1) },
  },
}

-- Traps are terrain too. They put cards in your deck for each fight they touch, some good
-- and some bad. The cards are in ground.lua.

delve_card { id = "spike_trap", name = "Spike Trap", kind = "terrain", on_held = { grow() }, on_won = { grow() }, on_fight = { gain("on_spikes", { 1, 1, 2 }) } }
delve_card { id = "loose_floor", name = "Loose Floor", kind = "terrain", on_held = { grow() }, on_won = { grow() }, on_fight = { gain("on_loose_floor", { 1, 1, 2 }) } }
delve_card { id = "tripwire", name = "Tripwire", kind = "terrain", on_held = { grow() }, on_won = { grow() }, on_fight = { gain("on_tripwire", { 1, 1, 2 }) } }

-- Prizes. "on_claim" is what one pays when the round ends, for the danger of every fight
-- you've won that it touches. It isn't called if there weren't any.

delve_card {
  id = "unknown_memory", name = "Unknown memory", kind = "prize",
  text = "choose 1 of 3 cards for your own deck. With 5 danger, it's 1 of 4. With 9, take 2 of them",
  on_claim = function(row, danger)
    local choices, picks = 3, 1
    if danger >= 5 then choices = 4 end
    if danger >= 9 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}
delve_card {
  id = "chest", name = "Chest", kind = "prize",
  text = "5 gold for each danger, and an item. With 5 danger, it's 2 items. With 9, it's 3",
  on_claim = function(row, danger)
    local items = 1
    if danger >= 5 then items = 2 end
    if danger >= 9 then items = 3 end
    row:find_gold(danger * 5)
    row:find_items(items)
  end,
}

-- Treasure is what monsters leave behind. It lies there until the round ends. "items" is
-- how many you find. They go into your hand.

delve_card { id = "trinket", name = "Stolen Trinket", kind = "treasure", gold = { 15, 30, 50 }, items = { 1, 1, 2 } }
delve_card { id = "bones", name = "Pile of Bones", kind = "treasure", gold = { 15, 25, 40 }, for_each_beside = { bones = { gold(15) } } }
delve_card { id = "hoard", name = "Ogre's Hoard", kind = "treasure", gold = { 30, 50, 80 }, items = { 1, 1, 2 } }
delve_card { id = "collar", name = "Keeper's Collar", kind = "treasure", collars = { 1, 1, 2 } }

-- Events are something to stop for. Only one that lets you catch your breath counts as a
-- gap between fights.

delve_card { id = "prayer", name = "Pray to the Goddess", kind = "event", on_descend = { grow() }, on_reach = { keepsake { 40, 50, 60 } } }
delve_card { id = "kit", name = "Camping Kit", kind = "item", on_descend = { grow() }, on_reach = { clear_strain { 2, 3, 4 }, heal { 6, 9, 12 }, catch_breath() } }

-- What something you left standing in a fight is here. "stands_for" says which card it
-- was. Only a talent puts one on the board.

delve_card { id = "standing_totem", name = "Totem", kind = "event", stands_for = "totem", on_reach = { catch_breath() }, beside = { monster = { apply("watched") } } }

-- Tools, which you stack on something else, or keep on your belt. "on" is kinds or tags of
-- card. "while_on" is what it does to that card, "on_fight" is what everyone starts with if
-- you fight there, and "on_past" is once you're past it. "in_fight" is the item it is if you
-- use it from your belt in a fight, or one for each level.
--
-- Only one of each fits on a card, unless "fits" says otherwise. It's told how many of the
-- same are already there.

local function always(already) return true end

delve_card { id = "rope", name = "Rope", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("tangled") }, in_fight = { "rope" } }
delve_card { id = "potion", name = "Potion", kind = "tool", on_descend = { grow() }, fits = always, on = { "monster" }, on_past = { heal { 8, 14, 22 } }, in_fight = { "potion", "strong_potion", "best_potion" } }
delve_card { id = "lure", name = "Lure", kind = "tool", on = { "monster" }, while_on = { level(1) } }
delve_card { id = "sword", name = "Fine Sword", kind = "tool", on_descend = { grow() }, fits = always, on = { "monster", "keeper" }, on_fight = { gain("well_armed", { 2, 3, 4 }) } }
delve_card { id = "holy", name = "Holy Symbol", kind = "tool", on_descend = { grow() }, on = { "undead" }, on_fight = { apply("hallowed", { 1, 2, 3 }) } }
delve_card { id = "fireball", name = "Scroll of Fireball", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("immolated") }, in_fight = { "fireball" } }
delve_card { id = "flash_powder", name = "Flash Powder", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("blinded") }, in_fight = { "flash_powder" } }
delve_card { id = "bomb", name = "Bomb", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("off_balance") }, in_fight = { "bomb" } }
delve_card { id = "oil", name = "Oil", kind = "tool", on = { "monster", "keeper" }, on_fight = { gain("well_armed", 3) }, in_fight = { "oil" } }
delve_card { id = "knife", name = "Throwing Knife", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("bleeding") }, in_fight = { "knife" } }

-- Nobody starts with these. You have to find them.

delve_card { id = "bandage", name = "Bandage", kind = "tool", on = { "monster" }, on_past = { heal(6) }, in_fight = { "bandage" } }
delve_card { id = "waterskin", name = "Waterskin", kind = "tool", on = { "monster" }, on_past = { clear_strain(1) }, in_fight = { "waterskin" } }
delve_card { id = "water_flask", name = "Flask of water", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("soaked") }, in_fight = { "water_flask" } }
delve_card { id = "fused_bomb", name = "Fused bomb", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("fused") }, in_fight = { "fused_bomb" } }
delve_card { id = "healing_flask", name = "Healing flask", kind = "tool", fits = always, on = { "monster" }, on_past = { heal(5) }, in_fight = { "healing_flask" } }

-- Where the paths on a level's map lead. What's in "on_arrive" happens when you get there,
-- and "on_open" is only if you choose to open it. "guard" waits in the last place of
-- the board before it.

delve_stop { id = "camp", name = "Camp", on_arrive = { make_camp() } }
delve_stop { id = "vault", name = "Vault", on_open = { gold { 40, 70, 100 }, items { 2, 3, 3 }, threat { 10, 14, 18 } } }
delve_stop { id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { gold { 40, 70, 100 }, items { 2, 3, 3 } } }
delve_stop { id = "stairs", name = "Stairs", on_arrive = { go_down() } }

-- The dungeons. Each level lists what's in its deck. "pack" is what you bring, apart from
-- your belt, which is in adventurers.lua. "finds" is the tools you can find.
--
-- "on_round" is as each round starts, and when the Keeper comes. "on_win" is after each
-- fight. "on_notice" is for each level of threat you reach, and again for each of them when
-- you go down a level. These are the same in every dungeon, apart from what the Keeper
-- sends when he notices you.

local pack = { "kit", "kit", "prayer", "prayer" }
local finds = { "sword", "holy", "lure", "potion", "rope", "knife", "bomb", "oil", "bandage", "flash_powder", "waterskin", "water_flask", "fused_bomb", "healing_flask", "fireball" }

-- The dungeon puts its own monsters on the board, and there are more of them further down.
-- A guard is one of them, and so is the Keeper.
local function fill_the_board(row)
  for _ = row.guards + 1, row.level + 1 do
    row:bring("rats", "skeletons", "ogre")
  end
end

-- A fight teaches you as much as it was dangerous.
local function learn(row, fight)
  row:gain_experience(fight.danger)
end

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and spikes. He never stops raising the dead",
  keeper = "bone_king", pack = pack, finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("skeletons", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "skeletons", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
    { deck = { "rats", "skeletons", "skeletons", "skeletons", "ogre", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
  },
}
delve {
  id = "chapel", name = "The Drowned Abbess", text = "Thin air and rotten floors. She fills your deck with Strain",
  keeper = "abbess", pack = pack, finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("thin_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "rats", "skeletons", "skeletons", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
    { deck = { "rats", "rats", "skeletons", "skeletons", "ogre", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
  },
}
delve {
  id = "forge", name = "The Furnace", text = "Blood and tripwires. One enormous attack, every three turns",
  keeper = "furnace", pack = pack, finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("blood_in_the_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "rats", "skeletons", "skeletons", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
    { deck = { "rats", "rats", "skeletons", "skeletons", "ogre", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest" } },
  },
}
