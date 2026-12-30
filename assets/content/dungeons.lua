-- Each dungeon supplies its own Keeper, encounters and response to threat.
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

-- How tough each kind of fight is. Every number is an example, so change them to suit how it plays.
--
-- "health" and "damage" are percentages, and 0 leaves that alone. Health can go down too, such as -20.
-- Every enemy that's there at the start of the fight gets them, as an aura the player can see.
--
-- A stack has one team at danger 1 to 3. The old big-fight adjustment
-- remains for explicit stair scenarios with several teams.
local small  = { danger = 1, health = 40, damage = 50 }
local big    = { danger = 5, health = -20, damage = 0 }
local keeper = { health = 25, damage = 15 }

effect { id = "hardy", name = "Hardy", text = "{n}% more health", only = "them", adds = "max_health_gained" }
effect { id = "ragged", name = "Ragged", bad = true, text = "{n}% less health", only = "them", adds = "max_health_lost" }
effect {
  id = "savage", name = "Savage", text = "attacks do {n}% more damage", only = "them",
  before_scale = n, signs = { "damage > n grow" },
}

-- The first few fights of a run are easy ones. "easy" is how many. They're only against who's in "meets",
-- and a small fight doesn't get any tougher until they're over. Elites and the Keeper don't count.
local easy = 3
local early = { fights = easy, meets = { "rats", "skeletons" } }

-- Adds one kind of fight to the list, unless it's set to change nothing.
local fights = {}
local function tough(id, name, change, which)
  if change.health == 0 and change.damage == 0 then return end
  aura {
    id = id, name = name,
    effects = {
      hardy = change.health > 0 and change.health or nil,
      ragged = change.health < 0 and -change.health or nil,
      savage = change.damage > 0 and change.damage or nil,
    },
  }
  which.gives = { apply(id) }
  fights[#fights + 1] = which
end

tough("desperate", "Desperate", small, { name = "Small fight", up_to = small.danger, after = easy })
tough("bedraggled", "Bedraggled", big, { name = "Big fight", from = big.danger })
tough("unleashed", "Unleashed", keeper, { name = "The Keeper", keeper = true })

-- A level has three independent piles. Pick one order per pile and replace
-- each "*" with a weighted draw from that pile's pool, without replacement.
-- Each order promises four fights. Padding gives a player who keeps two
-- useful rooms open enough ordinary fights to finish in the third pile.
local stacks = {
  goal = 6, padding = "fight", camp = "camp",
  tools = { "lantern", "hook" },
  threat = { fight = 4, elite = 6, service = 2 },
  piles = {
    {
      name = "Gaol", art = "gaol",
      orders = {
        { "merchant", "*", "fight", "fight", "*", "elite", "fight" },
        { "merchant", "fight", "*", "fight", "*", "elite", "fight" },
      },
      pool = {
        { id = "quiet_corner", weight = 3 }, { id = "chest" }, { id = "unknown_memory" },
        { id = "event", from_level = 2 },
      },
    },
    {
      name = "Chapel", art = "chapel",
      orders = {
        { "fight", "*", "fight", "*", "elite", "*", "fight" },
        { "fight", "fight", "*", "elite", "*", "fight", "*" },
      },
      pool = {
        { id = "unknown_memory", weight = 2 }, { id = "quiet_corner" }, { id = "event" },
        { id = "chest" }, { id = "unknown_memory", from_tier = 2 },
      },
    },
    {
      name = "Vault", art = "vault",
      orders = {
        { "*", "fight", "fight", "vault", "fight", "*", "fight" },
        { "fight", "vault", "fight", "*", "fight", "*", "fight" },
      },
      pool = {
        { id = "chest", weight = 2 }, { id = "event" }, { id = "unknown_memory" },
        { id = "quiet_corner", from_level = 2 },
      },
    },
  },
}

-- Each level chooses its regular opponents below. Repeating a name adds
-- weight. Elites rotate through these leaders in all three dungeons.
local leaders = { "champion", "stormcaller", "butcher", "poacher" }

-- Explicit stair scenarios still need their old supply and geometry.
-- Stack-only content can simply use { meets = opponents, led_by = leaders }.
local function level(number, opponents)
  return {
    meets = opponents, led_by = leaders,
    deck = { "fight", "fight", "fight", "fight", "fight", "fight", "fight", "fight", "fight", "fight",
             "unknown_memory", "unknown_memory", "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "chest",
             "quiet_corner", "quiet_corner", "quiet_corner", "elite", "elite", "merchant", "event", "vault" },
    grids = { count = 3 + number, starts = 3, paths = 5, ends = "camp" },
  }
end

delve {
  id = "crown", name = "The Bone King", text = "Skeletons and archers. He keeps bringing them back from the dead",
  keeper = "bone_king", equipment = equipment, on_win = learn, fights = fights, early = early, stacks = stacks,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
    row:shuffle_in("fight", 2)
  end,
  levels = {
    level(1, { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre" }),
    level(2, { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre" }),
  },
}

delve {
  id = "chapel", name = "The Drowned Abbess", text = "Hounds and the undead. She adds Strain cards to your deck",
  keeper = "abbess", equipment = equipment, on_win = learn, fights = fights, early = early, stacks = stacks,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  levels = {
    level(1, { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre" }),
    level(2, { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre" }),
  },
}

delve {
  id = "forge", name = "The Furnace", text = "Ghouls and Ogres. It makes 1 huge attack every 3 turns",
  keeper = "furnace", equipment = equipment, on_win = learn, fights = fights, early = early, stacks = stacks,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  levels = {
    level(1, { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre" }),
    level(2, { "rats", "rats", "skeletons", "ghouls", "ogre", "ogre" }),
  },
}
