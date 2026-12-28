-- The dungeons. Each level lists what's in its deck.
-- They're in one file because they share the functions below, and the first is the default.
--
-- "on_win" is after each
-- fight. "on_notice" is for each level of threat you reach, and again for each of them when
-- you go down a level. These are the same in every dungeon, apart from what the Keeper
-- sends when he notices you.

-- "finds" is the equipment you can find. You choose 1 of "choices" different pieces each time. "owned"
-- is the chance, in percent, that 1 of them is a piece you have. Merchants have their own, in
-- board/stops.lua. "copies" is how many copies it takes for each star after the first, so a piece with
-- 3 stars takes twice as many. "salvage" is how many memories you get for a copy you can't use, or if
-- there's nothing left to find. All the numbers are examples.
local equipment = {
  finds = { "ragged_cloak", "war_horn", "lead_bracers", "grudge_plate", "shepherds_crook", "spiked_knuckles" },
  choices = 3, owned = 50, copies = 3, salvage = 5,
}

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
-- have been quiet, or the other way around. "loud" and "quiet" are how likely each stop
-- is. All the numbers are examples.
local function map(elites)
  return {
    steps = 8, wide = 4, paths = 5, fights = 2, elites = elites, camps = 1, mix = 15,
    loud = { fight = 3, vault = 1, crypt = 1 }, quiet = { event = 3, merchant = 3, camp = 1 },
    camp = "camp", elite = "elite", down = "stairs",
    led_by = { "champion", "stormcaller", "butcher", "poacher" },
  }
end

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and archers. He keeps bringing them back from the dead",
  keeper = "bone_king", equipment = equipment, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("skeletons", 2)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(2) },
    { deck = { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(3) },
  },
}

delve {
  id = "chapel", name = "The Drowned Abbess", text = "Hounds and the undead. She adds Strain cards to your deck",
  keeper = "abbess", equipment = equipment, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(2) },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(3) },
  },
}

delve {
  id = "forge", name = "The Furnace", text = "Ghouls and Ogres. It makes 1 huge attack every 3 turns",
  keeper = "furnace", equipment = equipment, on_win = learn,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  levels = {
    { deck = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(2) },
    { deck = { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre",
               "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }, map = map(3) },
  },
}
