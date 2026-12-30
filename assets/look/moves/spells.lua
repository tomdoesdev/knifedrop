-- The same release and recovery beats work from either side of the line. The poses below
-- supply the different bodies, including the two mages whose whole staff turns with one arm.
local function spell(id, steps)
  clip { id = id, steps = steps, sound = "cast" }
  clip { id = id, steps = steps, who = "foe" }
end

-- Load over the back foot, drive the palm out fast and keep it there until the wave breaks.
spell("force_push", {
  { "press_ready", 160 }, { "press_ready", 50 }, { "press_out", 75, "hit" },
  { "press_out", 325 }, { "press_ease", 140 }, { "idle", 210 },
})

-- Give the hooks time to bite. The body moves first, then the hand shuts and follows the elbow.
spell("force_pull", {
  { "snare", 190, "hit" }, { "snare", 185 }, { "taut", 105 },
  { "wrench", 180 }, { "wrench", 200 }, { "idle", 260 },
})

-- Sweep up under the bird, follow it with the eyes, then cut the hand down as it dives.
spell("sunwing", {
  { "wing_low", 130 }, { "wing_high", 160, "hit" }, { "wing_high", 155 },
  { "wing_dive", 190 }, { "wing_dive", 140 }, { "idle", 235 },
})

-- Hold a precise sight line while the spear forms. The recoil comes as the ice breaks free.
spell("frost_lance", {
  { "sight", 215 }, { "sight", 100 }, { "level", 95, "hit" },
  { "level", 125 }, { "recoil", 80 }, { "recoil", 115 }, { "idle", 215 },
})

-- Stay down on one knee until the thorns reach the far end of the line.
spell("briar_wake", {
  { "uproot", 210 }, { "earth_strike", 110, "hit" }, { "earth_strike", 240 },
  { "earth_rise", 225 }, { "idle", 270 },
})

-- A long inhale, a blast that rocks the shoulders back, then a sag as the fire runs out.
spell("furnace_breath", {
  { "inhale", 275 }, { "exhale", 95, "hit" }, { "exhale", 165 },
  { "vent", 240 }, { "winded", 165 }, { "idle", 270 },
})

-- The staff tip traces a much larger arc than a hand. Both robed enemies share that rig.
local function cast_pose(id, bodies)
  bodies.stormcaller = bodies.skeleton_mage
  pose { id = id, bodies = bodies }
end

-- Player leg turns compensate for shifts of the hips. In particular Pip's foot cancels the
-- combined leg and shin rotation, keeping the sole flat through a change of weight.
cast_pose("press_ready", {
  marta = { hips = { -25, 12 }, chest = -14, head = 12, arm_b = 25, fist_b = -36, arm_a = -16, fist_a = 44, scarf = -16, thigh_a = -40, shin_a = 49, thigh_b = -22, shin_b = 23 },
  pip = { hips = { -24, 9 }, chest = -14, head = 14, arm_a = 18, staff = 17, leg_a = -35, shin_a = 46, foot_a = -11, leg_b = -32, shin_b = 36, foot_b = -4 },
  foe = { hips = { 22, 10 }, chest = 14, head = -9, arm_a = -22, arm_b = 40, cape = -16, tail = -15, leg_a = 12, leg_b = -8 },
})
cast_pose("press_out", {
  marta = { hips = { 38, 9 }, chest = 15, head = -13, arm_b = -72, fist_b = 97, open = true, arm_a = 79, fist_a = -22, scarf = 26, thigh_a = 25, shin_a = -14, thigh_b = -12, shin_b = 16 },
  pip = { hips = { 38, 8 }, chest = 14, head = -13, arm_a = -20, open = true, staff = -18, leg_a = 5, shin_a = 26, foot_a = -31, leg_b = -15, shin_b = 48, foot_b = -33 },
  foe = { hips = { -42, 8 }, chest = -16, head = 10, arm_a = 72, arm_b = -40, cape = 28, tail = 24, thigh_a = 26, shin_a = -18, thigh_b = -24, leg_a = 22, leg_b = -17 },
  skeleton_mage = { hips = { -25, 5 }, chest = -27, arm_a = -42, head = 6 },
})
cast_pose("press_ease", {
  marta = { hips = { 14, 5 }, chest = 6, head = -4, arm_b = -46, fist_b = 73, open = true, arm_a = 40, fist_a = 1, scarf = 16, thigh_a = -5, shin_a = 20, thigh_b = -6, shin_b = 14 },
  pip = { hips = { 12, 4 }, chest = 5, head = -4, arm_a = 6, open = true, staff = 6, leg_a = -6, shin_a = 23, foot_a = -17, leg_b = -15, shin_b = 28, foot_b = -13 },
  foe = { hips = { -15, 4 }, chest = -8, arm_a = 34, arm_b = -10, cape = 12, tail = 8 },
  skeleton_mage = { hips = { -12, 2 }, chest = -12, arm_a = -15 },
})
cast_pose("snare", {
  marta = { hips = { 26, 6 }, chest = 11, head = -10, arm_b = -54, fist_b = 69, open = true, arm_a = 18, fist_a = 38, scarf = 16, thigh_a = 6, shin_a = 13, thigh_b = -10, shin_b = 22 },
  pip = { hips = { 24, 4 }, chest = 10, head = -11, arm_a = -29, open = true, staff = -13, leg_a = 12, shin_a = 6, foot_a = -18, leg_b = -14, shin_b = 35, foot_b = -21 },
  foe = { hips = { -26, 4 }, chest = -10, head = 4, arm_a = 86, arm_b = 19, cape = 16, tail = 14, thigh_a = 18, thigh_b = -16, leg_a = 13, leg_b = -11 },
  skeleton_mage = { hips = { -16, 2 }, chest = -21, arm_a = -32 },
})
cast_pose("taut", {
  marta = { hips = { 4, 12 }, chest = -3, head = 4, arm_b = -55, fist_b = 106, open = true, arm_a = 55, fist_a = 29, scarf = 2, thigh_a = -16, shin_a = 44, thigh_b = -19, shin_b = 26 },
  pip = { hips = { 0, 8 }, chest = -2, head = 5, arm_a = -3, open = true, staff = 2, leg_a = -14, shin_a = 43, foot_a = -29, leg_b = -27, shin_b = 44, foot_b = -17 },
  foe = { hips = { -4, 8 }, chest = 4, arm_a = 50, arm_b = 28, thigh_a = 16, shin_a = -20, leg_a = 9, leg_b = -6 },
  skeleton_mage = { chest = 4, arm_a = -28 },
})
cast_pose("wrench", {
  marta = { hips = { -34, 20 }, chest = -28, head = 17, arm_b = 72, fist_b = -16, arm_a = 72, fist_a = -48, scarf = -32, thigh_a = -47, shin_a = 68, thigh_b = -30, shin_b = 27 },
  pip = { hips = { -32, 16 }, chest = -24, head = 13, arm_a = 19, staff = 23, leg_a = -45, shin_a = 60, foot_a = -15, leg_b = -44, shin_b = 52, foot_b = -8 },
  foe = { hips = { 36, 14 }, chest = 24, head = -14, arm_a = -36, arm_b = 44, cape = -26, tail = -24, thigh_a = 16, shin_a = -30, thigh_b = 4, shin_b = -18, leg_a = 10, leg_b = 4 },
  skeleton_mage = { hips = { 16, -8 }, chest = 32, arm_a = 20, head = -10 },
})

cast_pose("wing_low", {
  marta = { hips = { 4, 17 }, chest = 23, head = -6, arm_b = 6, fist_b = 51, arm_a = 66, fist_a = 5, scarf = 12, thigh_a = -19, shin_a = 55, thigh_b = -25, shin_b = 34 },
  pip = { hips = { 4, 16 }, chest = 18, head = -7, arm_a = 21, staff = 13, leg_a = -24, shin_a = 60, foot_a = -36, leg_b = -32, shin_b = 61, foot_b = -29 },
  foe = { hips = { -8, 15 }, chest = -20, head = 6, arm_a = 8, arm_b = -28, cape = 12, tail = 14, thigh_a = 25, shin_a = -30, leg_a = 14, leg_b = -15 },
  skeleton_mage = { hips = { -8, 10 }, chest = -18, arm_a = -39 },
})
cast_pose("wing_high", {
  marta = { hips = { 0, -6 }, chest = -13, head = -15, arm_b = -95, fist_b = 94, open = true, arm_a = 84, fist_a = 9, scarf = 18, thigh_a = -2, shin_a = 4, thigh_b = 9, shin_b = -18 },
  pip = { hips = { 0, -4 }, chest = -10, head = -14, arm_a = -41, open = true, staff = 42, foot_a = 0, leg_b = -1, shin_b = 3, foot_b = -2 },
  foe = { hips = { 0, -10 }, chest = 12, head = 9, arm_a = 128, arm_b = -42, cape = -10, tail = -22, smoke = -9 },
  skeleton_mage = { hips = { 4, -21 }, chest = 14, arm_a = 3, head = 12 },
})
cast_pose("wing_dive", {
  marta = { hips = { 26, 6 }, chest = 20, head = -13, arm_b = -48, fist_b = 89, open = true, arm_a = 24, fist_a = -20, scarf = 46, thigh_a = 6, shin_a = 13, thigh_b = -10, shin_b = 22 },
  pip = { hips = { 24, 4 }, chest = 18, head = -12, arm_a = 8, open = true, staff = -21, leg_a = 12, shin_a = 6, foot_a = -18, leg_b = -14, shin_b = 35, foot_b = -21 },
  foe = { hips = { -24, 6 }, chest = -20, head = 12, arm_a = 46, arm_b = -20, cape = 24, tail = 14, thigh_a = 18, thigh_b = -16, leg_a = 13, leg_b = -11 },
  skeleton_mage = { hips = { -8, 6 }, chest = -19, arm_a = -46 },
})

-- Sight along the leading arm and pull the other one right back, like a bowstring.
cast_pose("sight", {
  marta = { hips = { -8, 6 }, chest = -10, head = 8, arm_b = -29, fist_b = 57, arm_a = 104, fist_a = -101, scarf = -6, thigh_a = -19, shin_a = 38, thigh_b = -11, shin_b = 7 },
  pip = { hips = { -8, 6 }, chest = -8, head = 4, staff = 56, arm_a = -48, leg_a = -19, shin_a = 39, foot_a = -20, leg_b = -25, shin_b = 33, foot_b = -8 },
  foe = { hips = { 8, 4 }, chest = 8, head = -5, arm_a = 44, arm_b = -60, cape = -8, tail = -8, thigh_a = 14, shin_a = -14, leg_a = 8, leg_b = -8 },
  skeleton_mage = { hips = { 14, -12 }, chest = 18, head = -8, arm_a = 2 },
})
cast_pose("level", {
  marta = { hips = { 14, 5 }, chest = 3, head = -4, arm_b = -61, fist_b = 99, open = true, arm_a = 112, fist_a = -119, scarf = 8, thigh_a = -5, shin_a = 20, thigh_b = -6, shin_b = 14 },
  pip = { hips = { 12, 4 }, chest = 2, head = -5, arm_a = -10, open = true, staff = 63, leg_a = -6, shin_a = 23, foot_a = -17, leg_b = -15, shin_b = 28, foot_b = -13 },
  foe = { hips = { -18, 5 }, chest = -4, head = 5, arm_a = 68, arm_b = -72, cape = 5, tail = 4, thigh_a = 14, thigh_b = -12, leg_a = 8, leg_b = -8 },
  skeleton_mage = { hips = { -8, 0 }, chest = -14, head = 4, arm_a = -51 },
})
cast_pose("recoil", {
  marta = { hips = { -14, 5 }, chest = -15, head = 5, arm_b = -44, fist_b = 83, open = true, arm_a = 52, fist_a = -60, scarf = -20, thigh_a = -23, shin_a = 35, thigh_b = -13, shin_b = 9 },
  pip = { hips = { -14, 5 }, chest = -12, head = 5, arm_a = -14, open = true, staff = 43, leg_a = -25, shin_a = 37, foot_a = -12, leg_b = -23, shin_b = 27, foot_b = -4 },
  foe = { hips = { 16, 3 }, chest = 12, head = -4, arm_a = 84, arm_b = -31, cape = -14, tail = -16, leg_a = 6, leg_b = -8 },
  skeleton_mage = { hips = { 19, -6 }, chest = 21, head = -6, arm_a = -29 },
})

cast_pose("uproot", {
  marta = { hips = { -8, 6 }, chest = -20, head = 24, arm_a = -157, fist_a = 115, arm_b = -18, fist_b = 85, scarf = -6, thigh_a = -19, shin_a = 38, thigh_b = -11, shin_b = 7 },
  pip = { hips = { -8, 6 }, chest = -14, head = 20, arm_a = -111, staff = 12, leg_a = -19, shin_a = 39, foot_a = -20, leg_b = -25, shin_b = 33, foot_b = -8 },
  foe = { hips = { 8, 0 }, chest = 16, head = -19, arm_a = 146, arm_b = 29, cape = -10, tail = -17, leg_a = 6, leg_b = -6 },
  skeleton_mage = { hips = { 6, -30 }, chest = 10, arm_a = 18 },
})
cast_pose("earth_strike", {
  marta = { hips = { 24, 46 }, chest = 44, head = -13, arm_a = -19, fist_a = 100, arm_b = -74, fist_b = 36, scarf = 35, thigh_a = -11, shin_a = 81, thigh_b = -50, shin_b = 76 },
  pip = { hips = { 20, 34 }, chest = 42, head = -11, arm_a = 33, open = true, staff = 27, leg_a = -3, shin_a = 75, foot_a = -72, leg_b = -54, shin_b = 98, foot_b = -44 },
  foe = { hips = { -20, 31 }, chest = -34, head = 8, arm_a = 24, arm_b = -54, cape = 32, tail = 36, thigh_a = 35, shin_a = -40, thigh_b = -26, shin_b = -16, leg_a = 28, leg_b = -24 },
  skeleton_mage = { hips = { -16, 18 }, chest = -22, arm_a = -7 },
})
cast_pose("earth_rise", {
  marta = { hips = { 24, 22 }, chest = 19, head = -17, arm_a = 1, fist_a = 86, arm_b = -72, fist_b = 54, scarf = 22, thigh_a = -19, shin_a = 61, thigh_b = -27, shin_b = 44 },
  pip = { hips = { 24, 16 }, chest = 16, head = -16, arm_a = 4, open = true, staff = 30, leg_a = -16, shin_a = 60, foot_a = -44, leg_b = -36, shin_b = 67, foot_b = -31 },
  foe = { hips = { -18, 13 }, chest = -18, head = 14, arm_a = 44, arm_b = -24, cape = 18, tail = 20, thigh_a = 24, shin_a = -18, thigh_b = -18, leg_a = 18, leg_b = -14 },
  skeleton_mage = { hips = { -9, 10 }, chest = -14, arm_a = -18 },
})

cast_pose("inhale", {
  marta = { chest = -19, head = -18, arm_a = 94, fist_a = 19, arm_b = -84, fist_b = 114, scarf = -16 },
  pip = { chest = -16, head = -18, arm_a = 68, staff = 36 },
  foe = { hips = { 8, -5 }, chest = 10, head = 22, arm_a = 88, arm_b = -76, cape = -22, tail = -30, smoke = -20 },
  skeleton_mage = { hips = { 14, -14 }, chest = 14, head = 22, arm_a = 5 },
})
cast_pose("exhale", {
  marta = { hips = { 34, 8 }, chest = 27, head = -18, arm_a = 58, fist_a = 50, arm_b = 8, fist_b = 83, scarf = 54, thigh_a = 2, shin_a = 22, thigh_b = -11, shin_b = 29 },
  pip = { hips = { 32, 6 }, chest = 24, head = -18, arm_a = 42, staff = 12, leg_a = 7, shin_a = 19, foot_a = -26, leg_b = -15, shin_b = 43, foot_b = -28 },
  foe = { hips = { -16, 6 }, chest = -13, head = -12, arm_a = -24, arm_b = -36, cape = 35, tail = 26, smoke = 24, leg_a = 12, leg_b = -12 },
  skeleton_mage = { hips = { -18, 8 }, chest = -23, head = -12, arm_a = -24 },
})
cast_pose("vent", {
  marta = { hips = { 12, 10 }, chest = 9, head = -5, arm_a = 79, fist_a = 31, arm_b = 22, fist_b = 92, scarf = 34, thigh_a = -11, shin_a = 40, thigh_b = -15, shin_b = 23 },
  pip = { hips = { 10, 8 }, chest = 8, head = -4, arm_a = 55, staff = 24, leg_a = -8, shin_a = 36, foot_a = -28, leg_b = -23, shin_b = 42, foot_b = -19 },
  foe = { hips = { 9, 3 }, chest = 3, head = -11, arm_a = -49, arm_b = -61, cape = 18, tail = 12, smoke = 14, leg_a = 6, leg_b = -4 },
  skeleton_mage = { hips = { 9, 3 }, chest = 3, head = -11, arm_a = 2 },
})
cast_pose("winded", {
  marta = { hips = { 0, 16 }, chest = 21, head = 10, arm_a = 10, fist_a = 93, arm_b = 2, fist_b = 102, scarf = -10, thigh_a = -26, shin_a = 56, thigh_b = -21, shin_b = 32 },
  pip = { hips = { 0, 10 }, chest = 19, head = 12, arm_a = 27, staff = -4, leg_a = -24, shin_a = 52, foot_a = -28, leg_b = -26, shin_b = 49, foot_b = -23 },
  foe = { hips = { -4, 11 }, chest = -9, head = -19, arm_a = 7, arm_b = 6, cape = 4, tail = 8, smoke = -4, leg_a = 10, leg_b = -10 },
  skeleton_mage = { hips = { -4, 10 }, chest = -9, head = -19, arm_a = -4 },
})
