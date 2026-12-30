-- Hexes that go off every turn and wear off, to test with. docs/shaman.md says what they're for, and the real ones are
-- in assets/content/classes/shaman. They use the spirits in spirits.lua and the class in dormant.lua, which also has an
-- older version of the hexes. Only tests and scenarios load this file. All names and numbers are examples.
--
-- A hex's stacks are its level. It goes off as it lands, and as each of your turns starts. It does its effect for each
-- level. If it's raised, it does the extra level's at once. After each turn's, it loses a level. At 0 it's over. Only 1 spirit is ever in a hex, so nothing has to count them.
--
-- A hex never ends on its first turn. So one that lands at level 1 goes off 3 times: as it lands, and on your next 2 turns.
-- A hidden aura marks one that has just landed. It clears itself if the hex is pulled back first. A copy doesn't get one.

-- A spirit whose hex wears off comes home as your turn starts, and rests until the next one. Your own auras act after
-- the enemies', so if it went straight to coming back, it would arrive in the same moment. This holds it for a turn.
local function rests(name, spirit)
  local id = spirit .. "_tired"
  effect {
    id = id, name = name, text = "it rests for a turn", signs = { "later > held" }, after = { spirit .. "_back" },
    on_turn = function(game) game:apply(game.you, spirit .. "_back", game:spend_all(game.you, id)) end,
  }
  aura { id = id, name = name, hidden = true, max_stacks = 6, effects = { [id] = true } }
end
rests("Tired Bear", "debug_bear")
rests("Tired Wolf", "debug_wolf")

local function just_landed(name, hex)
  aura { id = hex .. "_new", name = name, hidden = true, lasts = 1 }
end
just_landed("New Wolf", "debug_haunt_wolf")
just_landed("New Bear", "debug_haunt_bear")
local function is_ending(game, me, hex) return game:stacks(me, hex) == 1 and game:stacks(me, hex .. "_new") == 0 end

-- Losing a level, after everything else the hex does that turn.
local function fades(id, name, hex, spirit, after)
  effect {
    id = id, name = name, bad = true, text = "it loses a level each turn", signs = { "each_turn > -1 held" }, after = after,
    on_applied = function(game, me) if spirit then game:apply(me, hex .. "_new", 1) end end,
    on_turn = function(game, me)
      if not spirit then
        game:spend(me, hex, 1)
        return
      end
      local ending = is_ending(game, me, hex)
      game:spend_all(me, hex .. "_new")
      if ending or game:stacks(me, hex) > 1 then game:spend(me, hex, 1) end
      if ending then game:apply(game.you, spirit .. "_tired", 1) end
    end,
    on_death = function(game, me, aura)
      if spirit then game:apply(game.you, aura.aimed_card == "debug_pull_back" and spirit or spirit .. "_back", 1) end
    end,
  }
end

effect { id = "debug_gnaws", name = "Gnaws", bad = true, text = "{n} damage now, and each turn", on_applied = { hurt(n) }, on_raised = { hurt(n) }, on_turn = { hurt(n) } }
effect { id = "debug_opens_up", name = "Opens Up", bad = true, text = "Bleeding {n} now, and each turn", on_applied = { apply("bleeding", n) }, on_raised = { apply("bleeding", n) }, on_turn = { apply("bleeding", n) } }
effect { id = "debug_pounces", name = "Pounces", bad = true, text = "{n} damage if you pull it back", on_called_back = { hurt(n) } }
-- You get this when the Wolf comes home by itself. For 2 turns, because the first can end as this turn starts.
aura { id = "debug_howl", name = "Debug Howl", max_stacks = 99, lasts = 2, effects = { fierce = 1 } }
effect {
  id = "debug_wolf_welcomes", name = "Wolf Welcomes", bad = true, tags = { "debug_wolf_home" }, signs = { "later > +n damage" },
  text = "your hits do {n} more when the Wolf comes home",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "debug_haunt_wolf") then game:apply(game.you, "debug_howl", aura.amount) end
  end,
  on_death = function(game, me, aura) game:apply(game.you, "debug_howl", aura.amount) end,
}
fades("debug_wolf_fades", "Wolf Fades", "debug_haunt_wolf", "debug_wolf", { "debug_gnaws", "debug_opens_up", "debug_wolf_welcomes" })
fades("debug_wolf_copy_fades", "Wolf Copy Fades", "debug_haunt_wolf_copy", nil, { "debug_gnaws", "debug_opens_up" })
aura {
  id = "debug_haunt_wolf", name = "Haunting Wolf", max_stacks = 3,
  effects = { debug_gnaws = 4, debug_opens_up = 1, debug_pounces = 8, debug_wolf_welcomes = 2, debug_wolf_fades = true },
}
aura {
  id = "debug_haunt_wolf_copy", name = "Copied Wolf", max_stacks = 3,
  effects = { debug_gnaws = 4, debug_opens_up = 1, debug_wolf_copy_fades = true },
}

-- on_turn gives 2 turns, because the first ends as this turn starts, right after the hex goes off.
effect { id = "debug_saps", name = "Saps", bad = true, text = "Weaken {n} now, and each turn", on_applied = { apply("weaken", n) }, on_raised = { apply("weaken", n) }, on_turn = { apply("weaken", n, 2) } }
effect { id = "debug_lays_bare", name = "Lays Bare", bad = true, text = "Vulnerability {n} now, and each turn", on_applied = { apply("vulnerability", n, 1) }, on_raised = { apply("vulnerability", n, 1) }, on_turn = { apply("vulnerability", n, 2) } }
effect {
  id = "debug_shields", name = "Shields", bad = true, text = "{n} block for you if you pull it back", signs = { "held > n block" },
  on_called_back = { block(n) },
}
-- You get this when the Bear comes home by itself. Pulling it back does debug_shields instead.
effect {
  id = "debug_welcomes", name = "Welcomes", bad = true, tags = { "debug_bear_home" }, signs = { "later > n block" },
  text = "{n} block for you when the Bear comes home",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "debug_haunt_bear") then game:gain_block(aura.amount) end
  end,
  on_death = { block(n) },
}
fades("debug_bear_fades", "Bear Fades", "debug_haunt_bear", "debug_bear", { "debug_saps", "debug_lays_bare", "debug_welcomes" })
aura {
  id = "debug_haunt_bear", name = "Haunting Bear", max_stacks = 3,
  effects = { debug_saps = 3, debug_lays_bare = 1, debug_shields = 8, debug_welcomes = 4, debug_bear_fades = true },
}

-- It sends 1 spirit, at level 1. You can't play it without a spirit to send, or aim it at someone who has that
-- hex already. A copy doesn't count.
local function haunts(id, name, spirit, hex, also)
  effect {
    id = id .. "ing", name = name, text = "send 1 to haunt it", signs = { "held > hurt" },
    on_attack = function(game, me, attack)
      if not attack.target then return end
      if also then also(game, attack.target) end
      if game:stacks(attack.target, hex) == 0 and game:stacks(game.you, spirit) > 0 then
        game:spend(game.you, spirit, 1)
        game:apply(attack.target, hex, 1)
      end
    end,
  }
  card {
    id = id, name = name, cost = "1-6", description = "Deal {damage}. Send 1 spirit to haunt it.",
    can_target = function(game, target) return game:stacks(game.you, spirit) > 0 and game:stacks(target, hex) == 0 end,
    on_use = { damage(1) }, while_used = { effects = { [id .. "ing"] = true } },
  }
end
haunts("debug_haunt_with_wolf", "Haunt With Wolf", "debug_wolf", "debug_haunt_wolf")
haunts("debug_haunt_with_bear", "Haunt With Bear", "debug_bear", "debug_haunt_bear")

effect {
  id = "debug_copying", name = "Copying", text = "copy a Wolf's hex onto it", signs = { "held > hurt" },
  on_attack = function(game, me, attack)
    if attack.target and game:enemy_stacks("debug_haunt_wolf") > 0 and game:stacks(attack.target, "debug_haunt_wolf") == 0 then
      game:apply(attack.target, "debug_haunt_wolf_copy", 1)
    end
  end,
}
card {
  id = "debug_copy_hex", name = "Copy Hex", cost = "1-6", description = "Deal {damage}. Copy a Wolf's hex onto it.",
  on_use = { damage(1) }, while_used = { effects = { debug_copying = true } },
}

-- Pulling a hex back ends it, and does its last part for each level. The spirit's ready at once.
local function pull(game, target, hex, spirit)
  if game:call_back(target, hex) > 0 then game:apply(game.you, spirit, 1) end
end
effect {
  id = "debug_pulling", name = "Pulling", text = "every spirit haunting it comes back to you", signs = { "later > held" },
  on_attack = function(game, me, attack)
    if not attack.target then return end
    pull(game, attack.target, "debug_haunt_bear", "debug_bear")
    pull(game, attack.target, "debug_haunt_wolf", "debug_wolf") -- last, because it can defeat them
  end,
}
card {
  id = "debug_pull_back", name = "Pull Back", cost = "1-6", description = "Deal {damage}. Every spirit haunting it comes back.",
  on_use = { damage(1) }, while_used = { effects = { debug_pulling = true } },
}

-- Feeding raises every hex on an enemy by a level. It can't be aimed at an enemy with nothing left to raise. What it
-- costs depends on the highest level on them.
local dearer_at_1, dearer_at_2 = 1, 3

local function highest(game, target)
  local wolf = math.max(game:stacks(target, "debug_haunt_wolf_copy"), game:stacks(target, "debug_haunt_wolf"))
  return math.max(wolf, game:stacks(target, "debug_haunt_bear"))
end
local function dearer(level)
  if level == 0 then return 0 end
  if level == 1 then return dearer_at_1 end
  return dearer_at_2
end
local function can_rise(game, target, hex)
  local level = game:stacks(target, hex)
  return level > 0 and level < 3
end
local function raise(game, target, hex)
  if can_rise(game, target, hex) then game:apply(target, hex, 1) end
end
effect {
  id = "debug_dearer", name = "Dearer", text = "it costs more, depending on the level of the hexes on it", signs = { "held > +1 die or +3 die" },
  before_cost = function(game, me, card) return card.target and -dearer(highest(game, card.target)) or 0 end,
}
card {
  id = "debug_feed", name = "Feed", cost = "1-6", role = "neutral", targeted = true,
  text = "every hex on it goes up a level", signs = { "held > +1 held" },
  can_target = function(game, target)
    return can_rise(game, target, "debug_haunt_wolf") or can_rise(game, target, "debug_haunt_wolf_copy")
      or can_rise(game, target, "debug_haunt_bear")
  end,
  on_use = function(game, target)
    raise(game, target, "debug_haunt_wolf_copy")
    raise(game, target, "debug_haunt_bear")
    raise(game, target, "debug_haunt_wolf")
  end,
  while_used = { effects = { debug_dearer = true } },
}

-- Setting a hex off does every turn it has left, all at once. Each time it goes off it loses a level, as usual, so it
-- ends, and its spirit goes home to rest. What it does as it comes home is for the level
-- it had before this, so this returns what's still owed.
local function use_up(game, target, hex, home)
  local level, whole, last = game:stacks(target, hex), game:effect_tag_strength(target, home), 0
  for _ = 1, level + 1 do -- 1 more, for a hex that has just landed
    local now = game:stacks(target, hex)
    if now > 0 then
      last = now
      game:go_off(target, hex)
    end
  end
  if last == level then return 0 end
  return whole / level * (level - last)
end
card {
  id = "debug_set_off", name = "Set Off", cost = "1-6", role = "neutral", targeted = true,
  text = "every hex on it does all its turns now", signs = { "held > hurt" },
  can_target = function(game, target)
    return game:stacks(target, "debug_haunt_wolf") + game:stacks(target, "debug_haunt_wolf_copy") + game:stacks(target, "debug_haunt_bear") > 0
  end,
  on_use = function(game, target)
    local block = use_up(game, target, "debug_haunt_bear", "debug_bear_home")
    if block > 0 then game:gain_block(block) end
    use_up(game, target, "debug_haunt_wolf_copy", "debug_wolf_home")
    local howl = use_up(game, target, "debug_haunt_wolf", "debug_wolf_home")
    if howl > 0 then game:apply(game.you, "debug_howl", howl) end
  end,
}

-- It hits harder for each Bleeding on whoever it lands on, and doesn't use the Bleeding up.
effect {
  id = "debug_smelling_blood", name = "Smelling Blood", text = "1 more damage for each Bleeding on the target", signs = { "hurt > +1 damage" },
  before_blow = function(game, me, hit) return game:stacks(hit.target, "bleeding") end,
}
card {
  id = "debug_smell_blood", name = "Smell Blood", cost = "1-6", description = "Deal {damage}, and 1 more for each Bleeding on it.",
  on_use = { damage(2) }, while_used = { effects = { debug_smelling_blood = true } },
}

-- Rousing wakes every spirit that's resting, and calls 1 more of each.
local function rouse(game, spirit) game:apply(game.you, spirit, 1 + game:spend_all(game.you, spirit .. "_back")) end
effect {
  id = "debug_rousing", name = "Rousing", text = "wake every resting spirit, and call 1 more of each", signs = { "+1 held" },
  on_play = function(game)
    rouse(game, "debug_bear")
    rouse(game, "debug_wolf")
  end,
}
card {
  id = "debug_rouse", name = "Rouse", cost = "1-6", description = "Gain {block}. Wake every resting spirit, and call 1 more of each.",
  on_use = { block(1) }, while_used = { effects = { debug_rousing = true } },
}
