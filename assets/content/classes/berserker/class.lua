-- The Berserker gets more dangerous as things go wrong. It has no deck, so you can only find
-- its fragments. Its own cards come later.

ability { id = "blood_for_it", name = "Blood for It", charges = 4, description = "Raise a die by as much as you like. Lose 1 health for each number.", on_use = { raise_die(1) } }

class { id = "berserker", name = "Berserker", ability = "blood_for_it", text = "The worse it gets, the harder you hit" }
