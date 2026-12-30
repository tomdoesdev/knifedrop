-- How enemies move. movements.lua says which clip each movement uses. A pose can name a bone that an
-- enemy hasn't got, and it's skipped, so one pose does for a skeleton and for a rat. To give one enemy
-- its own version of a pose, add it to "bodies" with that enemy's ID.

-- How they stand, get about and get hurt, and the moves that most of them share.
clip { id = "idle", who = "foe", steps = { { "breathe", 1000 }, { "idle", 1000 } } }
clip { id = "ready", who = "foe", steps = { { "wind_up", 700 }, { "wind_up", 500 } } }
clip { id = "walk", who = "foe", steps = { { "step", 190 }, { "idle", 190 } } }
clip { id = "reeling", who = "foe", steps = { { "reel", 500 }, { "hurt", 900 } } }
clip { id = "strike", who = "foe", steps = { { "wind_up", 150 }, { "strike", 80, "hit" }, { "strike", 130 }, { "idle", 220 } } }
clip { id = "cast", who = "foe", steps = { { "cast", 190, "hit" }, { "cast", 260 }, { "idle", 220 } } }
clip { id = "wind_up", who = "foe", steps = { { "wind_up", 260, "hit" }, { "wind_up", 200 } } }
clip { id = "yell", who = "foe", steps = { { "yell", 220 }, { "roar", 110, "hit" }, { "roar", 420 }, { "guard", 260 } } }
clip { id = "guard", who = "foe", steps = { { "guard", 900 }, { "guard_low", 900 } } }
clip { id = "hurt", who = "foe", steps = { { "hurt", 60, "hit" }, { "hurt", 130 }, { "idle", 240 } } }
clip { id = "die", who = "foe", steps = { { "hurt", 80, "hit" }, { "reel", 300 } } }

pose { id = "idle", bodies = { foe = {} } }
pose { id = "breathe", bodies = { foe = { hips = { 0, 3 }, chest = -1.4, head = 1.2, arm_a = 3, arm_b = -2, cape = -2, tail = 7, smoke = 5, rider_a = -4, rider_b = 4 } } }
pose { id = "wind_up", bodies = { foe = { hips = { 16, 5 }, chest = 10, head = -7, arm_a = 46, arm_b = -14, cape = -10, tail = -20, thigh_a = 14, shin_a = -20, thigh_b = -8, shin_b = 10, leg_a = 9, leg_b = -7, leg_d = -6, smoke = -8 } } }
pose { id = "strike", bodies = { foe = { hips = { -62, 6 }, chest = -16, head = 9, arm_a = -42, arm_b = 24, cape = 20, tail = 18, thigh_a = 26, shin_a = -14, thigh_b = -26, shin_b = -12, leg_a = 22, leg_b = -20, leg_c = 12, leg_d = -16, smoke = 14 } } }
pose { id = "cast", bodies = { foe = { hips = { 0, -2 }, chest = 5, head = -9, arm_a = 38, arm_b = -30, cape = -6, tail = 10, smoke = -6 } } }
pose { id = "yell", bodies = { foe = { hips = { 10, -4 }, chest = 13, head = 21, arm_a = 62, arm_b = 46, cape = -14, tail = -16, thigh_a = 10, shin_a = -8, thigh_b = -12, shin_b = 6, leg_a = 6, leg_b = -6, smoke = -12 } } }
pose { id = "roar", bodies = { foe = { hips = { -14, 2 }, chest = -9, head = 12, arm_a = 74, arm_b = 58, cape = 12, tail = 16, thigh_a = 18, shin_a = -10, thigh_b = -18, shin_b = -4, leg_a = 14, leg_b = -12, smoke = 10 } } }
pose { id = "guard", bodies = { foe = { hips = { -10, 9 }, chest = -7, head = 2, arm_a = 48, arm_b = 64, cape = 4, tail = 8, thigh_a = 20, shin_a = -22, thigh_b = -16, shin_b = -4, leg_a = 10, leg_b = -10, smoke = 4 } } }
pose { id = "guard_low", bodies = { foe = { hips = { -10, 12 }, chest = -8, head = 3, arm_a = 45, arm_b = 60, cape = 3, tail = 12, thigh_a = 24, shin_a = -28, thigh_b = -18, shin_b = -8, leg_a = 11, leg_b = -11, smoke = 7 } } }
pose { id = "hurt", bodies = { foe = { hips = { 20, 3 }, chest = 17, head = 15, arm_a = 22, arm_b = -26, cape = -16, tail = 14, thigh_a = 12, shin_a = -10, leg_a = 8, leg_b = -6, smoke = -14 } } }
pose { id = "reel", bodies = { foe = { hips = { 12, 14 }, chest = 20, head = 24, arm_a = -48, arm_b = 30, cape = -8, tail = -10, thigh_a = 18, shin_a = -34, thigh_b = 6, shin_b = -26, leg_a = 10, leg_b = 6 } } }
pose { id = "step", bodies = { foe = { hips = { -5, 0 }, chest = -4, thigh_a = 22, shin_a = -12, thigh_b = -20, shin_b = -16, leg_a = 18, leg_b = -16, leg_c = -14, leg_d = 14, arm_a = -8, arm_b = 10, cape = 8, tail = -8 } } }

-- Their other moves.
clip { id = "jab", who = "foe", steps = { { "thrust", 110, "hit" }, { "thrust", 80 }, { "idle", 200 } } }
clip { id = "swipe", who = "foe", steps = { { "wind_up", 90 }, { "slashed", 80, "hit" }, { "slashed", 120 }, { "idle", 200 } } }
clip { id = "uppercut", who = "foe", steps = { { "sag", 130 }, { "raised", 80, "hit" }, { "raised", 150 }, { "idle", 220 } } }
clip { id = "smash", who = "foe", steps = { { "raised", 170 }, { "raised", 40 }, { "bonked", 70, "hit" }, { "bonked", 230 }, { "idle", 240 } } }
clip { id = "bonk", who = "foe", steps = { { "raised", 150 }, { "bonked", 80, "hit" }, { "bonked", 160 }, { "idle", 220 } } }
clip { id = "slash", who = "foe", steps = { { "wind_up", 150 }, { "slashed", 80, "hit" }, { "slashed", 160 }, { "idle", 220 } } }
clip { id = "thrust", who = "foe", steps = { { "haul", 150 }, { "thrust", 70, "hit" }, { "thrust", 150 }, { "idle", 220 } } }
clip { id = "kick", who = "foe", steps = { { "wind_up", 140 }, { "kick", 90, "hit" }, { "kick", 130 }, { "idle", 220 } } }
clip { id = "sweep", who = "foe", steps = { { "sag", 130 }, { "low", 100, "hit" }, { "low", 140 }, { "idle", 220 } } }
clip { id = "stomp", who = "foe", steps = { { "knee_up", 160 }, { "stomp", 70, "hit" }, { "stomp", 180 }, { "idle", 220 } } }
clip { id = "butt", who = "foe", steps = { { "wind_up", 150 }, { "butt", 80, "hit" }, { "butt", 140 }, { "idle", 220 } } }
clip { id = "tackle", who = "foe", steps = { { "haul", 140 }, { "tackle", 90, "hit" }, { "tackle", 160 }, { "idle", 220 } } }
clip { id = "grab", who = "foe", steps = { { "grab", 150 }, { "haul", 80, "hit" }, { "haul", 170 }, { "idle", 220 } } }
clip { id = "throw", who = "foe", steps = { { "grab", 110 }, { "raised", 90 }, { "hurl", 60, "hit" }, { "hurl", 160 }, { "idle", 220 } } }
clip { id = "shoot", who = "foe", steps = { { "aim", 160 }, { "loose", 50, "hit" }, { "loose", 180 }, { "idle", 220 } } }
clip { id = "toss", who = "foe", steps = { { "raised", 150 }, { "hurl", 70, "hit" }, { "hurl", 170 }, { "idle", 220 } } }
clip { id = "bite", who = "foe", steps = { { "jaws", 150 }, { "bite", 80, "hit" }, { "bite", 130 }, { "idle", 220 } } }
clip { id = "hex", who = "foe", steps = { { "gather", 150 }, { "hex", 80, "hit" }, { "hex", 220 }, { "idle", 220 } } }
clip { id = "call", who = "foe", steps = { { "sag", 120 }, { "call", 130, "hit" }, { "call", 340 }, { "idle", 230 } } }
clip { id = "roar", who = "foe", steps = { { "yell", 160 }, { "roar", 90, "hit" }, { "roar", 340 }, { "idle", 230 } } }
clip { id = "drum", who = "foe", steps = { { "raised", 110 }, { "stomp", 70, "hit" }, { "raised", 110 }, { "stomp", 70 }, { "raised", 110 }, { "stomp", 70 }, { "idle", 200 } } }
clip { id = "brace", who = "foe", steps = { { "guard_low", 110, "hit" }, { "guard", 380 }, { "idle", 220 } } }
clip { id = "dodge", who = "foe", steps = { { "lean", 100, "hit" }, { "lean", 200 }, { "idle", 220 } } }
clip { id = "feint", who = "foe", steps = { { "wind_up", 100 }, { "step", 70, "hit" }, { "lean", 150 }, { "idle", 200 } } }
clip { id = "rest", who = "foe", steps = { { "sag", 240, "hit" }, { "sag", 260 }, { "idle", 240 } } }
clip { id = "focus", who = "foe", steps = { { "think", 220, "hit" }, { "think", 300 }, { "idle", 230 } } }
clip { id = "power_up", who = "foe", steps = { { "sag", 140 }, { "flex", 90, "hit" }, { "flex", 330 }, { "idle", 230 } } }
clip { id = "use", who = "foe", steps = { { "grab", 170, "hit" }, { "gather", 260 }, { "idle", 220 } } }
clip { id = "plant", who = "foe", steps = { { "raised", 130 }, { "planted", 100, "hit" }, { "planted", 260 }, { "idle", 240 } } }

pose { -- over their head
  id = "raised",
  bodies = {
    foe = { hips = { 12, -4 }, chest = 12, head = -4, arm_a = 118, arm_b = 96, cape = -10, tail = -16, thigh_a = 8, shin_a = -10, thigh_b = -8, shin_b = 8, leg_a = 6, leg_b = -6, leg_c = -24, leg_d = 6, smoke = -8 },
    skeleton_mage = { hips = { 8, -20 }, chest = 22, head = -2, arm_a = 24 },
    stormcaller = { hips = { 8, -20 }, chest = 22, head = -2, arm_a = 24 },
  },
}
pose { -- and down on top of you
  id = "bonked",
  bodies = {
    foe = { hips = { -48, 14 }, chest = -24, head = 12, arm_a = -40, arm_b = 26, cape = 22, tail = 20, thigh_a = 30, shin_a = -26, thigh_b = -22, shin_b = -14, leg_a = 20, leg_b = -18, leg_c = 10, leg_d = -14, smoke = 16 },
    skeleton_mage = { hips = { -34, 4 }, chest = -40, head = 8, arm_a = -46 },
    stormcaller = { hips = { -34, 4 }, chest = -40, head = 8, arm_a = -46 },
  },
}
pose { -- all the way across
  id = "slashed",
  bodies = {
    foe = { hips = { -54, 4 }, chest = -12, head = 8, arm_a = -64, arm_b = 40, cape = 30, tail = 26, thigh_a = 28, shin_a = -14, thigh_b = -24, shin_b = -10, leg_a = 20, leg_b = -20, leg_c = 14, leg_d = -18, smoke = 16 },
  },
}
pose { -- a straight point
  id = "thrust",
  bodies = {
    foe = { hips = { -72, 10 }, chest = -20, head = 16, arm_a = -30, arm_b = -20, cape = 26, tail = 14, thigh_a = 34, shin_a = -24, thigh_b = -32, shin_b = -6, leg_a = 26, leg_b = -24, leg_c = 18, leg_d = -18, smoke = 14 },
  },
}
pose { -- a foot in the ribs
  id = "kick",
  bodies = {
    foe = { hips = { -30, -2 }, chest = 16, head = -8, arm_a = 20, arm_b = -24, cape = -12, tail = 18, thigh_a = 78, shin_a = -6, thigh_b = -4, shin_b = 4, leg_a = 66, leg_b = -4, leg_c = 30, leg_d = -6, smoke = 10 },
  },
}
pose { -- a leg swung at your ankles
  id = "low",
  bodies = {
    foe = { hips = { -26, 18 }, chest = 14, head = -4, arm_a = 30, arm_b = -30, cape = -8, tail = -26, thigh_a = 54, shin_a = 4, thigh_b = -26, shin_b = -34, leg_a = 46, leg_b = -14, leg_c = 20, leg_d = -10, smoke = 8 },
  },
}
pose { -- a foot lifted, ready to come down
  id = "knee_up",
  bodies = {
    foe = { hips = { 6, -6 }, chest = 12, head = -6, arm_a = 30, arm_b = 20, cape = -8, tail = -12, thigh_a = 72, shin_a = -76, thigh_b = -4, shin_b = 4, leg_a = 40, leg_b = -4, leg_c = 36, leg_d = -4, smoke = -8 },
  },
}
pose { -- and down, hard
  id = "stomp",
  bodies = {
    foe = { hips = { -22, 16 }, chest = -14, head = 8, arm_a = -12, arm_b = -20, cape = 18, tail = 18, thigh_a = 32, shin_a = -28, thigh_b = -16, shin_b = -20, leg_a = 16, leg_b = -14, leg_c = 10, leg_d = -10, smoke = 14 },
  },
}
pose { -- shoulder first
  id = "tackle",
  bodies = {
    foe = { hips = { -74, 12 }, chest = -30, head = 14, arm_a = -24, arm_b = -34, cape = 36, tail = 10, thigh_a = 34, shin_a = -26, thigh_b = -36, shin_b = -14, leg_a = 26, leg_b = -26, leg_c = 20, leg_d = -22, smoke = 20 },
  },
}
pose { -- head first
  id = "butt",
  bodies = {
    foe = { hips = { -58, 10 }, chest = -28, head = -18, arm_a = -20, arm_b = -26, cape = 26, tail = 22, thigh_a = 30, shin_a = -18, thigh_b = -28, shin_b = -10, leg_a = 22, leg_b = -20, leg_c = 14, leg_d = -18, smoke = 16 },
  },
}
pose { -- reaching to take hold
  id = "grab",
  bodies = {
    foe = { hips = { -44, 6 }, chest = -12, head = 6, arm_a = 64, arm_b = 56, cape = 14, tail = 12, thigh_a = 24, shin_a = -14, thigh_b = -20, shin_b = -8, leg_a = 16, leg_b = -16, leg_c = 26, leg_d = -10, smoke = 10 },
  },
}
pose { -- and back again, with all their weight
  id = "haul",
  bodies = {
    foe = { hips = { 30, 14 }, chest = 20, head = -10, arm_a = 36, arm_b = 22, cape = -22, tail = -18, thigh_a = 16, shin_a = -30, thigh_b = 4, shin_b = -18, leg_a = 10, leg_b = 4, leg_c = 8, leg_d = 8, smoke = -14 },
  },
}
pose { -- and let go
  id = "hurl",
  bodies = {
    foe = { hips = { -40, 4 }, chest = -20, head = 10, arm_a = 58, arm_b = -26, cape = 24, tail = 18, thigh_a = 26, shin_a = -14, thigh_b = -26, shin_b = -8, leg_a = 18, leg_b = -18, leg_c = 12, leg_d = -14, smoke = 14 },
  },
}
pose { -- leaning back to see down the arrow
  id = "aim",
  bodies = {
    foe = { hips = { 10, 4 }, chest = 7, head = -5, arm_a = 6, arm_b = -10, cape = -6, tail = -8, thigh_a = 14, shin_a = -14, thigh_b = -8, shin_b = 4, leg_a = 8, leg_b = -8, leg_c = 4, leg_d = -4, smoke = -4 },
  },
}
pose { -- the kick of letting go
  id = "loose",
  bodies = {
    foe = { hips = { 20, 2 }, chest = 12, head = -9, arm_a = -10, arm_b = 18, cape = -16, tail = 10, thigh_a = 18, shin_a = -16, thigh_b = -4, shin_b = 2, leg_a = 10, leg_b = -6, leg_c = 8, leg_d = -6, smoke = -8 },
  },
}
pose { -- head back, mouth first
  id = "jaws",
  bodies = {
    foe = { hips = { 18, -4 }, chest = 12, head = 26, arm_a = 24, arm_b = 14, cape = -10, tail = -26, thigh_a = 10, shin_a = -14, thigh_b = -6, shin_b = 6, leg_a = 14, leg_b = -8, leg_c = 16, leg_d = -8, rider_a = -10, rider_b = 8, smoke = -8 },
  },
}
pose { -- and shut
  id = "bite",
  bodies = {
    foe = { hips = { -66, -10 }, chest = -3, head = -20, arm_a = 40, arm_b = 34, cape = 22, tail = 30, thigh_a = 30, shin_a = -18, thigh_b = -28, shin_b = -8, leg_a = 30, leg_b = -28, leg_c = 24, leg_d = -26, rider_a = 12, rider_b = -10, smoke = 16 },
  },
}
pose { -- drawn in close, with something growing in front of them
  id = "gather",
  bodies = {
    foe = { hips = { 10, 8 }, chest = 10, head = -12, arm_a = 22, arm_b = 26, cape = -6, tail = -10, thigh_a = 12, shin_a = -20, thigh_b = -4, shin_b = -8, leg_a = 6, leg_b = -4, smoke = -8 },
    skeleton_mage = { hips = { 12, 4 }, chest = 20, head = -10, arm_a = 14 },
    stormcaller = { hips = { 12, 4 }, chest = 20, head = -10, arm_a = 14 },
  },
}
pose { -- and pushed out at you
  id = "hex",
  bodies = {
    foe = { hips = { -24, 2 }, chest = -10, head = 6, arm_a = 66, arm_b = 42, cape = 16, tail = 14, thigh_a = 20, shin_a = -10, thigh_b = -18, shin_b = -8, leg_a = 14, leg_b = -14, leg_c = 8, leg_d = -10, smoke = 12 },
    skeleton_mage = { hips = { -26, 2 }, chest = -26, head = 6, arm_a = -34 },
    stormcaller = { hips = { -26, 2 }, chest = -26, head = 6, arm_a = -34 },
  },
}
pose { -- reaching for the sky
  id = "call",
  bodies = {
    foe = { hips = { 2, -8 }, chest = 8, head = 16, arm_a = 104, arm_b = -72, cape = -10, tail = -22, thigh_a = 4, shin_a = -4, thigh_b = -4, shin_b = 4, leg_a = 4, leg_b = -4, leg_c = -10, smoke = -10 },
    skeleton_mage = { hips = { 0, -26 }, chest = 10, head = 14, arm_a = 16 },
    stormcaller = { hips = { 0, -26 }, chest = 10, head = 14, arm_a = 16 },
  },
}
pose { -- quite still, with their head down
  id = "think",
  bodies = {
    foe = { hips = { 4, 6 }, chest = -4, head = -14, arm_a = 16, arm_b = 20, cape = 2, tail = 6, thigh_a = 10, shin_a = -14, thigh_b = -6, shin_b = -6, leg_a = 4, leg_b = -4, smoke = 2 },
  },
}
pose { -- everything tight at once
  id = "flex",
  bodies = {
    foe = { hips = { 0, 10 }, chest = 8, head = 14, arm_a = 52, arm_b = -52, cape = -14, tail = -24, thigh_a = 20, shin_a = -26, thigh_b = -18, shin_b = -10, leg_a = 14, leg_b = -14, leg_c = 8, leg_d = -8, smoke = -12 },
  },
}
pose { -- out of the way
  id = "lean",
  bodies = {
    foe = { hips = { 34, 12 }, chest = 22, head = -6, arm_a = -14, arm_b = 20, cape = -24, tail = 18, thigh_a = 22, shin_a = -38, thigh_b = 8, shin_b = -26, leg_a = 12, leg_b = 8, leg_c = 8, leg_d = 8, smoke = -14 },
  },
}
pose { -- bent right down, busy with the floor
  id = "planted",
  bodies = {
    foe = { hips = { -14, 26 }, chest = -30, head = -6, arm_a = 30, arm_b = 36, cape = 20, tail = 16, thigh_a = 46, shin_a = -62, thigh_b = -10, shin_b = -46, leg_a = 18, leg_b = -14, leg_c = 14, leg_d = -10, smoke = 16 },
  },
}
pose { -- a long breath out
  id = "sag",
  bodies = {
    foe = { hips = { 4, 10 }, chest = -9, head = -9, arm_a = -6, arm_b = 8, cape = 4, tail = 10, thigh_a = 14, shin_a = -22, thigh_b = -4, shin_b = -14, leg_a = 6, leg_b = -5, smoke = 6 },
  },
}
