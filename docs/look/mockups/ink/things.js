// Small pictures of what you've equipped, and of the cards that stay in the line once you've played them.

// Each item is 100 wide and 100 high. The game shows it about 70 dots wide on an almost black slot, where black doesn't
// show. So it's one big, light shape, its darkest shadow is still in its own colour, and nothing on it is thin.
const LITTLE = { black: .3, shade: [.6, 1], lost: .46 }, SIDE = { ...LITTLE, shade: [1, .2] }, BAND = { ...LITTLE, black: .2, line: 3 }
const ITEM_ART = {
  spiked_knuckles: d => {
    for (const [x, tip, lean] of [[20, 12, -5], [40, 3, -2], [60, 3, 2], [80, 12, 5]]) d.part(`${x - 10},48* ${x + lean},${tip}* ${x + 10},48*`, '#d3d7e2', { ...SIDE, line: 2.5 })
    d.part('8,48* 24,39 50,36 76,39 92,48* 96,68 85,88* 50,94 15,88* 4,68', '#969cab', LITTLE)
    for (const x of [21, 40, 60, 79]) d.blot(`${x - 7},58 ${x},53 ${x + 7},58 ${x + 7},70 ${x},75 ${x - 7},70`)
  },
  ragged_cloak: d => {
    d.part('50,3* 68,14 75,36 90,68 97,94* 84,85* 76,98* 65,87* 53,99* 42,87* 32,98* 23,85* 4,94* 11,68 25,36 32,14', '#4f9a91', LITTLE)
    d.blot('50,15* 63,24 64,39 50,48 36,39 37,24').ink('35,60 30,72 27,86|65,60 70,72 72,88', 6)
    d.part('34,46* 66,46* 62,57* 38,57*', '#d0a450', BAND)
  },
  war_horn: d => {
    d.part('8,78* 20,63* 44,63 61,51 70,30* 64,20* 92,5* 99,40* 90,44* 77,74 50,90 20,92*', '#dcc392', LITTLE)
    d.part('60,21* 91,2* 100,42* 89,48* 82,28 68,34*', '#b5873f', BAND).part('36,61* 49,60* 57,90* 43,93*', '#b5873f', BAND).part('2,78* 17,60* 27,91* 13,96*', '#b5873f', BAND)
  },
  lead_bracers: d => {
    for (const [x, y, turn] of [[73, 46, .16], [27, 54, -.16]]) d.moved({ dx: x, dy: y, scale: .94, turn }, () => {
      d.part('-21,-40* 21,-40* 15,40* -15,40*', '#8f8aac', SIDE)
      d.part('-25,-45* 25,-45* 22,-24* -22,-24*', '#cbc6e0', { ...SIDE, line: 3 }).part('-20,23* 20,23* 19,43* -19,43*', '#cbc6e0', { ...SIDE, line: 3 })
      for (const [u, v] of [[-13, -35], [11, -35], [0, 33]]) d.dot(u, v, 3.4, BLACK)
    })
  },
  grudge_plate: d => {
    d.part('22,5* 36,16 50,20 64,16 78,5* 98,18* 91,44* 81,41* 85,68 71,89 50,97* 29,89 15,68 19,41* 9,44* 2,18*', '#cf6b3a', LITTLE)
    d.blot('56,27* 67,27* 56,47* 68,51* 44,84* 49,60* 37,56*')
  },
  shepherds_crook: d => d.moved({ x: 50, y: 50, turn: .16 }, () => {
    d.part('30,100* 33,52 29,34 35,11 55,0 78,8 86,30 76,50* 60,41* 67,30 63,19 55,17 47,23 46,36 49,52 48,100*', '#c99a4e', SIDE)
    d.part('25,53* 55,53* 55,63* 25,63*', '#e6d9b8', BAND).part('25,65* 55,65* 55,75* 25,75*', '#e6d9b8', BAND)
  }),
}

// Each of these is 240 wide and 240 high, and the floor is 200 down. An enemy can stand in front of the middle, so you
// have to be able to tell what it is from the sides.
const RING = (rx, ry, n, dip) => Array.from({ length: n }, (_, i) => { const a = i / n * 6.283, r = i % 2 ? 1 : dip; return `${120 + rx * r * Math.cos(a)},${202 + ry * r * Math.sin(a)}*` }).join(' ')
const PLACED_ART = {
  totem: d => {
    d.blot('34,200 80,190 160,190 208,200 160,212 80,212', { free: true })
    for (const way of [1, -1]) {
      const wing = [[74, 92], [8, 54], [20, 84], [2, 92], [28, 116], [20, 128], [74, 134]].map(([x, y]) => `${way > 0 ? x : 240 - x},${y}*`).join(' ')
      d.part(wing, '#36939b', { black: way > 0 ? .34 : .5, shade: [.2, 1] })
    }
    d.part('74,34* 82,4* 102,22* 120,2* 138,22* 158,4* 166,34*', '#c2481e', { black: .24 })
    const wood = { black: .36, shade: [1, .12], teeth: .7 }
    d.part('76,144* 164,144* 174,204* 66,204*', '#a98048', wood).part('62,84* 178,86* 170,148* 70,148*', '#c99a58', wood).part('74,30* 166,30* 172,90* 68,90*', '#a98048', wood)
    d.blot('82,47* 112,56* 109,69* 83,65*|158,47* 128,56* 131,69* 157,65*|80,103* 112,112* 109,125* 82,121*|160,103* 128,112* 131,125* 158,121*|82,160* 158,160* 150,186* 90,186*', { free: true })
    for (const [x, y] of [[96, 60], [144, 60]]) d.glow(x, y, 22, '#7fe6ea', 1.2).dot(x, y, 6, '#b8f6f4')
    for (const [x, y] of [[96, 115], [144, 115]]) d.glow(x, y, 22, '#ffb13c', 1.1).dot(x, y, 6, '#ffdc8a')
    d.blot('88,160* 104,160* 96,176*|112,160* 128,160* 120,176*|136,160* 152,160* 144,176*', { free: true, colour: '#e8dcc0' })
  },
  lightning: d => {
    d.blot(RING(116, 30, 30, .86), { free: true }).blot(RING(102, 23, 26, .86), { free: true, colour: '#5fb4bd' }).blot(RING(88, 17, 22, .9), { free: true, colour: '#143c42' }).blot(RING(52, 8, 14, .8), { free: true, colour: '#24606a' })
    // The two at the back are smaller, and further in.
    for (const [x, y, s, way] of [[76, 188, .62, 1], [164, 188, .62, -1], [34, 204, 1, 1], [206, 204, 1, -1]]) {
      const at = [[8, -92], [-20, -42], [-3, -44], [-12, 0], [22, -58], [4, -56], [24, -92]].map(([u, v]) => `${x + u * s * way},${y + v * s}*`).join(' ')
      d.glow(x, y - 40 * s, 36 * s, '#7fe6ea', .8).part(at, '#c4f4f4', { black: .16, line: 5 * s })
    }
  },
}

// Where the face of everyone you can be is, in their drawing: its left, top and size.
const FACES = { marta: [460, 388, 154], pip: [430, 440, 176] }
const facePicture = (id, size) => {
  const [x, y, across] = FACES[id], k = size / across, c = new OffscreenCanvas(size, size), g = c.getContext('2d')
  g.fillStyle = '#2a1512'; g.fillRect(0, 0, size, size)
  g.drawImage(WHO[id]({ k }).finish({ fall: 0 }), -x * k, -y * k)
  return c
}

// Paints one, k dots to a unit.
function little(draw, size, k, { edge, fall = 0, ...how }) {
  const d = new Drawing(size, size, { k, light: RIGHT, ...how }), c = new OffscreenCanvas(Math.round(size * k), Math.round(size * k))
  draw(d)
  c.getContext('2d').drawImage(d.finish({ edge, fall }), 0, 0, c.width, c.height)
  return c
}
const itemArt = (id, k) => little(ITEM_ART[id], 100, k, { line: 4, seed: id.length * 7, edge: 0 })
const placedArt = (id, k) => little(PLACED_ART[id], 240, k, { line: 6, seed: id.length * 7, edge: 2.4 })
