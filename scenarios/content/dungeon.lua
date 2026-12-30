-- Dungeons for tests, with their own rooms. The real ones change all the time, and none of this ships
-- with the game.
--
-- Winning here only gives you memories. Use debug_rewards for a dungeon that offers you cards too.

-- One of the pieces you choose from is always one you have, so a scenario can count on it.
local equipment = {
  finds = { "debug_gauntlet", "debug_hook", "debug_shield", "debug_sword", "debug_boots", "debug_bell", "debug_knuckles", "debug_axe" },
  choices = 3, owned = 100, copies = 3, salvage = 4,
}

item {
  id = "debug_lamp", name = "Debug Lamp", exploration = "peek", charges = 1,
  text = "Look beneath the top card without moving it.",
}
item {
  id = "debug_pole", name = "Debug Pole", exploration = "swap", charges = 1,
  text = "Swap the top two cards, even if one is an enemy.",
}

-- Every kind of room costs a different amount of threat, so a test can tell which one it paid for.
-- "wins" is how many fights finish a level.
local function piles(wins)
  return {
    goal = wins, padding = "debug_fight", camp = "debug_camp",
    tools = { "debug_lamp", "debug_pole" },
    threat = { fight = 2, elite = 3, service = 1 },
    piles = {
      {
        name = "Debug First Pile",
        orders = { { "debug_fight", "*", "debug_market", "debug_fight", "*" } },
        pool = { { id = "debug_memory", weight = 2 }, { id = "debug_chest" }, { id = "debug_corner" } },
      },
      { name = "Debug Second Pile", orders = { { "debug_market", "debug_elite", "debug_fight" } } },
      { name = "Debug Third Pile", orders = { { "debug_vault", "debug_surprise", "debug_fight", "debug_chest" } } },
    },
  }
end

local leaders = { "debug_first_elite", "debug_second_elite", "debug_third_elite" }

-- What each level is made of. Most dungeons here share these.
local levels = {
  { meets = { "debug_pack", "debug_robbers", "debug_crowd" }, led_by = leaders },
  { meets = { "debug_robbers", "debug_crowd", "debug_crowd" }, led_by = leaders },
}

local function notice(row)
  row:shuffle_in("debug_hounds", 1)
  row:shuffle_in("debug_pack", 2)
end

local function remember(row, fight) row:gain_memories(fight.danger) end

delve {
  id = "debug_dungeon", name = "Debug Dungeon", text = "For tests",
  keeper = "debug_boss", equipment = equipment, on_notice = notice, on_win = remember,
  stacks = piles(3), levels = levels,
}

-- One fight takes you to the camp, and another to the next level or the Keeper.
delve {
  id = "debug_short", name = "Debug Short", text = "For testing camps and Keepers",
  keeper = "debug_boss", equipment = equipment, on_notice = notice, on_win = remember,
  stacks = piles(1), levels = levels,
}

delve {
  id = "debug_rewards", name = "Debug Rewards", text = "For testing what you get for a fight",
  keeper = "debug_boss", equipment = equipment, on_notice = notice,
  on_win = function(row, fight)
    row:gain_memories(fight.danger)
    row:offer_cards(3, 4)
  end,
  stacks = piles(3), levels = levels,
}

-- Small fights, big ones and the Keeper are each a different kind of tough. A fight of 2 danger isn't
-- any of them.
delve_card {
  id = "debug_boss", name = "Debug Boss", kind = "keeper",
  enemies = { { "debug_ogre", "debug_rat", "debug_rat" } },
}
delve {
  id = "debug_uneven", name = "Debug Uneven", text = "For testing how tough fights are",
  keeper = "debug_boss", equipment = equipment, on_notice = notice, on_win = remember,
  fights = {
    { name = "Debug small fight", up_to = 1, gives = { apply("debug_small") } },
    { name = "Debug big fight", from = 3, gives = { apply("debug_big") } },
    { name = "Debug Keeper", keeper = true, gives = { apply("debug_boss") } },
  },
  stacks = piles(1), levels = levels,
}

-- The first 2 fights are always Debug Packs, and small ones only get tough after those.
delve {
  id = "debug_hidden", name = "Debug Hidden", text = "For testing who a hidden fight turns out to be",
  keeper = "debug_boss", equipment = equipment, on_win = remember,
  on_notice = function(row) row:shuffle_in("debug_fight", 1) end,
  early = { fights = 2, meets = { "debug_pack" } },
  fights = { { name = "Debug small fight", up_to = 1, after = 2, gives = { apply("debug_small") } } },
  stacks = piles(4),
  levels = { { meets = { "debug_crowd" }, led_by = { "debug_second_elite" } } },
}

-- Stops.

delve_stop {
  id = "debug_vault", name = "Debug Vault", picks = 1,
  offers = { { name = "Debug Open", does = { items { 2, 3, 3 }, threat { 10, 14, 18 } } } },
}

delve_stop {
  id = "debug_camp", name = "Debug Camp", picks = 1,
  offers = {
    { name = "Debug Sleep", does = { rest(), heal_part(50) } },
    { name = "Debug Star", price = function(offer) return 5 * offer.stars end, does = { add_star() } },
    { name = "Debug Forget", does = { forget_card() } },
  },
}

delve_stop {
  id = "debug_market", name = "Debug Market", merchant = true,
  offers = {
    { name = "Debug Cards", price = 4, stock = "cards", count = 2 },
    { name = "Debug Items", price = 6, stock = "items", count = 2, owned = 100, swap = 2 },
    { name = "Debug Star", price = 5, most = 2, does = { add_star() } },
    { name = "Debug Equipment Slot", price = 7, does = { equipment_slot(1) } },
    { name = "Debug Imbue Slot", most = 5, limit = 2, price = function(offer) return 3 + 2 * offer.bought end, does = { imbue_slot(1) } },
  },
}

-- What this sells has threat of its own, so every one of them costs that much.
delve_stop {
  id = "debug_fence", name = "Debug Fence", merchant = true,
  offers = {
    { name = "Debug Secret", most = 3, does = { threat(3), memories(1) } },
    { name = "Debug Tip", most = 3, does = { memories(2) } },
  },
}

delve_stop { id = "debug_surprise", name = "Debug Surprise", text = "Anything could be here", one_of = { "debug_echo", "debug_shrine", "debug_fence" } }

delve_stop {
  id = "debug_echo", name = "Debug Echo", picks = 1, text = "Something repeats itself",
  offers = {
    { name = "Debug Copy", does = { copy_fragment() } },
    { name = "Debug Listen", does = { memories(3) } },
  },
}

delve_stop { id = "debug_shrine", name = "Debug Shrine", on_arrive = { offer_fragments(3) } }

-- Prizes, events and treasure.

delve_card {
  id = "debug_memory", name = "Debug Memory", kind = "prize",
  tiers = {
    { text = "choose 1 of 3 cards", signs = { "3 find" } },
    { text = "choose 1 of 4 cards", signs = { "4 find" } },
    { text = "choose 2 of 4 cards", signs = { "4 find > 2 card" } },
  },
  on_claim = function(row, danger)
    local choices, picks = 3, 1
    if danger >= 2 then choices = 4 end
    if danger >= 3 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}

delve_card {
  id = "debug_chest", name = "Debug Chest", kind = "prize",
  tiers = {
    { text = "find 1 item", signs = { "1 items" } },
    { text = "find 2 items", signs = { "2 items" } },
    { text = "find 3 items", signs = { "3 items" } },
  },
  on_claim = function(row, danger) row:find_items(danger) end,
}

-- It heals you and lets you catch your breath.
delve_card {
  id = "debug_corner", name = "Debug Corner", kind = "event",
  on_reach = { heal { 6, 9, 12 }, catch_breath() },
}

delve_card { id = "debug_trinket", name = "Debug Trinket", kind = "treasure", items = { 1, 1, 2 } }
delve_card { id = "debug_collar", name = "Debug Collar", kind = "treasure", collars = { 1, 1, 2 } }

-- Fights.

delve_card { id = "debug_fight", name = "Debug Fight", kind = "monster", hidden = true }

-- A Debug Elite turns out to be one of the others, and then you get what it promised, instead of what
-- theirs would be.
delve_card {
  id = "debug_elite", name = "Debug Elite", kind = "monster", hidden = true, elite = true,
  on_past = { imbue_slot(1), offer_fragments(3) },
}
delve_card {
  id = "debug_first_elite", name = "Debug First Elite", kind = "monster", classes = { "debug_first" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
}
delve_card {
  id = "debug_second_elite", name = "Debug Second Elite", kind = "monster", classes = { "debug_second" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
}
delve_card {
  id = "debug_third_elite", name = "Debug Third Elite", kind = "monster", classes = { "debug_third" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
}

-- A fight with no item drop isolates the state carried between battles.
delve_card {
  id = "debug_pack", name = "Debug Pack", kind = "monster",
  teams = { { "debug_rat", "debug_rat" } },
  gains = { { apply("debug_harrying") }, { apply("debug_harrying") } },
}

-- Who you meet at a Debug Fight later on, so you can tell them from a Debug Pack.
delve_card {
  id = "debug_crowd", name = "Debug Crowd", kind = "monster",
  teams = { { "debug_giant_rat", "debug_giant_rat" } },
  gains = { { apply("debug_harrying") }, { apply("debug_harrying") } },
}

-- These have something of yours. More threat brings a bigger team.
delve_card {
  id = "debug_robbers", name = "Debug Robbers", kind = "monster", becomes = "debug_trinket",
  teams = { { "debug_rat", "debug_rat" }, { "debug_rat", "debug_giant_rat", "debug_rat" } },
  gains = { { apply("debug_harrying") }, { apply("debug_harrying") } },
}

-- Only the first of them calls the others, which adds threat each turn.
effect { id = "debug_howling", name = "Debug Howling", text = "adds {n} threat each turn", on_turn = { threat(n) } }
aura { id = "debug_calling", name = "Debug Calling", effects = { debug_howling = 1 } }
delve_card {
  id = "debug_hounds", name = "Debug Hounds", kind = "monster", becomes = "debug_collar",
  teams = { { "debug_hound", "debug_hound" } },
  gains = { { apply_one("debug_calling") }, { apply("debug_harrying") } },
}
