// The spirits that hover near a Shaman, as heads that trail off into smoke. They're drawn in greys, because the game
// colours them in: white takes the whole colour, and black stays black.
const SPIRITS = {
  // Looking straight at you. 280 by 290.
  bear: d => d.moved({ dx: -100, dy: 8 }, () => {
    const pair = draw => { for (const s of [1, -1]) draw(t => t.replace(/(-?[\d.]+),/g, (_, x) => `${s > 0 ? x : 480 - x},`)) }
    d.part('146,150 122,186 104,232* 138,222 144,266* 176,238 198,280* 222,246 240,284* 258,246 282,280* 304,238 336,266* 342,222 376,232* 358,186 334,150', '#a8a8a8', { black: .22, shade: [0, 1], line: 8 })
    pair(x => d.part(x('150,64 154,18 192,8 216,40 196,76* 160,90*'), '#b4b4b4', { black: .3, line: 8 }).blot(x('166,56* 172,32 192,32 194,58*')))
    d.part('240,36 296,42 334,78 346,130 370,152* 338,170 342,198* 312,206 290,238 240,250 190,238 168,206 138,198* 142,170 110,152* 134,130 146,78 184,42', '#dedede', { black: .14, shade: [0, 1], line: 9 })
    d.part('240,126 284,140 300,180 282,224 240,238 198,224 180,180 196,140', '#f6f6f6', { black: .08, shade: [0, 1], line: 7 })
    d.blot('204,138* 240,128 276,138* 262,162 240,172 218,162', { free: true })
    d.blot('200,186* 240,178 280,186* 270,216 240,228 210,216', { free: true })
    for (const t of ['206,186* 222,184* 216,210*', '274,186* 258,184* 264,210*', '220,224* 232,226* 227,206*', '260,224* 248,226* 253,206*']) d.blot(t, { free: true, colour: '#ffffff' })
    pair(x => { d.blot(x('156,96* 220,120* 216,148 178,144'), { free: true }); d.blot(x('174,116* 213,129* 204,141 184,136'), { free: true, colour: '#ffffff' }) })
    d.ink('200,58 212,86 208,108|280,58 268,86 272,108|240,50 240,102', 8)
  }),
  // Howling, with its head thrown back. 274 by 262.
  wolf: d => {
    d.part('98,92 62,92* 74,116 26,120* 54,146 8,164* 50,176 18,210* 64,206 50,244* 94,224 106,256* 134,222 162,242* 168,204 192,200* 178,158', '#a8a8a8', { black: .22, shade: [0, 1], line: 8 })
    d.part('124,66 98,34 48,18* 64,52 92,92', '#a8a8a8', { black: .4, line: 7 })
    d.blot('168,104* 206,58 232,26* 262,86* 208,108', { free: true })
    d.part('160,108* 208,106 250,82* 266,90 260,108 226,128 192,144 164,148', '#c6c6c6', { black: .2, line: 8 })
    d.part('200,8* 230,14 233,32* 210,62 180,96* 192,124 176,150 188,178* 158,172 150,208* 126,180 98,198* 100,162 66,158* 88,134 80,110 98,86 124,66 148,56 172,32', '#e6e6e6', { black: .12, shade: [.3, 1], line: 9 })
    d.part('112,82 80,60 24,58* 50,86 84,116', '#cfcfcf', { black: .2, line: 8 }).blot('98,84* 72,70 42,66* 62,84 86,100*')
    d.blot('198,4* 232,10* 236,28 220,30 206,20', { free: true })
    for (const t of ['226,44* 212,60* 233,66*', '206,68* 194,84* 214,86*', '250,86* 236,94* 238,70*']) d.blot(t, { free: true, colour: '#ffffff' })
    d.blot('118,98* 152,68* 164,76 148,98 130,108', { free: true }); d.blot('134,98* 157,78* 147,95', { free: true, colour: '#ffffff' })
    d.ink('112,124 118,146 112,170|136,122 142,144 138,172|160,116 164,134 162,156', 8)
  },
  // Looking to the right too. The hooked beak and the dark stripe under its eye tell it from the wolf. 280 by 230.
  hawk: d => {
    d.part('160,52 104,30 40,34* 82,62 12,76* 70,98 6,126* 74,138 26,176* 94,170 72,214* 130,186 142,226* 172,184 196,160', '#a8a8a8', { black: .22, shade: [0, 1], line: 8 })
    d.part('112,52 152,22 200,22 232,48 244,84 234,124 208,150 178,164 142,176* 134,146 104,134* 118,108 86,94* 112,76', '#e6e6e6', { black: .12, shade: [-.3, 1], line: 9 })
    d.part('206,112 240,112 254,126* 232,142 202,138*', '#bdbdbd', { black: .2, line: 6 })
    d.part('218,58 252,62 274,86 276,140* 262,122 246,116 208,120* 204,88', '#ffffff', { black: .1, shade: [0, 1], line: 8 })
    d.blot('150,60* 222,82* 212,106 186,110 162,94', { free: true }); d.blot('176,79* 210,90* 199,102 184,100', { free: true, colour: '#ffffff' })
    d.blot('178,104* 206,108* 200,144 184,166* 176,136', { free: true })
    d.blot('234,78* 246,80* 242,87 234,85', { free: true })
    d.ink('134,60 120,92 130,122|158,104 148,130 156,154|150,40 176,34 202,40', 8)
  },
}
// A soft light round it, and an edge that thins out into smoke between two places.
function spirit(g, w, h, name, [x0, y0, x1, y1]) {
  const k = g.getTransform().a, c = canvas(w * k, h * k), b = c.getContext('2d'); b.scale(k, k)
  inkOn(b, w, h, SPIRITS[name], { seed: 6, line: 8, edge: 2, fall: 0 })
  b.globalCompositeOperation = 'destination-out'; const f = b.createLinearGradient(x0, y0, x1, y1); f.addColorStop(0, 'rgba(0,0,0,0)'); f.addColorStop(1, 'rgba(0,0,0,.95)'); b.fillStyle = f; b.fillRect(0, 0, w, h)
  // The light is the same shape, all in white.
  const s = canvas(w * k, h * k), q = s.getContext('2d'); q.drawImage(c, 0, 0); q.globalCompositeOperation = 'source-in'; q.fillStyle = '#fff'; q.fillRect(0, 0, w * k, h * k)
  for (const [by, much] of [[9, .6], [3, .8]]) { g.save(); g.filter = `blur(${by * k}px)`; g.globalAlpha = much; g.drawImage(s, 0, 0, w, h); g.restore() }
  g.drawImage(c, 0, 0, w, h)
}
// Each one is [wide, high, dots to a unit, how to draw it], with room round it for the light.
const SPIRIT_ART = {
  bear: [320, 340, 2, g => { g.translate(20, 20); spirit(g, 280, 300, 'bear', [0, 205, 0, 296]) }],
  wolf: [314, 304, 2, g => { g.translate(20, 20); spirit(g, 274, 264, 'wolf', [95, 150, 20, 250]) }],
  hawk: [320, 270, 2, g => { g.translate(20, 20); spirit(g, 280, 230, 'hawk', [115, 0, 5, 40]) }],
}
function spiritArt(name) { const [w, h, k, draw] = SPIRIT_ART[name], c = new OffscreenCanvas(w * k, h * k), g = c.getContext('2d'); g.scale(k, k); draw(g); return c }
