-- How you move when nothing else says so, and for the cards everyone can have.
-- "How you move" in docs/look/building.md explains every word here.

clip { id = "idle", steps = { { "breathe", 1000 }, { "idle", 1000 } } }
clip { id = "tired", steps = { { "tired", 700 }, { "breathe", 700 } } }
clip { id = "walk", steps = { { "step", 190 }, { "idle", 190 } } }
clip { id = "block", steps = { { "block", 80, "hit" }, { "block", 320 }, { "idle", 200 } } }
clip { id = "dodge", steps = { { "lean", 90, "hit" }, { "lean", 240 }, { "idle", 220 } } }
clip { id = "rest", steps = { { "rest", 260, "hit" }, { "rest", 280 }, { "idle", 260 } } }
clip { id = "hurt", steps = { { "hurt", 60, "hit" }, { "hurt", 160 }, { "idle", 280 } } }
clip { id = "die", steps = { { "hurt", 90, "hit" }, { "fall", 420 }, { "fall", 900 } } }
clip { id = "reach", steps = { { "reach", 170, "hit" }, { "reach", 260 }, { "idle", 220 } } }

-- Any attack punches, unless its card is listed somewhere.
clip {
  id = "punch", finisher = "haymaker",
  steps = { { "wind_up", 130 }, { "wind_up", 40 }, { "punch", 70, "hit" }, { "punch", 150 }, { "idle", 230 } },
}
clip {
  id = "kick", finisher = "high_kick",
  steps = { { "wind_up", 130 }, { "wind_up", 40 }, { "kick", 70, "hit" }, { "kick", 150 }, { "idle", 230 } },
}
clip {
  id = "butt", finisher = "close_up",
  steps = { { "wind_up", 130 }, { "wind_up", 40 }, { "butt", 70, "hit" }, { "butt", 150 }, { "idle", 230 } },
}

moves { cards = { "roundhouse", "wide_kick", "trip", "kick_dirt" }, swings = { "kick" } }
moves { cards = { "headbutt" }, swings = { "butt" } }
moves { cards = { "feint" }, swings = { "reach" } }
moves { cards = { "breather", "steady_breath", "quick_thinking" }, swings = { "rest" } }

-- The finishers. Each is a blow that kills someone, seen from closer up. "last" is the one
-- that ends the fight, so it's closer. "uber" is for whoever's in ubers.lua.

-- It has no swing, so you keep the one you were doing.
finisher {
  id = "close_up", zoom = 1.25, speed = .3, early = 40, slow_for = 700, throws = 60,
  last = { zoom = 1.6, slow_for = 1100, throws = 110 },
  uber = { zoom = 1.5, slow_for = 500, throws = 260, lifts = 130, dims = .5, tears = 300, lingers = 900 },
}

finisher {
  id = "haymaker", swing = "haymaker", zoom = 1.25, speed = .3, early = 40, slow_for = 700, throws = 80,
  last = { zoom = 1.6, slow_for = 1100, throws = 140 },
  uber = { swing = "meteor", zoom = 1.5, slow_for = 500, throws = 240, lifts = 120, dims = .5, tears = 300, lingers = 900 },
}
clip { id = "haymaker", sound = "punch", steps = { { "coil", 150 }, { "coil", 40 }, { "haymaker", 60, "hit" }, { "haymaker", 260 }, { "idle", 230 } } }
pose {
  id = "coil",
  bodies = {
    marta = { hips = { -26, 9 }, chest = -24, head = 15, arm_a = -19, fist_a = 3, arm_b = 92, fist_b = -20, thigh_a = 24, shin_a = -36, thigh_b = -8, shin_b = 26, scarf = 6 },
    pip = { hips = { -24, 9 }, chest = -19, head = 13, staff = -44, arm_a = 22, leg_a = 1.1, shin_a = 32.9, foot_a = -34, leg_b = -31.8, shin_b = 36.2, foot_b = -4.4 },
  },
}
pose {
  id = "haymaker",
  bodies = {
    marta = { hips = { 52, 14 }, chest = 25, head = -14, arm_a = 58, fist_a = -30, arm_b = -62, fist_b = 98, thigh_a = 43, shin_a = -14, thigh_b = -32, shin_b = 22, scarf = 46 },
    pip = { hips = { 50, 12 }, chest = 21, head = -12, staff = 62, arm_a = -28, leg_a = 28.8, shin_a = 1, foot_a = -29.8, leg_b = -29.2, shin_b = 3.9, foot_b = 25.2 },
  },
}

finisher {
  id = "high_kick", swing = "high_kick", zoom = 1.25, speed = .3, early = 40, slow_for = 700, throws = 90,
  last = { zoom = 1.6, slow_for = 1100, throws = 150 },
  uber = { swing = "flying_kick", zoom = 1.5, slow_for = 500, throws = 380, lifts = 120, dims = .5, tears = 300, lingers = 900 },
}
clip { id = "high_kick", sound = "kick", steps = { { "coil", 150 }, { "coil", 40 }, { "high_kick", 60, "hit" }, { "high_kick", 260 }, { "idle", 230 } } }
pose {
  id = "high_kick",
  bodies = {
    marta = { hips = { 62, -16 }, chest = -30, head = 16, arm_a = 59, fist_a = -3, arm_b = 40, fist_b = -7, thigh_a = 3, shin_a = -17, thigh_b = -101, shin_b = -31, scarf = 44 },
    pip = { hips = { 56, -14 }, chest = -24, head = 15, staff = 26, arm_a = 28, leg_a = 4, shin_a = 14, foot_a = 8, leg_b = -98 },
  },
}

-- What only an uber finisher gets.

-- Up in the air, and down on top of them.
clip { id = "meteor", sound = "punch", steps = { { "coil", 110 }, { "overhead", 130 }, { "meteor", 60, "hit" }, { "meteor", 260 }, { "kneel", 130 }, { "kneel", 280 }, { "idle", 220 } } }
pose {
  id = "overhead",
  bodies = {
    marta = { hips = { 20, -130 }, chest = -20, head = 12, arm_a = -47, fist_a = 63, arm_b = -184, fist_b = 127, thigh_a = -57, shin_a = 87, thigh_b = 3, shin_b = 43, scarf = 60 },
    pip = { hips = { 20, -120 }, chest = -18, head = 10, staff = -70, arm_a = -60, leg_a = -58, shin_a = 80, foot_a = 10, leg_b = 14, shin_b = 52, foot_b = 20 },
  },
}
pose {
  id = "meteor",
  bodies = {
    marta = { hips = { 96, 20 }, chest = 38, head = -16, arm_a = 91, fist_a = 75, arm_b = -22, fist_b = 109, thigh_a = 43, shin_a = -23, thigh_b = -39, shin_b = 43, scarf = 70 },
    pip = { hips = { 90, 16 }, chest = 28, head = -10, staff = -96, arm_a = -20, leg_a = 32.8, shin_a = 1, foot_a = -33.8, leg_b = -34.4, shin_b = 3.9, foot_b = 30.5 },
  },
}

clip { id = "flying_kick", sound = "kick", steps = { { "coil", 190 }, { "flying_kick", 90, "hit" }, { "flying_kick", 270 }, { "kneel", 130 }, { "kneel", 280 }, { "idle", 220 } } }
pose {
  id = "flying_kick",
  bodies = {
    marta = { hips = { 110, -70 }, chest = -34, head = 22, arm_a = 91, fist_a = 65, arm_b = 44, fist_b = 39, thigh_a = -57, shin_a = 97, thigh_b = -73, shin_b = -25, scarf = 50 },
    pip = { hips = { 100, -64 }, chest = -26, head = 18, staff = 30, arm_a = 30, leg_a = -34, shin_a = 104, foot_a = 20, leg_b = -96 },
  },
}

pose { -- back on the ground, with a fist on the floor
  id = "kneel",
  bodies = {
    marta = { hips = { 40, 46 }, chest = 26, head = 6, arm_a = 91, fist_a = 73, arm_b = 2, fist_b = 115, thigh_a = -77, shin_a = 63, thigh_b = 35, shin_b = 45, scarf = -20 },
    pip = { hips = { 36, 30 }, chest = 22, head = 12, staff = -22, arm_a = 10, leg_a = -2, shin_a = 78, foot_a = 74, leg_b = -62.1, shin_b = 72.8, foot_b = -10.7 },
  },
}
