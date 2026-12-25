// Rooms in a dungeon made of cards, seen from the side. Every card is painted from
// a few rectangles, on a canvas with big pixels, like the pictures of monsters.
import { sprite, isDrawn, SIZE } from './sprites.js'

export const TALL = 56, WIDE = 48
const FLOOR = 44 // where people stand

// The stone in each dungeon: bricks, the gaps between them, the floor, and its edge.
const stone = {
  crown: ['#1d2b35', '#141f27', '#2a3a40', '#3d5257'],
  chapel: ['#17303a', '#0f222a', '#23434a', '#386269'],
  forge: ['#33231f', '#241714', '#41302a', '#644539'],
}

// p paints a rectangle, and m is the middle of the room.
const rooms = {
  // Terrain
  heavy_silence(p, m) {
    p('#0b1416', m - 11, 12, 22, 32); p('#59676c', m - 9, 14, 18, 30); p('#3c484c', m, 14, 1, 30)
    for (const y of [18, 28, 38]) { p('#77878c', m - 9, y, 18, 2); for (const x of [-8, -3, 2, 7]) p('#aebcc0', m + x, y, 1, 1) }
    p('#e0c84f', m + 3, 32, 2, 3)
  },
  blood_in_the_air(p, m, w) {
    for (const [x, y, wide] of [[0, 8, 26], [14, 14, 34], [2, 21, 30], [18, 28, 30], [0, 34, 40]]) p('#a03a2230', x, y, wide, 5)
    for (let i = 0; i < 22; i++) p(i % 3 ? '#a03a22' : '#ee6a45', i * 29 % w, 6 + i * 17 % 38, 1, 1 + i % 2)
    for (const [x, y, wide] of [[-13, 2, 11], [-4, 5, 15], [6, 3, 8]]) p('#7a2417', m + x, FLOOR + y, wide, 2)
  },
  thin_air(p, m, w) {
    p('#050a0a', m - 15, FLOOR + 3, 30, TALL); p('#4b6266', m - 17, FLOOR, 5, 3); p('#4b6266', m + 12, FLOOR, 5, 3)
    for (const [x, y, wide] of [[3, 10, 16], [24, 15, 19], [8, 24, 22], [30, 31, 13], [2, 37, 17]]) p('#c9e6ea33', x % w, y, wide, 1)
    for (const [x, y] of [[-9, 34], [1, 27], [8, 38]]) { p('#c9e6ea66', m + x, y, 1, 5); p('#c9e6eaaa', m + x, y, 1, 1) }
  },
  spike_trap(p, m) { p('#050a0a', m - 14, FLOOR + 2, 28, 7); for (let i = 0; i < 6; i++) { p('#8fa39c', m - 12 + i * 4.5, FLOOR - 5, 1, 11); p('#d8e2dc', m - 12 + i * 4.5, FLOOR - 6, 1, 3); p('#59676c', m - 13 + i * 4.5, FLOOR + 1, 3, 5) } },
  loose_floor(p, m) { for (const [x, y, w] of [[-12, 1, 6], [-8, 3, 9], [0, 1, 7], [3, 5, 8], [-10, 6, 5]]) p('#0b1416', m + x, FLOOR + y, w, 1); p('#0b1416', m - 2, FLOOR, 2, 8) },
  tripwire(p, m) { p('#b9c7cc', m - 12, FLOOR - 3, 24, 1); p('#6c7d7b', m - 13, FLOOR - 5, 2, 5); p('#6c7d7b', m + 12, FLOOR - 5, 2, 5); p('#e0c84f', m + 11, 10, 4, 4); p('#a5862f', m + 12, 14, 2, 1) },

  // Prizes, treasure, and events
  unknown_memory(p, m) {
    p('#b277e018', m - 14, 6, 28, 38); p('#b277e026', m - 9, 10, 18, 30); p('#5d7074', m - 6, 36, 12, 8); p('#8fa39c', m - 8, 34, 16, 2)
    for (const [x, y, w, h] of [[-3, 16, 6, 2], [3, 18, 2, 4], [0, 22, 3, 2], [-1, 24, 2, 3], [-1, 29, 2, 2]]) p('#d9b6f2', m + x, y, w, h) // nobody's sure whose it is
  },
  chest(p, m) {
    p('#5a3b22', m - 8, FLOOR - 11, 16, 11); p('#7a5230', m - 8, FLOOR - 11, 16, 4); p('#c9a93a', m - 8, FLOOR - 7, 16, 1); p('#c9a93a', m - 8, FLOOR - 11, 1, 11); p('#c9a93a', m + 7, FLOOR - 11, 1, 11); p('#fff3b0', m - 1, FLOOR - 7, 2, 3)
  },
  trinket(p, m) { p('#e0c84f', m - 3, FLOOR - 3, 6, 3); p('#f1f5ea', m - 1, FLOOR - 4, 2, 1); p('#a5862f', m + 6, FLOOR - 1, 3, 1); p('#e0c84f', m - 9, FLOOR - 1, 2, 1) },
  hoard(p, m) {
    for (const [w, y] of [[30, 2], [24, 5], [16, 8], [8, 11]]) p('#c9a93a', m - w / 2, FLOOR - y, w, 3)
    for (const [x, y] of [[-10, 3], [-2, 7], [6, 4], [2, 10], [-6, 6]]) p('#fff3b0', m + x, FLOOR - y, 1, 1)
    p('#ee6a45', m + 7, FLOOR - 6, 2, 2); p('#77bfcf', m - 8, FLOOR - 5, 2, 2)
  },
  standing_totem(p, m) {
    p('#5a3b22', m - 4, 18, 8, 26); p('#7a5230', m - 4, 18, 3, 26); p('#7a5230', m - 9, 22, 18, 3)
    for (const y of [20, 29, 37]) { p('#e0c84f', m - 3, y, 2, 2); p('#e0c84f', m + 1, y, 2, 2); p('#a03a22', m - 2, y + 4, 4, 1) }
  },
  collar(p, m) { p('#7a3b2b', m - 6, FLOOR - 5, 12, 5); p('#111c1d', m - 4, FLOOR - 4, 8, 2); for (const x of [-6, -1, 4]) p('#b9c7cc', m + x, FLOOR - 7, 2, 2) },
  quiet_corner(p, m) {
    for (let i = 0; i < 12; i++) p(i % 4 ? '#5d6f3c' : '#75894c', m + 3 - i * .7, FLOOR - 13 + i, 2 + i * 1.4, 1)
    p('#5a3b22', m - 15, FLOOR - 1, 9, 2); flame(p, m - 11, FLOOR - 1, 8)
  },

  coffin(p, m) {
    p('#3d5257', m - 16, FLOOR - 2, 32, 4); p('#5a3b22', m - 13, FLOOR - 13, 26, 11); p('#7a5230', m - 14, FLOOR - 15, 28, 4); p('#2b1a10', m - 13, FLOOR - 11, 26, 1)
    for (const x of [-11, -1, 9]) p('#8fa39c', m + x, FLOOR - 14, 2, 2)
    p('#d8e2dc', m - 1, FLOOR - 9, 2, 6); p('#d8e2dc', m - 3, FLOOR - 7, 6, 2)
    for (const x of [-15, 14]) { p('#d8c9a0', m + x, FLOOR - 7, 2, 5); flame(p, m + x, FLOOR - 7, 4) }
  },
  prisoner(p, m) {
    p('#0b1416', m - 13, 14, 26, 30)
    p('#c98f63', m - 3, 23, 6, 6); p('#5a3b22', m - 4, 21, 8, 3); p('#0b1416', m - 2, 25, 1, 1); p('#0b1416', m + 1, 25, 1, 1)
    p('#8c8266', m - 5, 29, 10, 10); p('#6f674f', m - 5, 39, 4, 5); p('#6f674f', m + 1, 39, 4, 5); p('#c98f63', m - 8, 31, 3, 5); p('#c98f63', m + 5, 31, 3, 5)
    for (const x of [-12, -6, 6, 11]) { p('#77878c', m + x, 14, 1, 30); p('#aebcc0', m + x, 14, 1, 8) }
    p('#59676c', m - 13, 12, 26, 2) // the middle of the bars is bent, so they can get out to you
  },

  // Where the paths on the map lead
  vault(p, m) {
    p('#e0c84f33', m - 16, 8, 32, 36); p('#050a0a', m - 10, 14, 20, 30); p('#e0c84f55', m - 8, 16, 16, 28)
    p('#59676c', m + 10, 14, 5, 30); p('#aebcc0', m + 11, 20, 1, 1); p('#aebcc0', m + 11, 36, 1, 1); p('#c9a93a', m - 5, 40, 10, 4)
  },
  way_in(p, m) { p('#050a0a', m - 9, 14, 18, 30); p('#4b6266', m - 11, 12, 22, 2); for (let i = 0; i < 5; i++) p(i % 2 ? '#3d5257' : '#4b6266', m - 9, 34 + i * 2, 5 + i * 3, 2) },
  camp(p, m) {
    p('#ee6a4518', m - 20, 18, 40, 26); p('#5a3b22', m - 8, FLOOR - 2, 16, 2); p('#7a5230', m - 5, FLOOR - 3, 10, 1); flame(p, m, FLOOR - 2, 17); flame(p, m - 5, FLOOR - 2, 9); flame(p, m + 5, FLOOR - 2, 10)
  },
  crypt(p, m) {
    p('#4b6266', m - 13, 14, 26, 30); p('#6c8287', m - 15, 12, 30, 2); p('#6c8287', m - 10, 9, 20, 3); p('#050a0a', m - 7, 20, 14, 24)
    p('#d8e2dc', m - 4, 24, 8, 6); p('#0b1416', m - 3, 26, 2, 2); p('#0b1416', m + 1, 26, 2, 2); p('#d8e2dc', m - 2, 30, 4, 2)
  },
  stairs(p, m) { p('#050a0a', m - 13, 20, 26, 36); for (let i = 0; i < 6; i++) p(['#6c8287', '#596e73', '#4b6266', '#3d5257', '#2b3c40', '#1a282b'][i], m - 13 + i * 2, 24 + i * 5, 26 - i * 4, 3) },
}

function flame(p, x, base, tall) {
  p('#a03a22', x - 2, base - tall * .6, 5, tall * .6); p('#ee6a45', x - 1, base - tall * .85, 3, tall * .85); p('#e0c84f', x, base - tall * .55, 1, tall * .55)
}

// room paints a place on the board, or a stop on the map. "empty" leaves out the monsters,
// for when they're really there. "above" and "below" are more wall and more floor, for a
// closer look.
export function room(dungeon, place, { width = WIDE, empty = false, above = 0, below = 0 } = {}) {
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = above + TALL + below
  const pen = canvas.getContext('2d')
  pen.translate(0, above)
  pen.imageSmoothingEnabled = false
  const p = (colour, x, y, w, h) => { pen.fillStyle = colour; pen.fillRect(Math.round(x), Math.round(y), Math.max(1, Math.round(w)), Math.max(1, Math.round(h))) }
  const [brick, gap, ground, edge] = stone[dungeon] ?? stone.crown
  const m = width / 2, card = place?.card

  p(gap, 0, -above, width, above + FLOOR)
  for (let y = -Math.ceil(above / 12) * 12, odd = 0; y < FLOOR; y += 6, odd ^= 1) for (let x = odd ? -6 : 0; x < width; x += 12) p(brick, x + 1, y + 1, 11, 5)
  if (!above) p('#00000055', 0, 0, width, 5)
  p(ground, 0, FLOOR, width, TALL + below - FLOOR)
  p(edge, 0, FLOOR, width, 1)
  for (let x = 4; x < width; x += 13) p(gap, x, FLOOR + 5 + x % 2 * 3, 8, 1)

  if (card?.who.length) {
    if (!empty) crowd(pen, card.who, width)
  } else rooms[card ? card.id : place?.stop]?.(p, m, width)

  if (above) for (const x of [width * .22, width * .78]) { // torches, and the pillars they hang on
    p(gap, x - 5, -above, 11, above + FLOOR); p(edge, x - 5, -above, 1, above + FLOOR); p(edge, x - 7, FLOOR - 3, 15, 3)
    for (const r of [15, 10, 6]) p('#e0c84f0c', x - r, 14 - r, r * 2 + 1, r * 2)
    p('#5a3b22', x, 17, 1, 7); p('#4b6266', x - 1, 16, 3, 2); flame(p, x, 16, 5)
  }

  if (width === WIDE) { p('#050b0c', 0, 0, 2, FLOOR); p(edge, 2, 0, 1, FLOOR) } // the arch between rooms
  return canvas
}

// crowd squeezes everyone in, the ones at the back first.
function crowd(pen, who, width) {
  const big = who.length === 1 && ['bone_king', 'abbess', 'furnace', 'ogre'].includes(who[0]) ? 2 : 1
  const each = SIZE * big, gap = Math.min(each, (width - 14 - each) / Math.max(1, who.length - 1))
  const left = (width - gap * (who.length - 1) - each) / 2 + 3
  const order = who.map((id, i) => [id, i]).sort((a, b) => b[1] % 2 - a[1] % 2)
  for (const [id, i] of order) pen.drawImage(sprite(isDrawn(id) ? id : 'skeleton'), Math.round(left + gap * i), FLOOR + 2 - each - i % 2 * 4, each, each)
}
