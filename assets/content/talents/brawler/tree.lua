-- The Brawler bends exertion: the more tired you are, the more dangerous you get.
--
-- A tree's "keystones" are who you could be, and you choose one as you start. "minors" are
-- for anyone in the tree. Each keystone says which majors it leads to.
--
-- striker/       the Striker, with a file for each thing they're good at
-- heavy_hands.lua, grappler.lua   the other keystones, and their cards
-- majors.lua     majors that any of them can lead to
-- minors.lua     every minor

tree {
  id = "brawler", name = "Brawler", text = "The more exertion you use, the more dangerous you get",
  keystones = { "striker", "heavy_hands", "grappler" },
  minors = { "warmed_up", "grudge", "stubborn", "shake_it_off", "openings", "follow_through", "pile_up", "cover_up" },
}
