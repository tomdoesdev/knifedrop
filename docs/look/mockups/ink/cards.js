// The picture on every card. Each one is 206 wide and 142 high, and you mostly see it about 170 dots wide, so it's one
// big shape doing one thing. The top left corner is under the cost, and the top corners can be cut off.
//
// A drawing gets d, to ink on, back, for anything behind it that has no black edge, and pose, which gives someone in the
// game in one of their poses. Everyone on a card is the same person you see in a fight.
const CARD_WIDE = 206, CARD_HIGH = 142
// What's behind the picture, in the colour of the card's kind: the dark, and the rays across it.
const BEHIND = { attack: ['#34100c', '#74201a'], defend: ['#10263a', '#24527a'], trick: ['#33200a', '#7a4d16'], storm: ['#0d2b30', '#1f5f66'], junk: ['#17101c', '#38233f'], item: ['#18241a', '#3b5637'] }

const SKIN = '#c07f50', WRAP = '#d8c8a0', SHOE = '#7d5a3e', TROUSERS = '#80654a', FLASH = '#e0a236', HOT = '#fff0c0', EARTH = '#8a6e4c'

// Draw something somewhere else, with lines that shrink along with it.
function put(d, x, y, scale, turn, draw) {
  const { line, fine = 1 } = d
  d.line = line * scale ** .75; d.fine = fine * scale ** .9
  d.moved({ dx: x, dy: y, scale, turn }, draw)
  d.line = line; d.fine = fine
  return d
}
const star = (x, y, r, n, deep, seed = 0) => { const q = random(seed); return Array.from({ length: n * 2 }, (_, i) => { const a = i / n * Math.PI - Math.PI / 2, l = i % 2 ? r * deep : seed ? r * (.75 + q() * .5) : r; return [x + Math.cos(a) * l, y + Math.sin(a) * l] }) }
// Where a blow lands.
const burst = (g, x, y, r, seed = 3) => { poly(g, star(x, y, r * 1.3, 8, .4, seed), BLACK); poly(g, star(x, y, r * 1.1, 8, .4, seed), FLASH); poly(g, star(x, y, r * .6, 8, .4, seed), HOT) }
const spark = (g, x, y, r, colour) => { poly(g, star(x, y, r * 1.35, 4, .34), BLACK); poly(g, star(x, y, r, 4, .3), colour) }
// The path something took. It starts as nothing, and is w wide where it ends up. Angles are in degrees, from the right.
function swoosh(g, x, y, r, w, from, to, colour) {
  const out = [], inn = [], at = (a, l) => [x + Math.cos(a) * l, y + Math.sin(a) * l]
  for (let i = 0; i <= 40; i++) { const t = i / 40, a = (from + (to - from) * t) * Math.PI / 180; out.push(at(a, r + w * t * .5)); inn.push(at(a, r - w * t * .5)) }
  poly(g, [...out, ...inn.reverse()], colour)
}
// Lines that trail behind something fast. Each is x, y and how long it is.
const trails = (g, lines, colour = '#f0d9a8') => { for (const [x, y, l, w = 4] of lines) poly(g, [[x, y - w / 2], [x - l, y], [x, y + w / 2]], colour) }
// Someone from the game, with one of their joints at x and y. At a scale of 1, a grown-up is 344 high.
function someone(g, { c, k, joints }, joint, x, y, scale, { turn = 0, flip = false, clear = 1 } = {}) {
  const [jx, jy] = joints[joint]
  g.save(); g.globalAlpha = clear; g.translate(x, y); g.rotate(turn * Math.PI / 180); g.scale(flip ? -scale : scale, scale); g.imageSmoothingQuality = 'high'
  g.drawImage(c, -jx, -jy, c.width / k, c.height / k); g.restore()
}

// Marta's fist, pointing right. The middle of it is 0,0, and it's 130 high.
const bigFist = (d, x, y, scale, turn = 0) => put(d, x, y, scale, turn, () => {
  d.part('-250,-36* -130,-50* -60,-40* -56,46* -130,56* -250,46*', SKIN, { black: .46, shade: [0, 1] }).ink('-90,-20 -150,-10 -230,-14', 9)
  d.part('-22,-60* 30,-70* 58,-54* 54,62* 6,68* -26,50*', SKIN, { black: .4, shade: [0, 1] })
  for (const [a, h, w] of [[-66, 36, 76], [-31, 34, 84], [2, 33, 80], [33, 30, 68]]) d.part(`20,${a}* 52,${a - 5}* ${w - 6},${a + 2}* ${w},${a + h * .5}* ${w - 10},${a + h}* 22,${a + h}*`, SKIN, { black: .38, shade: [0, 1], line: d.line * 1.1 })
  d.part('-30,20* 14,12* 54,24* 66,42* 46,60* 6,60* -28,54*', SKIN, { black: .42, shade: [0, 1] })
  d.part('-86,-48* -24,-60* 32,-66* 34,-28* 22,8* 0,24* -24,34* -28,54* -84,52*', WRAP, { black: .36, shade: [0, 1] }).ink('-64,-50 -52,0 -62,50|-36,-58 -22,-8 -36,44|-6,-62 6,-20 -12,26', 9)
})
// Marta's boot, kicking right. The middle of the sole is about 70,-30.
const bigBoot = (d, x, y, scale, turn = 0) => put(d, x, y, scale, turn, () => {
  d.part('-280,-52* -150,-54* -96,-46* -96,44* -150,52* -280,54*', TROUSERS, { black: .5, shade: [0, 1] }).ink('-110,-20 -180,-8 -260,-16', 9)
  d.part('-150,-58* -92,-54* -90,52* -148,56*', WRAP, { black: .4, shade: [0, 1] }).ink('-132,-56 -122,0 -134,54|-110,-54 -100,-4 -112,52', 8)
  d.part('-100,-52* -30,-50* 10,-62* 24,-112* 44,-130* 66,-122* 70,-40 68,40* 62,58* 10,56* -30,48* -100,52*', SHOE, { black: .34, shade: [0, 1] })
    .ink('-84,-50 -74,0 -86,50|10,-60 -10,-20 -4,50', 8).ink('-66,-34 -30,-30 0,-40|-66,-14 -34,-12 -8,-20', 9, { colour: '#a98256' })
  d.part('58,-126* 84,-122* 90,-40 88,62* 58,64* 64,30* 62,-40', '#a3895f', { black: .3, shade: [1, .3] }).ink('62,-80 86,-78|62,-46 88,-44|62,-12 88,-10|62,24 88,26', 7)
})
const ground = (d, y, colour = '#4a4440') => d.part(`-20,${y}* 40,${y - 3} 110,${y + 2} 226,${y - 2}* 226,170* -20,170*`, colour, { black: .55, shade: [0, 1], teeth: .6 })
const clod = (d, x, y, r, colour = EARTH) => d.part(`${x - r},${y - r * .3}* ${x - r * .2},${y - r}* ${x + r},${y - r * .4}* ${x + r * .8},${y + r * .7}* ${x - r * .5},${y + r}*`, colour, { black: .4, line: 2.4 })
const cards = (d, x, y, scale, turn, mark, colour = '#d9cba6') => put(d, x, y, scale, turn, () => { d.part('-34,-50* 34,-50* 36,48* -34,50*', colour, { black: .26, teeth: .5 }); mark?.() })
const cloud = d => d.part('-10,-20* 216,-20* 216,34 196,48* 176,40 158,54* 132,42 108,56* 84,42 62,52* 40,40 14,48* -10,32*', '#3c6a72', { black: .5, shade: [0, 1], teeth: 1.4 }).ink('10,16 50,24 80,14|100,22 140,28 176,12', 5, { colour: '#6f9da3' })
// Breath, from a mouth at x and y.
const breath = (d, x, y, scale) => put(d, x, y, scale, 0, () => { for (const [a, b, r] of [[10, 2, 5], [27, -4, 9], [54, -13, 16]]) d.part(Array.from({ length: 9 }, (_, i) => `${a + Math.cos(i * .698) * r * (i % 2 ? 1.1 : .92)},${b + Math.sin(i * .698) * r * (i % 2 ? .95 : .82)}`).join(' '), '#cfdcd8', { black: .1, line: 3 }) })

// A spirit's head, with the middle of it at x and y, in a colour. The dark lines stay dark.
const PALE = '#e6f1f6', SPENT = '#ff8a3c', HAUNTS = '#a45cf2'
function head(d, name, x, y, scale, colour, turn = 0) {
  const art = spiritArt(name), w = art.width, h = art.height, c = new OffscreenCanvas(w, h), g = c.getContext('2d')
  g.drawImage(art, 0, 0); g.globalCompositeOperation = 'multiply'; g.fillStyle = colour; g.fillRect(0, 0, w, h)
  g.globalCompositeOperation = 'destination-in'; g.drawImage(art, 0, 0)
  d.g.save(); d.g.translate(x, y); d.g.rotate(turn); d.g.scale(scale / 2, scale / 2); d.g.imageSmoothingQuality = 'high'; d.g.drawImage(c, -w / 2, -h / 2); d.g.restore()
}
// Three marks from a claw.
const claws = (d, x, y, scale) => put(d, x, y, scale, .3, () => { for (const [a, l] of [[-24, 40], [0, 50], [24, 40]]) d.part(`${a - 2},${-l}* ${a + 8},0 ${a - 2},${l}* ${a - 7},0`, HOT, { black: .16, line: 5 }) })

// Marta, in poses made for a card. They turn each bone from how the old drawing held it, as in assets/look/moves.
const CARD_POSES = {
  hurl: { hips: [44, 8], chest: 26, head: -14, arm_b: -116, fist_b: 86, arm_a: -45, fist_a: 59, thigh_a: 16.3, shin_a: 4.3, thigh_b: -10.9, shin_b: 28.5, scarf: 54 },
  tackle: { hips: [66, 20], chest: 36, head: -16, arm_b: 28, fist_b: -8, arm_a: 15, fist_a: 39, scarf: 62 },
  cross: { hips: [44, 9], chest: 20, head: -12, arm_a: -65, fist_a: 93, arm_b: 40, fist_b: -51, thigh_a: 37, shin_a: -13, thigh_b: -25, shin_b: 21, scarf: 34 },
  grab: { hips: [34, 8], chest: 14, head: -10, arm_b: -76, fist_b: 74, arm_a: -75, fist_a: 101, scarf: 30 },
  flex: { chest: -6, head: -10, arm_b: -30, fist_b: -18, arm_a: 107, fist_a: -171, scarf: 6 },
  sit: { chest: -7, head: 4, arm_a: 23, fist_a: 46.6, arm_b: 5.7, fist_b: 58.6, thigh_a: -93.4, shin_a: -.7, thigh_b: -114.8, shin_b: 82.7, scarf: -30 },
  step: { hips: [6, 1], chest: 5, head: -3, arm_a: 32.96, fist_a: -3.43, arm_b: -18.31, fist_b: 12.58, thigh_a: -37.35, shin_a: 33.26, thigh_b: 49.16, shin_b: -11.28, scarf: 16 },
  block: { hips: [-8, 11], chest: 8, head: 9, arm_a: -39.04, fist_a: -3.43, arm_b: -40.31, fist_b: -21.42, thigh_a: 14.65, shin_a: -36.74, thigh_b: -14.84, shin_b: 30.72, scarf: -6 },
  lean: { hips: [-30, 14], chest: -24, head: 4, arm_a: 20.96, fist_a: -21.43, arm_b: 17.69, fist_b: -27.42, thigh_a: 30.65, shin_a: -56.74, thigh_b: -24.84, shin_b: 40.72, scarf: -30 },
  butt: { hips: [44, 12], chest: 34, head: 22, arm_a: 66.96, fist_a: 28.57, arm_b: 43.69, fist_b: 28.58, thigh_a: 30.65, shin_a: -14.74, thigh_b: -16.84, shin_b: 16.72, scarf: 40 },
  dazed: { chest: -10, head: 16, arm_b: 60, fist_b: 30, arm_a: 40, fist_a: 40, scarf: -14 },
}

const CARD_ART = {
  // Marta's
  punch: ['attack', d => { burst(d.g, 160, 66, 42); bigFist(d, 88, 76, .78, -.05) }],
  haymaker: ['attack', (d, back) => { swoosh(back, 70, 176, 118, 74, -168, -66, '#d98a4a'); burst(d.g, 164, 70, 46, 8); bigFist(d, 90, 92, .9, -.3) }],
  jab: ['attack', (d, back) => { trails(back, [[96, 38, 110, 7], [84, 112, 100, 7]]); burst(d.g, 158, 62, 32, 5); bigFist(d, 104, 74, .52, -.1) }],
  flurry_of_blows: ['attack', (d, back) => { trails(back, [[90, 14, 90, 5], [70, 82, 80, 5], [100, 134, 100, 5]]); bigFist(d, 98, 34, .36, .06); bigFist(d, 88, 112, .38, -.12); burst(d.g, 172, 70, 34, 5); bigFist(d, 128, 74, .44, -.03) }],
  hammer_fist: ['attack', d => { ground(d, 112); burst(d.g, 103, 116, 44, 11); bigFist(d, 103, 62, .74, Math.PI / 2); d.ink('56,120 34,126 20,140|150,120 172,128 186,140', 6) }],
  lunge: ['attack', (d, back, pose) => { trails(back, [[110, 20, 120, 6], [96, 128, 110, 6]]); burst(d.g, 178, 80, 30, 5); someone(d.g, pose('marta', 'cross'), 'head', 58, 60, .84) }],
  headbutt: ['attack', (d, back, pose) => { burst(d.g, 160, 60, 44, 5); someone(d.g, pose('marta', 'butt'), 'head', 84, 82, 1.3) }],
  dazing_headbutt: ['attack', (d, back, pose) => { someone(d.g, pose('skeleton', { chest: 16, head: 14 }), 'head', 170, 98, 1.05); burst(d.g, 124, 56, 34, 5); someone(d.g, pose('marta', 'butt'), 'head', 54, 88, 1.05); spark(d.g, 188, 24, 12, '#c78be0'); spark(d.g, 158, 14, 9, '#c78be0') }],
  throw: ['attack', (d, back, pose) => { swoosh(back, 96, 160, 116, 34, -150, -40, '#d98a4a'); someone(d.g, pose('marta', 'hurl'), 'head', 48, 76, .68); someone(d.g, pose('skeleton', { head: 14, arm_a: 100, arm_b: 60, thigh_a: 30, thigh_b: -24 }), 'chest', 146, 26, .56, { turn: 160 }) }],
  shove: ['attack', (d, back, pose) => { trails(back, [[70, 18, 80, 6], [60, 128, 70, 6]]); burst(d.g, 174, 62, 36, 5); someone(d.g, pose('marta', 'grab'), 'head', 54, 66, .82) }],
  haul: ['attack', (d, back, pose) => {
    const rope = (at, w) => d.ink(at, w + 5, { free: true, from: 1, to: 1 }).ink(at, w, { free: true, colour: '#e0a236', from: 1, to: 1 })
    someone(d.g, pose('skeleton', { chest: -16, head: 10, arm_a: 24, arm_b: 40 }), 'chest', 172, 126, .66, { turn: -14 })
    rope('66,84 100,92 138,84', 5); rope('136,72 144,84 162,90 180,84', 5); bigFist(d, 52, 82, .5, .05)
  }],
  roundhouse: ['attack', (d, back) => { swoosh(back, 40, 160, 128, 70, -150, -34, '#d98a4a'); burst(d.g, 172, 52, 34, 8); bigBoot(d, 112, 94, .54, -.32) }],
  feint: ['trick', (d, back) => { const ghost = new Drawing(CARD_WIDE, CARD_HIGH, { k: d.k, line: d.line, light: RIGHT }); bigFist(ghost, 132, 46, .56, -.12); back.save(); back.globalAlpha = .42; back.drawImage(ghost.finish({ fall: 0 }), 0, 0, CARD_WIDE, CARD_HIGH); back.restore(); bigFist(d, 84, 94, .62, .1) }],
  pocket_sand: ['defend', d => {
    d.part('76,72* 120,40 164,30* 176,10* 226,-6* 226,150* 184,138* 158,120* 118,108', '#c9a86c', { black: .16, shade: [0, 1] }).ink('100,70 150,58 200,40|104,82 150,86 206,92', 5, { colour: '#8a6e42' })
    for (const [x, y, r] of [[150, 14, 6], [128, 28, 4], [142, 128, 6], [116, 122, 4]]) clod(d, x, y, r, '#c9a86c')
    bigFist(d, 56, 86, .56, -.16)
  }],
  sidestep: ['trick', (d, back, pose) => { for (const [x, clear] of [[22, .24], [58, .45]]) someone(back, pose('marta', 'step'), 'head', x, 66, .66, { clear }); someone(d.g, pose('marta', 'step'), 'head', 100, 66, .66) }],
  guard: ['defend', (d, back, pose) => someone(d.g, pose('marta', 'block'), 'head', 88, 82, 1.12)],
  brace: ['defend', d => { bigFist(d, 142, 48, .6, -.8); d.g.save(); d.g.translate(206, 0); d.g.scale(-1, 1); bigFist(d, 142, 48, .6, -.8); d.g.restore() }],
  hunker: ['defend', (d, back, pose) => { someone(d.g, pose('marta', { hips: [0, 0], chest: 34, head: 10, arm_a: -62, fist_a: -34, arm_b: -58, fist_b: -30, scarf: 30 }), 'head', 92, 100, .98); d.part('-10,-10* 216,-10* 216,18* 170,30* 140,20* 104,36* 70,22* 34,32* -10,18*', '#5a5550', { black: .5, shade: [0, 1] }); for (const [x, y, r] of [[164, 52, 10], [186, 82, 7], [28, 62, 8]]) clod(d, x, y, r, '#6d675f') }],

  // Anyone's
  wild_swing: ['attack', (d, back) => { swoosh(back, 60, 60, 92, 92, 150, -28, '#d98a4a'); burst(d.g, 170, 34, 34, 8); bigFist(d, 128, 70, .62, -.75) }],
  wide_kick: ['attack', (d, back) => { swoosh(back, 30, 40, 128, 60, 100, 4, '#d98a4a'); burst(d.g, 178, 34, 20, 8); burst(d.g, 184, 78, 24, 5); burst(d.g, 164, 118, 20, 3); bigBoot(d, 104, 84, .54, .08) }],
  shoulder_barge: ['attack', (d, back, pose) => { trails(back, [[80, 26, 90, 6], [64, 122, 80, 6]]); burst(d.g, 160, 96, 42, 5); someone(d.g, pose('marta', 'tackle'), 'head', 104, 72, 1) }],
  push_kick: ['attack', (d, back) => { trails(back, [[90, 18, 90, 6], [80, 130, 80, 6]]); burst(d.g, 172, 74, 38, 3); bigBoot(d, 106, 90, .6) }],
  trip: ['attack', (d, back, pose) => { someone(d.g, pose('skeleton', { thigh_a: 34, thigh_b: -20, arm_a: 60 }), 'hips', 138, 70, .52, { turn: 38 }); ground(d, 126); bigBoot(d, 78, 110, .42, .06); burst(d.g, 122, 104, 18, 5) }],
  kick_dirt: ['trick', d => { d.part('104,104* 118,70 150,34* 156,60* 190,20* 182,58* 210,60* 178,84 170,112*', EARTH, { black: .42, teeth: 1.6 }); for (const [x, y, r] of [[128, 28, 9], [170, 14, 7], [196, 38, 6], [146, 12, 5], [198, 92, 8]]) clod(d, x, y, r); ground(d, 116, '#5a4a38'); bigBoot(d, 82, 100, .5, -.42) }],
  fake_out: ['trick', (d, back) => { cards(d, 134, 52, .84, 14, () => poly(d.g, star(136, 46, 24, 5, .45), '#a86a14')); bigFist(d, 92, 98, .56, -.42) }],
  weave: ['trick', (d, back, pose) => { someone(back, pose('marta', {}), 'head', 132, 78, .8, { clear: .34 }); someone(d.g, pose('marta', 'lean'), 'head', 74, 92, .84); swoosh(d.g, 120, -84, 112, 15, 145, 40, HOT) }],
  quick_thinking: ['trick', d => {
    cards(d, 70, 66, 1, -.32); cards(d, 136, 66, 1, .32)
    d.part('44,78* 74,50 103,42 132,50 162,78* 132,102 103,110 74,102', '#e8dcc0', { black: .16, shade: [0, -1], line: 6 }).dot(103, 76, 27, BLACK).dot(103, 76, 23, '#d08a1e').dot(103, 76, 11, BLACK).dot(112, 67, 5, HOT)
    d.ink('38,76 72,44 103,36 134,44 168,76', 9, { free: true })
  }],
  steady_breath: ['trick', (d, back, pose) => { someone(d.g, pose('marta', { head: -4 }), 'head', 62, 116, 1.7); breath(d, 122, 92, 1) }],
  breather: ['trick', (d, back, pose) => { ground(d, 122); someone(d.g, pose('marta', 'sit'), 'head', 74, 64, .82); breath(d, 104, 44, 1) }],
  grit: ['defend', d => {
    d.part('103,46* 86,22 58,20 42,44 48,76 76,104 104,130* 134,102 160,74 164,42 146,20 118,24', '#a8372c', { black: .4 }).ink('60,40 56,60 66,76', 7, { colour: '#e08a6a' })
    d.part('38,54* 164,82* 158,104* 40,76*', WRAP, { black: .3, shade: [0, 1] }).ink('70,62 66,82|104,70 100,90|136,76 132,98', 5)
    d.part('46,92* 150,36* 160,54* 60,112*', WRAP, { black: .3, shade: [0, 1] }).ink('76,76 86,96|106,60 116,80|132,46 142,66', 5)
  }],
  fury: ['trick', (d, back, pose) => { d.part('10,150* 4,96 22,60* 28,84* 44,26* 58,54* 84,-4* 100,34* 128,2* 134,44* 168,22* 160,64* 196,58* 186,104 192,150*', '#c2481e', { black: .2, shade: [0, -1], teeth: 1.5 }).part('36,150* 34,104 50,76* 60,92* 82,36* 100,64* 124,40* 128,76* 154,66* 152,104 162,150*', FLASH, { black: 0, line: 0 }); someone(d.g, pose('marta', 'flex'), 'head', 100, 98, 1) }],

  // In your way. What you can't do with them is written over the lower half, so everything's near the top.
  fumble: ['junk', d => { bigFist(d, 52, 36, .5, .3); cards(d, 142, 52, .72, .4, () => d.ink('-20,-30 14,34|18,-28 -16,32', 9, { colour: '#6b2a5e', from: 1, to: 1 }), '#b9a9c0'); d.ink('96,30 108,36|98,48 110,48|94,66 106,60', 6, { free: true, colour: '#cbb8d6' }) }],
  daze: ['junk', (d, back, pose) => { someone(d.g, pose('marta', 'dazed'), 'head', 98, 76, .9); for (const [x, y, r] of [[48, 40, 13], [72, 14, 8], [150, 24, 14], [172, 58, 10]]) spark(d.g, x, y, r, '#c78be0') }],
  strain: ['junk', d => { d.moved({ dy: -4 }, () => d.part('103,8* 164,70* 103,134* 42,70*', '#d08a1e', { black: .42, line: 6 }).ink('100,24 60,68', 6, { colour: '#f6d48a' }).blot('112,2* 96,44* 116,58* 92,84* 106,96* 98,140* 112,104* 128,90* 108,84* 134,56* 112,42*', { free: true })) }],

  // The Shaman's. The colours mean what they do in a fight: pale for a spirit you call, orange for one you spend, and
  // purple for one that haunts somebody.
  thick_hide: ['defend', d => head(d, 'bear', 103, 78, .56, PALE)],
  keen_eye: ['trick', d => head(d, 'hawk', 104, 74, .62, PALE)],
  hawks_cry: ['trick', d => { head(d, 'hawk', 74, 78, .56, PALE, .5); for (const [x, tall] of [[132, 24], [152, 38], [174, 54]]) d.ink(`${x - 8},${78 - tall} ${x + 6},78 ${x - 8},${78 + tall}`, 8, { free: true, colour: FLASH }) }],
  feeding_frenzy: ['attack', (d, back, pose) => { someone(d.g, pose('skeleton', {}), 'head', 102, 92, .5); head(d, 'wolf', 48, 66, .5, HAUNTS); head(d, 'bear', 158, 64, .5, HAUNTS); claws(d, 104, 84, 1) }],
  rend: ['attack', d => { head(d, 'wolf', 112, 76, .6, SPENT); claws(d, 86, 74, 1.25) }],
  snap: ['attack', (d, back) => { trails(back, [[70, 50, 80, 7], [62, 82, 70, 7], [74, 112, 74, 6]]); head(d, 'wolf', 120, 76, .54, SPENT) }],
  shelter: ['defend', (d, back, pose) => { head(d, 'bear', 142, 66, .54, SPENT); someone(d.g, pose('pip', {}), 'head', 62, 76, .5) }],
  swoop: ['attack', (d, back) => { trails(back, [[86, 28, 100, 7], [70, 58, 90, 8], [64, 92, 80, 7]]); head(d, 'hawk', 126, 82, .56, SPENT, .5) }],
  stand_together: ['defend', d => { head(d, 'wolf', 60, 74, .44, SPENT); head(d, 'bear', 146, 76, .46, SPENT) }],
  wild_hunt: ['attack', d => { head(d, 'hawk', 112, 38, .36, SPENT); head(d, 'wolf', 54, 92, .38, SPENT); head(d, 'bear', 154, 94, .38, SPENT) }],
  bears_grip: ['storm', (d, back, pose) => { head(d, 'bear', 138, 60, .56, HAUNTS); someone(d.g, pose('skeleton', {}), 'head', 66, 72, .5) }],
  wolf_at_the_door: ['storm', (d, back, pose) => { head(d, 'wolf', 136, 62, .54, HAUNTS); someone(d.g, pose('skeleton', {}), 'head', 62, 74, .5) }],
  hawks_shadow: ['storm', (d, back, pose) => { head(d, 'hawk', 132, 54, .54, HAUNTS); someone(d.g, pose('skeleton', {}), 'head', 70, 84, .5) }],
  call_back: ['trick', (d, back, pose) => { trails(back, [[176, 30, -90, 6], [186, 66, -90, 7], [176, 104, -90, 6]]); head(d, 'wolf', 142, 72, .44, HAUNTS); someone(d.g, pose('pip', {}), 'head', 56, 74, .5) }],

  // Storms
  lightning: ['storm', d => { ground(d, 124, '#3a4a4a'); burst(d.g, 92, 120, 26, 9); d.part('112,22* 148,24* 118,68* 140,66* 86,128* 102,82* 78,84*', '#ffe08a', { black: .1, line: 6 }); cloud(d) }],
  rain: ['storm', d => { ground(d, 126, '#3a4a4a'); for (const [x, y] of [[26, 66], [58, 80], [90, 64], [122, 82], [154, 66], [186, 78], [40, 104], [74, 110], [108, 102], [140, 114], [172, 106]]) d.part(`${x + 6},${y - 14}* ${x + 6},${y + 4} ${x},${y + 10} ${x - 6},${y + 3}`, '#8fd6de', { black: .24, line: 3 }); cloud(d) }],
  totem: ['storm', d => {
    ground(d, 126, '#3a4a4a')
    d.part('68,84* 138,84* 146,134* 60,134*', '#94703f', { black: .42 }).part('58,44* 148,46* 142,88* 64,88*', '#a98048', { black: .42 }).part('66,4* 140,4* 144,48* 62,48*', '#94703f', { black: .42 })
    d.part('62,50* 20,30* 28,52* 16,56* 34,72* 64,78*', '#2f7f86', { black: .4 }).part('146,50* 188,30* 180,52* 192,56* 174,72* 142,78*', '#2f7f86', { black: .5 })
    d.blot('76,18* 98,24* 94,36* 74,32*|132,18* 110,24* 114,36* 134,32*|72,58* 96,64* 94,78* 74,72*|136,58* 112,64* 114,78* 134,72*|74,100* 132,100* 126,120* 80,120*', { free: true })
    for (const [x, y] of [[86, 28], [122, 28], [85, 69], [123, 69]]) d.glow(x, y, 15, '#7fe6ea', 1.2).dot(x, y, 4, '#b8f6f4')
    d.blot('82,102* 92,102* 87,112*|98,102* 108,102* 103,112*|114,102* 124,102* 119,112*', { free: true, colour: '#e8dcc0' })
  }],

  // Things to carry
  spiked_knuckles: ['item', d => {
    for (const [x, l] of [[52, 34], [86, 44], [120, 44], [154, 34]]) d.part(`${x - 12},58* ${x + (x - 103) * .14},${54 - l}* ${x + 12},58*`, '#b9bdc9', { black: .4 })
    d.part('32,58* 60,48 103,44 146,48 174,58* 182,92 166,120* 103,128 40,120* 24,92', '#7f8593', { black: .4 }).ink('40,64 80,54 120,52', 5, { colour: '#c6cad4' })
    for (const x of [54, 87, 120, 153]) d.blot(`${x - 12},76 ${x},68 ${x + 12},76 ${x + 11},94 ${x},100 ${x - 11},94`)
    d.ink('44,112 103,118 162,112', 5)
  }],
  ragged_cloak: ['item', d => {
    d.part('103,6* 132,22 144,54 168,104 176,132* 158,120* 150,140* 134,122* 120,142* 104,124* 88,142* 74,122* 58,140* 48,120* 30,132* 38,104 62,54 74,22', '#3f7d76', { black: .46 })
    d.blot('103,24* 122,36 124,58 103,70 82,58 84,36').ink('78,72 66,100 60,122|96,78 90,120|122,74 134,102 138,120', 7)
    d.part('84,66* 122,66* 118,78* 88,78*', '#b08a48', { black: .3 })
  }],
  war_horn: ['item', d => {
    d.part('18,104* 34,88* 76,92 112,76 136,34* 128,22* 172,4* 192,48* 176,52* 146,100 96,128 36,124*', '#cbb081', { black: .46 }).ink('50,100 100,96 138,62', 5, { colour: '#efdcb0' })
    d.part('124,18* 172,-2* 196,48* 180,56* 164,30 134,34*', '#8a6a34', { black: .36 }).part('70,88* 88,86* 98,130* 78,130*', '#8a6a34', { black: .4 }).part('14,102* 32,86* 42,124* 26,124*', '#8a6a34', { black: .4 })
  }],
  lead_bracers: ['item', d => { for (const [x, turn] of [[148, .12], [60, -.12]]) put(d, x, 72, .9, turn, () => {
    const iron = '#8d89a6', pale = '#b9b4cc', dark = { black: .34, shade: [1, .2] }
    d.part('-40,-60* 40,-60* 30,56* -28,56*', iron, dark).part('-46,-68* 46,-68* 42,-44* -42,-44*', pale, dark).part('-40,-14* 38,-14* 36,8* -37,8*', pale, dark).part('-34,42* 34,42* 34,64* -32,64*', pale, dark)
    for (const [a, b] of [[-32, -56], [0, -56], [30, -56], [-26, -3], [0, -3], [26, -3], [-22, 53], [22, 53]]) d.dot(a, b, 3.4, BLACK)
  }) }],
  grudge_plate: ['item', d => {
    d.part('62,8* 84,22 103,28 122,22 144,8* 176,24* 164,58* 152,56* 156,98 134,128 103,138* 72,128 50,98 54,56* 42,58* 30,24*', '#a8552f', { black: .44 })
    d.ink('103,34 101,80 103,134', 6).ink('60,88 82,100 101,98|146,88 124,100 105,98', 6).ink('62,22 50,42', 4, { colour: '#dd8f5e' })
    d.blot('118,38* 134,58* 120,70* 138,92* 112,74* 124,62* 112,46*')
  }],
  shepherds_crook: ['item', d => {
    d.part('92,150* 96,60 92,42 100,14 128,2 156,16 162,44 148,62* 136,52* 146,40 140,24 126,18 112,26 110,42 114,62 112,150*', '#b08a48', { black: .46, shade: [1, .2] }).ink('100,140 104,80 100,46', 4, { colour: '#e2c684' })
    d.part('88,72* 118,72* 118,82* 88,82*', WRAP, { black: .3 }).part('88,84* 118,84* 118,94* 88,94*', WRAP, { black: .4 }).part('92,94* 78,128* 88,122* 92,134* 104,96*', WRAP, { black: .4 })
  }],
}

// Paints a card's picture, k dots to a unit.
function cardArt(id, k, pose) {
  const [kind, draw] = CARD_ART[id], [deep, ray] = BEHIND[kind], out = new OffscreenCanvas(CARD_WIDE * k, CARD_HIGH * k), back = out.getContext('2d')
  const seed = [...id].reduce((n, c) => (n * 31 + c.charCodeAt(0)) % 9973, 7), r = random(seed), d = new Drawing(CARD_WIDE, CARD_HIGH, { k, line: 5, seed: seed % 90 + 1, light: RIGHT })
  back.scale(k, k); back.fillStyle = deep; back.fillRect(0, 0, CARD_WIDE, CARD_HIGH)
  for (let i = 0; i < 11; i++) { const a = i / 11 * 6.283 + r() * .3, w = .1 + r() * .1; poly(back, [[110, 76], [110 + Math.cos(a - w) * 240, 76 + Math.sin(a - w) * 240], [110 + Math.cos(a + w) * 240, 76 + Math.sin(a + w) * 240]], ray) }
  draw(d, back, (who, how) => pose(who, CARD_POSES[how] ?? how))
  back.drawImage(d.finish({ edge: 1.6, fall: 0 }), 0, 0, CARD_WIDE, CARD_HIGH)
  return out
}
