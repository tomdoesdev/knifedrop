-- Lists reserve the same footprint on every page. The client binds
-- each visible entry and never derives a command from a label.
local center = { region = "play_area", point = "center" }
local back = { kind = "button", action = "close", text = "Back", secondary = true }
local function deck(title, action, label, optional)
  return {
    anchor = center, width = 1500, style = "gold", gap = 14,
    children = {
      { kind = "heading", text = title, height = 66 },
      {
        kind = "list", source = "cards", columns = 4, rows = 2, gap = 18,
        empty = "Your deck is empty.",
        each = {
          { kind = "card", value = "entry.card", height = 284 },
          { kind = "button", text = label, action = action, secondary = true, hideunavailable = optional },
        },
      },
      back,
    },
  }
end

-- Your four dice, side by side. The text says what the one you point at does.
local function dice(title, hint, action)
  return {
    anchor = center, width = 1560, style = "gold", gap = 18,
    children = {
      { kind = "heading", text = title, height = 66 },
      { kind = "text", text = hint, height = 48 },
      {
        kind = "list", source = "dice", columns = 4, rows = 1, gap = 20,
        empty = "You have no dice.",
        each = { { kind = "die", value = "entry.die", action = action } },
      },
      { kind = "text", value = "die.text", height = 150 },
      back,
    },
  }
end

-- Both comparisons use the same frame. Keep each action with the
-- object it changes, even when a designer rearranges the columns.
local function comparison(title, detail, columns, footer)
  return {
    anchor = center, style = "teal", width = 1540, gap = 24,
    children = {
      { kind = "heading", text = title },
      { kind = "text", text = detail, height = 54 },
      { kind = "row", gap = 32, children = columns },
      footer,
    },
  }
end
local function piece(role, name, effect)
  return { kind = "column", gap = 18, children = {
    { kind = "caption", text = role },
    { kind = "heading", value = name, height = 118 },
    { kind = "text", value = effect, height = 178 },
  } }
end
local cancel = { kind = "button", text = "Back", action = "back", secondary = true }

return {
  deck = deck("Your deck", "entry.upgrade", "Upgrade", true),
  forgetting = deck("Choose a card to forget", "entry.forget", "Forget"),
  dice = dice("Your dice", "Point at a die to see what it does."),
  loan = dice("Borrow a die", "Choose a die for an extra roll. It sits out next turn.", "die.borrow"),
  recipes = {
    anchor = { region = "beside_hero", point = "center" },
    width = 1180, style = "ember", gap = 24,
    children = {
      { kind = "heading", value = "room.name" },
      {
        kind = "list", source = "recipes", columns = 1, rows = 3, gap = 28,
        empty = "No matching pieces yet.",
        each = {
          { kind = "caption", value = "recipe.pair", height = 58 },
          { kind = "row", gap = 12, children = {
            { kind = "text", value = "recipe.result", height = 70 },
            { kind = "button", action = "recipe.review", text = "Compare", secondary = true },
          } },
        },
      },
      { kind = "button", text = "Return to stacks", action = "leave", secondary = true },
    },
  },
  upgrade = comparison("Choose one upgrade", "Costs one upgrade   ·   Only this copy changes", {
    { kind = "column", gap = 14, children = {
      { kind = "card", value = "current.card", height = 418 },
      { kind = "caption", text = "Current card", height = 96 },
    } },
    -- One template keeps each portrait and its command on the same branch.
    { kind = "choices", source = "branches", layout = "row", gap = 32,
      each = {
        { kind = "card", value = "branch.card", height = 418 },
        { kind = "button", text = "Choose", action = "branch.choose" },
      },
    },
  }, cancel),
  merge = comparison("Combine equipment", "The finished piece replaces both ingredients.", {
    piece("First piece", "left.name", "left.effect"),
    piece("Second piece", "right.name", "right.effect"),
    piece("Finished piece", "result.name", "result.effect"),
  }, { kind = "row", gap = 32, children = {
    cancel, { kind = "button", action = "combine", text = "Combine" },
  } }),
}
