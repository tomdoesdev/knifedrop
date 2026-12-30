-- How you get out of the cell. A stranger in a hood unlocks the gate, and you run for it.
--
-- Everything's in milliseconds, apart from speed, which is how many steps you run in each one.
-- "How everyone moves" in docs/look/building.md explains the other words.
escape {
  arrives = 1150, -- the stranger comes down the passage
  unlocks = 620,  -- and turns the key
  opens = 520,    -- the gate swings open
  waits = 420,    -- the stranger gets out of the way, and waves you through
  speed = .72,    -- you run
  lingers = 420,  -- the stranger's there by themself, before it goes dark
}

clip { id = "run", steps = { { "stride_a", 135 }, { "stride_b", 135 } } }

pose {
  id = "stride_a",
  bodies = {
    marta = { hips = { 6, -8 }, chest = 16, head = -8, arm_a = 34, fist_a = -10, arm_b = -30, fist_b = -8, thigh_a = -62, shin_a = 55, thigh_b = 54, shin_b = 20, scarf = 30 },
    pip = { hips = { 6, -8 }, chest = 15, head = -8, staff = 26, arm_a = 22, leg_a = -56, shin_a = 50, foot_a = 0, leg_b = 30, shin_b = 52, foot_b = 10 },
  },
}
pose {
  id = "stride_b",
  bodies = {
    marta = { hips = { 6, -8 }, chest = 13, head = -6, arm_a = -26, fist_a = 8, arm_b = 26, fist_b = -4, thigh_a = 28, shin_a = 42, thigh_b = -34, shin_b = 33, scarf = 18 },
    pip = { hips = { 6, -8 }, chest = 12, head = -6, staff = 18, arm_a = -14, leg_a = 30, shin_a = 52, foot_a = 10, leg_b = -56, shin_b = 50, foot_b = 0 },
  },
}

-- The stranger only ever comes to open the gate. They use the enemies' clips: "cast" is turning the key,
-- and "strike" is waving you through.
pose { id = "idle", bodies = { stranger = {} } }
pose { id = "breathe", bodies = { stranger = { hips = { 0, 2 }, chest = 1, head = -1.5, arm_a = 3 } } }
pose { id = "step", bodies = { stranger = { hips = { 0, -5 }, chest = -4, head = 3, arm_a = -9 } } }
pose { id = "cast", bodies = { stranger = { hips = { -6, 0 }, chest = -4, head = -4, arm_a = 17 } } }
pose { id = "wind_up", bodies = { stranger = { chest = 3, head = -6, arm_a = 74 } } }
pose { id = "strike", bodies = { stranger = { chest = 0, head = -9, arm_a = 22 } } }
