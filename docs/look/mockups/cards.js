// Every fighting card in the game, as it is in assets/content, in symbols instead of words.
const a = (name, cost, art, reach, ...does) => ({ kind: 'attack', name, cost, art, reach, do: does })
const d = (name, cost, art, reach, ...does) => ({ kind: 'defend', name, cost, art, reach, do: does })
const t = (name, cost, art, reach, ...does) => ({ kind: 'trick', name, cost, art, reach, do: does })
const s = (name, cost, art, reach, ...does) => ({ kind: 'storm', name, cost, art, reach, do: does })
const g = (name, cost, art, reach, ...does) => ({ kind: 'ground', name, cost, art, reach, do: does })
const j = (name, art, ...does) => ({ kind: 'junk', name, art, do: does })

const CARDS = {
  punch: a('Punch', 2, 'punch', 2, '6 knife'),
  roundhouse: a('Roundhouse', 4, 'roundhouse', 2, '7 sweep'),
  headbutt: a('Headbutt', 1, 'headbutt', 2, '3 knife delay', '3 shield'),
  lunge: a('Lunge', 2, 'lunge', 4, '5 knife'),
  brace: d('Brace', 1, 'brace', null, '4 shield'),
  guard: d('Guard', 2, 'guard', null, '7 shield'),
  hunker: d('Hunker', 3, 'hunker', null, '11 shield'),
  feint: t('Feint', 1, 'feint', 3, 'delay'),

  jab: a('Jab', 2, 'jab', 2, '4 knife', 'bonus'),
  flurry: a('Flurry of Blows', 1, 'flurry', 2, '1 knife x3'),
  dazing: a('Dazing Headbutt', 1, 'dazing', 2, '3 knife', '@spiral'),
  pushkick: a('Push Kick', 1, 'pushkick', 2, '2 knife push'),
  uppercut: { ...a('Uppercut', 0, 'uppercut', 2, '10 knife'), bonus: true },
  slip: d('Slip', 1, 'slip', 'any', 'miss > 4 knife'),
  sidestep: d('Sidestep', 1, 'sidestep', 3, 'swap'),
  weave: d('Weave', 1, 'weave', null, '@+weave'),
  fakeout: t('Fake Out', 1, 'fakeout', null, 'bonus', 'attackcard > -1 pip'),
  breather: t('Breather', 0, 'breather', null, '4 breath', 'endturn'),

  haymaker: { ...a('Haymaker', 4, 'haymaker', 2, '13 knife'), corner: 'loud' },
  hammer: a('Hammer Fist', 3, 'hammer', 2, '7 knife', '@tilt:3'),
  throw: a('Throw', 2, 'throw', 2, '4 knife push'),
  shove: a('Shove', 2, 'shove', 2, '3 knife push', '3 shield'),
  haul: a('Haul', 1, 'haul', 'any', '2 knife drag'),

  lightning: s('Lightning', 2, 'lightning', 'any', 'wait > 10 knife'),
  totem: s('Totem', 2, 'totem', null, 'loop > 3 knife'),
  rain: s('Rain', 1, 'rain', 'all', '3 heal', '@wave:2:2'),

  steady: t('Steady Breath', 0, 'steady', null, '3 breath'),
  quick: t('Quick Thinking', 1, 'quick', null, '2 draw'),
  wildswing: a('Wild Swing', 5, 'wildswing', 2, '17 knife'),
  widekick: a('Wide Kick', 3, 'roundhouse', 2, '5 sweep'),
  barge: a('Shoulder Barge', 2, 'barge', 2, '5 knife push'),
  dirt: t('Kick Dirt', 1, 'dirt', 'any', '@tilt:3'),
  trip: a('Trip', 2, 'trip', 2, '2 knife', '@knot'),
  grit: d('Grit', 2, 'grit', null, '5 shield', '2 heal'),

  spikepit: g('Spike Pit', 1, 'pit', 2, '4 knife', 'spring > 12 knife'),
  trapdoor: g('Trapdoor', 1, 'trapdoor', 2, '@tilt:3', 'spring > 4 knife @knot'),
  snare: g('Snare', 1, 'snare', 2, 'delay', 'spring > 6 knife @tilt:3'),
  spike: { ...j('Spike', 'spike', 'held > 4 hurt'), cost: 1 },
  board: { ...j('Loose Board', 'board', 'held > @tilt:3'), cost: 1 },
  wire: { ...j('Trip Line', 'wire', 'held > 3 eye'), cost: 1 },

  fumble: j('Fumble', 'fumble', '1 attackcard > clear'),
  daze: j('Daze', 'daze', '1 card > clear'),
  wornout: j('Worn Out', 'wornout', 'no breath', '2 card > clear'),
  strain: j('Strain', 'strain', 'endturn > drop', 'camp > clear'),
  rested: t('Well Rested', 0, 'rested', null, '2 find or 8 heal'),
}
