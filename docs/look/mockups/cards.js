// Every fighting card in the game, as it is in assets/content, in symbols instead of words.
const a = (name, cost, art, range, ...does) => ({ kind: 'attack', name, cost, art, range, do: does })
const d = (name, cost, art, range, ...does) => ({ kind: 'defend', name, cost, art, range, do: does })
const t = (name, cost, art, range, ...does) => ({ kind: 'trick', name, cost, art, range, do: does })
const s = (name, cost, art, range, ...does) => ({ kind: 'storm', name, cost, art, range, do: does })
const g = (name, cost, art, range, ...does) => ({ kind: 'ground', name, cost, art, range, do: does })
const j = (name, art, ...does) => ({ kind: 'junk', name, art, do: does })

const CARDS = {
  punch: a('Punch', 2, 'punch', '1-2', '6 knife', 'target > 2 shield'),
  roundhouse: a('Roundhouse', 4, 'roundhouse', null, '7 sweep'),
  headbutt: a('Headbutt', 1, 'headbutt', null, '3 knife delay', '3 shield'),
  lunge: a('Lunge', 2, 'lunge', '3-4', '5 knife', 'target > @tilt:3'),
  brace: d('Brace', 1, 'brace', null, '4 shield'),
  guard: d('Guard', 2, 'guard', null, '7 shield'),
  hunker: d('Hunker', 3, 'hunker', null, '11 shield'),
  feint: t('Feint', 1, 'feint', null, 'delay'),

  jab: a('Jab', 2, 'jab', '1-2', '4 knife', 'bonus', 'target > @tilt:3'),
  flurry: a('Flurry of Blows', 1, 'flurry', null, '1 knife x3'),
  dazing: a('Dazing Headbutt', 1, 'dazing', null, '3 knife', '@spiral'),
  pushkick: a('Push Kick', 1, 'pushkick', '1-2', '2 knife push', 'target > 3 shield'),
  uppercut: { ...a('Uppercut', 0, 'uppercut', null, '10 knife'), bonus: true },
  sand: d('Pocket Sand', 1, 'sand', null, '@blind::1'),
  sidestep: d('Sidestep', 1, 'sidestep', null, 'swap'),
  weave: d('Weave', 1, 'weave', null, '@+weave'),
  fakeout: t('Fake Out', 1, 'fakeout', null, 'bonus', 'attackcard > -1 pip'),
  breather: t('Breather', 0, 'breather', null, '4 breath', 'endturn'),

  haymaker: { ...a('Haymaker', 4, 'haymaker', '1-2', '13 knife', 'target > @tilt:3'), corner: 'loud' },
  hammer: a('Hammer Fist', 3, 'hammer', '1-2', '7 knife', '@tilt:3', 'target > draw'),
  throw: a('Throw', 2, 'throw', '1-2', '4 knife push', 'target > @tilt:3'),
  shove: a('Shove', 2, 'shove', null, '3 knife push', '3 shield'),
  haul: a('Haul', 1, 'haul', '4-6', '2 knife drag', 'target > @tilt:3'),

  lightning: s('Lightning', 2, 'lightning', null, 'wait > 10 knife'),
  totem: s('Totem', 2, 'totem', null, 'loop > 3 knife'),
  rain: s('Rain', 1, 'rain', 'all', '3 heal', '@tilt:2:2'),

  steady: t('Steady Breath', 0, 'steady', null, '1 breath', '@+haste:1:2'),
  quick: t('Quick Thinking', 1, 'quick', null, '2 draw'),
  wildswing: a('Wild Swing', 5, 'wildswing', null, '17 knife'),
  widekick: a('Wide Kick', 3, 'roundhouse', null, '5 sweep'),
  barge: a('Shoulder Barge', 2, 'barge', '1-2', '5 knife push', 'target > 3 shield'),
  dirt: t('Kick Dirt', 1, 'dirt', null, '@tilt:3'),
  trip: a('Trip', 2, 'trip', null, '2 knife', '@spiral'),
  grit: d('Grit', 2, 'grit', null, '5 shield', '@+plate:1:2'),

  spikepit: g('Spike Pit', 1, 'pit', null, '4 knife', 'spring > 12 knife'),
  trapdoor: g('Trapdoor', 1, 'trapdoor', null, '@tilt:3', 'spring > 4 knife @spiral'),
  snare: g('Snare', 1, 'snare', null, 'delay', 'spring > 6 knife @tilt:3'),
  spike: { ...j('Spike', 'spike', 'held > 4 hurt'), cost: 1 },
  board: { ...j('Loose Board', 'board', 'held > @tilt:3'), cost: 1 },
  wire: { ...j('Trip Line', 'wire', 'held > 3 eye'), cost: 1 },

  fumble: j('Fumble', 'fumble', '1 attackcard > clear'),
  daze: j('Daze', 'daze', '1 card > clear'),
  wornout: j('Worn Out', 'wornout', 'no breath', '2 card > clear'),
  strain: j('Strain', 'strain', 'endturn > drop', 'camp > clear'),
  rested: t('Well Rested', 0, 'rested', null, '2 find or 8 heal'),
}
