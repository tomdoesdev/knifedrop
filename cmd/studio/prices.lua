-- What 1 of each thing a card does is worth, for the estimates in Studio's trials. 1 point is 1
-- damage to 1 enemy. Change a number here and run a trial again.
--
-- It's a guide for finding cards to look at, and not a rule. Playing says whether a card is
-- right. All of these numbers are examples.

prices {
  damage = 1,
  block = .9, -- it's gone next turn
  heal = 1.2, -- it isn't
  delay = 7,  -- each turn that it holds an enemy back
}
