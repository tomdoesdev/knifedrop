-- Every effect there is. An effect doesn't say what it's for, so anything can use any of them: cards.lua,
-- auras.lua and enemies.lua choose, and so can the card builder. A shader in assets/look/shaders draws
-- each one. "Add a visual effect" in docs/look/building.md explains every word here.

-- Being hit

effect { id = "tap", name = "Tap", says = "A small, quick hit.", shader = "impact", colour = "#ffe2b0", takes = 200, size = 170, solid = true }
effect {
  id = "impact", name = "Impact", says = "A solid hit.", shader = "impact", colour = "#ffc46b", takes = 280, size = 270, solid = true,
  sparks = { count = 7, speed = .7, size = 5, takes = 300, edged = true },
}
effect {
  id = "crush", name = "Crush", says = "A huge hit, with pieces flying.", shader = "impact", colour = "#ff9a4d", takes = 380, size = 420, solid = true,
  sparks = { count = 18, speed = 1, size = 8, takes = 460, edged = true },
}
effect { id = "stars", name = "Stars", says = "Stars round their head, for a moment.", shader = "stars", colour = "#ffd84d", takes = 900, size = 270, solid = true, high = true }
effect { id = "quake", name = "Quake", says = "The floor cracks under them.", shader = "quake", colour = "#e8b27a", takes = 520, size = 460, low = true, sparks = { count = 12, speed = .7, size = 7, takes = 420 } }
effect { id = "dust", name = "Dust", says = "A puff of dust.", shader = "dust", colour = "#b9a78f", takes = 520, size = 260, solid = true }
effect { id = "dust_low", name = "Dust at their feet", says = "A puff of dust along the floor.", shader = "dust", colour = "#b9a78f", takes = 560, size = 280, solid = true, low = true }
effect { id = "gust", name = "Gust", says = "Air rushing past them, for a push or a throw.", shader = "gust", colour = "#cfe6ea", takes = 360, size = 380 }
effect { id = "pull", name = "Pull", says = "Air rushing back towards whoever did it.", shader = "gust", colour = "#cfe6ea", takes = 360, size = 380, back = true }

-- Being cut

effect {
  id = "blade", name = "Slash", says = "One wide cut.", shader = "slash", colour = "#ffd9a0", takes = 300, size = 330,
  sparks = { count = 10, speed = .8, size = 6, takes = 340 },
}
effect {
  id = "pierce", name = "Pierce", says = "A point going straight through.", shader = "pierce", colour = "#ffe0b8", takes = 260, size = 340,
  sparks = { count = 6, speed = .9, size = 5, takes = 280 },
}
effect { id = "claws", name = "Claws", says = "Three cuts, side by side.", shader = "claws", colour = "#ff8f7a", takes = 340, size = 270 }
effect { id = "bite", name = "Bite", says = "Teeth snapping shut.", shader = "jaws", colour = "#ffb9a8", takes = 400, size = 230, solid = true }
effect { id = "blood", name = "Blood", says = "Long drops thrown out of a wound.", shader = "gash", colour = "#a81a12", bright = "#ea5038", takes = 420, size = 290, solid = true }

-- Fire, water, lightning and worse

effect {
  id = "fire", name = "Fire", says = "Fire going off all at once.", shader = "blaze", colour = "#f0481c", bright = "#ffe08c", takes = 480, size = 330, solid = true,
  sparks = { count = 16, speed = .8, size = 6, takes = 560, edged = true },
}
effect { id = "splash", name = "Splash", says = "Water thrown up in a crown.", shader = "splash", colour = "#5fb6d8", takes = 620, size = 330, solid = true }
effect { id = "rain", name = "Rain", says = "Rain, falling only on them.", shader = "rain", colour = "#8fc7ea", takes = 1100, size = 330 }
effect {
  id = "shock", name = "Shock", says = "A crackle of lightning.", shader = "impact", colour = "#6fdcff", takes = 300, size = 260, solid = true,
  sparks = { count = 14, speed = .9, size = 6, takes = 380, edged = true },
}
effect {
  id = "lightning", name = "Lightning", says = "It comes down on them from the ceiling.", shader = "bolt", colour = "#8fe4ff", takes = 460, size = 210, falls = 640,
  sparks = { count = 26, speed = 1, size = 8, takes = 560 },
}
effect { id = "venom", name = "Venom", says = "A thick green splash that bubbles, then runs down them.", shader = "venom", colour = "#6fae2a", bright = "#d6ee72", takes = 460, size = 250, solid = true }
effect { id = "dark", name = "Dark", says = "Shadow closing round their head.", shader = "veil", colour = "#8a5cc4", takes = 800, size = 290, solid = true, high = true }
effect { id = "possessed", name = "Possessed", says = "Shadow closing round their head, once something’s had time to get to them.", shader = "veil", colour = "#8a5cc4", takes = 800, size = 290, solid = true, high = true, after = 560 }

-- Something good, or power being used

effect { id = "mend", name = "Mend", says = "Green light lifting off them.", shader = "rise", colour = "#7fe08a", takes = 900, size = 270 }
effect { id = "breath", name = "Breath", says = "Pale light lifting off them.", shader = "rise", colour = "#a8d8f0", takes = 800, size = 250 }
effect { id = "rage", name = "Rage", says = "Red light lifting off them.", shader = "rise", colour = "#ff6a45", takes = 850, size = 290 }
effect { id = "gleam", name = "Gleam", says = "Gold light lifting off them.", shader = "rise", colour = "#ffd36b", takes = 850, size = 260 }
effect { id = "glint", name = "Glint", says = "Light slides across them, as if they’re in armour.", shader = "glint", colour = "#a9c8e0", takes = 620, size = 290, skin = true }
effect { id = "shield", name = "Shield", says = "A battered shield grows in front of them, and fades.", picture = "shield", colour = "#7fb8ff", takes = 640, size = 172 }
effect { id = "shell", name = "Shell", says = "A shell closes round them, and fades.", shader = "ward", colour = "#7fb8ff", takes = 560, size = 290 }
effect { id = "parry", name = "Parry", says = "A shell flashes as something hits it.", shader = "ward", colour = "#ffe0a0", takes = 340, size = 290, sparks = { count = 9, speed = .9, size = 5, takes = 300 } }
effect { id = "sigil", name = "Circle of signs", says = "Signs turning on the floor.", shader = "sigil", colour = "#8fd8ff", takes = 1000, size = 340, low = true }
effect { id = "grave_sigil", name = "Grave circle", says = "The same signs, in the green of a grave.", shader = "sigil", colour = "#9be36a", takes = 1000, size = 380, low = true }
effect { id = "shout", name = "Shout", says = "Rings of sound.", shader = "rings", colour = "#ffd0a0", takes = 620, size = 420 }
effect { id = "drumbeat", name = "Drumbeat", says = "Rings of sound, with a drum.", shader = "rings", colour = "#ffb445", takes = 760, size = 460, sound = "drumbeat" }
effect { id = "squeal", name = "Squeal", says = "Rings of sound, with a rat’s squeal.", shader = "rings", colour = "#ff9385", takes = 620, size = 360, sound = "people/brood_rat" }
effect { id = "taunt", name = "Taunt", says = "Rings of sound, with a yell.", shader = "rings", colour = "#ff8a5c", takes = 700, size = 480, sound = "taunt" }

-- From one person to another. lands is how long each takes to get there.

effect {
  id = "chain_lightning", name = "Chain lightning", says = "It jumps straight to them.", goes = true, shader = "bolt", colour = "#6fdcff", takes = 420, size = 150, sound = "cards/lightning",
  sparks = { count = 18, speed = .8, size = 7, takes = 460 },
}
effect { id = "arrow", name = "Arrow", says = "An arrow.", goes = true, lands = 130, shader = "arrow", colour = "#e9dcc0", takes = 160, size = 44, solid = true }
effect { id = "pebble", name = "Something thrown", says = "Something small, in an arc.", goes = true, lands = 190, shader = "orb", colour = "#c9b18a", takes = 240, size = 70 }
effect { id = "fireball", name = "Fireball", says = "A ball of fire.", goes = true, lands = 240, shader = "orb", colour = "#ff6a24", takes = 300, size = 190 }
effect { id = "water_bolt", name = "Ball of water", says = "A ball of water.", goes = true, lands = 260, shader = "orb", colour = "#4fb4e0", takes = 320, size = 180 }
effect { id = "cold_light", name = "Cold light", says = "A pale, cold light.", goes = true, lands = 240, shader = "orb", colour = "#7fe0e8", takes = 300, size = 160 }
effect {
  id = "soul_drain", name = "Soul drain", says = "Wobbling purple strands pull something out of them, back to whoever did it.", goes = true, lands = 230,
  shader = "drain", colour = "#7a1fe0", bright = "#d09aff", takes = 950, size = 190,
}

-- Ranged spells. The hook stays attached to the hand and fire follows the caster's breath.
effect { id = "pressure_wave", name = "Pressure wave", says = "A curved wall of air rolls out from the palm.", goes = true, from = "cast", lands = 280, shader = "pressure", colour = "#14bbc2", bright = "#caffff", takes = 430, size = 246 }
effect { id = "spirit_hook", name = "Spirit hook", says = "Twin hooks of purple light catch hold and reel them in.", goes = true, from = "cast", tied = true, lands = 180, shader = "hook", colour = "#b546ff", bright = "#ffcaef", takes = 760, size = 182 }
effect { id = "sun_hawk", name = "Sun hawk", says = "A hawk of light dives at them, leaving streaks of gold.", goes = true, from = "cast", lands = 420, shader = "hawk", colour = "#ff9026", bright = "#fff8b0", takes = 600, size = 340 }
effect { id = "ice_spear", name = "Ice spear", says = "A blue crystal grows to a point, then shoots straight at them.", goes = true, from = "cast", lands = 310, shader = "lance", colour = "#3b8bff", bright = "#b1faff", takes = 410, size = 154 }

-- The shards flash first. The glint sweeps across the recovering pose and
-- the flakes drift beyond its outline, where a skin shader cannot draw.
effect {
  id = "chill", name = "Chill", says = "Ice-blue light sweeps over them and snowflakes fall away.",
  shader = "glint", skin = true, colour = "#008bff", size = 290, takes = 780, after = 100, with = "snowflakes",
}
effect {
  id = "snowflakes", name = "Snowflakes", says = "A few tiny crystals of frost drift down and melt.",
  shader = "snowflakes", colour = "#369fff", bright = "#daffff", size = 305, takes = 960, after = 250, solid = true,
}

-- Keep the plain shatter available for hits that don't leave frost behind.
local function shatter(id, name, says, with)
  effect {
    id = id, name = name, says = says, with = with,
    shader = "splinter", colour = "#398aff", bright = "#bdffff", takes = 510, size = 305,
    sparks = { count = 12, speed = .7, size = 5, takes = 470 },
  }
end
shatter("splinter", "Splinter", "Ice shatters in a spray of blue splinters.")
shatter("frost_impact", "Frost impact", "Ice shatters, then a chill runs over them.", "chill")

effect { id = "brambles", name = "Brambles", says = "A row of hooked thorns tears through the floor.", goes = true, low = true, lands = 410, shader = "briars", colour = "#56bf69", bright = "#deff86", takes = 820, size = 300, solid = true }
effect { id = "briar_crown", name = "Crown of thorns", says = "Long thorns snap shut around their feet.", low = true, shader = "briars", colour = "#56bf69", bright = "#deff86", takes = 590, size = 370, solid = true, sparks = { count = 13, speed = .68, size = 6, takes = 480, edged = true } }
effect { id = "flame_jet", name = "Flame jet", says = "A narrow stream of fire billows into a rolling blaze.", goes = true, from = "breath", tied = true, lands = 220, shader = "jet", colour = "#f03715", bright = "#ffda58", takes = 700, size = 206, solid = true }
effect { id = "flare_up", name = "Flare up", says = "A short burst of flames that scatters embers.", shader = "blaze", colour = "#eb3517", bright = "#ffdb68", takes = 410, size = 205, solid = true, sparks = { count = 20, speed = .84, size = 6, takes = 510, edged = true } }

-- For as long as someone has an aura. full is how many stacks it takes to look its strongest.

effect { id = "bleeding", name = "Bleeding", says = "Blood runs down them, and drips on the floor.", colour = "#d5301f", takes = 1500, size = 100, full = 8, drips = { count = 9, size = 8 } }
effect { id = "poison", name = "Poison", says = "A few green puffs come off them.", shader = "cloud", colour = "#8fd43a", takes = 2600, size = 290, solid = true, full = 6 }
effect { id = "burning", name = "Burning", says = "A few small flames, here and there.", shader = "flames", colour = "#f0481c", takes = 1500, size = 270, solid = true, full = 6 }
effect { id = "dizzy", name = "Dizzy", says = "Stars go round their head.", shader = "stars", colour = "#ffd84d", takes = 900, size = 270, solid = true, high = true, full = 1 }
effect { id = "chained", name = "Chained", says = "Chains hold them where they are.", shader = "chains", colour = "#a9adb8", takes = 1600, size = 260, solid = true, full = 1 }
effect { id = "blind", name = "Can’t see", says = "Smoke round their head.", shader = "veil", colour = "#6f6485", takes = 1700, size = 290, solid = true, high = true, full = 1 }
effect { id = "torment", name = "Torment", says = "Something purple whispers round their head.", shader = "veil", colour = "#b05ce0", takes = 1300, size = 300, solid = true, high = true, full = 4 }
effect { id = "cracked", name = "Cracked", says = "Glowing cracks, where a blow would hurt most.", shader = "cracks", colour = "#ff5cc0", takes = 1500, size = 230, solid = true, full = 6 }
effect {
  id = "split_guard", name = "Split Guard", says = "A shield splits above their head and stays broken while they’re vulnerable.",
  picture = "shield", split = "fracture", overhead = true, colour = "#c93622", takes = 1500, size = 48, full = 6,
}
effect { id = "shelled", name = "In a shell", says = "A thin shell of light round them.", shader = "ward", colour = "#7fb8ff", takes = 1500, size = 290, full = 8 }
effect { id = "haloed", name = "Halo", says = "A gold halo round their head, and a gold edge.", shader = "gilded", picture = "halo", colour = "#e0b04a", takes = 700, size = 285, skin = true, full = 1 }
effect { id = "fired_up", name = "Fired up", says = "Red light keeps lifting off them.", shader = "rise", colour = "#ff6a45", takes = 1500, size = 280, full = 8 }
effect { id = "mending", name = "Mending", says = "Green light keeps lifting off them.", shader = "rise", colour = "#7fe08a", takes = 1900, size = 260, full = 6 }
effect {
  id = "guard", name = "Guarded", says = "Shields circle them, with a line to whoever’s guarding them.", shader = "shields", colour = "#5fb0ff", takes = 900, size = 250, solid = true, full = 1,
  link = { shader = "tether", colour = "#5fb0ff", size = 150, takes = 700 },
}

-- What looks the same whatever caused it.

moment { id = "healed", effect = "mend" }
moment { id = "breath", effect = "breath" } -- your exertion went down
moment { id = "block", effect = "shield" } -- you gained some
moment { id = "blocked", effect = "parry" } -- it stopped all of a hit
moment { id = "stopped", effect = "parry" } -- something else stopped a hit
