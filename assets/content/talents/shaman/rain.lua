-- Rain falls on everyone. It has no majors of its own yet.

-- What each major leads to is the same, whichever you take. They're in lightning.lua and
-- totem.lua.
local second = { "rooted", "grounded", "eye_of_the_storm" }
local third = { "endless_storm", "circle", "thunderhead" }

talent {
  id = "rain", name = "Rain", cards = { "rain", "rain" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = second, shifting_ground = second, gathering_storm = second,
    rooted = third, grounded = third, eye_of_the_storm = third,
  },
}
card {
  id = "rain", name = "Rain", cost = 1,
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}
