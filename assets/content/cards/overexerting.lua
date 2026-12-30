-- What overexerting costs you. It's all over when the fight ends. All numbers are examples.

-- "locks" is how much of your exertion locks each time, for the rest of the fight. "leaves" is how much
-- never locks. Once that's all you have, overexerting costs you your next turn instead.
overexertion { id = "overexertion", name = "Overexertion", locks = 2, leaves = 4 }

-- You also get one of these. It doesn't have "clear", so nothing gets rid of it until the fight ends.
-- But you discard it with the rest of your hand. The rules name "strain" themselves.
card {
  id = "strain", name = "Strain",
  description = "This takes the place of a better card until the fight ends.",
  text = "this takes the place of a better card. It leaves your deck when the fight ends",
}
