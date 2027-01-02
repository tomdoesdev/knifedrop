-- Small stable templates for exercising scope, paging and reload errors.
local function sheet(children)
  return {style = "gold", width = 1450, anchor = {region = "play_area", point = "center"}, children = children}
end
local function button(action)
  return {kind = "button", text = "Select", action = action}
end
local function text(value)
  return {kind = "text", value = value}
end
local function cards(action, optional)
  local pick = button(action)
  pick.hideunavailable = optional
  return sheet({
    {kind = "list", source = "cards", columns = 4, rows = 2, empty = "Empty", each = {
      {kind = "card", value = "entry.card", height = 200}, pick,
    }},
    button("close"),
  })
end
local function dice(action)
  return sheet({
    {kind = "list", source = "dice", columns = 4, rows = 1, gap = 20, empty = "None", each = {
      {kind = "die", value = "entry.die", action = action},
    }},
    text("die.text"), button("close"),
  })
end
return {
  dice = dice(), loan = dice("die.borrow"),
  deck = cards("entry.upgrade", true),
  forgetting = cards("entry.forget"),
  recipes = sheet({
    text("room.name"),
    {kind = "list", source = "recipes", empty = "None", each = {
      text("recipe.pair"), text("recipe.result"), button("recipe.review"),
    }},
    button("leave"),
  }),
  upgrade = sheet({
    {kind = "card", value = "current.card", height = 190},
    {kind = "choices", source = "branches", layout = "row", each = {
      {kind = "card", value = "branch.card", height = 190},
      button("branch.choose"),
    }},
    button("back"),
  }),
  merge = sheet({
    text("left.name"), text("left.effect"), text("right.name"), text("right.effect"),
    text("result.name"), text("result.effect"), button("back"), button("combine"),
  }),
}
