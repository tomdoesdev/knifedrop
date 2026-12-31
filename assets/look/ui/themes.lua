-- Panel styles share Knifedrop palette colors. Sizes are starting sizes
-- in logical units. Wrapped or unusually long text can shrink to fit.
local function theme(accent)
  return { accent = accent, heading = 62, text = 32, caption = 30 }
end

return {
  gold = theme("gold"),
  teal = theme("teal"),
  ember = theme("ember"),
  violet = theme("violet"),
}
