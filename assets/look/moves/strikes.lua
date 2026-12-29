-- Your poses for the shared movements. movements.lua says what each movement is, and which clip it uses.
-- Everyone's drawn differently, so each body has its own numbers for the same pose.

-- From these poses, and some of the ones in everyone.lua and brawler.lua.

clip { id = "bonk", sound = "punch", finisher = "close_up", steps = { { "raised", 150 }, { "raised", 50 }, { "bonked", 60, "hit" }, { "bonked", 190 }, { "idle", 230 } } }
clip { id = "slash", sound = "punch", finisher = "close_up", steps = { { "coil", 140 }, { "coil", 30 }, { "slashed", 70, "hit" }, { "slashed", 170 }, { "idle", 230 } } }
clip { id = "thrust", sound = "punch", finisher = "close_up", steps = { { "cocked", 120 }, { "cocked", 30 }, { "thrust", 55, "hit" }, { "thrust", 160 }, { "idle", 220 } } }
clip { id = "sweep", sound = "kick", finisher = "close_up", steps = { { "crouch", 120 }, { "low", 90, "hit" }, { "low", 170 }, { "idle", 230 } } }
clip { id = "stomp", sound = "kick", finisher = "close_up", steps = { { "knee_up", 150 }, { "knee_up", 60 }, { "stomp", 60, "hit" }, { "stomp", 210 }, { "idle", 230 } } }
clip { id = "tackle", sound = "butt", finisher = "close_up", steps = { { "crouch", 130 }, { "tackle", 90, "hit" }, { "tackle", 190 }, { "idle", 230 } } }
clip { id = "grab", sound = "punch", finisher = "close_up", steps = { { "grab", 120 }, { "grab", 60 }, { "haul", 110, "hit" }, { "haul", 170 }, { "idle", 230 } } }
clip { id = "throw", sound = "punch", finisher = "close_up", steps = { { "grab", 110 }, { "haul", 110 }, { "hurl", 80, "hit" }, { "hurl", 200 }, { "idle", 230 } } }
clip { id = "shoot", sound = "reach", steps = { { "aim", 170 }, { "aim", 120 }, { "grab", 50, "hit" }, { "aim", 160 }, { "idle", 220 } } }
clip { id = "toss", sound = "reach", steps = { { "crouch", 120 }, { "toss", 90, "hit" }, { "toss", 180 }, { "idle", 220 } } }
clip { id = "cast", sound = "reach", steps = { { "gather", 170 }, { "gather", 90 }, { "cast", 70, "hit" }, { "cast", 260 }, { "idle", 230 } } }
clip { id = "drain", sound = "reach", steps = { { "gather", 150 }, { "cast", 80, "hit" }, { "cast", 620 }, { "gather", 170 }, { "idle", 230 } } }
clip { id = "call", sound = "reach", steps = { { "crouch", 150 }, { "call", 140, "hit" }, { "call", 340 }, { "idle", 240 } } }
clip { id = "shout", sound = "rest", steps = { { "rest", 170 }, { "shout", 80, "hit" }, { "shout", 360 }, { "idle", 230 } } }
clip { id = "drum", sound = "reach", steps = { { "raised", 130 }, { "planted", 80, "hit" }, { "raised", 130 }, { "planted", 80 }, { "planted", 120 }, { "idle", 230 } } }
clip { id = "feint", sound = "dodge", steps = { { "cocked", 80 }, { "jab", 60, "hit" }, { "lean", 120 }, { "lean", 130 }, { "idle", 210 } } }
clip { id = "focus", sound = "rest", steps = { { "think", 220, "hit" }, { "think", 320 }, { "idle", 240 } } }
clip { id = "power_up", sound = "rest", steps = { { "crouch", 170 }, { "flex", 90, "hit" }, { "flex", 340 }, { "idle", 230 } } }
clip { id = "plant", sound = "reach", steps = { { "raised", 150 }, { "planted", 110, "hit" }, { "planted", 220 }, { "idle", 240 } } }

pose { -- both hands up over their head
  id = "raised",
  bodies = {
    marta = { hips = { 4, -4 }, chest = -12, head = -6, arm_b = -114, fist_b = 32, arm_a = -147, fist_a = 129, thigh_a = -0.6, shin_a = 4.3, thigh_b = 10.8, shin_b = -17.9, scarf = 20 },
    pip = { hips = { 4, -2 }, chest = -10, head = -4, staff = -62, arm_a = -120, leg_a = 2.1, shin_a = 0.3, foot_a = -2.5, leg_b = 0.8, shin_b = 3.2, foot_b = -4.1 },
  },
}
pose { -- and down on top of someone
  id = "bonked",
  bodies = {
    marta = { hips = { 40, 16 }, chest = 30, head = -6, arm_b = -76, fist_b = 112, arm_a = -69, fist_a = 119, thigh_a = -10.7, shin_a = 48.7, thigh_b = -16.3, shin_b = 45, scarf = 44 },
    pip = { hips = { 40, 12 }, chest = 24, head = -6, staff = 66, arm_a = -40, leg_a = -1.2, shin_a = 41.1, foot_a = -39.9, leg_b = -17, shin_b = 58, foot_b = -41 },
  },
}
pose { -- all the way across
  id = "slashed",
  bodies = {
    marta = { hips = { 36, 8 }, chest = 16, head = -8, arm_b = -86, fist_b = 92, arm_a = 75, fist_a = 109, thigh_a = -0.2, shin_a = 25.2, thigh_b = -10.9, shin_b = 28.5, scarf = 46 },
    pip = { hips = { 38, 8 }, chest = 18, head = -10, staff = 84, arm_a = 20, leg_a = 5.1, shin_a = 26.2, foot_a = -31.3, leg_b = -15.3, shin_b = 48.2, foot_b = -33 },
  },
}
pose { -- as far as they can reach
  id = "thrust",
  bodies = {
    marta = { hips = { 58, 18 }, chest = 14, head = -12, arm_b = -74, fist_b = 84, arm_a = 97, fist_a = 69, thigh_a = 27.7, shin_a = 4.3, thigh_b = -21.3, shin_b = 46.3, scarf = 50 },
    pip = { hips = { 54, 14 }, chest = 20, head = -14, staff = 40, arm_a = 30, leg_a = 34.7, shin_a = 0.3, foot_a = -35, leg_b = -25, shin_b = 64.1, foot_b = -39 },
  },
}
pose { -- a leg swung round at their ankles
  id = "low",
  bodies = {
    marta = { hips = { 4, 40 }, chest = -18, head = 14, arm_b = 22, fist_b = 2, arm_a = 69, fist_a = 99, thigh_a = -42.8, shin_a = 95.6, thigh_b = -66, shin_b = -6, scarf = 30 },
    pip = { hips = { 4, 34 }, chest = -12, head = 12, staff = -20, arm_a = 20, leg_a = -41.5, shin_a = 97.8, foot_a = -56.3, leg_b = -66, shin_b = 6, foot_b = 40 },
  },
}
pose { -- a foot lifted, ready to come down
  id = "knee_up",
  bodies = {
    marta = { hips = { -4, -8 }, chest = -14, head = 8, arm_b = -22, fist_b = -8, arm_a = 85, fist_a = -21, thigh_a = -4.2, shin_a = 4.3, thigh_b = -88, shin_b = 86, scarf = 16 },
    pip = { hips = { -4, -6 }, chest = -12, head = 8, staff = -24, arm_a = 20, leg_a = -2.5, shin_a = 0.3, foot_a = 2.2, leg_b = -82, shin_b = 84, foot_b = 0 },
  },
}
pose { -- and down, hard
  id = "stomp",
  bodies = {
    marta = { hips = { 26, 20 }, chest = 22, head = -10, arm_b = 22, fist_b = 42, arm_a = 49, fist_a = 59, thigh_a = -19, shin_a = 60.6, thigh_b = -27.4, shin_b = 43.8, scarf = 36 },
    pip = { hips = { 24, 16 }, chest = 16, head = -8, staff = 12, arm_a = 24, leg_a = -15.6, shin_a = 59.8, foot_a = -44.2, leg_b = -35.9, shin_b = 66.6, foot_b = -30.7 },
  },
}
pose { -- shoulder first
  id = "tackle",
  bodies = {
    marta = { hips = { 66, 20 }, chest = 36, head = -16, arm_b = 28, fist_b = -8, arm_a = 15, fist_a = 39, thigh_a = 28.9, shin_a = 4.3, thigh_b = -18.7, shin_b = 51.6, scarf = 62 },
    pip = { hips = { 62, 16 }, chest = 32, head = -14, staff = -30, arm_a = 30, leg_a = 37.2, shin_a = 0.3, foot_a = -37.5, leg_b = -19.2, shin_b = 66.6, foot_b = -47.4 },
  },
}
pose { -- both hands out to take hold
  id = "grab",
  bodies = {
    marta = { hips = { 34, 8 }, chest = 14, head = -10, arm_b = -76, fist_b = 74, arm_a = -75, fist_a = 101, thigh_a = 2.4, shin_a = 21.9, thigh_b = -10.9, shin_b = 28.5, scarf = 30 },
    pip = { hips = { 32, 6 }, chest = 14, head = -10, staff = 24, arm_a = -84, leg_a = 7, shin_a = 18.9, foot_a = -25.9, leg_b = -15.2, shin_b = 42.5, foot_b = -27.3 },
  },
}
pose { -- and back again, with all their weight
  id = "haul",
  bodies = {
    marta = { hips = { -34, 20 }, chest = -24, head = 12, arm_b = -2, fist_b = 32, arm_a = 15, fist_a = 39, thigh_a = -47.3, shin_a = 68.2, thigh_b = -29.5, shin_b = 27.2, scarf = -24 },
    pip = { hips = { -32, 16 }, chest = -20, head = 10, staff = -14, arm_a = -50, leg_a = -45, shin_a = 59.8, foot_a = -14.8, leg_b = -43.5, shin_b = 52.3, foot_b = -8.8 },
  },
}
pose { -- turned right round, and let go
  id = "hurl",
  bodies = {
    marta = { hips = { 44, 8 }, chest = 26, head = -14, arm_b = -116, fist_b = 86, arm_a = -45, fist_a = 59, thigh_a = 16.3, shin_a = 4.3, thigh_b = -10.9, shin_b = 28.5, scarf = 54 },
    pip = { hips = { 42, 8 }, chest = 24, head = -12, staff = 56, arm_a = -80, leg_a = 23, shin_a = 0.3, foot_a = -23.4, leg_b = -16.7, shin_b = 48.6, foot_b = -31.9 },
  },
}
pose { -- one arm straight out, and one drawn back
  id = "aim",
  bodies = {
    marta = { hips = { -8, 6 }, chest = -8, head = 4, arm_b = -54, fist_b = 82, arm_a = 119, fist_a = -91, thigh_a = -19, shin_a = 38.4, thigh_b = -10.9, shin_b = 6.7, scarf = 8 },
    pip = { hips = { -8, 6 }, chest = -6, head = 2, staff = 28, arm_a = -84, leg_a = -18.7, shin_a = 39.4, foot_a = -20.7, leg_b = -25.3, shin_b = 32.8, foot_b = -7.5 },
  },
}
pose { -- a flick from the shoulder
  id = "toss",
  bodies = {
    marta = { hips = { 22, 4 }, chest = 10, head = -8, arm_b = -96, fist_b = 112, arm_a = 31, fist_a = 69, thigh_a = 0.5, shin_a = 15.8, thigh_b = -6.5, shin_b = 18.2, scarf = 28 },
    pip = { hips = { 20, 4 }, chest = 8, head = -8, staff = 8, arm_a = -96, leg_a = -1, shin_a = 22.8, foot_a = -21.7, leg_b = -13, shin_b = 35.3, foot_b = -22.2 },
  },
}
pose { -- drawn in close, with something growing between their hands
  id = "gather",
  bodies = {
    marta = { hips = { -12, 12 }, chest = 10, head = 8, arm_b = 4, fist_b = 2, arm_a = -19, fist_a = 33, thigh_a = -33, shin_a = 54.8, thigh_b = -19.8, shin_b = 26.7, scarf = 4 },
    pip = { hips = { -10, 10 }, chest = 10, head = 8, staff = -10, arm_a = -34, leg_a = -30.7, shin_a = 50.8, foot_a = -20.1, leg_b = -30.4, shin_b = 50.4, foot_b = -20 },
  },
}
pose { -- and pushed out in front
  id = "cast",
  bodies = {
    marta = { hips = { 26, 6 }, chest = 8, head = -8, arm_b = -78, fist_b = 76, arm_a = -73, fist_a = 87, thigh_a = 5.7, shin_a = 12.9, thigh_b = -9.6, shin_b = 22.4, scarf = 40 },
    pip = { hips = { 24, 4 }, chest = 8, head = -10, staff = 34, arm_a = -90, leg_a = 11.9, shin_a = 5.5, foot_a = -17.5, leg_b = -14.2, shin_b = 35.2, foot_b = -21 },
  },
}
pose { -- reaching for the sky
  id = "call",
  bodies = {
    marta = { hips = { 0, -6 }, chest = -10, head = -20, arm_b = -110, fist_b = 68, arm_a = -171, fist_a = 107, thigh_a = -2.4, shin_a = 4.3, thigh_b = 9.2, shin_b = -17.9, scarf = 12 },
    pip = { hips = { 0, -4 }, chest = -10, head = -18, staff = -30, arm_a = -140, leg_a = -0.2, shin_a = 0.3, foot_a = -0.1, leg_b = -1.4, shin_b = 3.2, foot_b = -1.9 },
  },
}
pose { -- chest out, and as loud as they can
  id = "shout",
  bodies = {
    marta = { hips = { 14, -2 }, chest = -14, head = -16, arm_b = 18, fist_b = 132, arm_a = 95, fist_a = 59, thigh_a = 6.5, shin_a = 4.3, thigh_b = 8.9, shin_b = -17.9, scarf = -10 },
    pip = { hips = { 12, 0 }, chest = -14, head = -18, staff = -34, arm_a = 36, leg_a = 10.4, shin_a = 0.3, foot_a = -10.7, leg_b = -1.5, shin_b = 3.2, foot_b = -1.7 },
  },
}
pose { -- a hand to their head
  id = "think",
  bodies = {
    marta = { hips = { -4, 4 }, chest = 8, head = 12, arm_b = 16, fist_b = -84, arm_a = 43, fist_a = 9, thigh_a = -18.3, shin_a = 33.1, thigh_b = -8.1, shin_b = 12.1, scarf = 0 },
    pip = { hips = { -4, 4 }, chest = 8, head = 14, staff = 2, arm_a = -8, leg_a = -17.8, shin_a = 32.1, foot_a = -14.3, leg_b = -18.1, shin_b = 33.1, foot_b = -15 },
  },
}
pose { -- everything tight at once
  id = "flex",
  bodies = {
    marta = { hips = { 0, 10 }, chest = -6, head = -10, arm_b = -30, fist_b = -18, arm_a = 107, fist_a = -171, thigh_a = -15.8, shin_a = 44, thigh_b = -17.3, shin_b = 22.2, scarf = 6 },
    pip = { hips = { 0, 8 }, chest = -8, head = -12, staff = -36, arm_a = -70, leg_a = -14, shin_a = 43, foot_a = -29.1, leg_b = -27.4, shin_b = 44.5, foot_b = -17.1 },
  },
}
pose { -- down on one knee, setting something on the floor
  id = "planted",
  bodies = {
    marta = { hips = { 24, 46 }, chest = 28, head = 2, arm_b = -34, fist_b = 102, arm_a = -27, fist_a = 109, thigh_a = -11, shin_a = 81.2, thigh_b = -50.3, shin_b = 75.5, scarf = -6 },
    pip = { hips = { 20, 34 }, chest = 24, head = 4, staff = 18, arm_a = -20, leg_a = -2.8, shin_a = 75.2, foot_a = -72.4, leg_b = -54, shin_b = 98.1, foot_b = -44.1 },
  },
}
