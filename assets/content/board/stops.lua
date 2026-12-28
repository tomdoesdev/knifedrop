-- Where the paths on a level's map lead. The dungeon says which ones there could be, in dungeons.lua.
--
-- Some have a stair on the way, and you're at the others at once. Those are "quiet". What's in
-- "on_arrive" happens when you get there, and "on_open" is only if you choose to open it. "guard"
-- waits at the end of the stair before it. An elite's guard is chosen for each map instead.
--
-- "offers" is what you can choose from, and "picks" is how many you can take. Leave "picks" out for
-- as many as you can pay for. Each offer has a "price" in memories, which can be a function of
-- offer.stars (on the card you chose), offer.bought (how many you've had this run) and offer.level.
-- "most" is how many you can take at one stop, and "limit" is how many in a whole run. An offer does
-- what's in "does", or sells "count" different things from "stock": "cards" from your classes, or
-- "items" from the dungeon. For items, "owned" is the chance, in percent, that 1 of them is a piece you
-- have, and "swap" is how many spare copies you can give for one instead of paying.
--
-- "one_of" is for a stop that turns out to be another one when you get there.
--
-- Every number here is an example.

-- Fights.

delve_stop { id = "fight", name = "Fight", text = "nobody guards it, and there's nothing extra to find", signs = { "danger" } }

delve_stop { id = "vault", name = "Vault", on_open = { items { 2, 3, 3 }, threat { 10, 14, 18 } } }

delve_stop { id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { items { 2, 3, 3 } } }

delve_stop { id = "elite", name = "Elite", on_arrive = { imbue_slot(1), offer_fragments(3) } }

-- Quiet stops. Each adds a little threat, so a long, safe path costs you something.

delve_stop { id = "stairs", name = "Stairs", quiet = true, on_arrive = { go_down() } }

-- A star costs more if the card has one already.
local function star_price(offer) return 12 * offer.stars end

delve_stop {
  id = "camp", name = "Camp", quiet = true, on_arrive = { threat(1) }, picks = 1,
  text = "choose 1: sleep, dream about a card, or forget one",
  offers = {
    { name = "Sleep", does = { rest(), heal_part(40), clear_strain(3) } },
    { name = "Dream", price = star_price, does = { add_star() } },
    { name = "Forget", does = { forget_card() } },
  },
}

-- What any merchant sells.
local function wares(cheaper)
  return {
    { name = "Card", price = 10 - cheaper, stock = "cards", count = 3 },
    { name = "Equipment", price = 14 - cheaper, stock = "items", count = 2, owned = 100, swap = 2 },
    { name = "Star", price = function(offer) return star_price(offer) + 4 - cheaper end, does = { add_star() } },
    { name = "Equipment slot", price = 18 - cheaper, does = { equipment_slot(1) } },
    { name = "Imbue slot", limit = 2, price = function(offer) return 24 + 16 * offer.bought - cheaper end, does = { imbue_slot(1) } },
    { name = "Forget a card", price = 16 - cheaper, does = { forget_card() } },
  }
end

delve_stop {
  id = "merchant", name = "Merchant", quiet = true, on_arrive = { threat(1) },
  text = "spend your memories on cards, stars, equipment and slots", offers = wares(0),
}

-- Events. You don't know which one it is until you get there.

delve_stop {
  id = "event", name = "Unknown", quiet = true, on_arrive = { threat(1) }, text = "anything could be here",
  one_of = { "echo", "bandolier", "strange_merchant" },
}

delve_stop {
  id = "echo", name = "Echoing Hall", quiet = true, picks = 1,
  text = "a memory repeats itself off the walls",
  offers = {
    { name = "Catch the echo", does = { copy_fragment() } },
    { name = "Listen", does = { memories(8) } },
  },
}

delve_stop {
  id = "bandolier", name = "Old Bandolier", quiet = true, picks = 1,
  text = "somebody left this behind, with the pockets still full",
  offers = {
    { name = "Wear it", does = { equipment_slot(1) } },
    { name = "Empty the pockets", does = { items(1) } },
  },
}

delve_stop {
  id = "strange_merchant", name = "Strange Merchant", quiet = true,
  text = "sells what other merchants do, for less",
  offers = wares(4),
}
