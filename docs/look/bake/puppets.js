// Whoever you play as.
const YOU = { faces: 'right', like: 'you' }
const round = n => Math.round(n * 100) / 100
// Marta's poses say which way her limbs point. The game only wants how far each has turned.
const turnsOf = pose => {
  const out = { hips: pose.hips ?? [0, 0] }
  for (const id of Object.keys(REST_ANGLE)) {
    const parent = JOINTED[id]
    const angle = round(turned(pose, id) - (parent ? turned(pose, parent) : 0))
    if (angle) out[id] = angle
  }
  return out
}

// Everyone in the game. They're drawn in mockups/ink/people.js and foes.js. Each shape there says which bone it's on, so
// there's nothing to count. These points are in that drawing, where they stand on 960 in a box 1000 wide.
//
// size: how much bigger to make them than they're drawn.
// fall: how dark they get towards the floor, or .5. Anyone low down needs less, or all of them is in the dark.
// stance: how far to turn a bone from how it's inked to how the old drawing held it, in degrees from the floor. The
// poses in assets/look/moves are all turns from the old drawing, and this keeps every one of them right.
const HIPS = { hips: ['', 500, 620] }
const BONY = { ...HIPS, thigh_b: ['hips', 548, 640], shin_b: ['thigh_b', 580, 786], thigh_a: ['hips', 470, 640], shin_a: ['thigh_a', 420, 785], chest: ['hips', 505, 615], head: ['chest', 490, 340] }
// A cast starts at the staff's stone, or at the palm for the two adventurers.
const ROBED = { ...HIPS, chest: ['hips', 510, 955], head: ['chest', 490, 345], arm_a: ['chest', 440, 420], cast: ['arm_a', 312, 84] }
const BOOTED = { ...HIPS, leg_b: ['hips', 562, 680], leg_a: ['hips', 448, 680], chest: ['hips', 495, 710], head: ['chest', 490, 390], arm_a: ['chest', 405, 425], arm_b: ['chest', 625, 425] }
const CAPED = { ...BOOTED, cape: ['chest', 500, 390] }
const GOBLIN = { ...HIPS, leg_b: ['hips', 520, 751], leg_a: ['hips', 432, 751], chest: ['hips', 466, 793], head: ['chest', 462, 557] }
const OGRE = { ...HIPS, leg_b: ['hips', 706, 740], leg_a: ['hips', 518, 740], chest: ['hips', 605, 765], head: ['chest', 545, 375], arm_a: ['chest', 420, 450], arm_b: ['chest', 815, 430] }
const RAT = { ...HIPS, tail: ['chest', 725, 880], chest: ['hips', 615, 940], head: ['chest', 405, 865], leg_a: ['hips', 425, 915], leg_b: ['hips', 667, 915], leg_c: ['hips', 355, 915], leg_d: ['hips', 600, 915] }
const HOUND = { ...HIPS, leg_b: ['hips', 790, 620], leg_c: ['hips', 555, 690], tail: ['chest', 820, 610], chest: ['hips', 700, 685], leg_d: ['hips', 750, 640], leg_a: ['hips', 445, 660], head: ['chest', 430, 535] }
// The same bones in a drawing that's been made bigger, as "bigger" does in foes.js.
const grown = (bones, scale, dx = 0) => Object.fromEntries(Object.entries(bones).map(([b, [on, x, y]]) => [b, [on, 500 + (x - 500) * scale + dx, 960 + (y - 960) * scale]]))

const INKED = {
  marta: {
    hand: 'fist_b',
    ...YOU, poses: () => Object.fromEntries(Object.entries({ ...POSES, ...YOUR_POSES }).map(([name, pose]) => [name, turnsOf(pose)])),
    bones: {
      hips: ['', 490, 600], thigh_b: ['hips', 565, 625], shin_b: ['thigh_b', 616, 748], thigh_a: ['hips', 455, 625], shin_a: ['thigh_a', 412, 752],
      coat: ['thigh_a', 470, 600], // so its tails lie flat when you sit
      cast: ['fist_b', 778, 272, [805, 321]],
      breath: ['head', 582, 291],
      chest: ['hips', 490, 600], arm_a: ['chest', 440, 395], fist_a: ['arm_a', 466, 536], head: ['chest', 505, 300], scarf: ['chest', 430, 330], arm_b: ['chest', 580, 385], fist_b: ['arm_b', 646, 500],
    },
    stance: { thigh_a: -12, thigh_b: 2, arm_a: -20, fist_a: 4, arm_b: -4, fist_b: 13 },
  },
  // Pip's legs bend at the knee. Turn a foot back by as much as its leg and shin have turned, and it stays flat.
  // Pip's staff bone is the arm that holds the stick. The stick only turns by itself when Pip sits down. It turns
  // around a point that takes it from Pip's hand to the wall, leaning on it, while the arm drops.
  pip: {
    hand: 'arm_a',
    ...YOU, fall: .35, poses: () => PIP_POSES,
    bones: {
      hips: ['', 500, 635], leg_a: ['hips', 450, 685], shin_a: ['leg_a', 447.5, 810], foot_a: ['shin_a', 442.5, 925], leg_b: ['hips', 555, 680], shin_b: ['leg_b', 561.25, 810], foot_b: ['shin_b', 570, 925],
      chest: ['hips', 500, 720], head: ['chest', 515, 380], arm_a: ['chest', 425, 440], staff: ['chest', 590, 440], stick: ['staff', 215.5, 334.75],
      cast: ['arm_a', 790, 476, [632, 521]],
      breath: ['head', 583, 342],
    },
  },
  stranger: { lean: .5, poses: () => STRANGER_POSES, bones: { hips: ['', 500, 635], chest: ['hips', 505, 955], head: ['chest', 510, 330], arm_a: ['chest', 470, 425] } },
  skeleton: { bones: { ...BONY, arm_a: ['chest', 414, 366], arm_b: ['chest', 588, 366] } },
  skeleton_warrior: { bones: { ...BONY, cape: ['chest', 575, 365], arm_a: ['chest', 420, 356], arm_b: ['chest', 584, 360] } },
  skeleton_brute: { size: 1.15, bones: { ...BONY, thigh_b: ['hips', 560, 640], shin_b: ['thigh_b', 610, 783], thigh_a: ['hips', 456, 640], shin_a: ['thigh_a', 400, 786], chest: ['hips', 505, 630], head: ['chest', 490, 312], cape: ['chest', 600, 340], arm_a: ['chest', 500, 316] } },
  skeleton_mage: { lean: .35, bones: ROBED },
  stormcaller: { lean: .35, bones: ROBED },
  archer: { bones: { ...BONY, thigh_a: ['hips', 476, 640], shin_b: ['thigh_b', 590, 786], cape: ['chest', 560, 350], arm_a: ['chest', 500, 380] } },
  ghoul: { bones: { ...HIPS, leg_a: ['hips', 445, 690], leg_b: ['hips', 600, 660], chest: ['hips', 540, 700], head: ['chest', 500, 300], arm_a: ['chest', 430, 430], arm_b: ['chest', 670, 370] } },
  crawler: { fall: 0, bones: { ...HIPS, chest: ['hips', 565, 950], arm_a: ['chest', 400, 850], tail: ['chest', 660, 880] } },
  rat: { fall: .1, bones: RAT },
  giant_rat: { fall: .15, bones: grown(RAT, 1.26, -20) },
  plague_rat: { fall: .05, bones: RAT },
  brood_rat: { fall: .1, bones: { ...grown(RAT, 1.2), rider_a: ['chest', 596, 672], rider_b: ['hips', 330, 964] } },
  hound: { fall: .3, bones: HOUND },
  whelp: { fall: .15, bones: grown(HOUND, .62) },
  stalker: { bones: { ...HIPS, leg_b: ['hips', 640, 630], leg_a: ['hips', 415, 695], chest: ['hips', 575, 695], head: ['chest', 450, 420], arm_a: ['chest', 395, 570] } },
  ogre: { bones: OGRE },
  butcher: { bones: OGRE },
  goblin: { fall: .25, bones: { ...GOBLIN, arm_a: ['chest', 410, 595] } },
  goblin_slinger: { fall: .25, bones: { ...GOBLIN, arm_a: ['chest', 535, 570], arm_b: ['chest', 400, 600] } },
  drummer: { bones: BOOTED },
  cutthroat: { bones: CAPED },
  poacher: { bones: CAPED },
  gravedigger: { bones: CAPED },
  champion: { fall: .35, bones: { ...BOOTED, arm_a: ['chest', 385, 435], arm_b: ['chest', 650, 440] } },
  bone_king: { size: 1.15, lean: .3, bones: { ...HIPS, chest: ['hips', 530, 955], head: ['chest', 500, 285], arm_a: ['chest', 384, 340], arm_b: ['chest', 672, 330] } },
  abbess: { size: 1.1, lean: .3, bones: { ...HIPS, chest: ['hips', 530, 955], head: ['chest', 503, 345], arm_a: ['chest', 420, 400], arm_b: ['chest', 625, 390] } },
  drowned: { fall: .3, lean: .35, bones: { ...HIPS, chest: ['hips', 510, 955], head: ['chest', 492, 385], arm_a: ['chest', 420, 430], arm_b: ['chest', 612, 430] } },
  // Fire streams from the hot grate, well below the Furnace's mouth.
  furnace: { size: 1.15, fall: .3, bones: { ...HIPS, leg_b: ['hips', 626, 750], leg_a: ['hips', 410, 750], chest: ['hips', 520, 780], head: ['chest', 518, 260], arm_a: ['chest', 300, 320], arm_b: ['chest', 770, 312], smoke: ['chest', 716, 40], breath: ['chest', 430, 562] } },
  cinder: { fall: 0, bones: { ...HIPS, chest: ['hips', 500, 960], head: ['chest', 500, 860], smoke: ['chest', 500, 735] } },
}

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

// A clip is the poses to move through, and how long each takes in milliseconds. "hit" is the
// moment it lands. Yours are in assets/look/moves, with any pose that only one of them needs.
const FOE_CLIPS = {
  idle: [['breathe', 1000], ['idle', 1000]], ready: [['wind_up', 700], ['wind_up', 500]], walk: [['step', 190], ['idle', 190]], reeling: [['reel', 500], ['hurt', 900]],
  strike: [['wind_up', 150], ['strike', 80, 'hit'], ['strike', 130], ['idle', 220]], cast: [['cast', 190, 'hit'], ['cast', 260], ['idle', 220]], wind_up: [['wind_up', 260, 'hit'], ['wind_up', 200]],
  yell: [['yell', 220], ['roar', 110, 'hit'], ['roar', 420], ['guard', 260]], guard: [['guard', 900], ['guard_low', 900]],
  hurt: [['hurt', 60, 'hit'], ['hurt', 130], ['idle', 240]], die: [['hurt', 80, 'hit'], ['reel', 300]],
}
