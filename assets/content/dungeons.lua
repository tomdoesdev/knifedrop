-- The dungeons. Each level lists what's in its deck. "finds" is the equipment cards you can find.
-- They're in one file because they share the functions below, and the first is the default.
--
-- "on_round" is as each round starts, and when the Keeper comes. "on_win" is after each
-- fight. "on_notice" is for each level of threat you reach, and again for each of them when
-- you go down a level. These are the same in every dungeon, apart from what the Keeper
-- sends when he notices you.

local finds = { "burning_gauntlet", "hookblade", "buckler", "greatsword", "iron_boots", "bell_charm", "spiked_knuckles", "rupture_axe" }

-- The dungeon puts its own monsters on the board, and there are more of them further down.
-- A guard is one of them, and so is the Keeper.
local function fill_the_board(row)
  for _ = row.guards + 1, row.level + 1 do
    row:bring("rats", "skeletons", "ghouls", "ogre")
  end
end

-- Every fight brings back some memories, and offers you a card. You can turn the cards down for more
-- memories. A harder fight brings back more of both.
local function learn(row, fight)
  row:gain_memories(2 + fight.danger)
  row:offer_cards(3, 3 + fight.danger)
end

-- What a level's map looks like. To change how many elites you meet, change the number in "levels"
-- below. Everyone meets that many on the level, whichever way they go.
--
-- "steps" is how many stops there are before the stairs. "fights" of them are ordinary fights,
-- "camps" are camps, and the rest are quiet. "wide" is the most stops side by side, and "paths" is how
-- many ways there are through. "mix" is the chance, in percent, that a stop is a fight when it would
-- have been quiet, or the other way around. "kin" is the chance that an elite is sure to share a
-- class with you. "loud" and "quiet" are how likely each stop is. All the numbers are examples.
local function map(elites)
  return {
    steps = 8, wide = 4, paths = 5, fights = 2, elites = elites, camps = 1, mix = 15, kin = 80,
    loud = { fight = 3, vault = 1, crypt = 1 }, quiet = { event = 3, merchant = 3, camp = 1 },
    camp = "camp", elite = "elite", down = "stairs",
    led_by = { "champion", "stormcaller", "butcher", "poacher" },
  }
end

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and archers. He keeps bringing them back from the dead",
  keeper = "bone_king", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("skeletons", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(2) },
    { deck = { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre",
               "heavy_silence", "heavy_silence", "blood_in_the_air", "thin_air", "spike_trap",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(3) },
  },
}

delve {
  id = "chapel", name = "The Drowned Abbess", text = "Hounds and the undead. She adds Strain cards to your deck",
  keeper = "abbess", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("thin_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(2) },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "thin_air", "thin_air", "heavy_silence", "blood_in_the_air", "loose_floor",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(3) },
  },
}

delve {
  id = "forge", name = "The Furnace", text = "Ghouls and Ogres. It makes 1 huge attack every 3 turns",
  keeper = "furnace", finds = finds, on_round = fill_the_board, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("blood_in_the_air", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(2) },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "blood_in_the_air", "blood_in_the_air", "heavy_silence", "thin_air", "tripwire",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner", "coffin", "prisoner" }, map = map(3) },
  },
}
