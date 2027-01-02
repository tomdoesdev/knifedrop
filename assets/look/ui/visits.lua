-- Browse and leave without committing. The client binds the current
-- price and checks the exact command, even after a reload.
local leave = { kind = "button", text = "Return to stacks", action = "leave", secondary = true }
local anchor = { region = "beside_hero", point = "center" }
local function offer(style, text, action)
  return {
    anchor = anchor, style = style, width = 1060, gap = 18,
    children = {
      { kind = "caption", value = "room.name" },
      { kind = "heading", value = "reward.name" },
      { kind = "text", value = "reward.benefit", height = 104 },
      { kind = "caption", value = "price", height = 120 },
      { kind = "text", value = "choice.help", height = 72 },
      { kind = "button", text = text, action = action },
      leave,
    },
  }
end

-- A room that sells a card shows the card itself, so its rules are clear.
local function sale(style, text, action)
  return {
    anchor = anchor, style = style, width = 1060, gap = 18,
    children = {
      { kind = "caption", value = "room.name" },
      { kind = "choices", source = "offers", layout = "row", gap = 32,
        each = { { kind = "card", value = "offer.card" } } },
      { kind = "caption", value = "price", height = 72 },
      { kind = "text", value = "choice.help", height = 72 },
      { kind = "button", text = text, action = action },
      leave,
    },
  }
end

-- You have the reward already, so there's no way back to the stacks. Mark a
-- place on your dice first. The button then commits.
local function carving(title, mark, text, action)
  return {
    anchor = { region = "play_area", point = "center" }, style = "teal", width = 1560, gap = 14,
    children = {
      { kind = "caption", text = title },
      { kind = "heading", value = "carving.name", height = 66 },
      { kind = "text", value = "carving.effect", height = 72 },
      {
        kind = "list", source = "dice", columns = 4, rows = 1, gap = 20,
        empty = "You have no dice.",
        each = { { kind = "die", value = "entry.die", action = mark } },
      },
      { kind = "text", value = "carving.help", height = 72 },
      { kind = "row", gap = 32, children = {
        { kind = "button", text = "Turn it down", action = "decline", secondary = true },
        { kind = "button", text = text, action = action },
      } },
    },
  }
end

return {
  carve = carving("Carve a face", "face.mark", "Carve", "carve"),
  bind = carving("Bind a die", "die.mark", "Bind", "bind"),
  shop = offer("gold", "Buy", "buy"),
  shop_card = sale("gold", "Buy", "buy"),
  bargain = offer("violet", "Accept", "accept"),
  bargain_card = sale("violet", "Accept", "accept"),
  camp = {
    anchor = anchor, style = "ember", width = 1060, gap = 14,
    children = {
      { kind = "fire", height = 286 },
      { kind = "heading", value = "room.name" },
      { kind = "caption", value = "camp.heal" },
      { kind = "text", value = "choice.help", height = 62 },
      { kind = "row", gap = 50, children = {
        { kind = "button", text = "Rest", action = "rest" },
        { kind = "button", text = "Forget", action = "forgetting", hideunavailable = true },
      } },
      leave,
    },
  },
}
