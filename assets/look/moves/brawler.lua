-- How a Brawler moves, and what a Striker does with their fists.

moves { cards = { "push_kick" }, swings = { "kick" } }
moves { cards = { "dazing_headbutt", "shoulder_barge" }, swings = { "butt" } }
moves { cards = { "fake_out", "pocket_sand" }, swings = { "reach" } }
moves { cards = { "sidestep", "weave" }, swings = { "dodge" } }

moves { cards = { "jab" }, swings = { "jab" } }

-- A swing for each blow. If there are more blows than swings, it starts again from the first.
moves { cards = { "flurry_of_blows" }, swings = { "jab", "cross", "hook" } }

clip { id = "jab", sound = "punch", finisher = "rising_fist", steps = { { "cocked", 90 }, { "jab", 55, "hit" }, { "jab", 110 }, { "idle", 200 } } }
clip { id = "cross", sound = "punch", finisher = "rising_fist", steps = { { "cocked", 50 }, { "cross", 60, "hit" }, { "cross", 110 }, { "idle", 200 } } }
clip { id = "hook", sound = "punch", finisher = "rising_fist", steps = { { "cross", 40 }, { "hook", 70, "hit" }, { "hook", 140 }, { "idle", 220 } } }

pose {
  id = "cocked",
  bodies = {
    marta = { hips = { -8, 4 }, chest = -8, head = 5, arm_a = -19, fist_a = 3, arm_b = 52, fist_b = -29, thigh_a = 15, shin_a = -27, thigh_b = -11, shin_b = 21, scarf = 10 },
    pip = { hips = { -8, 4 }, chest = -7, head = 5, staff = -18, arm_a = 8, leg_a = -7.2, shin_a = 28, foot_a = -20.9, leg_b = -19.9, shin_b = 29.1, foot_b = -9.2 },
  },
}
pose {
  id = "jab",
  bodies = {
    marta = { hips = { 26, 5 }, chest = 8, head = -5, arm_a = 15, fist_a = -35, arm_b = -64, fist_b = 101, thigh_a = 21, shin_a = -15, thigh_b = -17, shin_b = 17, scarf = 22 },
    pip = { hips = { 26, 5 }, chest = 8, head = -5, staff = 34, arm_a = -8, leg_a = 11.5, shin_a = 9.6, foot_a = -21.1, leg_b = -20.9, shin_b = 14.5, foot_b = 6.4 },
  },
}
pose { -- the other fist
  id = "cross",
  bodies = {
    marta = { hips = { 44, 9 }, chest = 20, head = -12, arm_a = -65, fist_a = 93, arm_b = 40, fist_b = -51, thigh_a = 37, shin_a = -13, thigh_b = -25, shin_b = 21, scarf = 34 },
    pip = { hips = { 50, 9 }, chest = 10, head = -8, staff = -62, arm_a = -40, leg_a = 26.5, shin_a = 1, foot_a = -27.5, leg_b = -23.7, shin_b = 3.9, foot_b = 19.8 },
  },
}
pose { -- round the side of their head
  id = "hook",
  bodies = {
    marta = { hips = { 62, 2 }, chest = 2, head = -4, arm_a = 33, fist_a = -43, arm_b = -90, fist_b = 37, thigh_a = 27, shin_a = -17, thigh_b = -19, shin_b = 17, scarf = 40 },
    pip = { hips = { 56, 2 }, chest = 4, head = -6, staff = 64, arm_a = -14, leg_a = 18.5, shin_a = 1, foot_a = -19.5, leg_b = -20.5, shin_b = 3.9, foot_b = 16.6 },
  },
}

-- Down low, and then up off the ground with a fist under their chin.
finisher {
  id = "rising_fist", swing = "rising_fist", zoom = 1.25, speed = .3, early = 40, slow_for = 700, throws = 70,
  last = { zoom = 1.6, slow_for = 1100, throws = 120 },
  uber = { swing = "skyward_fist", zoom = 1.5, slow_for = 500, throws = 200, lifts = 190, dims = .5, tears = 300, lingers = 900 },
}
clip { id = "rising_fist", sound = "punch", finisher = "rising_fist", steps = { { "crouch", 130 }, { "crouch", 40 }, { "rising_fist", 70, "hit" }, { "rising_fist", 240 }, { "idle", 230 } } }
pose {
  id = "crouch",
  bodies = {
    marta = { hips = { -14, 24 }, chest = 20, head = -6, arm_a = -25, fist_a = 1, arm_b = 82, fist_b = 9, thigh_a = 39, shin_a = -79, thigh_b = -39, shin_b = 65, scarf = 4 },
    pip = { hips = { -12, 16 }, chest = 18, head = -6, staff = -30, arm_a = 14, leg_a = 3.4, shin_a = 43.2, foot_a = -46.6, leg_b = -43.7, shin_b = 46.2, foot_b = -2.6 },
  },
}
pose {
  id = "rising_fist",
  bodies = {
    marta = { hips = { 84, -26 }, chest = -10, head = -14, arm_a = 53, fist_a = 43, arm_b = -128, fist_b = 87, thigh_a = 19, shin_a = 7, thigh_b = -7, shin_b = 27, scarf = 62 },
    pip = { hips = { 80, -26 }, chest = -10, head = -14, staff = -46, arm_a = -96, leg_a = 6, shin_a = 30, foot_a = 20, leg_b = -22, shin_b = 58, foot_b = 14 },
  },
}

-- The same, but you go up with them.
clip { id = "skyward_fist", sound = "punch", steps = { { "crouch", 170 }, { "crouch", 50 }, { "rising_fist", 60, "hit" }, { "soar", 130 }, { "soar", 190 }, { "kneel", 120 }, { "kneel", 280 }, { "idle", 220 } } }
pose {
  id = "soar",
  bodies = {
    marta = { hips = { 96, -150 }, chest = -14, head = -18, arm_a = 51, fist_a = 81, arm_b = -140, fist_b = 95, thigh_a = -37, shin_a = 57, thigh_b = 31, shin_b = -9, scarf = 84 },
    pip = { hips = { 90, -140 }, chest = -14, head = -16, staff = -46, arm_a = -110, leg_a = -62, shin_a = 84, foot_a = 10, leg_b = 4, shin_b = 46, foot_b = 20 },
  },
}
