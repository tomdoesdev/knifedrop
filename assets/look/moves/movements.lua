-- The words that everyone shares for how they move. A card or an enemy says "slash", and whoever's
-- doing it has their own way to. docs/look/building.md explains each field.
--
-- clips says which clip each kind of person uses: "you" for whoever you're playing, "foe" for enemies,
-- and an ID for anyone who does it differently. Everyone needs a clip for every word.
--
-- target, self and between are the effects it has, unless the card says something else.

-- What anything uses if it doesn't say.
usual { attack = "strike", defend = "brace", other = "use", rest = "rest", shoot = "shoot", prepare = "cast" }

-- Light blows

movement { id = "strike", name = "Strike", group = "Light blows", says = "A straight blow with whatever they fight with.", clips = { you = "punch", foe = "strike" }, target = "impact" }
movement { id = "jab", name = "Jab", group = "Light blows", says = "Quick, with hardly any swing first.", clips = { you = "jab", foe = "jab" }, target = "tap" }
movement { id = "cross", name = "Cross", group = "Light blows", says = "The other hand, straight after the first.", clips = { you = "cross", foe = "jab" }, target = "tap" }
movement { id = "hook", name = "Hook", group = "Light blows", says = "Round the side.", clips = { you = "hook", foe = "swipe" }, target = "impact" }
movement { id = "kick", name = "Kick", group = "Light blows", says = "A foot in the ribs.", clips = { you = "kick", foe = "kick" }, target = "impact" }
movement { id = "sweep", name = "Leg sweep", group = "Light blows", says = "Low, to take their feet away.", clips = { you = "sweep", foe = "sweep" }, target = "dust" }

-- Heavy blows

movement { id = "smash", name = "Smash", group = "Heavy blows", says = "All their weight in one blow.", clips = { you = "haymaker", foe = "smash" }, target = "crush" }
movement { id = "bonk", name = "Bonk", group = "Heavy blows", says = "Both hands down on top of their head.", clips = { you = "bonk", foe = "bonk" }, target = "stars" }
movement { id = "uppercut", name = "Uppercut", group = "Heavy blows", says = "Up from the floor, under the chin.", clips = { you = "rising_fist", foe = "uppercut" }, target = "impact" }
movement { id = "headbutt", name = "Headbutt", group = "Heavy blows", says = "Head first.", clips = { you = "butt", foe = "butt" }, target = "impact" }
movement { id = "tackle", name = "Tackle", group = "Heavy blows", says = "Shoulder first, at a run.", clips = { you = "tackle", foe = "tackle" }, target = "impact" }
movement { id = "stomp", name = "Stomp", group = "Heavy blows", says = "A foot down, hard enough to shake the floor.", clips = { you = "stomp", foe = "stomp" }, target = "quake" }

-- Blades and teeth

movement { id = "slash", name = "Slash", group = "Blades and teeth", says = "A wide cut, all the way across.", clips = { you = "slash", foe = "slash" }, target = "blade" }
movement { id = "thrust", name = "Thrust", group = "Blades and teeth", says = "The point first.", clips = { you = "thrust", foe = "thrust" }, target = "pierce" }
movement { id = "bite", name = "Bite", group = "Blades and teeth", says = "Teeth. A person does it like a headbutt.", clips = { you = "butt", foe = "bite" }, target = "bite" }
movement { id = "claw", name = "Claw", group = "Blades and teeth", says = "A swipe with every nail.", clips = { you = "hook", foe = "swipe" }, target = "claws" }

-- Taking hold

movement { id = "grab", name = "Grab", group = "Taking hold", says = "Take hold, and pull them in.", clips = { you = "grab", foe = "grab" }, target = "pull" }
movement { id = "throw", name = "Throw", group = "Taking hold", says = "Take hold, turn, and let go.", clips = { you = "throw", foe = "throw" }, target = "gust" }

-- From where they are. They don't go over to whoever they hit.

movement { id = "shoot", name = "Shoot", group = "From far away", says = "Aim, and let go of the string.", stays = true, clips = { you = "shoot", foe = "shoot" }, between = "arrow", target = "tap" }
movement { id = "toss", name = "Toss", group = "From far away", says = "Something small, with a flick.", stays = true, clips = { you = "toss", foe = "toss" }, between = "pebble", target = "dust" }
movement { id = "cast", name = "Cast", group = "From far away", says = "Draw power in, and push it out.", stays = true, clips = { you = "cast", foe = "hex" }, self = "sigil" }
movement { id = "call", name = "Call", group = "From far away", says = "Both arms up, for something from above or below.", stays = true, clips = { you = "call", foe = "call" }, self = "sigil" }
movement { id = "drain", name = "Drain", group = "From far away", says = "Reach out, hold on, and draw something back.", stays = true, clips = { you = "drain", foe = "hex" }, between = "soul_drain", target = "dark" }

-- Ranged spells. The gesture releases the spell, then its travel time sets the beat for the hit.

movement { id = "force_push", name = "Force Push", group = "From far away", says = "Brace, then drive an open palm straight out.", stays = true, clips = { you = "force_push", foe = "force_push" }, between = "pressure_wave", target = "gust" }
movement { id = "force_pull", name = "Force Pull", group = "From far away", says = "Reach out, catch them and wrench a fist back to the ribs.", stays = true, clips = { you = "force_pull", foe = "force_pull" }, between = "spirit_hook", target = "pull" }
movement { id = "sunwing", name = "Sunwing", group = "From far away", says = "Sweep a hand up to loose a golden hawk, then point it down.", stays = true, clips = { you = "sunwing", foe = "sunwing" }, between = "sun_hawk", target = "claws" }
movement { id = "frost_lance", name = "Frost Lance", group = "From far away", says = "Take careful aim and fire a long spear of ice.", stays = true, clips = { you = "frost_lance", foe = "frost_lance" }, between = "ice_spear", target = "frost_impact" }
movement { id = "briar_wake", name = "Briar Wake", group = "From far away", says = "Strike the floor and send thorns racing along it.", stays = true, clips = { you = "briar_wake", foe = "briar_wake" }, between = "brambles", target = "briar_crown" }
movement { id = "furnace_breath", name = "Furnace Breath", group = "From far away", says = "Draw a deep breath and blow a long jet of fire.", stays = true, clips = { you = "furnace_breath", foe = "furnace_breath" }, between = "flame_jet", target = "flare_up" }

-- Not a blow

movement { id = "shout", name = "Shout", group = "On themselves", says = "As loud as they can.", stays = true, clips = { you = "shout", foe = "roar", skeleton_warrior = "yell" }, self = "shout" }
movement { id = "drum", name = "Drum", group = "On themselves", says = "Beat out a rhythm.", stays = true, clips = { you = "drum", foe = "drum" }, self = "drumbeat" }
movement { id = "power_up", name = "Power up", group = "On themselves", says = "Everything tight at once.", stays = true, clips = { you = "power_up", foe = "power_up" }, self = "rage" }
movement { id = "brace", name = "Brace", group = "On themselves", says = "Get ready to be hit.", stays = true, clips = { you = "block", foe = "brace" } }
movement { id = "dodge", name = "Dodge", group = "On themselves", says = "Lean out of the way.", stays = true, clips = { you = "dodge", foe = "dodge" } }
movement { id = "feint", name = "Feint", group = "On themselves", says = "Start to hit them, and don’t.", stays = true, clips = { you = "feint", foe = "feint" } }
movement { id = "rest", name = "Breathe", group = "On themselves", says = "One long breath.", stays = true, clips = { you = "rest", foe = "rest" } }
movement { id = "focus", name = "Focus", group = "On themselves", says = "Stop, and think.", stays = true, clips = { you = "focus", foe = "focus" } }
movement { id = "use", name = "Use", group = "On themselves", says = "Reach for something they’re carrying.", stays = true, clips = { you = "reach", foe = "use" } }
movement { id = "plant", name = "Plant", group = "On themselves", says = "Bend down, and set something on the floor.", stays = true, clips = { you = "plant", foe = "plant" }, self = "dust_low" }
