// The board, drawn as a slice through the dungeon. Each place is a room, 400 by 206.
const ROOM_W = 400, ROOM_H = 206, LEFT = 272, TOP = 86, GROUND = 178
const who = (id, x, h) => { const k = h * .9 / 250; return at(x - 150 * k, GROUND + 4 - 350 * k, k, 0, FOLK[id]()) }
const WALL = { empty: ['#2b2549', '#241e3f'], monster: ['#6b3a55', '#54304b'], terrain: ['#3d6d84', '#315a70'], prize: ['#8a6a3a', '#6e5333'], event: ['#5a4a86', '#483b70'], deep: ['#1e1733', '#1a142d'] }

const ROOMS = {
  rats: () => who('giant_rat', 250, 170) + who('rat', 130, 150) + who('rat', 330, 120),
  skeletons: () => who('archer', 306, 118) + who('skeleton_warrior', 206, 122) + who('skeleton_brute', 104, 112),
  mages: () => who('skeleton_mage', 312, 118) + who('skeleton_warrior', 216, 122) + who('skeleton_warrior', 112, 122),
  ghouls: () => who('crawler', 320, 150) + who('ghoul', 210, 128) + who('crawler', 100, 150),
  ogre: () => who('ogre', 200, 150) + who('rat', 330, 110),
  chest: () => glow(200, 140, 170, .5) + P('#5a3518', '136,110 264,110 264,178 136,178') + P('#7e4e26', '136,110 206,110 200,178 136,178') + P('#3d2212', '130,96 148,70 252,70 270,96 270,114 130,114') + P('#9c6432', '130,96 148,70 200,70 194,114 130,114') + P('#ffc85a', '128,108 272,108 272,118 128,118', '188,98 212,98 212,136 188,136', '150,70 162,70 156,178 144,178', '240,70 250,70 258,178 246,178') + P(K, '196,112 204,112 204,128 196,128'),
  memory: () => glow(200, 100, 190, .28) + P('#bfe9f2', '176,40 236,52 250,110 214,160 158,134 154,74') + P('#fff', '176,40 200,104 154,74') + P('#7cc4d8', '236,52 250,110 200,104') + P('#5a9fc0', '214,160 158,134 200,104') + P('#e9dcff', '282,66 304,74 296,104 278,96', '112,110 130,100 136,130 118,138'),
  coffin: () => P('#3a4a50', '110,156 290,156 300,178 100,178') + P('#4a2f1c', '124,112 276,104 282,156 118,156') + P('#6b4528', '124,112 210,108 206,156 118,156') + P('#7e5633', '116,98 284,90 286,108 114,114') + P('#d8e2dc', '194,112 206,111 206,150 194,150', '178,122 222,120 222,131 178,133') + C('#c9cbe0', [130, 107, 4], [180, 104, 4], [226, 102, 4], [272, 100, 4]) + [84, 316].map(x => P('#f4e8cf', `${x - 5},144 ${x + 5},144 ${x + 6},178 ${x - 6},178`) + P('#ffb445', `${x},120 ${x + 7},140 ${x - 7},140`)).join(''),
  prisoner: () => P('#140e22', '126,28 274,28 274,178 126,178') + who('prisoner', 200, 122) + [134, 160, 186, 216, 242, 266].map(x => P('#8d8fae', `${x - 4},28 ${x + 4},28 ${x + 4},178 ${x - 4},178`)).join('') + P('#6c6a86', '120,20 280,20 280,34 120,34'),
  thin_air: () => [[20, 40, 200], [150, 70, 220], [10, 104, 170], [220, 118, 160], [80, 146, 240]].map(([x, y, w]) => P('#cfeef455', `${x},${y} ${x + w},${y + 4} ${x + w - 26},${y + 17} ${x + 14},${y + 15}`)).join('') + P('#1d4256', '60,178 90,60 104,178', '290,178 318,40 340,178'),
  silence: () => P('#14283a', '40,28 120,28 104,178 56,178', '280,28 360,28 344,178 296,178') + P('#274a62', '168,60 232,60 246,178 154,178') + P('#86e0e6', '180,86 192,86 192,94 180,94', '208,86 220,86 220,94 208,94') + P('#14283a', '176,116 224,116 224,122 176,122'),
  blood: () => P('#7a1f2c', '0,18 400,18 400,40 370,96 350,44 300,120 276,40 210,82 180,44 130,130 104,42 50,88 30,38 0,60'),
  spikes: () => [60, 120, 180, 240, 300, 350].map(x => P('#c9cbe0', `${x - 18},178 ${x},${88 + x % 37} ${x + 18},178`) + P('#77759a', `${x},${88 + x % 37} ${x + 18},178 ${x + 4},178`)).join(''),
  loose: () => P('#7a5230', '0,150 104,146 98,178 0,178', '296,146 400,150 400,178 304,178') + P(K, '98,150 304,150 296,206 108,206') + P('#9c6b3e', '150,60 206,44 232,164 176,176') + P('#7a5230', '206,44 222,52 246,166 232,164') + P('#9c6b3e', '248,120 340,98 344,120 256,146') + L('#4a2f18', 4, '40,150 38,178', '356,150 358,178', '178,70 200,160'),
  wire: () => L('#f4e8cf', 4, '30,146 370,140') + P('#5a3a20', '24,96 38,96 38,178 24,178', '362,92 376,92 376,178 362,178') + [120, 200, 280].map(x => L('#e0b050', 3, `${x},20 ${x},56`) + P('#e0b050', `${x - 14},56 ${x + 14},56 ${x + 20},92 ${x - 20},92`) + P('#8a6424', `${x + 2},56 ${x + 14},56 ${x + 20},92 ${x + 6},92`)).join(''),
  quiet: () => glow(200, 150, 190, .6) + at(160, 100, 1.25, 0, `<g style="color:#ffb445;--cut:#5a4a86">${ICONS.camp}</g>`) + P('#6b4526', '70,160 126,154 128,178 68,178', '280,154 336,160 338,178 278,178'),
  empty: () => '',
}
const KIND = { rats: 'monster', skeletons: 'monster', mages: 'monster', ghouls: 'monster', ogre: 'monster', chest: 'prize', memory: 'prize', coffin: 'event', prisoner: 'event', quiet: 'event', thin_air: 'terrain', silence: 'terrain', blood: 'terrain', spikes: 'terrain', loose: 'terrain', wire: 'terrain', empty: 'empty' }

const placeAt = i => [LEFT + (i % 3) * ROOM_W, TOP + Math.floor(i / 3) * ROOM_H]
function building(rooms, { spills = [], on = -1 } = {}) {
  const joined = i => i % 3 && KIND[rooms[i]] === 'monster' && KIND[rooms[i - 1]] === 'monster'
  const inside = rooms.map((r, i) => {
    const [x, y] = placeAt(i), [wall, brick] = WALL[KIND[r]]
    return `<g transform="translate(${x} ${y})"><svg width="400" height="206" viewBox="0 0 400 206"><rect width="400" height="206" fill="${wall}"/>${bricks(brick, [[30, 34, 60, 20], [120, 62, 60, 20], [300, 30, 64, 20], [250, 88, 56, 20], [40, 110, 60, 20], [340, 120, 56, 20], [170, 24, 50, 18]])}${ROOMS[r]()}
      ${P(K + '99', '0,178 400,178 400,206 0,206')}${P(r === 'empty' ? '#3a3260' : '#8f8bc044', '0,178 400,178 400,183 0,183')}</svg></g>`
  }).join('')
  const walls = rooms.map((_, i) => {
    const [x, y] = placeAt(i)
    if (i % 3 === 0) return ''
    return joined(i) ? P('#120d1d', `${x - 13},${y} ${x + 13},${y} ${x + 9},${y + 20} ${x - 9},${y + 20}`, `${x - 8},${y + 178} ${x + 9},${y + 178} ${x + 4},${y + 168} ${x - 3},${y + 171}`) + P('#8f8bc0', `${x - 26},${y + 178} ${x - 16},${y + 170} ${x - 8},${y + 178}`, `${x + 10},${y + 178} ${x + 20},${y + 166} ${x + 27},${y + 178}`)
      : P('#120d1d', `${x - 9},${y} ${x + 9},${y} ${x + 9},${y + 92} ${x - 9},${y + 92}`) + P('#120d1d', `${x - 9},${y + 90} ${x + 9},${y + 90} ${x + 9},${y + 100} ${x - 9},${y + 100}`)
  }).join('')
  const spill = spills.map(([from, to, colour]) => {
    const [x, y] = placeAt(from), [a, b] = placeAt(to)
    if (y === b) return ''
    const up = b < y, edge = up ? y : b, [mx, my] = [(x + a) / 2 + 200, edge]
    return [[-170, 30, 150], [10, 52, 170], [-110, 84, 130], [40, 112, 110]].map(([o, rise, w], i) => { const t = my + (up ? -rise : rise); return `<g opacity="${0.6 - i * 0.12}">${P(colour, `${mx + o},${t} ${mx + o + w},${t + 4} ${mx + o + w - 22},${t + 15} ${mx + o + 12},${t + 13}`)}</g>` }).join('')
      + P(colour, `${mx - 22},${my + (up ? 18 : -18)} ${mx + 22},${my + (up ? 18 : -18)} ${mx},${my + (up ? -14 : 14)}`)
  }).join('')
  const path = [0, 1, 2].map(f => { const y = TOP + f * ROOM_H + 192; return `<path d="M${LEFT + 14} ${y}H${LEFT + 1186}" stroke="#ffb445" stroke-width="5" stroke-dasharray="4 14" opacity=".85"/>` + (f < 2 ? P('#ffb445', `${LEFT + 1180},${y - 10} ${LEFT + 1200},${y} ${LEFT + 1180},${y + 10}`) : '') }).join('')
  return svg(`<g filter="url(#rough)">${P(K, `${LEFT - 14},${TOP - 14} ${LEFT + 1214},${TOP - 14} ${LEFT + 1214},${TOP + 632} ${LEFT - 14},${TOP + 632}`)}${inside}${walls}${spill}${[1, 2].map(f => P(K, `${LEFT},${TOP + f * ROOM_H - 6} ${LEFT + 1200},${TOP + f * ROOM_H - 6} ${LEFT + 1200},${TOP + f * ROOM_H + 5} ${LEFT},${TOP + f * ROOM_H + 5}`)).join('')}${path}</g>`)
}
const TILES = { full: ['any', 'any', 'any'], gap: ['empty'], company: ['fang joined', 'fang joined'], one: ['fang only'], terrain: ['hill'], prize: ['chest'], first: ['fang', 'any', 'any'], mixed: ['fang', 'hill', 'chest'] }
// One tile means it can be anywhere on the floor. Three are the floor itself, in order.
const tiles = id => `<div class="tiles">${TILES[id].map(t => { const [k] = t.split(' '); return `<div class="tile ${t} ">${k === 'any' ? (id === 'full' ? icon('card') : '') : k === 'empty' ? '' : icon(k)}</div>` }).join('')}${id === 'one' ? '<b style="font-size:32px;align-self:center;margin-left:4px">×1</b>' : ''}</div>`
const ask = (floor, id, met, gives) => `<div class="ask ${met ? '' : 'no'}" style="top:${TOP + floor * ROOM_H + 14}px">${tiles(id)}<div class="gives"><span class="state ${met ? 'heal' : 'hurt'}" style="${met ? '' : 'color:#7f7cb3'}">${icon(met ? 'clear' : 'no')}</span>${fx(gives)}</div></div>`

// The board's cards, as you'd hold them.
const b = (kind, name, room, hold, level, ...does) => ({ kind, name, art: `room:${room}`, hold, level, do: does })
const BOARD_CARDS = {
  rats: b('monster', 'Rats', 'rats', 2, 1, '1 skull', '> pouch'),
  skeletons: b('monster', 'Skeletons', 'skeletons', 2, 1, '1 skull'),
  ghouls: b('monster', 'Ghouls', 'ghouls', 4, 2, '2 skull', '> pouch'),
  ogre: b('monster', 'Ogre', 'ogre', 2, 1, '1 skull', '> pouch'),
  silence: b('terrain', 'Heavy Silence', 'silence', 2, 1, 'guard!fist wait > +1 knife', 'fang wait > +3 knife'),
  blood: b('terrain', 'Blood in the Air', 'blood', 2, 1, 'guard!fist hurt > +1 knife', 'fang hurt > +1 knife'),
  thin_air: b('terrain', 'Thin Air', 'thin_air', 2, 1, 'guard!fist -1 breath', 'fang +1 delay'),
  spikes: b('terrain', 'Spike Trap', 'spikes', 2, 1, 'guard!fist +2 badcard', 'guard!fist +1 spring'),
  loose: b('terrain', 'Loose Floor', 'loose', 2, 1, 'guard!fist +2 badcard', 'guard!fist +1 spring'),
  wire: b('terrain', 'Tripwire', 'wire', 2, 1, 'guard!fist +2 badcard', 'guard!fist +1 spring'),
  chest: b('prize', 'Chest', 'chest', 1, null, 'skull > pouch', '5 skull > 2 pouch'),
  memory: b('prize', 'Unknown Memory', 'memory', 1, null, 'skull > find', '5 skull > +1 find'),
  quiet: b('happening', 'Quiet Corner', 'quiet', 1, 1, '2 badcard > clear', '6 heal sun'),
  coffin: b('happening', 'Sealed Coffin', 'coffin', 1, null, 'pouch or fang'),
  prisoner: b('happening', 'Another Prisoner', 'prisoner', 1, null, 'card > wait > up'),
}
const roomPicture = PICTURES
const oldPicture = picture
picture = id => id.startsWith('room:') ? `<svg class="pic" viewBox="56 -2 294 202" preserveAspectRatio="xMidYMid slice"><g filter="url(#rough)">${ROOMS[id.slice(5)]()}${P('#120d1d66', '0,178 400,178 400,220 0,220')}</g></svg>` : oldPicture(id)
