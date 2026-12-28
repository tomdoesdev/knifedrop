// Shields for when you gain block. The game uses the knight's. Each is 240 by 300, and it's drawn to be seen about 170 wide.
const SHIELDS = (() => {
const STEEL = '#8d949c', FIELD = '#4d7ea6', DEEP = '#35597a', BONE = '#d9cba6'
const ring = (r, n = 24, x = 120, y = 150, from = 0) => Array.from({ length: n }, (_, i) => { const a = from + i / n * Math.PI * 2; return [x + Math.cos(a) * r, y + Math.sin(a) * r] })
const loop = pts => pts.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ')
const stud = (d, x, y, r = 5) => d.dot(x, y, r + 2.6, BLACK).dot(x - .8, y - 1, r, '#c3c9cf')

return {
  // An iron rim, a blue field, and a skull.
  skull: d => {
    d.part('22,42* 70,30 120,36* 170,30 218,42* 216,128 186,208 120,282* 54,208 24,128', STEEL, { black: .2, line: 9 })
    d.part('44,62* 120,54* 196,62* 194,128 168,194 120,248* 72,194 46,128', FIELD, { black: .3, teeth: 1.5, line: 6 })
    d.spikes('190,70 190,130 164,192 124,240', { long: 34, way: [-1, -.25], every: 8, w: 7, free: true })
    d.part('120,74 160,84 174,116 164,146* 152,154* 150,186* 136,194* 104,194* 90,186* 88,154* 76,146* 66,116 80,84', BONE, { black: .2, line: 7 })
    d.blot('84,116* 104,112 112,126 104,142 88,142* 80,130|156,116* 136,112 128,126 136,142 152,142* 160,130|120,140* 128,158* 120,154* 112,158*', { free: true })
    d.ink('78,108 96,102 114,114|162,108 144,102 126,114', 7, { free: true }).ink('104,168 104,194|114,168 114,196|125,168 125,196|136,168 136,194|94,170 120,166 146,170', 5, { free: true })
    d.ink('136,76 130,88 138,96 132,106', 4, { free: true })
    for (const [x, y] of [[33, 54], [120, 45], [207, 54], [35, 128], [205, 128], [62, 202], [178, 202], [120, 264]]) stud(d, x, y)
    d.blot('214,84* 200,92* 216,102*|40,172* 56,176* 46,190*', { free: true })
  },
  // A knight's long shield, that's been through a lot.
  knight: d => {
    d.part('120,12 184,30 212,86 190,176 120,292* 50,176 28,86 56,30', STEEL, { black: .2, line: 9 })
    d.part('120,30 172,46 194,90 174,168 120,262* 66,168 46,90 68,46', FIELD, { black: .16, line: 6 })
    d.blot('120,28* 176,44 196,90 180,132* 120,132*|120,132* 120,264* 64,168 52,132*', { free: true, colour: '#24384c' })
    d.spikes('186,70 188,120 168,170 126,244', { long: 30, way: [-1, -.2], every: 8, w: 7, free: true })
    d.part('108,24* 132,24* 131,274* 120,290* 109,274*', STEEL, { black: .24, line: 5 }).part('38,120* 202,120* 198,144* 42,144*', STEEL, { black: .2, shade: [0, 1], line: 5 })
    d.part('120,104 146,118* 146,146* 120,162 94,146* 94,118*', '#b9bfc6', { black: .26, line: 6 }).dot(118, 130, 7, '#eef2f4')
    for (const [x, y] of [[120, 48], [120, 80], [120, 190], [120, 224], [60, 132], [180, 132]]) stud(d, x, y, 4.5)
    d.ink('62,60 84,84 92,108|70,54 96,82|142,182 158,156|150,192 168,160', 7, { free: true }).ink('63,58 85,82 92,104|143,180 157,158', 2.5, { free: true, colour: '#c9d3da' })
    d.blot('208,64* 190,76* 212,92*|40,140* 54,152* 46,164*', { free: true })
    d.moved({ dx: 158, dy: 82, turn: .5 }, () => d.part('-3,-4* 3,-4* 3,-62* -3,-62*', '#8a6440', { black: .3, line: 4 }).part('-3,-44* -13,-56* -13,-76* -2,-62*', '#a8372c', { black: .3, line: 4 }).part('3,-44* 13,-56* 13,-76* 2,-62*', '#a8372c', { black: .4, line: 4 }))
  },
  // A round one with a spike, and bolted iron.
  buckler: d => {
    d.part(loop(ring(112)), STEEL, { black: .2, line: 9 }); d.part(loop(ring(88)), DEEP, { black: .2, line: 6 })
    for (let i = 0; i < 8; i += 2) { const a = i / 8 * Math.PI * 2 - .2, p = (r, b) => `${(120 + Math.cos(b) * r).toFixed(1)},${(150 + Math.sin(b) * r).toFixed(1)}*`; d.blot([p(30, a), p(86, a), p(89, a + .26), p(89, a + .52), p(86, a + .785), p(30, a + .785)].join(' '), { free: true, colour: FIELD }) }
    for (let i = 0; i < 8; i++) { const a = i / 8 * Math.PI * 2 - .2; d.ink(`${120 + Math.cos(a) * 30},${150 + Math.sin(a) * 30} ${120 + Math.cos(a) * 90},${150 + Math.sin(a) * 90}`, 7, { free: true, from: 1, to: 1 }) }
    d.spikes('200,110 206,160 180,212 130,236', { long: 46, way: [-1, -.7], every: 8, w: 8, free: true })
    for (const [x, y] of ring(100, 10, 120, 150, .15)) stud(d, x, y, 5)
    d.part(loop(ring(40, 16)), STEEL, { black: .3, line: 7 }).part('120,116* 132,142* 154,150* 132,160* 120,186* 108,160* 86,150* 108,142*', '#c9cfd5', { black: .36, line: 6 })
    d.blot('214,96* 196,108* 206,114* 198,124* 222,124*|40,216* 52,206* 56,222*', { free: true })
    d.ink('72,84 84,100 80,112 92,126|66,190 84,184 88,196', 6, { free: true })
  },
  // The shield is a face.
  face: d => {
    for (const s of [1, -1]) d.part(`${120 + s * 58},58* ${120 + s * 84},44 ${120 + s * 100},4* ${120 + s * 114},50 ${120 + s * 94},92*`, BONE, { black: .26, line: 7 })
    d.part('30,60* 74,42 120,56* 166,42 210,60* 212,130 188,204 120,286* 52,204 28,130', STEEL, { black: .2, line: 9 })
    d.part('48,78* 120,74* 192,78* 194,132 172,196 120,256* 68,196 46,132', FIELD, { black: .26, teeth: 1.4, line: 6 })
    d.spikes('190,86 190,140 166,196 126,246', { long: 32, way: [-1, -.2], every: 8, w: 7, free: true })
    d.part('44,84* 92,96 120,122* 148,96 196,84* 190,112 150,122 132,136* 128,176* 112,176* 108,136* 90,122 50,112', STEEL, { black: .2, line: 7 })
    d.blot('62,122* 88,126 106,142* 92,154 70,146*|178,122* 152,126 134,142* 148,154 170,146*', { free: true }).blot('78,134* 94,138 98,144* 84,146*|162,134* 146,138 142,144* 156,146*', { free: true, colour: '#e8b04a' })
    d.blot('78,186* 120,178* 162,186* 150,216 120,236* 90,216', { free: true })
    for (const [x, y, h] of [[90, 186, 18], [104, 183, 22], [120, 181, 24], [136, 183, 22], [150, 186, 18]]) d.part(`${x - 7},${y}* ${x + 7},${y}* ${x},${y + h}*`, BONE, { black: .2, line: 4 })
    for (const [x, y] of [[42, 72], [198, 72], [40, 132], [200, 132], [66, 206], [174, 206], [120, 270]]) stud(d, x, y)
    d.blot('212,104* 198,112* 214,122*', { free: true })
  },
}
})()
