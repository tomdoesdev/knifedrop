-- The cards you build a board with, and which ones are in each dungeon. All names and
-- numbers are examples.
--
-- Three numbers are for a card at levels 1, 2, and 3. One is the same at every level.
--
-- Nothing here is a switch. Everything a card does is a hook: "on_" and the moment it
-- happens. Most hooks are lists of what happens, and the card's text is written from them.
-- One that has to work something out is a function, and needs its own text.
-- docs/content.md has every hook, and everything that can go in one.

-- Monsters. Each list in "enemies" is one band you could meet, picked when you first see the
-- card. A group is the first three, four, or five of them, by its size, so whoever's last only
-- comes when it's big. Every band needs something at the front, and something worth reaching. "gains" is what
-- levels 2 and 3 let them do, and "merged" is what two or three cards of them on top
-- of each other are called. "appears" is whether you could meet them yet.

delve_card {
  id = "rats", name = "Rats", kind = "monster", becomes = "trinket", on_held = { grow() },
  enemies = {
    { "rat", "rat", "giant_rat", "rat", "plague_rat" },
    { "giant_rat", "rat", "plague_rat", "rat", "brood_rat" },
    { "rat", "rat", "brood_rat", "plague_rat", "giant_rat" },
    { "rat", "plague_rat", "rat", "giant_rat", "rat" },
  },
  gains = { { apply("gnawing") }, { apply("grasping") } },
  merged = { "Pack of Rats", "Swarm of Rats" },
  for_each_beside = { treasure = { apply("fierce") } },
}
delve_card {
  id = "skeletons", name = "Skeletons", kind = "monster", tags = { "undead" }, on_held = { grow() },
  enemies = {
    { "skeleton_warrior", "skeleton_brute", "skeleton_mage", "skeleton_warrior", "archer" },
    { "skeleton_warrior", "skeleton_warrior", "archer", "skeleton_brute", "skeleton_mage" },
    { "skeleton_warrior", "archer", "skeleton_mage", "skeleton_warrior", "drummer" },
    { "skeleton_warrior", "skeleton_warrior", "drummer", "archer", "skeleton_brute" },
    { "skeleton_warrior", "archer", "gravedigger", "skeleton_warrior", "skeleton_brute" },
  },
  gains = { { apply("mending", 2) }, { apply("undying") } },
  merged = { "Skeleton Patrol", "Skeleton Legion" },
}
delve_card {
  id = "ogre", name = "Ogre", kind = "monster", becomes = "hoard",
  appears = function(threat_level) return threat_level >= 1 end,
  enemies = {
    { "ogre", "goblin", "goblin_slinger", "goblin", "cutthroat" },
    { "ogre", "cutthroat", "goblin_slinger", "goblin", "goblin" },
    { "ogre", "goblin", "cutthroat", "goblin_slinger", "goblin_slinger" },
  },
  gains = { { apply("crushing") }, { apply("stability") } },
  merged = { "Ogre Brothers", "Ogre Clan" },
}
delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", becomes = "collar", on_held = { grow() },
  enemies = {
    { "hound", "whelp", "whelp", "hound", "stalker" },
    { "hound", "stalker", "whelp", "whelp", "hound" },
    { "hound", "hound", "whelp", "stalker", "whelp" },
  },
  gains = { { apply_one("calling") }, { apply("harrying") } },
  merged = { "Hunting Hounds", "The Wild Hunt" },
}

delve_card {
  id = "ghouls", name = "Ghouls", kind = "monster", tags = { "undead" }, becomes = "trinket", on_held = { grow() },
  enemies = {
    { "ghoul", "crawler", "crawler", "ghoul", "gravedigger" },
    { "ghoul", "crawler", "gravedigger", "crawler", "ghoul" },
    { "ghoul", "skeleton_warrior", "crawler", "crawler", "archer" },
  },
  gains = { { apply("harrying") }, { apply("crushing") } },
  merged = { "Ghoul Pack", "Ghoul Feast" },
}

-- What fighting two different kinds together does, and to which of them.

delve_pair { id = "rats_bones", name = "The rats drag the bones back", cards = { "rats", "skeletons" }, on = "skeletons", gives = { apply("mending", 2) } }
delve_pair { id = "rats_ogre", name = "The Ogre throws rats at you", cards = { "rats", "ogre" }, on = "ogre", gives = { apply("fierce", 3) } }
delve_pair { id = "hound_rats", name = "The Hound leads the pack", cards = { "hound", "rats" }, on = "rats", gives = { apply("fierce", 2) } }
delve_pair { id = "hound_bones", name = "The Hound leads the pack", cards = { "hound", "skeletons" }, on = "skeletons", gives = { apply("fierce", 2) } }
delve_pair { id = "hound_ogre", name = "The Hound leads the pack", cards = { "hound", "ogre" }, on = "ogre", gives = { apply("fierce", 2) } }
delve_pair { id = "hound_ghouls", name = "The Hound leads the pack", cards = { "hound", "ghouls" }, on = "ghouls", gives = { apply("fierce", 2) } }
delve_pair { id = "ghouls_bones", name = "The ghouls gnaw on the bones", cards = { "ghouls", "skeletons" }, on = "ghouls", gives = { apply("mending", 2) } }

-- What a floor can ask for. Every board has three, one for each floor. They're about how
-- you set the floor out, and never about how you fight. "name" is what it asks you to do.

delve_ask { id = "full", name = "Leave no empty places", met = function(floor) return floor.empty == 0 end }
delve_ask { id = "gap", name = "Leave an empty place", met = function(floor) return floor.empty > 0 end }
delve_ask { id = "company", name = "Have a fight, with nobody on their own", met = function(floor) return floor.fights > 0 and floor.alone == 0 end }
delve_ask { id = "one", name = "Have exactly one card of monsters", met = function(floor) return floor:count("monster") == 1 end }
delve_ask { id = "terrain", name = "Have some terrain", met = function(floor) return floor:count("terrain") > 0 end }
delve_ask { id = "prize", name = "Have a prize", met = function(floor) return floor:count("prize") > 0 end }
delve_ask { id = "first", name = "Start with a fight", met = function(floor) return floor:starts_with("monster") end }
delve_ask { id = "mixed", name = "Have three different kinds of card", met = function(floor) return floor.kinds == 3 end }

-- What comes of that depends on where you're going. Both of these have something for each
-- floor, from the top. "on_met" is what you get for every floor that had what it asked for,
-- once you've walked the board. "on_unmet" is what everyone on the last floor starts with,
-- for every one that didn't.

-- The Keepers. You can stack tools on one, like any other monster. What each has in
-- "on_unmet" makes more of how he already fights, and every one of the three asks something
-- different of you.

-- Beat everyone at once, don't let the axe land, and don't get hit.
delve_card {
  id = "bone_king", name = "The Bone King", kind = "keeper", tags = { "undead" }, enemies = { { "bone_king", "skeleton_warrior", "archer" } },
  on_unmet = { apply("undying"), apply("looming", 6), apply("crushing") },
}
-- Finish it quickly, hit harder than she heals, and don't get hit.
delve_card {
  id = "abbess", name = "The Drowned Abbess", kind = "keeper", tags = { "undead" }, enemies = { { "abbess", "drowned", "drowned" } },
  on_unmet = { apply("on_edge"), apply("mending", 3), apply("grasping") },
}
-- Don't leave it half dead, don't count on breaking the big one, and don't get hit.
delve_card {
  id = "furnace", name = "The Furnace", kind = "keeper", enemies = { { "furnace", "cinder", "cinder" } },
  on_unmet = { apply("stoked", 3), apply("stability"), apply("scorching") },
}

-- Terrain changes every fight it touches, for both sides. "on_won" is when you win one of
-- them. A "challenge" is judged as you walk across, by the fights you've already had in
-- it. "kept" is asked about each of them, and it has to be true of them all.

delve_card {
  id = "heavy_silence", name = "Heavy silence", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("heavy_silence", { 1, 2, 3 }), apply("looming", { 3, 5, 7 }), apply("on_edge", { 1, 2, 3 }) },
  challenge = {
    text = "win with a card you've held for 2 turns",
    kept = function(fight) return fight.last_card_held >= 2 end,
    on_kept = { gain("patient") },
    on_broken = { threat { 4, 6, 8 } },
  },
}
delve_card {
  id = "blood_in_the_air", name = "Blood in the air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("stoked", { 1, 2, 3 }), apply("stoked", { 1, 2, 3 }) },
  challenge = {
    text = "beat someone with at least 12 health in one turn, from full",
    kept = function(fight) return fight.felled_in_a_turn >= 12 end,
    on_kept = { gain("bloodthirsty") },
    on_broken = { hurt { 4, 6, 8 } },
  },
}
delve_card {
  id = "thin_air", name = "Thin air", kind = "terrain", on_held = { grow() }, on_won = { grow() },
  on_fight = { gain("slow", { 1, 2, 3 }), apply("slow") },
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
  signs = { "danger > find", "5 danger > +1 find" },
  on_claim = function(row, danger)
    local choices, picks = 3, 1
    if danger >= 5 then choices = 4 end
    if danger >= 9 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}
delve_card {
  id = "chest", name = "Chest", kind = "prize",
  text = "find an item. With 5 danger, it's 2 items. With 9, it's 3",
  signs = { "danger > items", "5 danger > +1 items" },
  on_claim = function(row, danger)
    local items = 1
    if danger >= 5 then items = 2 end
    if danger >= 9 then items = 3 end
    row:find_items(items)
  end,
}

-- Treasure is what monsters leave behind. It lies there until the round ends. "items" is
-- how many you find. They go into your hand.

delve_card { id = "trinket", name = "Stolen Trinket", kind = "treasure", items = { 1, 1, 2 } }
delve_card { id = "hoard", name = "Ogre's Hoard", kind = "treasure", items = { 1, 1, 2 } }
delve_card { id = "collar", name = "Keeper's Collar", kind = "treasure", collars = { 1, 1, 2 } }

-- Events are something to stop for. Only one that lets you catch your breath counts as a
-- gap between fights.

delve_card { id = "quiet_corner", name = "Quiet Corner", kind = "event", on_descend = { grow() }, on_reach = { clear_strain { 2, 3, 4 }, heal { 6, 9, 12 }, catch_breath() } }

-- "gamble" is something you can try when you get there, or walk past. One of its four marks
-- starts good, and everything it "likes" that it touches turns another. "likes" is "empty"
-- for an empty place, or a kind, a tag, or an ID.
delve_card {
  id = "coffin", name = "Sealed Coffin", kind = "event",
  gamble = { likes = "empty", on_well = { items { 2, 3, 3 } }, on_badly = { follow("ghoul") } },
}

-- "on_given" means you can leave a card with it. It's what happens to that card before you
-- get it back, as the next round starts.
delve_card { id = "prisoner", name = "Another Prisoner", kind = "event", on_given = { grow() } }

-- What something you left standing in a fight is here. "stands_for" says which card it
-- was. Only a talent puts one on the board.

delve_card { id = "standing_totem", name = "Totem", kind = "event", stands_for = "totem", on_reach = { catch_breath() }, beside = { monster = { apply("vulnerability", 2) } } }

-- Tools, which you stack on something else, or keep on your belt. "on" is kinds or tags of
-- card. "while_on" is what it does to that card, "on_fight" is what everyone starts with if
-- you fight there, and "on_past" is once you're past it. "in_fight" is the item it is if you
-- use it from your belt in a fight, or one for each level.
--
-- Only one of each fits on a card, unless "fits" says otherwise. It's told how many of the
-- same are already there.

local function always(already) return true end

delve_card { id = "rope", name = "Rope", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("immobilized", 1, 2) }, in_fight = { "rope" } }
delve_card { id = "potion", name = "Potion", kind = "tool", on_descend = { grow() }, fits = always, on = { "monster" }, on_past = { heal { 8, 14, 22 } }, in_fight = { "potion", "strong_potion", "best_potion" } }
delve_card { id = "lure", name = "Lure", kind = "tool", on = { "monster" }, while_on = { level(1) } }
delve_card { id = "sword", name = "Fine Sword", kind = "tool", on_descend = { grow() }, fits = always, on = { "monster", "keeper" }, on_fight = { gain("fierce", { 2, 3, 4 }) } }
delve_card { id = "holy", name = "Holy Symbol", kind = "tool", on_descend = { grow() }, on = { "undead" }, on_fight = { apply("vulnerability", { 2, 4, 6 }) } }
delve_card { id = "fireball", name = "Scroll of Fireball", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("burning", 2) }, in_fight = { "fireball" } }
delve_card { id = "flash_powder", name = "Flash Powder", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("blinded") }, in_fight = { "flash_powder" } }
delve_card { id = "bomb", name = "Bomb", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("vulnerability", 3, "hit") }, in_fight = { "bomb" } }
delve_card { id = "oil", name = "Oil", kind = "tool", on = { "monster", "keeper" }, on_fight = { gain("fierce", 3) }, in_fight = { "oil" } }
delve_card { id = "knife", name = "Throwing Knife", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("bleeding", 2) }, in_fight = { "knife" } }

-- Nobody starts with these. You have to find them.

delve_card { id = "bandage", name = "Bandage", kind = "tool", on = { "monster" }, on_past = { heal(6) }, in_fight = { "bandage" } }
delve_card { id = "waterskin", name = "Waterskin", kind = "tool", on = { "monster" }, on_past = { clear_strain(1) }, in_fight = { "waterskin" } }
delve_card { id = "water_flask", name = "Flask of water", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("soaked") }, in_fight = { "water_flask" } }
delve_card { id = "fused_bomb", name = "Fused bomb", kind = "tool", on = { "monster", "keeper" }, on_fight = { apply("fused") }, in_fight = { "fused_bomb" } }
delve_card { id = "healing_flask", name = "Healing flask", kind = "tool", fits = always, on = { "monster" }, on_past = { heal(5) }, in_fight = { "healing_flask" } }

-- Where the paths on a level's map lead. What's in "on_arrive" happens when you get there,
-- and "on_open" is only if you choose to open it. "guard" waits in the last place of
-- the board before it.

delve_stop { id = "camp", name = "Camp", on_met = { heal(5), clear_strain(1), experience(2) }, on_arrive = { make_camp() } }
delve_stop { id = "vault", name = "Vault", on_met = { experience(2), experience(2), offer_memory(3) }, on_open = { items { 2, 3, 3 }, threat { 10, 14, 18 } } }
delve_stop {
  id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { items { 2, 3, 3 } },
  on_unmet = { apply("fierce", { 2, 3, 3 }), apply("mending", 2), apply("harrying") },
}
delve_stop { id = "stairs", name = "Stairs", on_met = { heal(6), clear_strain(1), heal(6) }, on_arrive = { go_down() } }

-- The dungeons. Each level lists what's in its deck. "finds" is the tools you can find.
--
-- "on_round" is as each round starts, and when the Keeper comes. "on_win" is after each
-- fight. "on_notice" is for each level of threat you reach, and again for each of them when
-- you go down a level. These are the same in every dungeon, apart from what the Keeper
-- sends when he notices you.

local finds = { "sword", "holy", "lure", "potion", "rope", "knife", "bomb", "oil", "bandage", "flash_powder", "waterskin", "water_flask", "fused_bomb", "healing_flask", "fireball" }

-- The dungeon puts its own monsters on the board, and there are more of them further down.
-- A guard is one of them, and so is the Keeper.
local function fill_the_board(row)
  for _ = row.guards + 1, row.level + 1 do
    row:bring("rats", "skeletons", "ghouls", "ogre")
  end
end

-- A fight teaches you as much as it was dangerous.
local function learn(row, fight)
  row:gain_experience(fight.danger)
end

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and spikes. He never stops raising the dead",
  keeper = "bone_king", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("skeletons", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
    { deck = { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
  },
}
delve {
  id = "chapel", name = "The Drowned Abbess", text = "Thin air and rotten floors. She fills your deck with Strain",
  keeper = "abbess", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("thin_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
  },
}
delve {
  id = "forge", name = "The Furnace", text = "Blood and tripwires. One enormous attack, every three turns",
  keeper = "furnace", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("blood_in_the_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" } },
  },
}
