-- The Shaman bends where everyone stands: you claim the ground, then put them on it. None of
-- the keystones has a rule of its own yet, and there are no minors.
--
-- lightning.lua, totem.lua, rain.lua   each keystone, its card, and the majors about it
--
-- Every keystone can lead to every major, and each major brings another card to use it with,
-- whoever you are.

tree {
  id = "shaman", name = "Shaman", text = "You place magic in the enemy line, then move enemies into it",
  keystones = { "lightning", "totem", "rain" },
}
