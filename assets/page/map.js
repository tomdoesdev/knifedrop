// The map of a level: stops, and the paths between them. Each path is one board to walk.
import { el, button } from './el.js'
import { room } from './room.js'

const SVG = 'http://www.w3.org/2000/svg'
const LONG = .4 // how much of the way from one stop to the next a path is drawn along

// spots says where each stop goes, in percent. The columns go from left to right.
function spots(stops) {
  const last = Math.max(...stops.map(s => s.column))
  return stops.map(s => {
    const column = stops.filter(o => o.column === s.column)
    return { x: 7 + 86 * s.column / last, y: 100 * (column.indexOf(s) + .5) / column.length }
  })
}

function path(from, to, cls) {
  const line = document.createElementNS(SVG, 'line')
  const at = t => [from.x + (to.x - from.x) * t, from.y + (to.y - from.y) * t]
  const [[x1, y1], [x2, y2]] = [at(.5 - LONG / 2), at(.5 + LONG / 2)]
  for (const [name, value] of Object.entries({ x1, y1, x2, y2, class: cls })) line.setAttribute(name, value)
  return line
}

// showMap draws it. choices are the paths you could take, if you're choosing one, and go
// takes it.
export function showMap(row, choices, go) {
  const { stops, from, to } = row.map
  const at = spots(stops)
  const lines = document.createElementNS(SVG, 'svg')
  lines.setAttribute('viewBox', '0 0 100 100')
  lines.setAttribute('preserveAspectRatio', 'none')
  stops.forEach((s, i) => s.paths.forEach(end => {
    const cls = i !== from ? '' : end === to ? 'on' : to ? '' : 'open'
    lines.append(path(at[i], at[end], cls))
  }))
  const places = stops.map((s, i) => {
    const choice = choices.find(c => c.line.go === i)
    const b = button(`stop${i === from ? ' here' : ''}${i === to && to ? ' next' : ''}`, () => go(choice.line),
      room(row.id, { stop: s.id || 'way_in' }), el('span', '', s.name, choice ? el('kbd', '', choice.key) : ''))
    b.disabled = !choice
    b.title = s.text
    b.style.left = `${at[i].x}%`
    b.style.top = `${at[i].y}%`
    return b
  })
  return el('div', 'map', lines, ...places)
}

// legend is what each kind of stop is for, so you can plan further than the next one.
export function legend({ stops }) {
  const kinds = stops.filter((s, i) => s.text && stops.findIndex(o => o.id === s.id) === i)
  return el('div', 'legend', ...kinds.map(s => el('p', '', el('b', 'gold', s.name), ` ${s.text}.`)))
}

// onTheWay is where you're going, for when there's no room for the map.
export function onTheWay({ stops, to }, open, toggle) {
  if (!to) return ''
  const b = button('way', toggle, `On the way to the ${stops[to].name}`, el('kbd', '', 'M'))
  b.title = open ? 'Put the map away' : 'Look at the map'
  return b
}
