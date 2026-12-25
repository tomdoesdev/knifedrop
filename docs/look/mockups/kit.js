// Turns short descriptions into cards, coins, and lines of symbols.
//
// A line of symbols is written as words: "6 knife" is 6 damage, "crack > @blood:2" is "if it
// gets past your block, then 2 of bleeding", and "x3" is three times. "@" makes a coin, and
// "@+" one that's good for whoever has it.
const words = text => text.trim().split(/\s+/)

function coin(text) {
  const good = text[1] === '+'
  const [id, n, left] = text.slice(good ? 2 : 1).split(':')
  return `<span class="coin ${good ? 'good' : 'bad'}">${icon(id)}${n ? `<span class="q">${n}</span>` : ''}${left ? `<span class="left">${'<i></i>'.repeat(left)}</span>` : ''}</span>`
}

function fx(text, cls = '') {
  const inside = words(text).map(w => {
    if (w[0] === '@') return coin(w)
    if (w === '>') return icon('then', 'then plain')
    if (/^x\d/.test(w)) return `<span class="n x">×${w.slice(1)}</span>`
    if (ICONS[w]) return icon(w, toneOf(w))
    const [, tone, rest] = w.match(/^(?:(\w+)!)?(.*)$/)
    if (tone && ICONS[rest]) return icon(rest, tone)
    return `<span class="n ${tone ?? ''}">${rest}</span>`
  })
  // a number is the colour of the symbol after it
  words(text).forEach((w, i, all) => { if (/^[-+]?\d/.test(w) && ICONS[all[i + 1]]) inside[i] = inside[i].replace('class="n ', `class="n ${toneOf(all[i + 1])} `) })
  return `<span class="fx ${cls}">${inside.join('')}</span>`
}

// range is where it's super effective: "1-2", "all" for everyone at once, or nothing if it's the same everywhere.
function range(at) {
  if (!at) return ''
  const [from, to] = at === 'all' ? [1, 6] : at.split('-').map(Number)
  return `<div class="range ${at === 'all' ? 'all' : ''}">${[1, 2, 3, 4, 5, 6].map(i => `<i class="${i >= from && i <= to ? 'on' : ''}"></i>`).join('')}</div>`
}

// How far it's grown, out of three.
const levels = (n, style = '') => `<div class="level" style="${style}">${[1, 2, 3].map(i => `<i class="${i > n ? 'off' : ''}"></i>`).join('')}</div>`

function card(c, style = '') {
  const lines = c.do ?? [], wide = lines.length === 1 && words(lines[0]).length > 3
  return `<div class="card ${c.kind} ${c.bonus ? 'bonus-card' : ''} ${c.cls ?? ''}" style="${style}">
    <div class="body"></div><div class="face paper"><div class="art">${c.art ? picture(c.art) : ''}</div><div class="name">${c.name}</div>
    <div class="do ${lines.length === 2 ? 'two' : lines.length > 2 ? 'three' : wide ? 'wide' : ''}">${lines.map(l => fx(l)).join('')}</div>${range(c.range)}${c.hold ? `<div class="hold">+${c.hold}${icon('eye')}</div>` : ''}</div>
    ${c.level ? levels(c.level) : ''}
    ${c.cost === undefined ? '' : `<div class="cost">${c.cost}</div>`}${c.corner ? `<div class="corner">${icon(c.corner)}</div>` : ''}</div>`
}

// Fill the window, whatever size it is.
function fit() {
  const g = document.getElementById('game'), long = document.body.classList.contains('long')
  const k = long ? innerWidth / 1920 : Math.min(innerWidth / 1920, innerHeight / 1080)
  g.style.transform = `scale(${k})`
  if (!long) { g.style.left = `${(innerWidth - 1920 * k) / 2}px`; g.style.top = `${(innerHeight - 1080 * k) / 2}px` } else document.body.style.height = `${g.offsetHeight * k}px`
}
addEventListener('resize', fit); addEventListener('load', fit)
// Someone on a skeleton, instead of drawn in one piece.
const rigged = (skin, pose, x, y, h, style = '') => `<svg class="abs folk" style="left:${x - h * .55}px;top:${y - h * 1.32}px;width:${h * 1.1}px;height:${h * 1.4}px;${style}" viewBox="-42 -116 385 490"><g filter="url(#rough)">${posed(skin, between(POSES[pose], POSES[pose], 0))}</g></svg>`
const show = html => { document.getElementById('game').innerHTML = html; fit() }
