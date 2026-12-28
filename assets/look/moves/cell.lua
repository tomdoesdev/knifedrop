-- How everyone moves in the cell, where you choose who to be. They doze until you choose them, and
-- slump back down if you choose someone else. "How everyone moves" in docs/look/building.md explains
-- every word here.

clip { id = "dozing", steps = { { "doze", 1700 }, { "sit", 1700 } } }
clip { id = "wake", steps = { { "rise", 260 }, { "idle", 280 } } }
clip { id = "slump", steps = { { "rise", 240 }, { "sit", 320 } } }

pose { -- on the floor, against the wall
  id = "sit",
  bodies = {
    marta = { hips = { -34, 108 }, chest = -7, head = 36, arm_a = 23, fist_a = 46.6, arm_b = 5.7, fist_b = 58.6, thigh_a = -93.4, shin_a = -.7, thigh_b = -114.8, shin_b = 82.7, scarf = -46 },
    pip = { hips = { -24, 88 }, chest = -2, head = 14, arm_a = 8, staff = 62, stick = -53, leg_a = -122.3, shin_a = 77.1, foot_a = 45.1, leg_b = -115.7, shin_b = 79.1, foot_b = 36.6 },
  },
}
pose { -- the same, breathing in. Pip's chest stays still, because the stick would move with it
  id = "doze",
  bodies = {
    marta = { hips = { -34, 108 }, chest = -5, head = 39, arm_a = 21, fist_a = 46.6, arm_b = 3.7, fist_b = 58.6, thigh_a = -93.4, shin_a = -.7, thigh_b = -114.8, shin_b = 82.7, scarf = -44 },
    pip = { hips = { -24, 88 }, chest = -2, head = 18, arm_a = 5, staff = 62, stick = -53, leg_a = -122.3, shin_a = 77.1, foot_a = 45.1, leg_b = -115.7, shin_b = 79.1, foot_b = 36.6 },
  },
}
pose { -- halfway up. Pip slides up the wall, with both feet flat on the floor
  id = "rise",
  bodies = {
    marta = { hips = { -18, 48 }, chest = 26, head = 2, arm_a = 20, fist_a = 88, arm_b = 8, fist_b = 98, thigh_a = -82, shin_a = 80, thigh_b = -39, shin_b = 83, scarf = -22 },
    pip = { hips = { -20, 26 }, chest = 0, head = 6, arm_a = 4, staff = 24, stick = -20.5, leg_a = -62.3, shin_a = 64.6, foot_a = -2.3, leg_b = -57.3, shin_b = 58.1, foot_b = -0.8 },
  },
}
