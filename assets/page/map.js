// The map of a level: stops, and the paths between them. A path has a dash for every
// row you'd walk to get to the end of it.
import { el, button } from './el.js'
import { room } from './room.js'

const SVG = 'http://www.w3.org/2000/svg'
const LONG = .12, GAP = .045 // of a dash, along the way from one stop to the next. Three have to fit between them

// spots says where each stop goes, in percent. The columns go from left to right.
function spots(stops) {
  const last = Math.max(...stops.map(s => s.column))
  return stops.map(s => {
    const column = stops.filter(o => o.column === s.column)
    return { x: 7 + 86 * s.column / last, y: 100 * (column.indexOf(s) + .5) / column.length }
  })
}

function dashes(from, to, rounds, cls) {
  const length = rounds * LONG + (rounds - 1) * GAP
  return Array.from({ length: rounds }, (_, i) => {
    const start = .5 - length / 2 + i * (LONG + GAP)
    const line = document.createElementNS(SVG, 'line')
    const at = t => [from.x + (to.x - from.x) * t, from.y + (to.y - from.y) * t]
    const [[x1, y1], [x2, y2]] = [at(start), at(start + LONG)]
    for (const [name, value] of Object.entries({ x1, y1, x2, y2, class: cls })) line.setAttribute(name, value)
    return line
  })
}

const rounds = n => n === 1 ? '1 round' : `${n} rounds`

// showMap draws it. choices are the paths you could take, if you're choosing one, and go
// takes it.
export function showMap(row, choices, go) {
  const { stops, from, to } = row.map
  const at = spots(stops)
  const lines = document.createElementNS(SVG, 'svg')
  lines.setAttribute('viewBox', '0 0 100 100')
  lines.setAttribute('preserveAspectRatio', 'none')
  stops.forEach((s, i) => s.paths.forEach(p => {
    const cls = i !== from ? '' : p.to === to ? 'on' : to ? '' : 'open'
    lines.append(...dashes(at[i], at[p.to], p.rounds, cls))
  }))
  const places = stops.map((s, i) => {
    const choice = choices.find(c => c.line.go === i)
    const b = button(`stop${i === from ? ' here' : ''}${i === to && to ? ' next' : ''}`, () => go(choice.line),
      room(row.id, { groundId: s.id || 'way_in' }), el('span', '', s.name, choice ? el('kbd', '', choice.key) : ''))
    b.disabled = !choice
    b.title = [s.text, s.way && `On the way: ${s.way}`].filter(Boolean).join('. ')
    b.style.left = `${at[i].x}%`
    b.style.top = `${at[i].y}%`
    return b
  })
  return el('div', 'map', lines, ...places)
}

// legend is what each kind of stop is for, so you can plan further than the next one.
export function legend({ stops }) {
  const kinds = stops.filter((s, i) => s.text && stops.findIndex(o => o.id === s.id) === i)
  return el('div', 'legend', ...kinds.map(s => el('p', '', el('b', 'gold', s.name), ` ${s.text}.`, s.way ? el('span', 'dim', ` On the way: ${s.way}.`) : '')))
}

// onTheWay is how far you've got to go, for when there's no room for the map.
export function onTheWay({ stops, to, left }, open, toggle) {
  if (!to) return ''
  const b = button('way', toggle, el('span', 'left', ...Array.from({ length: left }, () => el('i'))), `${rounds(left)} to the ${stops[to].name}`, el('kbd', '', 'M'))
  b.title = open ? 'Put the map away' : 'Look at the map'
  return b
}
