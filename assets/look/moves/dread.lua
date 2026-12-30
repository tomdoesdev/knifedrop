-- How the music gets worse as threat rises. Something wakes up over the top of whatever's playing,
-- and it gets a little louder with every point.
--
-- Each layer is a file in assets/sound/music. It's silent up to "from", and as loud as it gets at
-- "full". Both are amounts of threat. "loud" is from 0 to 1. Let the layers overlap, so that
-- there's always one of them rising. All the numbers are examples.
dread {
  layers = {
    { tune = "dread_asleep",   from = 0,  full = 25,  loud = 1 }, -- it's breathing
    { tune = "dread_whispers", from = 10, full = 55,  loud = 1 }, -- it knows about you
    { tune = "dread_falling",  from = 35, full = 80,  loud = 1 }, -- it's looking for you
    { tune = "dread_heart",    from = 55, full = 100, loud = 1 }, -- it's nearly found you
  },

  -- The tune underneath gets quieter by this much.
  sinks = { from = 0, full = 100, by = .25 },

  -- How much of all that you hear over each tune. It's less in a fight, so that you can hear what
  -- hits you. A tune that isn't here has none.
  places = { dungeon = 1, fight = .9, camp = .7 },

  -- How many seconds a layer takes to go from nothing to as loud as it gets. Opening a vault adds a
  -- lot of threat at once, and it should creep up on you.
  settles = 6,
}
