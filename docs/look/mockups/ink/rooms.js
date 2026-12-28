// Rooms, light and furniture. A room is a few flat greys, so the people in it are what you see first.
const GREY = { back: '#2c3231', wall: '#1d2222', mark: '#272d2c', near: '#131617', void: '#0b090c' }
const poly = (g, pts, colour) => { g.fillStyle = colour; g.beginPath(); pts.forEach(([x, y], i) => i ? g.lineTo(x, y) : g.moveTo(x, y)); g.closePath(); g.fill() }
// A pointed arch, from the floor up.
const archway = (x, ground, w, h) => { const l = x - w / 2, r = x + w / 2, t = ground - h, s = t + w * .62; return [[l, ground], [l, s], [l + w * .07, s - w * .22], [l + w * .22, s - w * .43], [x, t], [r - w * .22, s - w * .43], [r - w * .07, s - w * .22], [r, s], [r, ground]] }
// A few stones here and there. The eye fills in the rest of the wall.
function stones(g, x0, y0, x1, y1, colour, { seed = 1, many = .3, tall = 46 } = {}) {
  const r = random(seed)
  for (let y = y0, row = 0; y < y1; y += tall, row++) for (let x = x0 - (row % 2) * 50; x < x1; x += 104) {
    if (noise(x / 210 + seed, y / 150) + r() * .25 < 1 - many) continue
    const j = () => (r() - .5) * 8; poly(g, [[x + 4 + j(), y + 4 + j()], [x + 96 + j(), y + 4 + j()], [x + 97 + j(), y + tall - 5 + j()], [x + 60, y + tall - 9 + j()], [x + 5 + j(), y + tall - 4 + j()]], colour)
  }
}
// Light on the floor, with a ragged edge.
function pool(g, x, y, w, h, bright, seed = 3) {
  const r = random(seed), pts = []; for (let i = 0; i < 64; i++) { const a = i / 64 * Math.PI * 2, k = .86 + r() * .2; pts.push([x + Math.cos(a) * w * k, y + Math.sin(a) * h * k]) }
  g.save(); g.beginPath(); pts.forEach(([a, b], i) => i ? g.lineTo(a, b) : g.moveTo(a, b)); g.clip(); g.translate(x, y); g.scale(1, h / w)
  const f = g.createRadialGradient(0, 0, 0, 0, 0, w); bright.forEach((c, i) => f.addColorStop(i / (bright.length - 1), c)); g.fillStyle = f; g.fillRect(-w * 1.1, -w * 1.1, w * 2.2, w * 2.2); g.restore()
  for (let i = 0; i < 46; i++) { const a = r() * 6.283, q = .35 + r() * .65, X = x + Math.cos(a) * w * q, Y = y + Math.sin(a) * h * q, l = 26 + r() * 90; poly(g, [[X - l, Y], [X, Y - 2 - r() * 3], [X + l * .7, Y + 1], [X, Y + 2]], 'rgba(20,14,12,.5)') }
}
const wash = (g, x, y, r, stops) => { const f = g.createRadialGradient(x, y, 0, x, y, r); stops.forEach(([t, c]) => f.addColorStop(t, c)); g.fillStyle = f; g.fillRect(x - r, y - r, r * 2, r * 2) }
// halo is how strong the light round it is. The game adds its own.
function lantern(d, x, y, s = 1, lit = true, halo = .5) {
  const g = d.g; g.strokeStyle = BLACK; g.lineWidth = 9 * s; g.beginPath(); g.moveTo(x, -10); g.lineTo(x, y - 90 * s); g.stroke(); g.strokeStyle = '#3b3a3a'; g.lineWidth = 3 * s; g.stroke()
  if (lit && halo) d.glow(x, y, 230 * s, '#d9782a', halo)
  d.moved({ dx: x, dy: y, scale: s }, () => {
    d.part('-34,-50* 34,-50* 42,54* -42,54*', lit ? '#d8781f' : '#1c1e20', { black: 0 })
    if (lit) d.blot('0,-40* 14,-12* 28,10* 22,36* 8,50* -12,50* -28,34* -22,4* -12,-8* -6,6*', { free: true, colour: '#ffc845' }).blot('2,-10* 14,16* 8,42* -10,42* -12,20*', { free: true, colour: '#fff3c4' })
    d.blot('-42,-52* -30,-52* -36,58* -52,58*|30,-52* 42,-52* 52,58* 36,58*|-4,-52* 4,-52* 2,-24*', { free: true })
    d.part('-52,-46* -30,-80* 0,-94* 30,-80* 52,-46*', lit ? '#55504e' : '#26282a', { black: .5 }); d.part('-50,52* 50,52* 58,74* -58,74*', lit ? '#55504e' : '#26282a', { black: .5 })
  })
}
function gate(d, x, ground, w, h) {
  for (let i = 0; i < 5; i++) { const a = x - w / 2 + w * (i + .5) / 5; d.part(`${a - 9},${ground}* ${a - 9},${ground - h}* ${a},${ground - h - 26}* ${a + 9},${ground - h}* ${a + 9},${ground}*`, '#5d5a58', { black: .5, line: 6 }) }
  for (const y of [ground - h * .28, ground - h * .7]) d.part(`${x - w / 2 - 6},${y - 11}* ${x + w / 2 + 6},${y - 11}* ${x + w / 2 + 6},${y + 11}* ${x - w / 2 - 6},${y + 11}*`, '#5d5a58', { black: .5, line: 6 })
}

// What's different about each dungeon's halls. Everything else is the same in all of them.
//   light: the middle and the edge of the light on the walls    pool: the light on the floor, from the middle out
//   behind: what you see through an arch, where x is its middle    over: what goes on top of the floor
const PLACES = {
  // Rows of tombs.
  crown: {
    grey: GREY, trim: '#232828', ground: '#0f0d0f', light: ['190,128,70', '120,84,56'], pool: ['#d9a75c', '#b98544', '#8d6a3a', '#54391f', '#1a1310'],
    behind(b, x) { for (const [s, t, w] of [[-104, 150, 28], [-34, 220, 34], [44, 170, 30], [108, 240, 26]]) poly(b, [[x + s - w, 640], [x + s - w, 640 - t], [x + s, 586 - t], [x + s + w, 640 - t], [x + s + w, 640]], '#1e2423') },
  },
  // Tall church windows, and a floor that's under water.
  chapel: {
    grey: { back: '#1f2e32', wall: '#172124', mark: '#1f2c30', near: '#0f181b', void: '#080c0f' }, trim: '#1f2d31', ground: '#0b1113', light: ['120,160,140', '70,104,100'], pool: ['#b4b88f', '#8b9a7e', '#5f7768', '#2c4140', '#10181a'],
    behind(b, x) {
      for (const s of [-74, 74]) {
        poly(b, archway(x + s, 560, 116, 340), '#3b5454'); poly(b, archway(x + s, 560, 60, 280), '#486563')
        for (const y of [330, 400, 470]) poly(b, [[x + s - 60, y], [x + s + 60, y], [x + s + 60, y + 7], [x + s - 60, y + 7]], '#1f2e32')
        poly(b, [[x + s - 4, 200], [x + s + 4, 200], [x + s + 4, 560], [x + s - 4, 560]], '#1f2e32')
      }
      const ring = (r, c) => poly(b, Array.from({ length: 16 }, (_, i) => [x + Math.cos(i * Math.PI / 8) * r, 218 + Math.sin(i * Math.PI / 8) * r]), c)
      ring(40, '#3b5454'); ring(15, '#1f2e32')
      // how high the water's been
      poly(b, [[x - 158, 566], [x - 60, 574], [x + 40, 562], [x + 158, 572], [x + 158, 640], [x - 158, 640]], '#131d20')
    },
    over(g) {
      const r = random(12)
      // the windows, on the water
      for (const x of [250, 730, 1210, 1690]) for (const s of [-74, 74]) for (let i = 0; i < 9; i++) { const y = 616 + i * 14, w = 44 - i * 2 + r() * 16, X = x + s + (r() - .5) * 26; poly(g, [[X - w, y], [X, y - 3], [X + w, y + 1], [X, y + 4]], `rgba(150,196,186,${.24 - i * .021})`) }
      for (let i = 0; i < 40; i++) { const a = r() * 6.283, q = r() ** .6, X = 960 + Math.cos(a) * 880 * q, Y = 676 + Math.sin(a) * 58 * q, w = 40 + r() * 100; poly(g, [[X - w, Y], [X, Y - 2.5], [X + w, Y + 1], [X, Y + 2]], 'rgba(222,232,204,.34)') }
    },
  },
  // Furnaces behind bars, and chains to lift things with.
  forge: {
    grey: { back: '#2e2422', wall: '#201a1a', mark: '#2b2221', near: '#161112', void: '#0c090a' }, trim: '#2f2523', ground: '#120d0d', light: ['200,96,48', '120,56,40'], pool: ['#cf9058', '#a86a40', '#7a452c', '#43271d', '#170f0e'],
    behind(b, x) {
      const hot = b.createRadialGradient(x, 640, 0, x, 640, 330); hot.addColorStop(0, 'rgba(206,92,34,.62)'); hot.addColorStop(.5, 'rgba(130,54,28,.3)'); hot.addColorStop(1, 'rgba(60,30,24,0)')
      b.save(); b.beginPath(); archway(x, 640, 316, 510).forEach(([X, Y], i) => i ? b.lineTo(X, Y) : b.moveTo(X, Y)); b.clip(); b.fillStyle = hot; b.fillRect(x - 160, 120, 320, 520); b.restore()
      poly(b, [[x - 116, 640], [x - 122, 430], [x - 60, 350], [x - 46, 130], [x + 46, 130], [x + 60, 350], [x + 122, 430], [x + 116, 640]], '#1a1314')
      const mouth = b.createLinearGradient(0, 470, 0, 640); mouth.addColorStop(0, '#6b2f1b'); mouth.addColorStop(1, '#c0642a')
      poly(b, [[x - 78, 640], [x - 78, 520], [x - 48, 474], [x + 48, 474], [x + 78, 520], [x + 78, 640]], mouth)
      for (const s of [-46, 0, 46]) poly(b, [[x + s - 8, 640], [x + s - 8, 470], [x + s + 8, 470], [x + s + 8, 640]], '#1a1314')
      for (const [s, y] of [[-134, 300], [132, 380]]) { for (let i = 60; i < y; i += 24) poly(b, [[x + s - 7, i], [x + s, i - 5], [x + s + 7, i], [x + s + 7, i + 15], [x + s, i + 20], [x + s - 7, i + 15]], '#120d0e'); poly(b, [[x + s - 5, y], [x + s + 6, y], [x + s + 6, y + 34], [x + s - 12, y + 52], [x + s - 30, y + 34], [x + s - 26, y + 22], [x + s - 12, y + 34], [x + s - 5, y + 24]], '#120d0e') }
    },
    over(g) {
      const r = random(9)
      for (let i = 0; i < 34; i++) { const a = r() * 6.283, q = r() ** .5, X = 960 + Math.cos(a) * 900 * q, Y = 672 + Math.sin(a) * 56 * q, s = 2 + r() * 3; poly(g, [[X - s * 1.8, Y], [X, Y - s], [X + s * 1.8, Y], [X, Y + s]], r() < .5 ? '#ffb45a' : '#e0702c') }
    },
  },
}

// A vaulted hall, 1920 by 1080, for the mock-ups and the game. feet is where everyone stands. The walls are
// flat, dull and slightly out of focus, and there's a pool of light on the floor, so people stand clear of it.
//   mood: another colour for the middle of the pool    sides: how dark it gets at the left and right
//   low: where the dark ground in front starts, if it's part of the picture
function vault(g, { place = 'crown', feet = 668, mood, sides = [.95, .95], low } = {}) {
  const { grey, trim, ground, light, pool: bright, behind, over } = PLACES[place]
  const W = 1920, H = 1080, down = feet - 668, k = g.getTransform().a, hall = canvas(W * k, H * k), b = hall.getContext('2d')
  b.scale(k, k); b.fillStyle = grey.wall; b.fillRect(0, 0, W, H); b.translate(0, down); stones(b, 0, 60 - (down > 0 ? 92 : 0), W, 640, grey.mark, { seed: 7, many: .42 })
  for (const x of [250, 730, 1210, 1690]) { poly(b, archway(x, 640, 380, 560), grey.near); poly(b, archway(x, 640, 316, 510), grey.back); behind(b, x) }
  for (const x of [10, 490, 970, 1450, 1910]) { poly(b, [[x - 44, 640], [x - 36, 130], [x - 66, 60], [x - 70, -down], [x + 70, -down], [x + 66, 60], [x + 36, 130], [x + 44, 640]], grey.void); poly(b, [[x - 26, 620], [x - 22, 150], [x - 8, 150], [x - 14, 620]], trim) }
  g.filter = `blur(${2.5 * k}px)`; g.drawImage(hall, 0, 0, W, H); g.filter = 'none'
  g.save(); g.translate(0, down)
  wash(g, 960, 470, 1000, [[0, `rgba(${light[0]},.22)`], [.5, `rgba(${light[1]},.08)`], [1, 'rgba(0,0,0,0)']])
  poly(g, [[0, 604], [300, 612], [900, 602], [1500, 612], [W, 602], [W, H], [0, H]], ground); pool(g, 960, 668, 1010, 70, bright.with(2, mood ?? bright[2])); over?.(g)
  g.restore()
  const dark = g.createLinearGradient(0, 0, 0, 330); dark.addColorStop(0, 'rgba(9,7,10,.96)'); dark.addColorStop(.6, 'rgba(9,7,10,.72)'); dark.addColorStop(1, 'rgba(9,7,10,0)'); g.fillStyle = dark; g.fillRect(0, 0, W, 330)
  for (const [i, [x, w]] of [[0, 320], [W, -260]].entries()) { const s = g.createLinearGradient(x, 0, x + w, 0); s.addColorStop(0, `rgba(9,7,10,${sides[i]})`); s.addColorStop(1, 'rgba(9,7,10,0)'); g.fillStyle = s; g.fillRect(0, 0, W, 740 + down) }
  if (low) poly(g, [[0, low], [240, low + 8], [620, low - 2], [980, low + 10], [1400, low - 1], [W, low + 8], [W, H], [0, H]], '#0b090c')
}
