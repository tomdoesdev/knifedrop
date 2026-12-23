-- Places to explore. This says what each floor should have in it, and the game
-- draws a new one from the seed every time. Anything locked gets an iron door, and
-- a key somewhere else on the same floor. Anything hidden is behind a fake wall,
-- so there should be a way to see through it somewhere. One piece of the gear on
-- each list is lying around too. All names are examples.

dungeon {
  id = "cellars", name = "The old cellars",
  floors = {
    {
      name = "Wine cellars", packs = 3, loot = 5, shrine = true,
      enemies = { { "skeleton" }, { "skeleton", "archer" }, { "cutthroat" }, { "skeleton", "skeleton" } },
      items = { "ration", "potion", "healing_flask", "knife", "waterskin", "oil", "bandage" },
      hidden = { "fireball", "bomb", "luxurious_ration" },
      gear = { "buckler" },
    },
    {
      name = "Flooded crypt", packs = 4, loot = 5, shrine = true,
      enemies = { { "skeleton", "archer" }, { "ghoul" }, { "skeleton", "drummer" }, { "cutthroat", "cutthroat" }, { "gravedigger" } },
      items = { "ration", "ration", "potion", "potion", "bomb", "fused_bomb", "water_flask", "flash_powder" },
      always = { "seers_gem" },
      locked = { "fireball", "luxurious_ration", "bandage" },
      gear = { "longsword" },
    },
    {
      name = "Vault", packs = 4, loot = 4, shrine = true,
      enemies = { { "skeleton", "skeleton", "archer" }, { "stalker" }, { "ghoul", "archer" }, { "skeleton", "cutthroat", "archer" }, { "skeleton", "drummer", "skeleton" } },
      items = { "ration", "potion", "potion", "bomb", "oil" },
      locked = { "idol" }, guards = { "ogre", "archer" },
      hidden = { "potion", "fireball", "sight_draught" },
      gear = { "hammer", "torch" },
    },
  },
}
