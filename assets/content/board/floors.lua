-- What a floor can ask for. Every board has three, one for each floor. They're about how
-- you set the floor out, and never about how you fight. "name" is what it asks you to do.
--
-- What comes of that depends on where you're going, which is in stops.lua and keepers/.

delve_ask {
  id = "full", name = "Leave no empty places",
  met = function(floor) return floor.empty == 0 end,
}

delve_ask {
  id = "gap", name = "Leave an empty place",
  met = function(floor) return floor.empty > 0 end,
}

delve_ask {
  id = "company", name = "Have a fight, with 2 or more monster cards in every fight",
  met = function(floor) return floor.fights > 0 and floor.alone == 0 end,
}

delve_ask {
  id = "one", name = "Have exactly 1 monster card",
  met = function(floor) return floor:count("monster") == 1 end,
}

delve_ask {
  id = "terrain", name = "Have some terrain",
  met = function(floor) return floor:count("terrain") > 0 end,
}

delve_ask {
  id = "prize", name = "Have a prize",
  met = function(floor) return floor:count("prize") > 0 end,
}

delve_ask {
  id = "first", name = "Start with a fight",
  met = function(floor) return floor:starts_with("monster") end,
}

delve_ask {
  id = "mixed", name = "Have 3 different kinds of card",
  met = function(floor) return floor.kinds == 3 end,
}
