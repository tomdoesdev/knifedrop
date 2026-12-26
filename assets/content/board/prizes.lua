-- Prizes. "on_claim" is what one pays when the round ends, for the danger of every fight
-- you've won that it touches. It isn't called if there weren't any.

delve_card {
  id = "unknown_memory", name = "Unknown memory", kind = "prize",
  text = "choose 1 of 3 cards for your own deck. With 5 danger, it's 1 of 4. With 9, take 2 of them",
  signs = { "danger > find", "5 danger > +1 find" },
  on_claim = function(row, danger)
    local choices, picks = 3, 1
    if danger >= 5 then choices = 4 end
    if danger >= 9 then picks = 2 end
    row:offer_memories(choices, picks)
  end,
}

delve_card {
  id = "chest", opens = "monster", name = "Chest", kind = "prize",
  text = "find an item. With 5 danger, it's 2 items. With 9, it's 3",
  signs = { "danger > items", "5 danger > +1 items" },
  on_claim = function(row, danger)
    local items = 1
    if danger >= 5 then items = 2 end
    if danger >= 9 then items = 3 end
    row:find_items(items)
  end,
}
