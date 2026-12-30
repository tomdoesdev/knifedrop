-- Place a stop in an order or pool in dungeons.lua. A merchant keeps its
-- wares between visits. Other stops leave the pile after one choice.
-- Arrival threat is only for legacy stairs. Stacks charge the first
-- transaction or the amount in an offer, so a look around is free.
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

-- A vault is yours if you open it, but that's loud.
delve_stop {
  id = "vault", name = "Vault", picks = 1,
  offers = { { name = "Open it", does = { items { 2, 3, 3 }, threat { 10, 14, 18 } } } },
}

-- The guaranteed Camp gives you one service before leaving the level.

-- A star costs more if the card has one already.
local function star_price(offer) return 12 * offer.stars end

delve_stop {
  id = "camp", name = "Camp", on_arrive = { threat(1) }, picks = 1,
  text = "choose 1: sleep, dream about a card, or forget one",
  offers = {
    { name = "Sleep", does = { rest(), heal_part(40) } },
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
  id = "merchant", name = "Merchant", merchant = true, on_arrive = { threat(1) },
  text = "spend your memories on cards, stars, equipment and slots", offers = wares(0),
}

-- Resolve an event once when you first see it, including a Lantern peek.

delve_stop {
  id = "event", name = "Unknown", on_arrive = { threat(1) }, text = "anything could be here",
  one_of = { "echo", "bandolier", "strange_merchant", "bone_carver", "last_game" },
}

delve_stop {
  id = "echo", name = "Echoing Hall", picks = 1,
  text = "a memory repeats itself off the walls",
  offers = {
    { name = "Catch the echo", does = { copy_fragment() } },
    { name = "Listen", does = { memories(8) } },
  },
}

delve_stop {
  id = "bandolier", name = "Old Bandolier", picks = 1,
  text = "somebody left this behind, with the pockets still full",
  offers = {
    { name = "Wear it", does = { equipment_slot(1) } },
    { name = "Empty the pockets", does = { items(1) } },
  },
}

delve_stop {
  id = "strange_merchant", name = "Strange Merchant", merchant = true, art = "merchant",
  text = "sells what other merchants do, for less",
  offers = wares(4),
}

-- These change your dice for the rest of the run. dice.lua says what each enchantment does.

delve_stop {
  id = "bone_carver", name = "Bone Carver", picks = 1,
  text = "a skeleton with a small knife holds out its hand for your dice",
  offers = {
    { name = "Ask for an edge", does = { enchant("jagged") } },
    { name = "Ask for a shell", does = { enchant("guarded") } },
    { name = "Ask for a face", does = { enchant("grim") } },
    { name = "Let it cut deep", does = { enchant("weighted"), enchant("cracked", { opposite = true }) } },
  },
}

delve_stop {
  id = "last_game", name = "The Last Game", picks = 1,
  text = "two gamblers died before they finished, and their dice are still on the table",
  offers = {
    { name = "Swap with the cheat", does = { swap_die("loaded_die") } },
    { name = "Swap with the other one", does = { swap_die("worn_die") } },
    { name = "Play it out", does = { enchant("restless") } },
  },
}
