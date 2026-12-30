-- A stack pins danger when you first see the prize. One fight is worth
-- 1 to 3. Old stair recordings used combined fights worth up to 9.
local function tier(row, danger)
  if row.stacks then return danger end
  if danger >= 9 then return 3 end
  if danger >= 5 then return 2 end
  return 1
end

delve_card {
  id = "unknown_memory", name = "Unknown memory", kind = "prize",
  text = "choose 1 of 3 cards to add to your deck. With 5 or more danger, choose 1 of 4 cards. With 9 or more danger, choose 2 of 4 cards",
  signs = { "danger > find", "5 danger > +1 find" },
  tiers = {
    { text = "choose 1 of 3 cards", signs = { "3 find" } },
    { text = "choose 1 of 4 cards", signs = { "4 find" } },
    { text = "choose 2 of 4 cards", signs = { "4 find > 2 card" } },
  },
  on_claim = function(row, danger)
    local value = tier(row, danger)
    local choices, picks = 3, 1
    if value >= 2 then choices = 4 end
    if value >= 3 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}

delve_card {
  id = "chest", name = "Chest", kind = "prize",
  text = "find 1 item. With 5 or more danger, find 2 items. With 9 or more danger, find 3 items",
  signs = { "danger > items", "5 danger > +1 items" },
  tiers = {
    { text = "find 1 item", signs = { "1 items" } },
    { text = "find 2 items", signs = { "2 items" } },
    { text = "find 3 items", signs = { "3 items" } },
  },
  on_claim = function(row, danger)
    row:find_items(tier(row, danger))
  end,
}
