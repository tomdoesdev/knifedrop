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
return {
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
