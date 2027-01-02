-- The keys that tests press, so the shipped ones can change freely.
-- The keys for each action. List as many as you like. The game shows the
-- first one that works where the player is. Mouse buttons are MouseRight and
-- MouseMiddle. See docs/tech.md.
return {
  -- Everywhere
  confirm = { "Enter" },
  back = { "Escape" },
  cancel = { "MouseRight" }, -- like back, but never opens the menu
  skip = { "Space" },
  deck = { "D" },
  dice = { "F" },

  -- Moving around a window, or moving an item you picked up with confirm
  next = { "Tab" },
  left = { "ArrowLeft" },
  right = { "ArrowRight" },
  up = { "ArrowUp" },
  down = { "ArrowDown" },

  -- The table
  room_1 = { "1" },
  room_2 = { "2" },
  room_3 = { "3" },
  inventory = { "E" },
  peek = { "L" },
  swap = { "H" },

  -- A fight
  end_turn = { "E" },

  -- Holding an item. These get the arrows only while the mouse holds it.
  -- With the keyboard the arrows move the item, so each needs another key.
  turn_left = { "ArrowLeft", "ArrowUp", "Q" },
  turn_right = { "ArrowRight", "ArrowDown", "R" },

  -- The layout preview, for authors
  next_sample = { "N" },
  previous_sample = { "P" },
  reload = { "R" },
  guides = { "G" },
}
