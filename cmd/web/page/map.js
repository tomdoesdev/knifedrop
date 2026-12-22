// Draws the floor you're on: what you can see, lit up, and what you remember.
import { SIZE, sprite, tileSprite, itemSprite, dark } from './sprites.js'

const canvas = document.getElementById('map')
const pen = canvas.getContext('2d')
let place = null
let face = 'marta'
let whole = false      // showing the whole floor instead of following you
let hover = null       // the tile being pointed at
let path = false       // whether it could be travelled to
let view = { size: 36, x: 0, y: 0 }  // how big a tile is, and where the map's corner is

export function showMap(newPlace, adventurer) {
  place = newPlace
  face = adventurer
  paint()
}

export function toggleWhole() { whole = !whole; paint() }

export const tileAt = (x, y) => {
  const p = { x: Math.floor((x - view.x) / view.size), y: Math.floor((y - view.y) / view.size) }
  return place && place.map[p.y]?.[p.x] ? p : null
}

export function point(p) {
  if (p?.x === hover?.x && p?.y === hover?.y) return
  hover = p
  path = p && !' #*'.includes(place.map[p.y][p.x])
  paint()
}

const known = (x, y) => place.map[y]?.[x] ?? ' '
const seen = (x, y) => place.seen[y]?.[x] === '1'
const solid = t => t === '#' || t === ' ' || t === '%'

// Where the camera goes: over you, but never past the edge of the map.
function aim(width, height) {
  const columns = place.map[0].length, rows = place.map.length
  if (whole) {
    const size = Math.max(SIZE, Math.floor(Math.min(width / columns, height / rows)))
    return { size, x: Math.round((width - size * columns) / 2), y: Math.round((height - size * rows) / 2) }
  }
  const size = SIZE * (width > 1000 && height > 560 ? 3 : 2)
  const follow = (span, at, count) => {
    const across = size * count
    if (across <= span) return Math.round((span - across) / 2)
    return Math.round(Math.min(0, Math.max(span - across, span / 2 - (at + .5) * size)))
  }
  return { size, x: follow(width, place.at.x, columns), y: follow(height, place.at.y, rows) }
}

function paint() {
  if (!place || canvas.hidden) return
  const { clientWidth: width, clientHeight: height } = canvas
  const sharp = window.devicePixelRatio || 1
  if (canvas.width !== width * sharp || canvas.height !== height * sharp) {
    canvas.width = width * sharp
    canvas.height = height * sharp
  }
  pen.setTransform(sharp, 0, 0, sharp, 0, 0)
  pen.imageSmoothingEnabled = false
  pen.fillStyle = '#071314'
  pen.fillRect(0, 0, width, height)
  view = aim(width, height)
  const { size } = view
  const put = (name, x, y) => pen.drawImage(sprite(name), view.x + x * size, view.y + y * size, size, size)
  const fill = (colour, x, y) => { pen.fillStyle = colour; pen.fillRect(view.x + x * size, view.y + y * size, size, size) }
  const flicker = Math.floor(performance.now() / 260) % 2
  const fires = []
  place.map.forEach((row, y) => [...row].forEach((t, x) => { if (t === '*') fires.push({ x, y }) }))

  place.map.forEach((row, y) => [...row].forEach((tile, x) => {
    if (tile === ' ') return
    fill(dark, x, y)
    let name = tileSprite(tile)
    if (tile === '#' && solid(known(x, y + 1))) name = 'walltop'
    if (tile === '*' && flicker && seen(x, y)) name = 'brazier2'
    put(name, x, y)
  }))
  for (const item of place.items) put(itemSprite(item.id), item.at.x, item.at.y)

  // Shade everything drawn so far, by how far it is from a light.
  place.map.forEach((row, y) => [...row].forEach((tile, x) => {
    if (tile === ' ') return
    if (!seen(x, y)) return fill('#071314b0', x, y)
    const near = Math.hypot(x - place.at.x, y - place.at.y) / (place.light + 1)
    const fire = Math.min(9, ...fires.map(f => Math.hypot(x - f.x, y - f.y))) / 6
    const shade = Math.min(near, fire) ** 2 * .5
    fill(`rgba(7, 19, 20, ${Math.max(0, Math.min(.55, shade))})`, x, y)
    if (fire < 1) fill(`rgba(238, 138, 58, ${(1 - fire) * (flicker ? .26 : .22)})`, x, y)
    else if (near < 1) fill(`rgba(224, 200, 79, ${(1 - near) * .16})`, x, y)
  }))

  for (const pack of place.packs) {
    pen.globalAlpha = pack.memory ? .35 : 1
    for (const who of pack.who) {
      put(who.id, who.at.x, who.at.y)
      mark(pack.mood === 'asleep' ? 'z' : pack.mood === 'hunting' ? '!' : '?', pack.mood === 'hunting' ? '#ee6a45' : '#e0c84f', who.at)
    }
  }
  pen.globalAlpha = 1
  put(face, place.at.x, place.at.y)
  if (place.keeper && !place.keeper.behind) put('keeper', place.keeper.at.x, place.keeper.at.y)
  if (hover) {
    pen.strokeStyle = path ? '#e0c84f' : '#24494a'
    pen.strokeRect(view.x + hover.x * size + .5, view.y + hover.y * size + .5, size - 1, size - 1)
  }
}

// mark says what someone's up to, just above their shoulder.
function mark(text, colour, at) {
  const { size } = view
  pen.font = `bold ${Math.round(size * .42)}px ui-monospace, Menlo, Consolas, monospace`
  pen.lineWidth = 3
  pen.strokeStyle = '#071314'
  const x = view.x + (at.x + .78) * size, y = view.y + (at.y + .28) * size
  pen.strokeText(text, x, y)
  pen.fillStyle = colour
  pen.fillText(text, x, y)
  pen.lineWidth = 1
}

new ResizeObserver(paint).observe(canvas)
if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
  setInterval(() => { if (!document.hidden && place?.map.some(row => row.includes('*'))) paint() }, 260)
}
