-- "danger" is from the last fight you'd won when you first saw the prize, or 1 before any. It's 1 to 3,
-- and "tiers" says what each of those is worth, so keep them matching what "on_claim" does.

delve_card {
  id = "unknown_memory", name = "Unknown memory", kind = "prize",
  tiers = {
    { text = "choose 1 of 3 cards", signs = { "3 find" } },
    { text = "choose 1 of 4 cards", signs = { "4 find" } },
    { text = "choose 2 of 4 cards", signs = { "4 find > 2 card" } },
  },
  on_claim = function(row, danger)
    local choices, picks = 3, 1
    if danger >= 2 then choices = 4 end
    if danger >= 3 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}

delve_card {
  id = "chest", name = "Chest", kind = "prize",
  tiers = {
    { text = "find 1 item", signs = { "1 items" } },
    { text = "find 2 items", signs = { "2 items" } },
    { text = "find 3 items", signs = { "3 items" } },
  },
  on_claim = function(row, danger) row:find_items(danger) end,
}
