-- How you move when nothing else says so, and for the cards everyone can have.
-- "How everyone moves" in docs/look/building.md explains every word here.

clip { id = "idle", steps = { { "breathe", 1000 }, { "idle", 1000 } } }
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

-- The poses for these.
pose {
  id = "idle",
  bodies = {
    marta = {},
    pip = {},
  },
}
pose {
  id = "breathe",
  bodies = {
    marta = { hips = { 0, 3 }, chest = 1.5, head = -1, arm_a = 4.96, fist_a = -0.43, arm_b = 3.69, fist_b = 0.58, scarf = 4 },
    pip = { hips = { 0, 3 }, chest = 1.4, head = -1, arm_a = 3, staff = -2, leg_a = -13.1, shin_a = 27.4, foot_a = -14.3, leg_b = -14.2, shin_b = 30.1, foot_b = -15.8 },
  },
}
pose {
  id = "step",
  bodies = {
    marta = { hips = { 6, 1 }, chest = 5, head = -3, arm_a = 32.96, fist_a = -3.43, arm_b = -18.31, fist_b = 12.58, thigh_a = -37.35, shin_a = 33.26, thigh_b = 49.16, shin_b = -11.28, scarf = 16 },
    pip = { hips = { 6, 1 }, chest = 5, head = -3, staff = 4, arm_a = 8, leg_a = -22, shin_a = 4, foot_a = 18, leg_b = 18, shin_b = 26, foot_b = -12 },
  },
}
pose {
  id = "block",
  bodies = {
    marta = { hips = { -8, 11 }, chest = 8, head = 9, arm_a = -39.04, fist_a = -3.43, arm_b = -40.31, fist_b = -21.42, thigh_a = 14.65, shin_a = -36.74, thigh_b = -14.84, shin_b = 30.72, scarf = -6 },
    pip = { hips = { -8, 9 }, chest = 6, head = 8, staff = 14, arm_a = -46, leg_a = -9.3, shin_a = 42.3, foot_a = -33, leg_b = -31.8, shin_b = 36.2, foot_b = -4.4 },
  },
}
pose {
  id = "lean",
  bodies = {
    marta = { hips = { -30, 14 }, chest = -24, head = 4, arm_a = 20.96, fist_a = -21.43, arm_b = 17.69, fist_b = -27.42, thigh_a = 30.65, shin_a = -56.74, thigh_b = -24.84, shin_b = 40.72, scarf = -30 },
    pip = { hips = { -32, 10 }, chest = -20, head = 4, staff = -8, arm_a = 10, leg_a = -4, shin_a = 40, foot_a = -36, leg_b = -28.7, shin_b = 13.9, foot_b = 14.8 },
  },
}
pose {
  id = "rest",
  bodies = {
    marta = { hips = { 0, 6 }, chest = -9, head = -14, arm_a = 38.96, fist_a = 82.57, arm_b = 27.69, fist_b = 88.58, scarf = -6 },
    pip = { hips = { 0, 4 }, chest = -7, head = -12, staff = 0, arm_a = 8, leg_a = -15.2, shin_a = 31.9, foot_a = -16.7, leg_b = -16.3, shin_b = 34.5, foot_b = -18.2 },
  },
}
pose {
  id = "hurt",
  bodies = {
    marta = { hips = { -24, 4 }, chest = -21, head = -15, arm_a = 58.96, fist_a = 38.57, arm_b = -12.31, fist_b = 58.58, thigh_a = 10.65, shin_a = -20.74, thigh_b = 7.16, shin_b = -21.28, scarf = -28 },
    pip = { hips = { -24, 4 }, chest = -20, head = -14, staff = -18, arm_a = 30, leg_a = -3.9, shin_a = 25.5, foot_a = -21.6, leg_b = -20.2, shin_b = 21.3, foot_b = -1.1 },
  },
}
pose {
  id = "fall",
  bodies = {
    marta = { hips = { -10, 60 }, chest = 30, head = 34, arm_a = 36.96, fist_a = 98.57, arm_b = 31.69, fist_b = 106.58, thigh_a = -27.35, shin_a = 97.26, thigh_b = -16.84, shin_b = 88.72, scarf = -40 },
    pip = { hips = { -10, 52 }, chest = 40, head = 30, staff = 30, arm_a = -20, leg_a = 6, shin_a = 84, foot_a = 70, leg_b = -6, shin_b = 92, foot_b = 70 },
  },
}
pose {
  id = "reach",
  bodies = {
    marta = { hips = { 14, 0 }, chest = 4, head = -10, arm_a = 40.96, fist_a = 4.57, arm_b = -114.31, fist_b = 84.58, thigh_a = 6.65, shin_a = -12.74, scarf = 18 },
    pip = { hips = { 6, -2 }, chest = -4, head = -12, staff = -14, arm_a = -60, leg_a = -0.5, shin_a = 1, foot_a = -0.5, leg_b = -1.8, shin_b = 3.9, foot_b = -2.1 },
  },
}
pose {
  id = "wind_up",
  bodies = {
    marta = { hips = { -16, 5 }, chest = -14, head = 9, arm_a = -19.04, fist_a = 2.57, arm_b = 71.69, fist_b = -17.42, thigh_a = 14.65, shin_a = -26.74, thigh_b = -10.84, shin_b = 20.72, scarf = 14 },
    pip = { hips = { -14, 5 }, chest = -11, head = 8, staff = -26, arm_a = 14, leg_a = -2.7, shin_a = 27.2, foot_a = -24.6, leg_b = -23.1, shin_b = 27.1, foot_b = -4 },
  },
}
pose {
  id = "punch",
  bodies = {
    marta = { hips = { 34, 7 }, chest = 13, head = -8, arm_a = 44.96, fist_a = -45.43, arm_b = -68.31, fist_b = 102.58, thigh_a = 28.65, shin_a = -12.74, thigh_b = -22.84, shin_b = 20.72, scarf = 28 },
    pip = { hips = { 34, 7 }, chest = 12, head = -7, staff = 44, arm_a = -18, leg_a = 21.3, shin_a = 1, foot_a = -22.3, leg_b = -21.6, shin_b = 3.9, foot_b = 17.7 },
  },
}
pose {
  id = "kick",
  bodies = {
    marta = { hips = { 16, 2 }, chest = -19, head = 12, arm_a = 40.96, fist_a = -25.43, arm_b = 17.69, fist_b = -21.42, thigh_a = 6.65, shin_a = -24.74, thigh_b = -74.84, shin_b = -23.28, scarf = 24 },
    pip = { hips = { 18, 0 }, chest = -16, head = 10, staff = -12, arm_a = 20, leg_a = 7.4, shin_a = 1, foot_a = -8.4, leg_b = -74 },
  },
}
pose {
  id = "butt",
  bodies = {
    marta = { hips = { 44, 12 }, chest = 34, head = 22, arm_a = 66.96, fist_a = 28.57, arm_b = 43.69, fist_b = 28.58, thigh_a = 30.65, shin_a = -14.74, thigh_b = -16.84, shin_b = 16.72, scarf = 40 },
    pip = { hips = { 44, 10 }, chest = 30, head = 20, staff = -20, arm_a = 20, leg_a = 19.5, shin_a = 9.6, foot_a = -29.1, leg_b = -33.1, shin_b = 30.6, foot_b = 2.5 },
  },
}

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
