-- Bears, Wolves and Hawks: how many you can have, how they help you, and how they come back. docs/shaman.md says
-- what they're for. All names and numbers are examples.

-- How many of each spirit you can have.
local most = 3

-- How much each spirit gives you.
local link = 1

-- Spirit Link: each spirit helps you while it's with you. If you spend it, or send it to haunt an enemy, that stops
-- until you have it again. assets/look/moves/shaman.lua has how they look.
local function spirit(id, name, boon, text, sign)
  effect {
    id = id, name = name, text = text .. " while they're with you. Some cards spend them", signs = { sign },
    keeps_up = boon, how_much = function(game, me, aura) return aura.amount end,
  }
  aura { id = id, name = name, max_stacks = most, effects = { [id] = link } }
end

spirit("bear", "Bear", "protection", "Bears give you Protection {n}", "-n hurt")
spirit("wolf", "Wolf", "fierce", "Wolves give you Fierce {n}", "+n damage")
spirit("hawk", "Hawk", "alacrity", "Hawks give you Alacrity {n}", "+n breath")

-- If a hexed enemy dies first, you get the spirits back, but only as your next turn starts. Otherwise the card
-- that defeated them could spend the spirits as they arrive, for nothing.
local function coming_back(spirit, name, many)
  local id = spirit .. "_back"
  effect {
    id = id, name = name .. " Coming Back", signs = { "later > n held" },
    text = many .. " come back as your next turn starts: {n}",
    on_turn = { gain(spirit, n), cure(id) },
  }
  aura { id = id, name = name .. " Coming Back", max_stacks = most * 2, effects = { [id] = 1 } }
end

coming_back("bear", "Bear", "Bears")
coming_back("wolf", "Wolf", "Wolves")
coming_back("hawk", "Hawk", "Hawks")
