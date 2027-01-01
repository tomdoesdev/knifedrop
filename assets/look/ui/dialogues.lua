-- Only presentation lives here. The game supplies the visible objects,
-- forecasts and legal actions for each window. See docs/dialogues.md.
return {
  reward = {
    anchor = { region = "beside_hero", point = "center" },
    style = "gold", width = 950, gap = 26,
    children = {
      { kind = "caption", text = "REWARD" },
      { kind = "icon", value = "keepsake", height = 166 },
      { kind = "heading", value = "reward.name" },
      { kind = "text", value = "reward.benefit", height = 98 },
      { kind = "button", text = "Collect", action = "reward.claim" },
    },
  },

  take_one = {
    anchor = { region = "play_area", point = "center" },
    style = "gold", width = 1440, gap = 24,
    children = {
      { kind = "heading", value = "reward.name" },
      { kind = "text", value = "reward.benefit", height = 104 },
      {
        kind = "choices", source = "offers", layout = "row", gap = 32,
        each = {
          { kind = "card", value = "offer.card" },
          { kind = "button", text = "Take", action = "offer.take" },
        },
      },
      { kind = "button", text = "Take no card", action = "reward.none", secondary = true },
    },
  },

  keep_one = {
    anchor = { region = "play_area", point = "center" },
    style = "gold", width = 1440, gap = 32,
    children = {
      { kind = "heading", text = "Keep one" },
      {
        kind = "choices", source = "offers", layout = "row", gap = 32,
        each = {
          { kind = "card", value = "offer.card" },
          { kind = "caption", value = "offer.forecast" },
          { kind = "button", text = "Keep", action = "offer.keep" },
        },
      },
    },
  },

  equipment = {
    anchor = { region = "play_area", point = "right", x = -32 },
    style = "teal", width = 740, gap = 24,
    children = {
      { kind = "icon", value = "bag", height = 76 },
      { kind = "heading", text = "Equipment" },
      {
        kind = "list", source = "gear", columns = 1, rows = 3, gap = 22,
        empty = "No equipment found yet.",
        each = {
          { kind = "caption", value = "item.name" },
          { kind = "text", value = "item.text", height = 84 },
        },
      },
      { kind = "button", text = "Back", action = "close", secondary = true },
    },
  },
}
