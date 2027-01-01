-- Each window here shows one way to lay out a class's containers. A class
-- names its window in assets/core/classes. Every slot and grid it has must appear once,
-- under the same key. The backpack shows whatever has no place.
-- See docs/dialogues.md.
return {
  -- A weapon slot beside a grid.
  mixed = {
    anchor = { region = "play_area", point = "center" },
    style = "teal", width = 1240, gap = 20,
    children = {
      { kind = "row", gap = 40, children = {
        { kind = "column", gap = 20, children = {
          { kind = "slot", value = "weapon", height = 220 },
          { kind = "backpack", columns = 4, rows = 1, cell = 110 },
        } },
        { kind = "grid", value = "pack", columns = 4, rows = 4, cell = 112 },
      } },
      { kind = "caption", value = "detail.name" },
      { kind = "text", value = "detail.text", height = 96 },
      { kind = "row", gap = 40, children = {
        { kind = "button", text = "Turn", action = "item.turn", secondary = true },
        { kind = "button", text = "Back", action = "close", secondary = true },
      } },
    },
  },

  -- Only equipment slots.
  slots = {
    anchor = { region = "play_area", point = "center" },
    style = "teal", width = 1240, gap = 20,
    children = {
      { kind = "row", gap = 32, children = {
        { kind = "slot", value = "weapon", height = 180 },
        { kind = "slot", value = "body", height = 180 },
        { kind = "slot", value = "charm", height = 180 },
      } },
      { kind = "backpack", columns = 8, rows = 1, cell = 110 },
      { kind = "caption", value = "detail.name" },
      { kind = "text", value = "detail.text", height = 96 },
      { kind = "row", gap = 40, children = {
        { kind = "button", text = "Turn", action = "item.turn", secondary = true },
        { kind = "button", text = "Back", action = "close", secondary = true },
      } },
    },
  },

  -- Everything in one grid.
  grid = {
    anchor = { region = "play_area", point = "center" },
    style = "teal", width = 1400, gap = 20,
    children = {
      { kind = "row", gap = 40, children = {
        { kind = "grid", value = "pack", columns = 6, rows = 6, cell = 100 },
        { kind = "column", gap = 20, children = {
          { kind = "backpack", columns = 5, rows = 2, cell = 110 },
          { kind = "caption", value = "detail.name" },
          { kind = "text", value = "detail.text", height = 140 },
        } },
      } },
      { kind = "row", gap = 40, children = {
        { kind = "button", text = "Turn", action = "item.turn", secondary = true },
        { kind = "button", text = "Back", action = "close", secondary = true },
      } },
    },
  },
}
