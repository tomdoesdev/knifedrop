-- Spirits that go dormant, to play and to test with. docs/shaman.md says what they're for, and the real ones are in
-- assets/content/classes/shaman. spirits.lua has the spirits themselves, and an older version of the hexes.
-- Only tests and scenarios load this file. All names and numbers are examples.
--
-- You start with one of each spirit. Sending one to haunt an enemy leaves it dormant, until the hex ends or a card
-- wakes it.

class {
  id = "debug_dormant", name = "Debug Dormant", text = "Your spirits go dormant when you send them away",
  always = {
    effects = { debug_link_bear = true, debug_link_wolf = true, debug_link_hawk = true, debug_first_spirits = true },
  },
  deck = {
    "debug_send_bear", "debug_send_bear", "debug_send_wolf", "debug_send_wolf", "debug_send_hawk", "debug_send_hawk",
    "debug_wake", "debug_wake", "debug_recall", "debug_unleash", "debug_block", "debug_block",
  },
}

adventurer {
  id = "debug_sleeper", name = "Debug Sleeper", class = "debug_dormant", recovery = 2, slots = 0, passive = "No passive",
  ability = { name = "Debug fingers", description = "Draw a bonus card.", on_use = { draw_bonus(1) } },
}

effect {
  id = "debug_first_spirits", name = "First Spirits", text = "start each fight with a Bear, a Wolf and a Hawk",
  signs = { "start > 1 held" },
  on_fight_start = { gain("debug_bear"), gain("debug_wolf"), gain("debug_hawk") },
}

-- A hex's stacks are how strong it is, and a card can add to them. So how many spirits are in it is counted apart, by
-- something the player never sees. Only those come home.
aura { id = "debug_bear_inside", name = "Bears Inside", hidden = true, max_stacks = 6 }
aura { id = "debug_wolf_inside", name = "Wolves Inside", hidden = true, max_stacks = 6 }
aura { id = "debug_hawk_inside", name = "Hawks Inside", hidden = true, max_stacks = 6 }

local function let_out(game, enemy, spirit) return game:spend_all(enemy, spirit .. "_inside") end

-- A hex that ends by itself sends its spirits home. If time ended it, your turn is already starting, so they come
-- straight back. Otherwise it's still the enemy's turn, so they come back as yours starts.
local function come_home(game, me, aura, spirit)
  if aura.why == "time" then
    game:apply(game.you, spirit, let_out(game, me, spirit))
  elseif aura.why == "cured" then
    game:apply(game.you, spirit .. "_back", let_out(game, me, spirit))
  end
end

local function homeward(id, name, spirit)
  effect {
    id = id, name = name, bad = true, signs = { "later > held" },
    text = "when it ends, you get the spirits back",
    after_removed = function(game, me, aura) come_home(game, me, aura, spirit) end,
    on_death = function(game, me, aura)
      local id = aura.aimed_card == "debug_recall" and spirit or spirit .. "_back"
      game:apply(game.you, id, let_out(game, me, spirit))
    end,
  }
end

homeward("debug_bear_home", "Bear Goes Home", "debug_bear")
homeward("debug_wolf_home", "Wolf Goes Home", "debug_wolf")
homeward("debug_hawk_home", "Hawk Goes Home", "debug_hawk")

effect {
  id = "debug_crushed", name = "Crushed", bad = true, text = "it takes {n} damage after its next attack",
  on_swing = { hurt(n), cure("debug_crushed") },
}
aura {
  id = "debug_sent_bear", name = "Sent Bear", max_stacks = 6,
  effects = { debug_squeezed = 8, debug_crushed = 8, debug_gripped_called = 3, debug_bear_home = true },
}
aura {
  id = "debug_sent_wolf", name = "Sent Wolf", max_stacks = 6, lasts = 2,
  effects = { debug_bites = 5, debug_bitten_called = 4, debug_wolf_home = true },
}
effect {
  id = "debug_distracted", name = "Distracted", bad = true, text = "this ends after its next attack",
  signs = { "later > no held" }, on_swing = { cure("debug_distracted") },
}
aura {
  id = "debug_sent_hawk", name = "Sent Hawk", max_stacks = 6,
  effects = { debug_squeezed = 4, debug_distracted = true, debug_hawk_home = true },
}

-- What a Hawk leaves behind when it spreads a hex. They're weaker, and they have no spirit to send home.
effect {
  id = "debug_scratched", name = "Scratched", bad = true, text = "it takes {n} damage after its next attack",
  on_swing = { hurt(n), cure("debug_scratched") },
}
aura { id = "debug_bear_echo", name = "Bear Echo", max_stacks = 6, effects = { debug_squeezed = 4, debug_scratched = 4 } }
aura { id = "debug_wolf_echo", name = "Wolf Echo", max_stacks = 6, lasts = 2, effects = { debug_bites = 3 } }

local function spread(game, target, hex, echo, hawks)
  local there = game:enemy_stacks(hex)
  if there == 0 or game:stacks(target, hex) > 0 then return end
  if there > hawks then there = hawks end
  game:apply(target, echo, there)
end

local function sends(id, name, spirit, hex, text, also)
  effect {
    id = id .. "ing", name = name, text = text, signs = { "held > hurt" },
    lights_up = function(game) return game:stacks(game.you, spirit) > 0 end,
    on_attack = function(game, me, attack)
      local count = game:stacks(game.you, spirit)
      if not attack.target or count == 0 then return end
      if also then also(game, attack.target, count) end
      game:apply(attack.target, hex, count)
      game:apply(attack.target, spirit .. "_inside", count)
    end,
    on_play = function(game) game:spend_all(game.you, spirit) end,
  }
  card {
    id = id, name = name, cost = 1, description = "Deal {damage}. Send every spirit of a kind to haunt it.",
    on_use = { damage(1) }, while_used = { effects = { [id .. "ing"] = true } },
  }
end

sends("debug_send_bear", "Send Bear", "debug_bear", "debug_sent_bear", "send every Bear to haunt it")
sends("debug_send_wolf", "Send Wolf", "debug_wolf", "debug_sent_wolf", "send every Wolf to haunt it")
sends("debug_send_hawk", "Send Hawk", "debug_hawk", "debug_sent_hawk", "send every Hawk to haunt it, and copy other hexes onto it",
  function(game, target, hawks)
    spread(game, target, "debug_sent_bear", "debug_bear_echo", hawks)
    spread(game, target, "debug_sent_wolf", "debug_wolf_echo", hawks)
  end)

-- It only wakes the kinds you have none of, so it can't make a spirit that's with you any stronger.
local function wake(game, spirit)
  if game:stacks(game.you, spirit) == 0 then game:apply(game.you, spirit, 1) end
end
effect {
  id = "debug_waking", name = "Waking", text = "wake every dormant spirit", signs = { "held" },
  on_play = function(game)
    wake(game, "debug_bear")
    wake(game, "debug_wolf")
    wake(game, "debug_hawk")
  end,
}
card {
  id = "debug_wake", name = "Wake", cost = 1, description = "Gain {block}. Wake every dormant spirit.",
  on_use = { block(1) }, while_used = { effects = { debug_waking = true } },
}

local function recall(game, target, hex, spirit)
  local count = let_out(game, target, spirit) -- first, because calling it back can defeat them
  if game:call_back(target, hex) > 0 then game:apply(game.you, spirit, count) end
end
effect {
  id = "debug_recalling", name = "Recalling", text = "every spirit haunting it comes back to you", signs = { "later > held" },
  on_attack = function(game, me, attack)
    if not attack.target then return end
    recall(game, attack.target, "debug_sent_bear", "debug_bear")
    recall(game, attack.target, "debug_sent_hawk", "debug_hawk")
    recall(game, attack.target, "debug_sent_wolf", "debug_wolf") -- last, because it can defeat them
  end,
}
card {
  id = "debug_recall", name = "Recall", cost = 1, description = "Deal {damage}. Every spirit haunting it comes back.",
  on_use = { damage(1) }, while_used = { effects = { debug_recalling = true } },
}

-- Unleashing tires a spirit out. It comes back next turn, but only as one, however many there were.
effect {
  id = "debug_unleashing", name = "Unleashing", text = "spend every Wolf to deal 5 more damage for each", signs = { "held > +5 damage" },
  before_attack = function(game) return 5 * game:stacks(game.you, "debug_wolf") end,
  on_play = function(game)
    if game:spend_all(game.you, "debug_wolf") > 0 then game:apply(game.you, "debug_wolf_back", 1) end
  end,
}
card {
  id = "debug_unleash", name = "Unleash", cost = 1, description = "Deal {damage}. Spend every Wolf to add 5 each.",
  on_use = { damage(1) }, while_used = { effects = { debug_unleashing = true } },
}

-- Channelling makes every hex on an enemy 1 stronger. One that's already as strong as it gets does its call back part
-- instead, and stays. It costs 1 more for each time you've played it this turn.
local function channel(game, target, hex)
  local count = game:stacks(target, hex)
  if count >= 3 then
    game:as_if_called_back(target, hex)
  elseif count > 0 then
    game:apply(target, hex, 1)
  end
end
effect {
  id = "debug_channelling", name = "Channelling", text = "every hex on it gets 1 stronger, up to 3", signs = { "held > +1 held or 3 held > hurt" },
  on_attack = function(game, me, attack)
    if not attack.target then return end
    channel(game, attack.target, "debug_bear_echo")
    channel(game, attack.target, "debug_wolf_echo")
    channel(game, attack.target, "debug_sent_bear")
    channel(game, attack.target, "debug_sent_hawk")
    channel(game, attack.target, "debug_sent_wolf") -- last, because it can defeat them
  end,
  on_play = { gain("debug_channelled", 1, 1) },
}
aura { id = "debug_channelled", name = "Channelled", hidden = true, max_stacks = 99, lasts = 1 }
effect {
  id = "debug_climbing", name = "Climbing", text = "it costs 1 more for each time you've played it this turn",
  signs = { "card > +1 exertion" },
  rule = { when = "before_cost", action = "surcharge", value = "stacks:you:debug_channelled", times = 1, divide = 1, cap = 9 },
}
card {
  id = "debug_channel", name = "Channel", cost = 0, description = "Deal {damage}. Every hex on it gets 1 stronger.",
  on_use = { damage(1) }, while_used = { effects = { debug_channelling = true, debug_climbing = 1 } },
}
