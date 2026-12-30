-- The cards that send your spirits to haunt an enemy, and the ones that call them back or make them stronger. All names
-- and numbers are examples.
--
-- A hex's stacks are its level, from 1 to 3. It goes off as it lands, and again as each of your turns starts. A higher
-- level does more, and raising one does the extra at once. After each turn's, it loses a level. At 0 it's over, and its spirit comes home dormant: it's ready a
-- turn later.
--
-- A hex never ends on its first turn. So one that lands at level 1 goes off 3 times: as it lands, and on your next 2 turns.
-- The hidden auras called _new mark one that has just landed.
--
-- Every hex holds 1 spirit. Channel Spirits is the only way to raise its level. An enemy can have a hex of every kind at
-- once, but you can't use a hex card on somebody who already has that hex. A Hawk's copy doesn't get in the way.
--
-- A hex has two parts: what it does when it goes off, and what it does if you call it back. Both are for each level.
--
-- Each one is written out in full, so that the card builder can show its numbers and change them. In an aura's
-- effects, the number is how much it does for each level. The cards read it from there, so only change it there:
-- {gripped.saps} is how strong saps is in the aura gripped.

local first_level = 1   -- where a hex starts
local full_strength = 3 -- the highest level. It's max_stacks in each hex too

-- You need one of its spirits with you to play a hex card, and they can't have that hex already.
local function can_haunt(game, target, spirit, hexed)
  return game:stacks(game.you, spirit) > 0 and game:stacks(target, hexed) == 0
end

-- What a hex card does: it sends 1 spirit to haunt whoever it's aimed at. If you overexert, the second time finds the hex
-- there already, so it doesn't send another.
local function haunt(game, attack, spirit, hexed)
  if attack.target and game:stacks(attack.target, hexed) == 0 and game:stacks(game.you, spirit) > 0 then
    game:spend(game.you, spirit, 1)
    game:apply(attack.target, hexed, first_level)
  end
end

-- Each hex gets one of these as it lands, so that it can't end on its first turn. It clears itself after that turn, even
-- if you called the hex back first.
aura { id = "gripped_new", name = "New Bear’s Grip", hidden = true, lasts = 1 }
aura { id = "bitten_new", name = "New Wolf at the Door", hidden = true, lasts = 1 }
aura { id = "shadowed_new", name = "New Hawk’s Shadow", hidden = true, lasts = 1 }

-- Is this the hex's last turn?
local function is_ending(game, me, hexed)
  return game:stacks(me, hexed) == 1 and game:stacks(me, hexed .. "_new") == 0
end

-- It loses a level. If this was its last turn, its spirit goes home to rest.
local function wear_off(game, me, hexed, spirit)
  local ending = is_ending(game, me, hexed)
  game:spend_all(me, hexed .. "_new")
  if ending or game:stacks(me, hexed) > 1 then game:spend(me, hexed, 1) end
  if ending then game:apply(game.you, spirit .. "_tired", 1) end
end

-- If the enemy dies, the spirit's ready as your next turn starts. If it came home at once, the card that defeated them
-- could use it again for nothing. Only Spirit Recall brings it straight back.
local function escape(game, aura, spirit)
  game:apply(game.you, aura.aimed_card == "call_back" and spirit or spirit .. "_back", 1)
end

-- Bear's Grip: it keeps you safe. The enemy hits softly, and you get a little block.

-- How much it does at levels 1, 2 and 3. The words and signs below say these numbers too, and so does the card.
local function weakens(level)
  if level == 1 then return 6 end
  if level == 2 then return 10 end
  return 16
end
local function guards(level)
  if level == 1 then return 3 end
  if level == 2 then return 5 end
  return 8
end

-- on_raised is when Channel Spirits raises its level. The hex has already gone off this turn, so this only adds what the
-- new level does on top of the old one. aura.size is the level now, and aura.stacks is how many of those are new.
--
-- on_turn gives 2 turns, because the first ends as this turn starts, right after the hex goes off. So you get 1.
effect {
  id = "saps", name = "Saps", bad = true, signs = { "each_turn > -6 damage or -10 damage or -16 damage" },
  text = "it gets Weaken 6, 10 or 16 now, and each turn, depending on the level",
  on_applied = function(game, me, aura) game:apply(me, "weaken", weakens(aura.amount), 1) end,
  on_raised = function(game, me, aura) game:apply(me, "weaken", weakens(aura.size) - weakens(aura.size - aura.stacks), 1) end,
  on_turn = function(game, me, aura) game:apply(me, "weaken", weakens(aura.amount), 2) end,
}
effect {
  id = "stands_guard", name = "Stands Guard", bad = true, signs = { "each_turn > 3 block or 5 block or 8 block" },
  text = "you gain 3, 5 or 8 block now, and each turn, depending on the level",
  on_applied = function(game, me, aura) game:gain_block(guards(aura.amount)) end,
  on_raised = function(game, me, aura) game:gain_block(guards(aura.size) - guards(aura.size - aura.stacks)) end,
  on_turn = function(game, me, aura) game:gain_block(guards(aura.amount)) end,
}
effect {
  id = "gripped_called", name = "Bear’s Grip Called Back", bad = true, signs = { "held > n block" },
  text = "if you call it back, you gain {n} block",
  on_called_back = { block(n) },
}
-- Every spirit does something for you as it comes home by itself, for the level its hex has then. Bears block, Wolves howl
-- and Hawks draw. Calling one back does the hex's recall part instead. The tag is how Feeding Frenzy finds the number.
effect {
  id = "gripped_home", name = "Bear’s Welcome", bad = true, tags = { "bear_home" }, signs = { "later > n block" },
  text = "when the Bear comes home, you gain {n} block",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "gripped") then game:gain_block(aura.amount) end
  end,
  on_death = function(game, me, aura) game:gain_block(aura.amount) end,
}
effect {
  id = "gripped_fades", name = "Bear’s Grip Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "saps", "stands_guard", "gripped_home" },
  text = "it loses 1 level each turn, but it goes off on at least 3 turns, counting the one it lands on. Then the Bear comes home",
  on_applied = function(game, me) game:apply(me, "gripped_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "gripped", "bear") end,
  on_death = function(game, me, aura) escape(game, aura, "bear") end,
}
aura {
  id = "gripped", name = "Bear’s Grip", max_stacks = 3,
  effects = { saps = true, stands_guard = true, gripped_called = 8, gripped_home = 3, gripped_fades = true },
}
effect {
  id = "gripping", name = "Gripping", signs = { "held > each_turn -6 damage 3 block or -10 damage 5 block or -16 damage 8 block" },
  text = "send a Bear to haunt it. Now and each turn, it gets Weaken 6, 10 or 16, and you gain 3, 5 or 8 block",
  lights_up = function(game) return game:stacks(game.you, "bear") > 0 end,
  on_attack = function(game, me, attack) haunt(game, attack, "bear", "gripped") end,
}
card {
  id = "bears_grip", class = "shaman", name = "Bear’s Grip", cost = "1-6",
  description = "Weaken {weaken}. Send a {bear_spirit} for 3 turns. By level, each turn: Weaken 6, 10 or 16, block 3, 5 or 8. Home: {gripped.gripped_home} block. Recall: {gripped.gripped_called}.",
  can_target = function(game, target) return can_haunt(game, target, "bear", "gripped") end,
  on_use = { apply("weaken", 2) }, while_used = { effects = { gripping = true } },
}

-- Wolf at the Door: the enemy takes a lot of damage.

-- How much it does at levels 1, 2 and 3. The words and signs below say these numbers too, and so does the card.
local function bites(level)
  if level == 1 then return 6 end
  if level == 2 then return 9 end
  return 12
end

effect {
  id = "bites", name = "Bites", bad = true, signs = { "each_turn > 6 hurt or 9 hurt or 12 hurt" },
  text = "it takes 6, 9 or 12 damage now, and each turn, depending on the level",
  on_applied = function(game, me, aura) game:hurt(me, bites(aura.amount)) end,
  on_raised = function(game, me, aura) game:hurt(me, bites(aura.size) - bites(aura.size - aura.stacks)) end,
  on_turn = function(game, me, aura) game:hurt(me, bites(aura.amount)) end,
}
effect {
  id = "tears", name = "Tears", bad = true, text = "it gets Bleeding {n} now, and each turn",
  on_applied = { apply("bleeding", n) }, on_raised = { apply("bleeding", n) }, on_turn = { apply("bleeding", n) },
}
effect {
  id = "bitten_called", name = "Wolf at the Door Called Back", bad = true,
  text = "if you call it back, it takes {n} damage",
  on_called_back = { hurt(n) },
}
-- It lasts 2 turns, because the first ends as this turn starts, right after the Wolf comes home. If it comes home during
-- your turn, you get the rest of that turn as well.
aura { id = "howling", name = "Howl", max_stacks = 99, lasts = 2, effects = { fierce = 1 } }
effect {
  id = "bitten_home", name = "Wolf’s Welcome", bad = true, tags = { "wolf_home" }, signs = { "later > +n damage" },
  text = "when the Wolf comes home, your hits do {n} more damage until your next turn ends",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "bitten") then game:apply(game.you, "howling", aura.amount) end
  end,
  on_death = function(game, me, aura) game:apply(game.you, "howling", aura.amount) end,
}
effect {
  id = "bitten_fades", name = "Wolf at the Door Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "bites", "tears", "bitten_home" },
  text = "it loses 1 level each turn, but it goes off on at least 3 turns, counting the one it lands on. Then the Wolf comes home",
  on_applied = function(game, me) game:apply(me, "bitten_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "bitten", "wolf") end,
  on_death = function(game, me, aura) escape(game, aura, "wolf") end,
}
aura {
  id = "bitten", name = "Wolf at the Door", max_stacks = 3,
  effects = { bites = true, tears = 1, bitten_called = 8, bitten_home = 2, bitten_fades = true },
}
effect {
  id = "stalking", name = "Stalking", signs = { "held > each_turn 6 hurt or 9 hurt or 12 hurt {bitten.tears} later hurt" },
  text = "send a Wolf to haunt it: now and each turn, it takes 6, 9 or 12 damage, and gets Bleeding {bitten.tears} for each level",
  lights_up = function(game) return game:stacks(game.you, "wolf") > 0 end,
  on_attack = function(game, me, attack) haunt(game, attack, "wolf", "bitten") end,
}
card {
  id = "wolf_at_the_door", class = "shaman", name = "Wolf at the Door", cost = "1-6",
  description = "Bleeding {bleeding}. Send a Wolf. For 3 turns, by level: 6, 9 or 12 damage, Bleeding 1 to 3. Home: Fierce {bitten.bitten_home}. Recall: {bitten.bitten_called}.",
  can_target = function(game, target) return can_haunt(game, target, "wolf", "bitten") end,
  on_use = { apply("bleeding", 6) }, while_used = { effects = { stalking = true } },
}

-- Hawk's Shadow: Hawks support the other two. The enemy hits a little softer for as long as it's haunted, and any Bear
-- and Wolf hexes on somebody else spread to it.

effect {
  id = "overshadowed", name = "Overshadowed", bad = true, text = "its attacks do {n} less damage",
  adds = "damage_lost",
}
effect {
  id = "shadowed_called", name = "Hawk’s Shadow Called Back", bad = true, signs = { "held > n no step" },
  text = "if you call it back, it gets Immobilized {n}",
  on_called_back = function(game, me, aura) for _ = 1, aura.amount do game:apply(me, "immobilized") end end,
}
effect {
  id = "shadowed_home", name = "Hawk’s Welcome", bad = true, tags = { "hawk_home" }, signs = { "later > n draw" },
  text = "when the Hawk comes home, you draw {n}",
  on_turn = function(game, me, aura)
    if is_ending(game, me, "shadowed") then game:draw(aura.amount) end
  end,
  on_death = function(game, me, aura) game:draw(aura.amount) end,
}
effect {
  id = "shadowed_fades", name = "Hawk’s Shadow Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "shadowed_home" },
  text = "it loses 1 level each turn, but it goes off on at least 3 turns, counting the one it lands on. Then the Hawk comes home",
  on_applied = function(game, me) game:apply(me, "shadowed_new", 1) end,
  on_turn = function(game, me) wear_off(game, me, "shadowed", "hawk") end,
  on_death = function(game, me, aura) escape(game, aura, "hawk") end,
}
aura {
  id = "shadowed", name = "Hawk’s Shadow", max_stacks = 3,
  effects = { overshadowed = 4, shadowed_called = 1, shadowed_home = 1, shadowed_fades = true },
}

-- The copies. Each starts at level 1, and does the same each turn as the hex it came from. It wears off a turn sooner,
-- because it can end on its first turn. It has no spirit to send home, and you can't call it back.
effect {
  id = "gripped_copy_fades", name = "Bear’s Echo Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "saps", "stands_guard" },
  text = "it loses 1 level each turn", on_turn = function(game, me) game:spend(me, "gripped_copy", 1) end,
}
aura {
  id = "gripped_copy", name = "Bear’s Echo", max_stacks = 3,
  effects = { saps = true, stands_guard = true, gripped_copy_fades = true },
}
effect {
  id = "bitten_copy_fades", name = "Wolf’s Echo Fades", bad = true, signs = { "each_turn > -1 held" }, after = { "bites", "tears" },
  text = "it loses 1 level each turn", on_turn = function(game, me) game:spend(me, "bitten_copy", 1) end,
}
aura {
  id = "bitten_copy", name = "Wolf’s Echo", max_stacks = 3,
  effects = { bites = true, tears = 1, bitten_copy_fades = true },
}

local function spread(game, target, hexed, copy)
  if game:enemy_stacks(hexed) > 0 and game:stacks(target, hexed) == 0 and game:stacks(target, copy) == 0 then
    game:apply(target, copy, 1)
  end
end

effect {
  id = "shadowing", name = "Shadowing", signs = { "held > -{shadowed.overshadowed} damage" },
  text = "send a Hawk to haunt it: its attacks do {shadowed.overshadowed} less damage for each level. Bear and Wolf hexes on other enemies spread to it",
  lights_up = function(game) return game:stacks(game.you, "hawk") > 0 end,
  on_attack = function(game, me, attack)
    if attack.target and game:stacks(game.you, "hawk") > 0 then
      spread(game, attack.target, "gripped", "gripped_copy")
      spread(game, attack.target, "bitten", "bitten_copy")
    end
    haunt(game, attack, "hawk", "shadowed")
  end,
}
card {
  id = "hawks_shadow", class = "shaman", name = "Hawk’s Shadow", cost = "1-6",
  description = "Vulnerability {vulnerability}. Send a Hawk for 3 turns. Copy your other hexes to it. Per level: its hits do {shadowed.overshadowed} less. Home: draw {shadowed.shadowed_home}.",
  can_target = function(game, target) return can_haunt(game, target, "hawk", "shadowed") end,
  on_use = { apply("vulnerability", 2, "hit") }, while_used = { effects = { shadowing = true } },
}

-- Spirit Recall ends every hex on an enemy. Each does its second part, for each level it still has. The spirits come back
-- at once, so you can use them again this turn.
local function call_back(game, target, hexed, spirit)
  if game:call_back(target, hexed) > 0 then game:apply(game.you, spirit, 1) end
end

effect {
  id = "calling_back", name = "Calling Back", signs = { "later > held" },
  text = "every spirit haunting it comes back to you, and each hex does its recall part",
  lights_up = function(game)
    return game:enemy_stacks("gripped") + game:enemy_stacks("bitten") + game:enemy_stacks("shadowed") > 0
  end,
  on_attack = function(game, me, attack)
    if attack.target then
      call_back(game, attack.target, "gripped", "bear")
      call_back(game, attack.target, "shadowed", "hawk")
      call_back(game, attack.target, "bitten", "wolf") -- last, because it can defeat them
    end
  end,
}
card {
  id = "call_back", class = "shaman", name = "Spirit Recall", cost = "1-6",
  description = "Deal {damage}. Every spirit haunting it comes back to you, and its hex does its Recall part.",
  on_use = { damage(5) }, while_used = { effects = { calling_back = true } },
}

local function can_rise(game, target, hexed)
  local level = game:stacks(target, hexed)
  return level > 0 and level < full_strength
end

local function raise(game, target, hexed)
  if can_rise(game, target, hexed) then game:apply(target, hexed, 1) end
end

-- Channel Spirits raises every hex on an enemy by 1 level, copies too. Each does what the new level adds at once. You can't aim it at an enemy with nothing to raise.

-- How much more than the card's own cost it is, for the highest level on whoever you aim it at.
local more_at_1, more_at_2 = 0, 1

local function highest_level(game, target)
  local bear = math.max(game:stacks(target, "gripped"), game:stacks(target, "gripped_copy"))
  local wolf = math.max(game:stacks(target, "bitten"), game:stacks(target, "bitten_copy"))
  return math.max(math.max(bear, wolf), game:stacks(target, "shadowed"))
end

effect {
  id = "deepening", name = "Deepening", signs = { "held > +" .. more_at_2 .. " die" },
  text = "it takes a die that shows " .. more_at_2 .. " more if one of its hexes has already gone up a level",
  before_cost = function(game, me, card)
    if card.target and highest_level(game, card.target) > 1 then return -more_at_2 end
    return -more_at_1
  end,
}
card {
  id = "spirit_bolt", name = "Channel Spirits", cost = "1-6", role = "neutral", targeted = true,
  description = "Every hex on it goes up 1 level, and does the extra now. Takes a die 1 higher if one is already above level 1.",
  text = "every hex on it goes up 1 level, and does what the new level adds now", signs = { "held > +1 held" },
  can_target = function(game, target)
    return can_rise(game, target, "gripped") or can_rise(game, target, "bitten") or can_rise(game, target, "shadowed")
      or can_rise(game, target, "gripped_copy") or can_rise(game, target, "bitten_copy")
  end,
  on_use = function(game, target)
    raise(game, target, "gripped")
    raise(game, target, "gripped_copy")
    raise(game, target, "shadowed")
    raise(game, target, "bitten_copy")
    raise(game, target, "bitten") -- last, because it can defeat them
  end,
  while_used = { effects = { deepening = true } },
  suits = 2,
  stars = { { cost = "free" } },
}

-- Feeding Frenzy does every turn that a hex has left, all at once. A level 3 hex does 3 levels, then 2, then 1. Then it's
-- over, and its spirit comes home to rest, the same as if it had worn off. Hawk's Shadow does nothing each turn, so this leaves
-- it where it is.
--
-- A spirit that comes home this way counts as the level it had when you used the card. The hex only sees the level it's at
-- as it ends, so this returns what's still owed for the others.
local function use_up(game, target, hexed, home)
  local level, whole, last = game:stacks(target, hexed), game:effect_tag_strength(target, home), 0
  for _ = 1, level + 1 do -- 1 more, for a hex that has just landed
    local now = game:stacks(target, hexed)
    if now > 0 then -- it's 0 if they've been defeated
      last = now
      game:go_off(target, hexed)
    end
  end
  if last == level then return 0 end
  return whole / level * (level - last)
end
card {
  id = "feeding_frenzy", class = "shaman", name = "Feeding Frenzy", cost = "1-6", role = "offensive", targeted = true,
  description = "Use on an enemy with a Bear or Wolf hex. Each one does all its turns now. Then it ends.",
  text = "every Bear and Wolf hex on it does all the turns it has left now, and then ends", signs = { "held > each_turn hurt" },
  can_target = function(game, target)
    return game:stacks(target, "gripped") + game:stacks(target, "bitten")
      + game:stacks(target, "gripped_copy") + game:stacks(target, "bitten_copy") > 0
  end,
  on_use = function(game, target)
    local block = use_up(game, target, "gripped", "bear_home")
    if block > 0 then game:gain_block(block) end
    use_up(game, target, "gripped_copy", "bear_home")
    use_up(game, target, "bitten_copy", "wolf_home")
    local howl = use_up(game, target, "bitten", "wolf_home") -- last, because it can defeat them
    if howl > 0 then game:apply(game.you, "howling", howl) end
  end,
}
