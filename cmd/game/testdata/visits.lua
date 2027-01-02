-- Minimal offers for validation. None of these choices can execute in preview.
local anchor = {region = "play_area", point = "center"}
local leave = {kind = "button", action = "leave", text = "Leave", secondary = true}
local function offer(action)
  return {style = "gold", width = 900, anchor = anchor, children = {
    {kind = "heading", value = "room.name"},
    {kind = "text", value = "reward.name"},
    {kind = "text", value = "reward.benefit"},
    {kind = "text", value = "price"},
    {kind = "text", value = "choice.help"},
    {kind = "button", action = action, text = "Take"}, leave,
  }}
end
local function sale(action)
  return {style = "gold", width = 900, anchor = anchor, children = {
    {kind = "heading", value = "room.name"},
    {kind = "choices", source = "offers", layout = "row", each = {{kind = "card", value = "offer.card"}}},
    {kind = "text", value = "price"},
    {kind = "text", value = "choice.help"},
    {kind = "button", action = action, text = "Take"}, leave,
  }}
end
local function carving(mark, action)
  return {style = "gold", width = 1500, anchor = anchor, children = {
    {kind = "heading", value = "carving.name"},
    {kind = "text", value = "carving.effect"},
    {kind = "list", source = "dice", columns = 4, rows = 1, gap = 20, empty = "None", each = {
      {kind = "die", value = "entry.die", action = mark},
    }},
    {kind = "text", value = "carving.help"},
    {kind = "button", action = action, text = "Take"},
    {kind = "button", action = "decline", text = "Leave", secondary = true},
  }}
end
return {
  carve = carving("face.mark", "carve"), bind = carving("die.mark", "bind"),
  shop = offer("buy"), bargain = offer("accept"),
  shop_card = sale("buy"), bargain_card = sale("accept"),
  camp = {style = "gold", width = 900, anchor = anchor, children = {
    {kind = "heading", value = "room.name"},
    {kind = "text", value = "camp.heal"},
    {kind = "text", value = "choice.help"},
    {kind = "row", children = {
      {kind = "button", action = "rest", text = "Rest"},
      {kind = "button", action = "forgetting", text = "Forget", hideunavailable = true},
    }}, leave,
  }},
}
