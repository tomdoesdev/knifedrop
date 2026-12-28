// Everywhere that isn't a fight: the title, the cell, the doors, the map, the rooms on the stair, and the stops. Each one
// is [wide, high, dots to a unit, how to draw it]. The game puts people, chains and light on top, so the floors, the hole
// for the gate and the doorways have to stay where they are.
const WARM = ['#d9a75c', '#a97a40', '#6e4c2b', '#33241a', '#120e0e'], OAK = '#8a6440', OAK2 = '#6d4c31', BARE_IRON = '#6f7276', BRASS = '#c9963c', CLOTH = '#d2c3a0', EMBER = '#e0762a', ICE = '#a9d6de'
const box = (x, y, w, h) => [[x, y], [x + w, y], [x + w, y + h], [x, y + h]]
const at = pts => pts.map(p => p.join()).join('* ') + '*'
// Ink something with a black edge, and put it on a picture that's been started.
function inkOn(g, w, h, draw, { line = 6, seed = 1, fall = .3, edge = 3, light = LEFT, ...o } = {}) {
  const d = new Drawing(w, h, { k: g.getTransform().a, line, seed, light, ...o })
  draw(d); g.drawImage(d.finish({ edge, fall }), 0, 0, w, h)
}
const fade = (g, x0, y0, x1, y1, from, to = 'rgba(9,7,10,0)', w = 1920, h = 1080) => { const f = g.createLinearGradient(x0, y0, x1, y1); f.addColorStop(0, from); f.addColorStop(1, to); g.fillStyle = f; g.fillRect(0, 0, w, h) }
const inArch = (g, arch, draw) => { g.save(); g.beginPath(); arch.forEach(([x, y], i) => i ? g.lineTo(x, y) : g.moveTo(x, y)); g.closePath(); g.clip(); draw(g); g.restore() }
// Draw something slightly out of focus, so whoever's in front of it stands clear.
function soft(g, w, h, by, draw) { const k = g.getTransform().a, c = canvas(w * k, h * k), b = c.getContext('2d'); b.scale(k, k); draw(b); g.save(); g.filter = `blur(${by * k}px)`; g.drawImage(c, 0, 0, w, h); g.restore() }

// Things that turn up in more than one place. They all stand on y, or have their middle there.
const flame = (d, x, y, s) => d.moved({ dx: x, dy: y, scale: s }, () => d.part('-34,0* -44,-30 -28,-62* -22,-44* -10,-104* 10,-66* 24,-84* 26,-52* 44,-30 34,0*', EMBER, { black: 0 }).blot('-20,-2* -26,-24 -12,-44* -4,-72* 8,-44* 24,-24 18,-2*', { free: true, colour: '#ffc845' }).blot('-9,-2* -12,-18 0,-40* 12,-18 9,-2*', { free: true, colour: '#fff3c4' }))
const log = (d, x, y, w, turn = 0) => d.moved({ dx: x, dy: y, turn }, () => d.part(`${-w / 2},-11* ${w / 2},-13* ${w / 2 + 3},10* ${-w / 2},12*`, OAK2, { black: .46, shade: [0, 1] }).part(`${w / 2 - 8},-14* ${w / 2 + 8},-13* ${w / 2 + 9},11* ${w / 2 - 6},12*`, '#c09a68', { black: .1, line: d.line * .7 }))
// It has to glow less than there's room for, or you'd see the edge of the picture.
const campfire = (d, x, y, s, room) => { d.glow(x, y - 40 * s, room, '#d9782a', .7); d.moved({ dx: x, dy: y, scale: s }, () => { flame(d, 0, -14, 1); log(d, 0, -14, 96, -.24); log(d, 0, -12, 96, .24) }) }
const crystal = (d, x, y, s, turn = 0) => d.moved({ dx: x, dy: y, scale: s, turn }, () => d.part('-4,-64* 36,-36* 32,30* 2,64* -36,28* -32,-34*', ICE, { black: .34 }).blot('-4,-60* 2,-14* -30,-30*', { colour: '#e6f6f6' }).ink('-4,-62 4,-10 2,62|-32,-34 4,-10 36,-34|-34,26 4,-10 32,28', 4))
const planks = (d, x, y, w, h, n, colour = OAK) => { for (let i = 0; i < n; i++) d.part(at(box(x, y + h * i / n, w, h / n)), colour, { black: .4, shade: [.4, 1], line: d.line * .7 }).ink(`${x + w * .1},${y + h * (i + .45) / n} ${x + w * .5},${y + h * (i + .55) / n} ${x + w * .8},${y + h * (i + .4) / n}`, 3) }
const rivet = (d, x, y, r = 5) => d.dot(x, y, r + 2.4, BLACK).dot(x - .6, y - .8, r, '#d8b465')
const keyhole = (d, x, y, s) => d.dot(x, y, 14 * s, BLACK).blot(at([[x - 7 * s, y], [x + 7 * s, y], [x + 13 * s, y + 38 * s], [x - 13 * s, y + 38 * s]]), { free: true })

// A room on the stair, in the colour of what's in it. [the wall, a few stones, the light in the middle]
const ROOM = { monster: ['#3a2220', '#4a2c28', '190,84,62'], keeper: ['#2c1a1b', '#3d2322', '200,60,46'], prize: ['#3a2f1d', '#4b3d25', '214,160,80'], treasure: ['#3a2f1d', '#4b3d25', '214,160,80'], event: ['#1f2f33', '#2a3e43', '120,176,180'] }
const roomOf = ([wall, stone, light], seed) => g => {
  g.fillStyle = wall; g.fillRect(0, 0, 400, 206); g.save(); g.scale(.6, .6); stones(g, -20, -10, 700, 290, stone, { seed, many: .5 }); g.restore()
  wash(g, 200, 120, 230, [[0, `rgba(${light},.42)`], [.6, `rgba(${light},.12)`], [1, `rgba(${light},0)`]])
  for (const x of [0, 400]) poly(g, [[x - 26, 184], [x - 22, 44], [x - 40, 0], [x + 40, 0], [x + 22, 44], [x + 26, 184]], BLACK)
  poly(g, [[0, 176], [130, 180], [270, 175], [400, 179], [400, 206], [0, 206]], '#0f0c0d'); pool(g, 200, 184, 190, 9, [`rgba(${light},.6)`, `rgba(${light},.3)`, `rgba(${light},0)`], seed)
}
// What you find in one. The game puts it in front of the room, and shows it by itself when you walk in.
const find = (draw, light = '224,150,70', strong = .4) => [400, 206, 2, g => { wash(g, 200, 124, 82, [[0, `rgba(${light},${strong})`], [1, `rgba(${light},0)`]]); inkOn(g, 400, 206, draw, { line: 5 }) }]

// A doorway into a dungeon, with a glimpse of the hall you'd be fighting in.
const doorway = place => [560, 620, 2, g => {
  const { grey, light, pool: bright, behind } = PLACES[place], gap = archway(280, 592, 372, 446)
  poly(g, archway(280, 600, 470, 520), BLACK); poly(g, archway(280, 594, 448, 498), '#4c4a47')
  // the stones round it
  const inside = archway(280, 594, 392, 462), outside = archway(280, 594, 448, 498)
  for (const [i, [x, y]] of outside.entries()) { const [u, v] = inside[i]; if (i && i < outside.length - 1) poly(g, [[x - 2, y - 3], [x + 2, y + 3], [u + 3, v + 3], [u - 3, v - 3]], BLACK) }
  for (const y of [500, 416]) for (const [x, w] of [[54, 32], [474, 34]]) poly(g, box(x, y, w, 5), BLACK)
  inArch(g, outside, b => fade(b, 0, 300, 0, 620, 'rgba(9,7,10,0)', 'rgba(9,7,10,.6)', 560, 620)); poly(g, inside, BLACK)
  inArch(g, gap, b => soft(b, 560, 620, 1.2, s => {
    s.fillStyle = grey.back; s.fillRect(0, 0, 560, 620); s.save(); s.translate(280, 560); s.scale(1.16, .9); s.translate(-300, -640); behind(s, 300); s.restore()
    wash(s, 280, 380, 330, [[0, `rgba(${light[0]},.5)`], [.6, `rgba(${light[1]},.24)`], [1, 'rgba(0,0,0,0)']])
  }))
  inArch(g, gap, b => { poly(b, [[60, 548], [280, 542], [500, 549], [500, 620], [60, 620]], '#0f0d0f'); pool(b, 280, 580, 210, 26, bright, 5) })
}]

const stopOn = (draw, light = '224,150,70') => [600, 570, 2, g => { wash(g, 300, 320, 280, [[0, `rgba(${light},.26)`], [1, `rgba(${light},0)`]]); inkOn(g, 600, 570, draw, { line: 7, edge: 4, seed: 6 }) }]
// A stall, with cloth in two colours over it. goods is what's on the counter, and behind is who's at the back.
const stall = (a, b, wood, goods, behind) => stopOn(d => {
  d.blot('80,240* 520,240* 520,400* 80,400*', { free: true, colour: '#171213' }); behind?.(d)
  for (const x of [66, 512]) d.part(`${x},200* ${x + 24},200* ${x + 26},404* ${x - 2},404*`, wood, { black: .5 })
  goods(d)
  planks(d, 44, 404, 512, 146, 3, wood); d.part('20,374* 580,374* 586,408* 14,408*', wood, { black: .34, shade: [0, 1] })
  for (let i = 0; i < 6; i++) { const u = 62 + i * 79.4, v = 18 + i * 94; d.part(`${u},140* ${u + 79},140* ${v + 94},244* ${v + 80},266 ${v + 47},274 ${v + 14},266 ${v},244*`, i % 2 ? b : a, { black: .4, shade: [.2, 1] }) }
  d.part('54,128* 546,128* 550,146* 50,146*', wood, { black: .4, shade: [0, 1] })
})
const bottle = (d, x, colour, s = 1) => d.moved({ dx: x, dy: 374, scale: s }, () => d.part('-9,-72* 9,-72* 9,-52* 24,-34 22,0* -22,0* -24,-34 -9,-52*', colour, { black: .36 }).part('-11,-82* 11,-82* 11,-70* -11,-70*', OAK2, { black: .3 }))
const wareCard = (d, x, turn) => d.moved({ dx: x, dy: 338, turn }, () => d.part('-24,-36* 24,-36* 24,36* -24,36*', CLOTH, { black: .28 }).blot('0,-18* 13,0* 0,18* -13,0*', { colour: '#9a2c20' }))

const SCENES = {
  'halls/title': [1920, 1080, 4 / 3, g => vault(g, { place: 'crown', feet: 856, sides: [.4, .95], low: 962 })],
  // Behind every menu, and the map.
  'halls/stone': [1920, 1080, 4 / 3, g => {
    g.fillStyle = '#1a1e1e'; g.fillRect(0, 0, 1920, 1080); g.save(); g.scale(1.5, 1.5); stones(g, 0, -10, 1290, 740, '#222827', { seed: 5, many: .44, tall: 48 }); stones(g, 0, -10, 1290, 740, '#282e2d', { seed: 23, many: .16, tall: 48 }); g.restore()
    wash(g, 960, 500, 1000, [[0, 'rgba(150,120,84,.12)'], [1, 'rgba(0,0,0,0)']])
    // not too dark, or you couldn't see the edge of a black button on it
    for (const [x, w] of [[0, 420], [1920, -420]]) fade(g, x, 0, x + w, 0, 'rgba(9,7,10,.24)')
  }],
  // Behind something you've won. The game makes it 2.7 times as big, and turns it.
  'halls/rays': [1920, 1080, 4 / 3, g => {
    g.fillStyle = '#121011'; g.fillRect(0, 0, 1920, 1080); const r = random(4)
    for (let i = 0; i < 18; i++) { const a = i / 18 * 6.283 + r() * .12, w = .07 + r() * .07; poly(g, [[960, 540], [960 + Math.cos(a - w) * 1300, 540 + Math.sin(a - w) * 1300], [960 + Math.cos(a + w) * 1300, 540 + Math.sin(a + w) * 1300]], '#221a14') }
    wash(g, 960, 540, 420, [[0, 'rgba(214,150,70,.3)'], [1, 'rgba(214,150,70,0)']])
  }],
  // You got out. You walk in front of the archway, with your feet at 890.
  'halls/won': [1920, 1080, 4 / 3, g => {
    soft(g, 1920, 1080, 1.5, b => { b.fillStyle = GREY.wall; b.fillRect(0, 0, 1920, 1080); stones(b, 0, 10, 1920, 850, GREY.mark, { seed: 9, many: .44, tall: 58 }) })
    poly(g, archway(1370, 862, 910, 806), BLACK); poly(g, archway(1370, 860, 880, 778), '#4c4a47'); poly(g, archway(1370, 860, 826, 740), BLACK)
    inArch(g, archway(1370, 858, 806, 722), b => {
      fade(b, 0, 130, 0, 860, '#8f7a5c', '#f0cf8c'); b.fillStyle = '#fff0c8'; b.beginPath(); b.arc(1390, 420, 74, 0, 7); b.fill(); wash(b, 1390, 420, 420, [[0, 'rgba(255,236,190,.6)'], [1, 'rgba(255,220,150,0)']])
      for (const [x, y, w] of [[1130, 300, 190], [1620, 250, 230], [1500, 360, 150]]) poly(b, [[x - w, y], [x - w * .3, y - 12], [x + w, y + 3], [x + w * .2, y + 12]], 'rgba(120,96,70,.5)')
      poly(b, [[960, 640], [1090, 520], [1160, 566], [1300, 470], [1420, 570], [1560, 500], [1680, 590], [1790, 540], [1790, 860], [960, 860]], '#a0845c')
      poly(b, [[960, 720], [1120, 650], [1290, 700], [1460, 640], [1640, 706], [1790, 660], [1790, 860], [960, 860]], '#5f4b38'); poly(b, [[960, 800], [1200, 770], [1500, 796], [1790, 764], [1790, 870], [960, 870]], '#241c18')
      const d = new Drawing(1920, 1080, { k: 4 / 3, line: 0, seed: 8 }); for (const [x, y, s] of [[1660, 790, 1], [1074, 796, .7]]) d.moved({ dx: x, dy: y, scale: s }, () => d.ink('0,10 -6,-90 8,-190 0,-280', 26, { free: true, from: 1 }).ink('0,-120 50,-170 64,-250|-2,-90 -54,-150 -60,-220|4,-180 44,-230 40,-290|50,-172 86,-190 104,-230|-50,-146 -84,-160 -100,-200', 12, { free: true })); b.drawImage(d.c, 0, 0, 1920, 1080)
    })
    poly(g, [[0, 856], [500, 864], [1100, 855], [1920, 862], [1920, 1080], [0, 1080]], '#0f0d0f')
    poly(g, [[978, 862], [1762, 862], [1560, 960], [1600, 984], [1420, 1080], [300, 1080], [520, 1010], [500, 990]], '#7d5f3a'); poly(g, [[1040, 862], [1700, 862], [1330, 1030], [1300, 1080], [620, 1080], [760, 1000]], '#b58d54')
    const r = random(6); for (let i = 0; i < 44; i++) { const t = r(), x = mix(1360, 800, t) + (r() - .5) * 700, y = 872 + t * 190, w = 40 + r() * 100; poly(g, [[x - w, y], [x, y - 3], [x + w, y + 1], [x, y + 3]], 'rgba(20,14,12,.45)') }
    fade(g, 0, 0, 900, 0, 'rgba(9,7,10,.78)'); fade(g, 0, 0, 0, 260, 'rgba(9,7,10,.8)')
  }],
  // Where you choose who to be. The game adds everyone in it, their lamps and their chains. You can see the passage
  // through the hole where the gate goes.
  'halls/cell': [1920, 1080, 4 / 3, g => {
    const floor = 742, gate = 935
    soft(g, 1920, 1080, 1.2, b => {
      b.fillStyle = GREY.wall; b.fillRect(0, 0, 1920, 1080); stones(b, 0, 14, 1920, floor, GREY.mark, { seed: 11, many: .46, tall: 54 })
      for (const x of [470, 1400]) { poly(b, archway(x, floor, 590, 640), GREY.near); inArch(b, archway(x, floor, 500, 580), c => { c.fillStyle = '#2f3635'; c.fillRect(0, 0, 1920, 1080); stones(c, x - 260, 200, x + 260, floor, '#38403e', { seed: x, many: .4, tall: 54 }) }) }
      for (const x of [22, 1898]) poly(b, [[x - 60, floor], [x - 48, 130], [x - 90, 40], [x - 90, 0], [x + 90, 0], [x + 90, 40], [x + 48, 130], [x + 60, floor]], GREY.void)
    })
    // someone's been counting
    for (const [x, y, n] of [[628, 470, 5], [668, 474, 5], [708, 468, 3], [1530, 396, 5], [1568, 400, 2]]) { for (let i = 0; i < Math.min(n, 4); i++) poly(g, [[x + i * 7, y], [x + i * 7 + 2.5, y + 1], [x + i * 7 + 1.5, y + 28], [x + i * 7 - .5, y + 27]], '#6b6a62'); if (n > 4) poly(g, [[x - 6, y + 20], [x + 28, y + 5], [x + 29, y + 8], [x - 5, y + 23]], '#6b6a62') }
    poly(g, archway(gate, floor, 344, 574), BLACK); poly(g, archway(gate, floor, 318, 550), '#4c4640'); poly(g, archway(gate, floor, 280, 526), BLACK)
    wash(g, gate, 470, 640, [[0, 'rgba(214,136,62,.32)'], [.5, 'rgba(150,92,46,.1)'], [1, 'rgba(0,0,0,0)']])
    poly(g, [[0, floor - 16], [600, floor - 10], [1300, floor - 18], [1920, floor - 10], [1920, 1080], [0, 1080]], '#131112')
    for (const x of [470, 1400]) pool(g, x, floor + 8, 330, 24, ['#35373a', '#2a2b2d', '#1c1b1c', '#131112'], x); pool(g, gate, floor + 14, 330, 38, WARM, 8)
    poly(g, [[0, 794], [400, 802], [900, 792], [1500, 804], [1920, 794], [1920, 1080], [0, 1080]], BLACK)
    inkOn(g, 1920, 1080, d => { for (const [x, y, w] of [[250, 764, 60], [690, 768, 46], [1190, 766, 52], [1630, 764, 64]]) d.ink(`${x - w},${y} ${x},${y - 7} ${x + w},${y + 3}|${x - w * .7},${y + 7} ${x},${y + 1} ${x + w * .8},${y - 6}|${x - w * .3},${y - 6} ${x + w * .5},${y + 8}`, 5, { free: true, colour: '#6b5a3c' }) }, { edge: 1.5, fall: 0 })
    fade(g, 0, 0, 260, 0, 'rgba(9,7,10,.8)'); fade(g, 1920, 0, 1660, 0, 'rgba(9,7,10,.8)'); fade(g, 0, 0, 0, 240, 'rgba(9,7,10,.8)')
    g.globalCompositeOperation = 'destination-out'; poly(g, archway(gate, floor, 260, 510), '#000'); g.globalCompositeOperation = 'source-over'
  }],
  'halls/passage': [1920, 1080, 4 / 3, g => inArch(g, box(780, 200, 310, 570), b => {
    b.fillStyle = '#3d2d20'; b.fillRect(780, 200, 310, 570); stones(b, 780, 200, 1090, 740, '#4c3827', { seed: 3, many: .5 })
    for (const [w, h, c] of [[206, 440, '#5f432a'], [158, 356, '#84592f'], [106, 262, '#ab7a3e']]) poly(b, archway(935, 716, w, h), c)
    wash(b, 935, 440, 300, [[0, 'rgba(255,196,110,.5)'], [1, 'rgba(200,120,50,0)']]); poly(b, [[780, 706], [935, 700], [1090, 707], [1090, 770], [780, 770]], '#2a1c14'); pool(b, 935, 728, 150, 20, WARM, 4)
    inkOn(b, 1920, 1080, d => lantern(d, 935, 440, .5), { fall: 0 })
  })],
  'cell/gate': [270, 516, 2, g => inkOn(g, 270, 516, d => {
    // It's drawn from 800,230 in the cell. Each bar goes up to the arch.
    const tops = [170, 62, 12, 62, 170]
    for (const [i, top] of tops.entries()) { const x = 24 + i * 55.5; d.part(`${x - 8},512* ${x - 7},${top + 10}* ${x},${top - 6}* ${x + 7},${top + 10}* ${x + 8},512*`, '#6a6662', { black: .5 }) }
    for (const y of [184, 386]) { d.part(`5,${y - 10}* 265,${y - 10}* 265,${y + 10}* 5,${y + 10}*`, '#6a6662', { black: .46, shade: [0, 1] }); for (let i = 0; i < 5; i++) rivet(d, 24 + i * 55.5, y, 3) }
    d.part('48,242* 108,242* 106,320* 50,320*', '#8a7a62', { black: .4 }); keyhole(d, 78, 268, .8)
  }, { line: 4.500, edge: 2, fall: .2 })],
  'cell/ring': [52, 58, 3, g => inkOn(g, 52, 58, d => { d.part('7,5* 45,5* 43,40* 9,40*', '#5d5a56', { black: .44 }); for (const [x, y] of [[13, 11], [39, 11]]) d.dot(x, y, 2.6, BLACK); d.g.lineWidth = 12; d.g.strokeStyle = BLACK; d.g.beginPath(); d.g.arc(26, 38, 13, 0, 7); d.g.stroke(); d.g.lineWidth = 6; d.g.strokeStyle = '#8f8a80'; d.g.stroke() }, { line: 3, edge: 1, fall: 0 })],
  'cell/link': [30, 18, 4, g => { for (const [w, c] of [[6.5, BLACK], [3.2, '#b3ab9a']]) { g.lineWidth = w; g.strokeStyle = c; g.beginPath(); g.roundRect(3.5, 3.5, 23, 11, 5.5); g.stroke() } }],
  // The lamp that shows your exertion. The game draws the oil and the glass behind the tank, 14,42 to 90,230.
  'lamp/tank': [104, 244, 3, g => inkOn(g, 104, 244, d => {
    for (const x of [5, 89]) d.part(`${x},34* ${x + 10},34* ${x + 10},236* ${x},236*`, '#6a645a', { black: .4, shaky: .3 })
    d.part('2,228* 102,228* 103,241* 1,241*', '#6a645a', { black: .46, shade: [0, 1], shaky: .4 }); d.part('41,8* 63,8* 65,26* 39,26*', '#8a8272', { black: .44, shaky: .4 })
    d.part('19,19* 85,19* 103,44* 1,44*', '#6a645a', { black: .46, shade: [0, 1], shaky: .4 })
  }, { line: 3.500, edge: 2, fall: 0 })],
  // Its flame and its smoke stand on the middle of their bottom edge.
  'lamp/flame': [72, 96, 3, g => { for (const [z, c] of [[1.16, BLACK], [1, '#e07a1e'], [.68, '#ffc65a'], [.36, '#fff3d0']]) { const x = 36, y = 94; g.fillStyle = c; g.beginPath(); g.moveTo(x, y); g.bezierCurveTo(x - 26 * z, y - 10, x - 19 * z, y + 20 - 62 * z, x + 3 * z, y + 24 - 92 * z); g.bezierCurveTo(x + 5 * z, y + 22 - 66 * z, x + 27 * z, y + 24 - 48 * z, x, y); g.fill() } }],
  'lamp/smoke': [60, 84, 3, g => { g.lineCap = 'round'; for (const [w, c] of [[11, BLACK], [5, '#8f8875']]) { g.lineWidth = w; g.strokeStyle = c; g.beginPath(); g.moveTo(30, 76); g.bezierCurveTo(6, 54, 52, 38, 28, 10); g.stroke() } }],
  // It appears when you gain block. The other shields that were tried are in shields.js too.
  'effects/halo': [400, 400, 2, g => { inkOn(g, 400, 400, d => AEGIS.halo(d), { seed: 4, line: 6, edge: 3, fall: .2 }); AEGIS.opened(g) }], // behind whoever has Aegis
  'effects/shield': [240, 300, 3, g => inkOn(g, 240, 300, d => SHIELDS.knight(d), { seed: 4, edge: 3, fall: .25, light: [-.6, -.8] })],
  'stops/lamp': [120, 500, 2, g => inkOn(g, 120, 500, d => { lantern(d, 60, 420, .62, true, 0) }, { fall: 0 })],

  'doors/crown': doorway('crown'), 'doors/chapel': doorway('chapel'), 'doors/forge': doorway('forge'),
  // Behind a door you're pointing at.
  'doors/lit': [560, 620, 2, g => poly(g, archway(280, 604, 498, 548), '#e0a236')],

  // The game tints this twice: once for the edge, and once for the inside. The greys are what's left in shadow.
  'map/cave': [200, 170, 2, g => {
    const mouth = [[14, 152], [10, 112], [24, 96], [26, 66], [50, 48], [66, 24], [98, 20], [124, 26], [146, 42], [168, 62], [172, 88], [190, 108], [186, 152], [140, 148], [104, 154], [60, 149]]
    poly(g, mouth, '#fff'); inArch(g, mouth, b => {
      fade(b, 0, 20, 0, 160, 'rgba(0,0,0,0)', 'rgba(0,0,0,.3)', 200, 170)
      for (const p of [[[10, 112], [40, 104], [52, 120], [40, 152], [10, 152]], [[190, 108], [160, 98], [146, 120], [160, 152], [190, 152]], [[26, 66], [52, 62], [44, 84], [24, 96]], [[168, 62], [146, 56], [152, 80], [172, 88]]]) poly(b, p, 'rgba(0,0,0,.24)')
      for (const p of [[[66, 24], [74, 44], [70, 58], [64, 42]], [[124, 26], [118, 44], [124, 56], [130, 40]], [[40, 104], [54, 98], [50, 112]], [[160, 98], [146, 92], [152, 110]]]) poly(b, p, 'rgba(0,0,0,.5)')
    })
  }],
  ...Object.fromEntries(Object.entries(ROOM).map(([kind, of], i) => [`rooms/${kind}`, [400, 206, 2, roomOf(of, i + 3)]])),

  'board/chest': find(d => {
    planks(d, 130, 112, 140, 66, 2); d.part('126,112* 130,82 146,66* 254,66* 270,82 274,112*', OAK, { black: .42 }).ink('140,90 200,84 262,92', 3)
    for (const x of [146, 236]) d.part(`${x},66* ${x + 18},66* ${x + 18},178* ${x},178*`, BRASS, { black: .4 })
    d.part('124,106* 276,106* 276,120* 124,120*', BRASS, { black: .36, shade: [0, 1] }).part('184,98* 216,98* 214,136* 200,144* 186,136*', BRASS, { black: .3 }); keyhole(d, 200, 114, .5)
  }),
  'board/collar': find(d => {
    d.part('200,60* 234,70 250,104 236,144 200,158 164,144 150,104 166,70', BARE_IRON, { black: .46, line: 6 }).blot('200,84* 222,90 230,108 220,130 200,138 180,130 170,108 178,90', { free: true, colour: '#171213' })
    for (const [x, y, a] of [[200, 58, 0], [164, 70, -.7], [236, 70, .7], [148, 104, -1.57], [252, 104, 1.57]]) d.moved({ dx: x, dy: y, turn: a }, () => d.part('-9,4* 0,-28* 9,4*', '#a7a9ac', { black: .4 }))
    d.part('200,134* 214,150* 200,170* 186,150*', '#b06ad0', { black: .3 }).glow(200, 152, 44, '#c274e6', .9)
  }, '150,90,190', .36),
  'board/hoard': find(d => {
    d.moved({ dx: 136, dy: 124, turn: -.62 }, () => d.part('-7,-78* 0,-92* 7,-78* 7,10* -7,10*', '#b9bdc4', { black: .4 }).part('-24,8* 24,8* 24,18* -24,18*', BRASS, { black: .3 }).part('-5,18* 5,18* 5,44* -5,44*', OAK2, { black: .4 }))
    crystal(d, 262, 104, .52, .3)
    d.part('60,180* 96,146 130,142 158,116 200,96 238,116 268,140 304,146 342,180*', BRASS, { black: .46, teeth: 1.6 })
    for (const [x, y] of [[200, 112], [176, 126], [226, 128], [150, 144], [200, 146], [252, 150], [116, 160], [172, 164], [226, 166], [286, 162], [314, 172], [88, 174]]) d.part(`${x - 11},${y} ${x},${y - 5} ${x + 11},${y} ${x},${y + 5}`, '#f0cd74', { black: .1, line: 3 })
  }),
  'board/quiet_corner': find(d => { for (const [x, s] of [[98, 1], [302, -1]]) d.part(`${x - 34},150* ${x + 34},${150 - 3 * s}* ${x + 36},176* ${x - 34},178*`, OAK2, { black: .46, shade: [0, 1] }).ink(`${x - 26},160 ${x + 26},158`, 4); campfire(d, 200, 180, .82, 58) }),
  'board/trinket': find(d => {
    d.part('134,146* 266,146* 258,180* 142,180*', '#57534e', { black: .5 }).part('126,134* 274,134* 278,150* 122,150*', '#77726b', { black: .36, shade: [0, 1] })
    d.ink('186,60 166,92 172,132|214,60 236,92 230,132|186,60 200,50 214,60', 7, { free: true, colour: BLACK, from: 1, to: 1 }).ink('186,60 166,92 172,132|214,60 236,92 230,132|186,60 200,50 214,60', 3.500, { free: true, colour: BRASS, from: 1, to: 1 })
    d.part('200,64* 228,80* 230,110* 200,132* 170,110* 172,80*', BRASS, { black: .38 }).part('200,80* 214,98* 200,118* 186,98*', '#a8372c', { black: .24 }).glow(200, 98, 34, '#ff7a5a', .5)
  }),
  'board/unknown_memory': find(d => { crystal(d, 200, 104, 1.1, .12); crystal(d, 134, 128, .34, -.4); crystal(d, 268, 82, .38, .5); crystal(d, 256, 148, .24, -.2); d.glow(200, 104, 100, '#7fc4d4', .5) }, '120,190,205', .4),

  'stops/camp': [580, 280, 2, g => inkOn(g, 580, 280, d => { campfire(d, 122, 258, 1.5, 80); log(d, 446, 238, 220, -.03) }, { line: 7, edge: 4, fall: 0 })],
  'stops/merchant': stall('#a83a2a', CLOTH, OAK, d => { wareCard(d, 118, -.12); crystal(d, 200, 334, .56); bottle(d, 278, '#5f8f5a'); d.moved({ dx: 372, dy: 374 }, () => d.part('-40,0* -46,-56 -24,-78* 24,-78* 46,-56 40,0*', BRASS, { black: .42 }).ink('0,-74 0,-4', 5)); bottle(d, 462, '#a8482f', .84) }),
  'stops/strange_merchant': stall('#5a3a6a', '#2f2338', '#57443e', d => { bottle(d, 112, '#8a5aa6'); crystal(d, 178, 342, .42); wareCard(d, 440, .14); bottle(d, 492, '#5f8f5a', .8) }, d => {
    d.part('186,410* 200,366 244,336 262,290 304,270 344,292 362,336 404,366 420,410*', '#6a4a7c', { black: .34 }).blot('304,290 334,308 332,346 304,366 276,346 272,308', { free: true }); for (const x of [290, 320]) d.glow(x, 328, 34, '#ffc845', 1.200).dot(x, 328, 5, '#fff0b0')
  }),
  'stops/echo': stopOn(d => {
    for (const [w, h, c] of [[520, 520, '#25363a'], [420, 440, '#35525a'], [310, 350, '#4a7680'], [200, 250, '#0f171b']]) d.part(at(archway(300, 552, w, h)), c, { black: c === '#0f171b' ? 0 : .34, teeth: .6 })
    d.glow(300, 420, 210, '#7fc4d4', .7); crystal(d, 300, 420, 1.05, .1); for (const [x, y, s, t] of [[112, 330, .34, .3], [178, 300, .44, -.3], [424, 300, .44, .3], [490, 330, .34, -.3]]) crystal(d, x, y, s, t)
  }, '110,180,195'),
  'stops/bandolier': stopOn(d => {
    d.part('252,96* 348,96* 352,552* 248,552*', '#54453a', { black: .5 }).ink('290,130 284,300 292,500|320,160 326,330 318,470', 6).part('232,74* 368,74* 368,106* 232,106*', '#77644c', { black: .4, shade: [0, 1] })
    d.part('150,160* 206,132* 470,452* 418,486*', '#7a5434', { black: .4 }).ink('170,164 430,474|196,146 456,456', 4)
    for (let i = 0; i < 4; i++) d.moved({ dx: 208 + i * 70, dy: 196 + i * 86, turn: .86 }, () => { d.part('-30,-30* 30,-30* 32,34* -32,34*', '#8a6238', { black: .44 }).part('-34,-36* 34,-36* 32,-2* 0,10* -32,-2*', '#a87c48', { black: .32 }); rivet(d, 0, -2, 5) })
  }),
  'stops/vault': stopOn(d => {
    d.part(at(archway(300, 552, 524, 520)), '#4c4a47', { black: .46 }).part(at(archway(300, 552, 430, 446)), BARE_IRON, { black: .46 }).ink('300,120 300,540', 6)
    for (const y of [300, 460]) { d.part(`84,${y}* 516,${y - 4}* 516,${y + 34}* 84,${y + 38}*`, '#8b8e92', { black: .4, shade: [0, 1] }); for (const x of [112, 188, 412, 488]) rivet(d, x, y + 17, 7) }
    d.part('236,280* 256,244 300,230 344,244 364,280* 364,432* 236,432*', BRASS, { black: .38 }); keyhole(d, 300, 318, 1.9)
  }),
  'stops/crypt': stopOn(d => {
    d.part('70,220* 530,220* 530,552* 70,552*', '#55585a', { black: .4 }).part('30,226* 300,60* 570,226*', '#6c6f70', { black: .46, shade: [.3, 1] }).part('24,214* 576,214* 576,246* 24,246*', '#85888a', { black: .36, shade: [0, 1] })
    for (const x of [92, 456]) d.part(`${x},246* ${x + 52},246* ${x + 48},540* ${x + 4},540*`, '#85888a', { black: .5 }).ink(`${x + 18},262 ${x + 18},520|${x + 34},270 ${x + 34},510`, 4)
    d.blot(at(archway(300, 552, 260, 270)), { free: true }).part('20,540* 580,540* 584,564* 16,564*', '#6c6f70', { black: .4, shade: [0, 1] })
    skull(d, 300, 420, 1.05, { eye: '#e4513a' })
  }, '170,180,180'),
}
function place(name) { const [w, h, k, draw] = SCENES[name], c = new OffscreenCanvas(w * k, h * k), g = c.getContext('2d'); g.scale(k, k); draw(g); return c }
