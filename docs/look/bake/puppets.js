// Whoever you play as.
const YOU = { faces: 'right', like: 'you' }
const round = n => Math.round(n * 100) / 100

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
    ...YOU,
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
    ...YOU, fall: .35,
    bones: {
      hips: ['', 500, 635], leg_a: ['hips', 450, 685], shin_a: ['leg_a', 447.5, 810], foot_a: ['shin_a', 442.5, 925], leg_b: ['hips', 555, 680], shin_b: ['leg_b', 561.25, 810], foot_b: ['shin_b', 570, 925],
      chest: ['hips', 500, 720], head: ['chest', 515, 380], arm_a: ['chest', 425, 440], staff: ['chest', 590, 440], stick: ['staff', 215.5, 334.75],
      cast: ['arm_a', 790, 476, [632, 521]],
      breath: ['head', 583, 342],
    },
  },
  stranger: { lean: .5, bones: { hips: ['', 500, 635], chest: ['hips', 505, 955], head: ['chest', 510, 330], arm_a: ['chest', 470, 425] } },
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
