// Cuts everyone in the mockups into parts, and pins each part to a bone.
//
// bones: what each hangs from, and the point where it turns, in the drawing.
// pins: the shapes in the order they're drawn, as "bone how-many". A bone can come up more
// than once, because what's in front of what matters more than keeping it in one piece.
const pins = text => text.trim().split(/\s*,\s*/).map(p => { const [bone, n] = p.split(' '); return [bone, +n] })

const BONY_LEGS = 'thigh_b 1, shin_b 2, thigh_a 1, shin_a 3, shin_b 1'
const BONY = { thigh_b: ['hips', 168, 228], shin_b: ['thigh_b', 184, 286], thigh_a: ['hips', 128, 228], shin_a: ['thigh_a', 121, 286], chest: ['hips', 148, 216], head: ['chest', 148, 108], cape: ['chest', 150, 112] }
const RAT = { tail: ['chest', 240, 318], chest: ['hips', 196, 342], head: ['chest', 112, 312], leg_a: ['hips', 116, 338], leg_b: ['hips', 217, 338] }
const RAT_PINS = 'tail 1, chest 3, head 7, leg_a 1, leg_b 1'
const LEGS = { leg_a: ['hips', 130, 242], leg_b: ['hips', 172, 240] }
const LEG_PINS = 'leg_b 1, leg_a 1, leg_b 1, leg_a 1'
const GOBLIN = { ...LEGS, chest: ['hips', 148, 262], head: ['chest', 146, 138], arm_a: ['chest', 112, 158] }
const HOUND = { leg_b: ['hips', 262, 222], leg_a: ['hips', 126, 240], leg_c: ['hips', 172, 246], leg_d: ['hips', 244, 240], chest: ['hips', 230, 240], tail: ['chest', 278, 214], head: ['chest', 122, 180] }
const HOUND_PINS = 'leg_b 1, leg_a 1, leg_c 1, chest 2, tail 1, head 9, chest 4, leg_d 1'

// Pip's legs bend at the knee. Turn a foot back by as much as its leg and shin have turned, and it stays flat.
// Pip's staff bone is the arm that holds the stick. The stick only turns by itself when Pip sits down. It turns
// around a point that takes it from Pip's hand to the wall, leaning on it, while the arm drops.
const PUPPETS = {
  skeleton: { bones: { ...BONY, arm_a: ['chest', 110, 124], arm_b: ['chest', 186, 122] }, pins: `${BONY_LEGS}, chest 11, arm_b 2, head 11, arm_a 5` },
  skeleton_warrior: { bones: { ...BONY, arm_a: ['chest', 110, 126], arm_b: ['chest', 186, 122] }, pins: `cape 1, ${BONY_LEGS}, chest 11, arm_b 6, head 14, arm_a 6` },
  skeleton_brute: { bones: { ...BONY, arm_a: ['chest', 146, 118] }, pins: `cape 1, ${BONY_LEGS}, chest 14, head 12, arm_a 8` },
  skeleton_mage: { bones: { chest: ['hips', 154, 348], head: ['chest', 146, 104], arm_a: ['chest', 108, 124] }, lean: .35, pins: 'chest 4, head 13, arm_a 6' },
  archer: { bones: { ...BONY, arm_a: ['chest', 150, 126] }, pins: `cape 1, ${BONY_LEGS}, chest 12, head 13, arm_a 9` },
  ghoul: { bones: { leg_b: ['hips', 184, 236], leg_a: ['hips', 122, 246], chest: ['hips', 150, 252], head: ['chest', 134, 136], arm_a: ['chest', 114, 160], arm_b: ['chest', 208, 158] }, pins: 'leg_b 2, leg_a 2, chest 7, arm_b 3, head 12, arm_a 3' },
  crawler: { bones: { chest: ['hips', 176, 346], arm_a: ['chest', 106, 308], tail: ['chest', 210, 318] }, pins: 'chest 2, arm_a 6, tail 1' },
  rat: { bones: RAT, pins: RAT_PINS },
  giant_rat: { bones: RAT, pins: `${RAT_PINS}, chest 2` },
  plague_rat: { bones: RAT, pins: `${RAT_PINS}, chest 6` },
  brood_rat: { bones: { ...RAT, rider_a: ['chest', 196, 340], rider_b: ['hips', 196, 340] }, pins: `${RAT_PINS}, rider_a 13, rider_b 13` },
  ogre: { bones: { leg_a: ['hips', 155, 264], leg_b: ['hips', 230, 262], chest: ['hips', 192, 272], head: ['chest', 166, 112], arm_a: ['chest', 114, 142], arm_b: ['chest', 280, 142] }, pins: 'leg_a 2, leg_b 2, chest 7, head 10, arm_a 9, arm_b 2' },
  goblin: { bones: GOBLIN, pins: 'leg_b 1, leg_a 2, leg_b 1, chest 3, head 12, arm_a 3' },
  goblin_slinger: { bones: { ...GOBLIN, arm_a: ['chest', 184, 150], arm_b: ['chest', 112, 160] }, pins: 'leg_b 1, leg_a 2, leg_b 1, chest 3, head 10, arm_a 6, arm_b 1' },
  drummer: { bones: { ...LEGS, chest: ['hips', 148, 250], head: ['chest', 146, 122], arm_a: ['chest', 114, 142], arm_b: ['chest', 200, 144] }, pins: `${LEG_PINS}, chest 3, head 11, chest 5, arm_a 3, arm_b 3` },
  cutthroat: { bones: { ...LEGS, chest: ['hips', 148, 250], head: ['chest', 146, 116], cape: ['chest', 150, 120], arm_a: ['chest', 112, 136], arm_b: ['chest', 194, 136] }, pins: `cape 1, ${LEG_PINS}, chest 3, head 7, arm_a 3, arm_b 3` },
  stalker: { bones: { leg_b: ['hips', 206, 218], leg_a: ['hips', 116, 244], chest: ['hips', 180, 244], head: ['chest', 126, 134], arm_a: ['chest', 104, 200] }, pins: 'leg_b 1, leg_a 1, chest 6, head 10, arm_a 3' },
  gravedigger: { bones: { ...LEGS, cape: ['chest', 150, 130], chest: ['hips', 150, 250], head: ['chest', 144, 120], arm_a: ['chest', 112, 142] }, pins: `cape 1, ${LEG_PINS}, chest 3, head 11, arm_a 5` },
  hound: { bones: HOUND, pins: HOUND_PINS },
  whelp: { bones: HOUND, pins: HOUND_PINS },
  drowned: { bones: { chest: ['hips', 152, 348], head: ['chest', 146, 114], arm_a: ['chest', 116, 140], arm_b: ['chest', 192, 140] }, lean: .35, pins: 'chest 3, head 8, arm_a 2, arm_b 2, chest 2' },
  abbess: { bones: { chest: ['hips', 162, 350], head: ['chest', 150, 102], arm_a: ['chest', 108, 146], arm_b: ['chest', 204, 138] }, lean: .3, pins: 'chest 7, head 13, arm_a 2, arm_b 5' },
  furnace: { bones: { leg_a: ['hips', 118, 274], leg_b: ['hips', 196, 274], chest: ['hips', 160, 286], head: ['chest', 156, 76], arm_a: ['chest', 80, 142], arm_b: ['chest', 262, 142], smoke: ['chest', 204, -44] }, pins: 'leg_a 1, leg_b 1, chest 10, head 6, chest 2, smoke 3, arm_a 4, arm_b 2, chest 4' },
  bone_king: { bones: { chest: ['hips', 162, 350], head: ['chest', 148, 106], arm_a: ['chest', 104, 134], arm_b: ['chest', 212, 134] }, lean: .3, pins: 'chest 21, head 15, arm_a 6, arm_b 4' },
  cinder: { bones: { chest: ['hips', 150, 350], head: ['chest', 150, 346], smoke: ['chest', 150, 260] }, pins: 'head 3, chest 6, smoke 3' },
  pip: { faces: 'right', like: 'you', bones: { leg_a: ['hips', 130, 240], shin_a: ['leg_a', 129, 290], foot_a: ['shin_a', 127, 336], leg_b: ['hips', 172, 238], shin_b: ['leg_b', 174.5, 290], foot_b: ['shin_b', 178, 336], chest: ['hips', 150, 254], head: ['chest', 156, 118], arm_a: ['chest', 120, 142], staff: ['chest', 186, 142], stick: ['staff', 36.2, 99.9] }, pins: 'leg_a 1, shin_a 1, leg_b 1, shin_b 1, foot_a 1, foot_b 1, chest 3, chest 7, head 8, arm_a 2, staff 2, stick 3, staff 1' },
  stranger: { lean: .5, bones: { chest: ['hips', 152, 348], head: ['chest', 150, 136], arm_a: ['chest', 118, 152] }, pins: 'chest 3, head 5, arm_a 5' },
  champion: { bones: { ...LEGS, chest: ['hips', 148, 250], head: ['chest', 146, 120], arm_a: ['chest', 104, 140], arm_b: ['chest', 200, 140] }, pins: `${LEG_PINS}, chest 6, head 7, arm_a 4, arm_b 3` },
  get stormcaller() { return this.skeleton_mage },
  get butcher() { return this.ogre },
  get poacher() { return this.cutthroat },
}

// Marta was drawn in parts to start with.
const MARTA = { faces: 'right', like: 'you' }

// Poses for everyone who faces left. Each bone says how far it's turned from how it was drawn,
// in degrees, and "hips" is how far the whole of them moves. A bone they haven't got is skipped.
const FOE_POSES = {
  idle: {},
  breathe: { hips: [0, 3], chest: -1.4, head: 1.2, arm_a: 3, arm_b: -2, cape: -2, tail: 7, smoke: 5, rider_a: -4, rider_b: 4 },
  wind_up: { hips: [16, 5], chest: 10, head: -7, arm_a: 46, arm_b: -14, cape: -10, tail: -20, thigh_a: 14, shin_a: -20, thigh_b: -8, shin_b: 10, leg_a: 9, leg_b: -7, leg_d: -6, smoke: -8 },
  strike: { hips: [-62, 6], chest: -16, head: 9, arm_a: -42, arm_b: 24, cape: 20, tail: 18, thigh_a: 26, shin_a: -14, thigh_b: -26, shin_b: -12, leg_a: 22, leg_b: -20, leg_c: 12, leg_d: -16, smoke: 14 },
  cast: { hips: [0, -2], chest: 5, head: -9, arm_a: 38, arm_b: -30, cape: -6, tail: 10, smoke: -6 },
  yell: { hips: [10, -4], chest: 13, head: 21, arm_a: 62, arm_b: 46, cape: -14, tail: -16, thigh_a: 10, shin_a: -8, thigh_b: -12, shin_b: 6, leg_a: 6, leg_b: -6, smoke: -12 },
  roar: { hips: [-14, 2], chest: -9, head: 12, arm_a: 74, arm_b: 58, cape: 12, tail: 16, thigh_a: 18, shin_a: -10, thigh_b: -18, shin_b: -4, leg_a: 14, leg_b: -12, smoke: 10 },
  guard: { hips: [-10, 9], chest: -7, head: 2, arm_a: 48, arm_b: 64, cape: 4, tail: 8, thigh_a: 20, shin_a: -22, thigh_b: -16, shin_b: -4, leg_a: 10, leg_b: -10, smoke: 4 },
  guard_low: { hips: [-10, 12], chest: -8, head: 3, arm_a: 45, arm_b: 60, cape: 3, tail: 12, thigh_a: 24, shin_a: -28, thigh_b: -18, shin_b: -8, leg_a: 11, leg_b: -11, smoke: 7 },
  hurt: { hips: [20, 3], chest: 17, head: 15, arm_a: 22, arm_b: -26, cape: -16, tail: 14, thigh_a: 12, shin_a: -10, leg_a: 8, leg_b: -6, smoke: -14 },
  reel: { hips: [12, 14], chest: 20, head: 24, arm_a: -48, arm_b: 30, cape: -8, tail: -10, thigh_a: 18, shin_a: -34, thigh_b: 6, shin_b: -26, leg_a: 10, leg_b: 6 },
  step: { hips: [-5, 0], chest: -4, thigh_a: 22, shin_a: -12, thigh_b: -20, shin_b: -16, leg_a: 18, leg_b: -16, leg_c: -14, leg_d: 14, arm_a: -8, arm_b: 10, cape: 8, tail: -8 },
}
// What Marta does in the game and didn't in the mockup. These are in her own bones, where a
// limb says which way it points.
const YOUR_POSES = {
  kick: { hips: [16, 2], chest: -19, head: 12, thigh_b: -6, shin_b: -2, thigh_a: 104, shin_a: 84, arm_a: 100, fist_a: -20, arm_b: 74, fist_b: -46, scarf: 24 },
  butt: { hips: [44, 12], chest: 34, head: 22, thigh_a: 128, shin_a: 118, thigh_b: 52, shin_b: 96, arm_a: 126, fist_a: 60, arm_b: 100, fist_b: 30, scarf: 40 },
  reach: { hips: [14, 0], chest: 4, head: -10, arm_b: -58, fist_b: -72, arm_a: 100, fist_a: 10, thigh_a: 104, shin_a: 96, scarf: 18 },
  lean: { hips: [-30, 14], chest: -24, head: 4, thigh_a: 128, shin_a: 76, thigh_b: 44, shin_b: 112, arm_a: 80, fist_a: -36, arm_b: 74, fist_b: -52, scarf: -30 },
  rest: { hips: [0, 6], chest: -9, head: -14, arm_a: 98, fist_a: 86, arm_b: 84, fist_b: 74, scarf: -6 },
  fall: { hips: [-10, 60], chest: 30, head: 34, thigh_a: 70, shin_a: 172, thigh_b: 52, shin_b: 168, arm_a: 96, fist_a: 100, arm_b: 88, fist_b: 96, scarf: -40 },
}
const PIP_POSES = {
  idle: {}, breathe: { hips: [0, 3], chest: 1.4, head: -1, arm_a: 3, staff: -2, leg_a: -13.1, shin_a: 27.4, foot_a: -14.3, leg_b: -14.2, shin_b: 30.1, foot_b: -15.8 },
  wind_up: { hips: [-14, 5], chest: -11, head: 8, staff: -26, arm_a: 14, leg_a: -2.7, shin_a: 27.2, foot_a: -24.6, leg_b: -23.1, shin_b: 27.1, foot_b: -4 },
  punch: { hips: [34, 7], chest: 12, head: -7, staff: 44, arm_a: -18, leg_a: 21.3, shin_a: 1, foot_a: -22.3, leg_b: -21.6, shin_b: 3.9, foot_b: 17.7 },
  kick: { hips: [18, 0], chest: -16, head: 10, staff: -12, arm_a: 20, leg_a: 7.4, shin_a: 1, foot_a: -8.4, leg_b: -74 },
  butt: { hips: [44, 10], chest: 30, head: 20, staff: -20, arm_a: 20, leg_a: 19.5, shin_a: 9.6, foot_a: -29.1, leg_b: -33.1, shin_b: 30.6, foot_b: 2.5 },
  reach: { hips: [6, -2], chest: -4, head: -12, staff: -14, arm_a: -60, leg_a: -0.5, shin_a: 1, foot_a: -0.5, leg_b: -1.8, shin_b: 3.9, foot_b: -2.1 },
  block: { hips: [-8, 9], chest: 6, head: 8, staff: 14, arm_a: -46, leg_a: -9.3, shin_a: 42.3, foot_a: -33, leg_b: -31.8, shin_b: 36.2, foot_b: -4.4 },
  lean: { hips: [-32, 10], chest: -20, head: 4, staff: -8, arm_a: 10, leg_a: -4, shin_a: 40, foot_a: -36, leg_b: -28.7, shin_b: 13.9, foot_b: 14.8 },
  rest: { hips: [0, 4], chest: -7, head: -12, staff: 0, arm_a: 8, leg_a: -15.2, shin_a: 31.9, foot_a: -16.7, leg_b: -16.3, shin_b: 34.5, foot_b: -18.2 },
  hurt: { hips: [-24, 4], chest: -20, head: -14, staff: -18, arm_a: 30, leg_a: -3.9, shin_a: 25.5, foot_a: -21.6, leg_b: -20.2, shin_b: 21.3, foot_b: -1.1 },
  tired: { hips: [0, 10], chest: 24, head: 14, staff: 12, arm_a: -10, leg_a: -24.4, shin_a: 51.5, foot_a: -27.1, leg_b: -25.6, shin_b: 53.8, foot_b: -28.3 },
  step: { hips: [6, 1], chest: 5, head: -3, staff: 4, arm_a: 8, leg_a: -22, shin_a: 4, foot_a: 18, leg_b: 18, shin_b: 26, foot_b: -12 },
  fall: { hips: [-10, 52], chest: 40, head: 30, staff: 30, arm_a: -20, leg_a: 6, shin_a: 84, foot_a: 70, leg_b: -6, shin_b: 92, foot_b: 70 },
}

// The stranger only ever comes to open the gate. They use everyone's clips: "cast" is turning the key, and
// "strike" is waving you through.
const STRANGER_POSES = {
  idle: {}, breathe: { hips: [0, 2], chest: 1, head: -1.5, arm_a: 3 },
  step: { hips: [0, -5], chest: -4, head: 3, arm_a: -9 },
  cast: { hips: [-6, 0], chest: -4, head: -4, arm_a: 17 },
  wind_up: { hips: [0, 0], chest: 3, head: -6, arm_a: 74 }, strike: { hips: [0, 0], chest: 0, head: -9, arm_a: 22 },
}
const OWN_POSES = { pip: PIP_POSES, stranger: STRANGER_POSES }

// A clip is the poses to move through, and how long each takes in milliseconds. "hit" is the
// moment it lands. Yours are in assets/look/moves, with any pose that only one of them needs.
const FOE_CLIPS = {
  idle: [['breathe', 1000], ['idle', 1000]], ready: [['wind_up', 700], ['wind_up', 500]], walk: [['step', 190], ['idle', 190]], reeling: [['reel', 500], ['hurt', 900]],
  strike: [['wind_up', 150], ['strike', 80, 'hit'], ['strike', 130], ['idle', 220]], cast: [['cast', 190, 'hit'], ['cast', 260], ['idle', 220]], wind_up: [['wind_up', 260, 'hit'], ['wind_up', 200]],
  yell: [['yell', 220], ['roar', 110, 'hit'], ['roar', 420], ['guard', 260]], guard: [['guard', 900], ['guard_low', 900]],
  hurt: [['hurt', 60, 'hit'], ['hurt', 130], ['idle', 240]], die: [['hurt', 80, 'hit'], ['reel', 300]],
}
