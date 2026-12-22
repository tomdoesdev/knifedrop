-- Places to explore. Rooms sit on a 3 by 3 map, written like the squares in a
-- fight, so b1 is the middle of the bottom row. Doors join rooms that are side
-- by side, and ask what's true about you, never what you're carrying. All names
-- are examples.

dungeon {
  id = "cellars", name = "The old cellars", start = "stairs",
  rooms = {
    {
      id = "stairs", name = "Stairs", at = "b1", exit = true,
      text = "Daylight falls down the steps behind you. You can leave whenever you like.",
      hint = "a little daylight",
    },
    {
      id = "hall", name = "Hall", at = "b2",
      text = "Everything down here seems to meet in this hall. The door to the north is iron.",
      hint = "a wide, empty space",
      items = { "ration" },
    },
    {
      id = "guardroom", name = "Guardroom", at = "a2",
      text = "Two bunks, a table, and a hook on the wall for keys.",
      hint = "bones scraping on stone",
      enemies = { { id = "skeleton", at = "a1" }, { id = "archer", at = "a3" } },
      items = { "iron_key" },
    },
    {
      id = "chapel", name = "Chapel", at = "c2",
      text = "A saint with one eye. The other socket held something that shines.",
      hint = "someone breathing, slowly",
      enemies = { { id = "skeleton", at = "b1" }, { id = "cutthroat", at = "b3" } },
      items = { "seers_gem" },
    },
    {
      id = "storeroom", name = "Storeroom", at = "b3",
      text = "Shelves of dusty jars. The east wall is the only thing in here with no dust on it.",
      hint = "it smells of oil and old bread",
      items = { "potion", "bomb", "ration" },
    },
    {
      id = "vault", name = "Vault", at = "c3",
      text = "Somebody went to a lot of trouble to hide this.",
      hint = "something gold",
      enemies = { { id = "ogre", at = "b1" } },
      items = { "idol" },
    },
  },
  doors = {
    { from = "stairs",    to = "hall" },
    { from = "hall",      to = "guardroom" },
    { from = "hall",      to = "chapel" },
    { from = "hall",      to = "storeroom", needs = "opens_iron" },
    { from = "storeroom", to = "vault",     needs = "true_sight", hidden = true },
  },
}
