// Looks for Aegis, which stops the next attack. They last, so they're drawn behind whoever has it. The game uses the halo.
const AEGIS = (() => {
  const GOLD = '#c9963c', PALE = '#ead9a4', at = (a, r, x = 200, y = 200) => `${(x + Math.cos(a) * r).toFixed(1)},${(y + Math.sin(a) * r).toFixed(1)}`
  const round = (r, n = 30) => Array.from({ length: n }, (_, i) => at(i / n * Math.PI * 2, r)).join(' ')
  return {
    // A saint's halo in beaten metal. 400 by 400. opened cuts out the middle.
    halo: d => {
      for (let i = 0; i < 24; i++) {
        const a = i / 24 * Math.PI * 2 - Math.PI / 2, long = [194, 146, 168, 146][i % 4], w = i % 2 ? .05 : .075
        d.part(`${at(a - w, 112)}* ${at(a, long)}* ${at(a + w, 112)}*`, i % 2 ? '#a87c34' : PALE, { black: .24, line: 4.5 })
      }
      d.part(round(124), GOLD, { black: .16, line: 7 })
      for (let i = 0; i < 12; i++) { const [x, y] = at((i + .5) / 12 * Math.PI * 2, 111).split(',').map(Number); d.dot(x, y, 5.5, BLACK).dot(x - .7, y - .8, 3, '#fff3d0') }
    },
    opened: g => {
      g.lineWidth = 8; g.strokeStyle = BLACK
      g.beginPath(); g.arc(200, 200, 97, 0, 7); g.stroke()
      g.globalCompositeOperation = 'destination-out'
      g.beginPath(); g.arc(200, 200, 95, 0, 7); g.fill()
    },
    // Someone in a hood who stands behind them. 420 by 480. Pale, so it's clearly not alive.
    guardian: d => {
      d.part('196,14* 246,34 282,92 300,150 372,206 404,300 396,392* 372,360* 366,452* 334,396* 316,470* 286,404* 258,474* 232,408* 200,468* 176,400* 144,462* 124,392* 92,440* 84,356* 54,392* 44,300 74,206 132,150 146,82 166,38', '#5f7f86', { black: .2, teeth: 1.6, line: 9 })
      d.part('204,44* 240,66 262,112 256,160 216,186* 176,160 166,112 178,66', '#0d1114', { black: 0, line: 7, shine: 0 })
      d.blot('186,112* 206,120 200,130* 188,126*|248,112* 226,120 232,130* 246,126*', { free: true, colour: '#e9f4ea' })
      d.ink('140,190 116,250 112,330|300,190 328,250 330,340|180,204 168,290 172,380|256,204 266,290 262,390|216,200 216,280 220,350', 9, { free: true })
      for (const s of [1, -1]) {
        const x = v => (s > 0 ? 210 + v : 210 - v).toFixed(1)
        d.part(`${x(104)},236* ${x(150)},226 ${x(176)},262 ${x(168)},300 ${x(118)},306 ${x(96)},276`, '#86a6a6', { black: .3, line: 7 })
        d.part(`${x(110)},288* ${x(168)},284* ${x(170)},310 ${x(160)},342* ${x(152)},314 ${x(144)},350* ${x(136)},316 ${x(126)},342* ${x(118)},312 ${x(104)},324*`, '#cfd8c4', { black: .3, line: 6 })
      }
    },
  }
})()
