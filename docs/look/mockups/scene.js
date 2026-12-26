// Rooms, and everything around a fight.
const svg = (inside, extra = '') => `<svg class="scene" viewBox="0 0 1920 1080" ${extra}>${inside}</svg>`

const MOODS = {
  crypt: { sky: '#6d69a8', far: '#514d86', mid: '#3a3465', near: '#241c40', floor: '#4b4478', edge: '#6f69a6', deep: '#1a1430' },
  water: { sky: '#4e8c9c', far: '#356b7f', mid: '#234c63', near: '#152d42', floor: '#2f6478', edge: '#5fa3ae', deep: '#0f2032' },
  forge: { sky: '#a8574a', far: '#833f41', mid: '#5b2b38', near: '#341a2b', floor: '#6f3a40', edge: '#b3634d', deep: '#241020' },
}
const arch = (x, y, w, h, fill) => { const l = x - w / 2, r = x + w / 2, t = y - h; return `<path d="M${l} ${y}V${t + w * .45}L${l + w * .1} ${t + w * .2}L${l + w * .28} ${t + w * .06}L${x} ${t}L${r - w * .28} ${t + w * .06}L${r - w * .1} ${t + w * .2}L${r} ${t + w * .45}V${y}Z" fill="${fill}"/>` }
const lamp = (x, y, s = 1) => `<g transform="translate(${x} ${y}) scale(${s})">${L('#120d1d', 5, '0,-400 0,-46')}${P('#120d1d', '-26,-40 0,-62 26,-40', '-30,40 30,40 24,54 -24,54')}${P('#ffb445', '-22,-40 22,-40 28,40 -28,40')}${P('#fff0c4', '-9,30 -12,4 0,-24 12,4 9,30')}${L('#120d1d', 5, '-24,-40 -29,40', '24,-40 29,40')}</g>`
const glow = (x, y, r, o = .5) => `<radialGradient id="g${x}${y}"><stop offset="0" stop-color="#ffcf7a" stop-opacity="${o}"/><stop offset=".45" stop-color="#ff9c4a" stop-opacity="${o * .36}"/><stop offset="1" stop-color="#ff7a3a" stop-opacity="0"/></radialGradient><circle cx="${x}" cy="${y}" r="${r}" fill="url(#g${x}${y})"/>`
const bricks = (fill, boxes) => boxes.map(([x, y, w = 74, h = 26]) => P(fill, `${x},${y} ${x + w},${y + 3} ${x + w - 4},${y + h} ${x + 3},${y + h - 2}`)).join('')

// A long hall. ground is where the floor starts.
function hall(mood = 'crypt', ground = 690) {
  const m = MOODS[mood], g = ground
  return svg(`<g filter="url(#rough)"><rect width="1920" height="1080" fill="${m.mid}"/>
    ${[360, 860, 1360, 1860].map(x => arch(x, g, 400, g - 130, m.far) + arch(x, g, 300, g - 200, m.sky)).join('')}
    ${[250, 480, 760, 960, 1270, 1450, 1790].map((x, i) => P(m.far, `${x},${g} ${x + 8},${g - 190 - (i * 53) % 130} ${x + 30},${g - 220 - (i * 53) % 130} ${x + 50},${g - 180 - (i * 53) % 130} ${x + 54},${g}`)).join('')}
    ${bricks(m.near + '77', [[60, 180], [150, 240], [40, 420], [600, 170], [570, 300], [630, 430], [1090, 210], [1120, 330], [1070, 480], [1590, 180], [1620, 310], [1580, 450]])}
    ${[110, 610, 1110, 1610].map(x => P(m.near, `${x - 34},0 ${x + 34},0 ${x + 26},120 ${x + 30},${g} ${x - 30},${g} ${x - 26},120`, `${x - 60},${g - 26} ${x + 60},${g - 26} ${x + 70},${g} ${x - 70},${g}`, `${x - 70},0 ${x + 70},0 ${x + 34},70 ${x - 34},70`)).join('')}
    ${P(m.floor, `0,${g - 14} 1920,${g - 14} 1920,1080 0,1080`)}${P(m.edge, `0,${g - 14} 1920,${g - 14} 1920,${g - 4} 0,${g - 2}`)}
    ${bricks(m.mid, [[60, g + 24, 210, 16], [420, g + 50, 170, 15], [770, g + 26, 220, 16], [1130, g + 56, 180, 15], [1440, g + 28, 230, 16], [1730, g + 60, 150, 15]])}
    ${P(m.deep, `0,${g + 96} 340,${g + 82} 900,${g + 96} 1500,${g + 80} 1920,${g + 94} 1920,1080 0,1080`)}</g>${glow(96, 262, 620, .62)}${lamp(96, 262, 1)}`)
}

const RANK = [0, 700, 915, 1130, 1345, 1560, 1775], FLOOR = 690, RUNG = [0, 405, 322, 243, 166]

// What everyone could be told about a fight, as a picture.
function plan(at, p) {
  const now = p.in === 1
  return `<div class="cord" style="left:${RANK[at]}px;height:${RUNG[p.in] - 90}px"></div><div class="plan ${now ? 'now' : 'later'} ${p.kind ?? ''}" style="left:${RANK[at]}px;top:${RUNG[p.in]}px;${p.gone ? 'opacity:.35' : ''}"><div class="what">${fx(p.what)}</div>${p.more || p.breaks ? `<div class="more">${p.breaks ? `<span class="brk">${icon('snap')}${p.breaks - (p.done ?? 0)}<span class="bar"><i style="width:${100 * (p.done ?? 0) / p.breaks}%"></i></span></span>` : ''}${p.more ? fx(p.more) : ''}</div>` : ''}</div>`
}
const hp = (x, y, w, health, max, lose = 0, cls = '') => `<div class="hp ${cls}" style="left:${x}px;top:${y}px;width:${w}px"><div class="in"><div class="full" style="width:${100 * health / max}%"></div>${lose ? `<div class="lose" style="left:${100 * (health - lose) / max}%;width:${100 * lose / max}%"></div>` : ''}</div><div class="num">${health}</div></div>`
const enemy = e => folk(e.id, RANK[e.at], FLOOR + 6, e.tall ?? 205) + (e.plan ? plan(e.at, e.plan) : '') + hp(RANK[e.at], FLOOR + 14, e.wide ?? 138, e.health, e.max, e.lose) + (e.coins ? `<div class="coins" style="left:${RANK[e.at]}px;top:${FLOOR + 76}px">${words(e.coins).map(coin).join('')}</div>` : '')
const ladder = totals => RUNG.slice(1).map((y, i) => `<div class="rung ${i ? '' : 'now'}" style="top:${y}px"></div><div class="when" style="top:${y}px">${i ? '<i></i>'.repeat(i) : icon('endturn')}</div>`).join('') + totals.map((n, i) => `<div class="total ${i ? '' : 'now'} ${n === 0 ? 'none' : ''} ${String(n).includes('gone') ? 'gone' : ''}" style="left:300px;top:${RUNG[i + 1]}px">${n === 0 ? '–' : parseInt(n) + icon('knife')}</div>`).join('')
const dots = on => [1, 2, 3, 4, 5, 6].map(i => `<div class="floor-dot ${i <= on ? 'on' : ''}" style="left:${RANK[i]}px;top:${FLOOR + 58}px"></div>`).join('')
const front = `<svg class="scene" viewBox="0 0 1920 1080"><polygon points="600,676 1022,676 1044,776 578,776" fill="#ff5a45" opacity=".2"/><polygon points="600,676 1022,676 1023,683 598,683" fill="#ff5a45" opacity=".75"/></svg>`
// kinds are one letter a pip: "o" full, "b" comes back, "w" would fill, "x" locked, "." empty
const pips = (kinds, y = 816) => `<div class="pips" style="top:${y}px">${[...kinds].map((k, i) => `<div class="p ${{ o: 'on', b: 'on back', w: 'will', d: 'dodge', x: 'locked' }[k] ?? ''} ${i === 9 && k !== 'x' && k !== 'w' ? 'edge' : ''}">${k === 'x' ? icon('lock') : i === 9 && k === '.' ? icon('burst') : ''}</div>`).join('')}</div>`

function hand(cards, up = -1) {
  const n = cards.length, gap = Math.min(196, 1080 / n), k = .82
  return `<div class="handrow">${cards.map((c, i) => { const o = i - (n - 1) / 2, lift = i === up; return card(typeof c === 'string' ? CARDS[c] : c, `left:${1010 - 110 + o * gap}px;transform:translateY(${lift ? -44 : -16 + o * o * 2.500}px) rotate(${lift ? 0 : o * 1.6}deg) scale(${lift ? .98 : k});z-index:${lift ? 20 : i}`) }).join('')}</div>`
}
const topbar = ({ threat = 26, next = 40, xp = 3, memories = 0, cards = 17, soon = 0, dare = '' }) => `<div class="top"></div>
  <div class="stat" style="left:32px">${icon('stairs')}<span>1</span><span style="opacity:.4">/2</span></div>${dare}
  <div class="abs" style="left:760px;top:6px;width:400px;height:64px">${eye(threat)}</div><div class="stat threat" style="left:1056px;top:20px">${threat}${soon ? `<span style="color:#fff6e6;font-size:22px">+${soon}</span>` : ''}</div>
  <div class="stat" style="right:310px"><span class="breath" style="display:contents">${icon('spark', 'breath')}</span>${[1, 2, 3, 4, 5].map(i => `<i style="width:11px;height:24px;background:${i <= xp ? '#ffb02e' : '#4a4579'};margin-right:-3px"></i>`).join('')}</div>
  <div class="stat" style="right:206px">${icon('memory')}${memories}</div><div class="stat" style="right:96px">${icon('card')}${cards}</div><div class="stat" style="right:30px;opacity:.75"><svg class="i" viewBox="0 0 64 64">${ink('M6 12H58V20H6ZM6 28H58V36H6ZM6 44H58V52H6Z')}</svg></div>`
// The Keeper's eye opens as threat rises. The ticks are where something changes.
function eye(threat) {
  const o = 4 + 24 * threat / 100
  return `<svg viewBox="0 0 400 64" width="400" height="64"><polygon points="96,48 304,48 300,56 100,56" fill="#120d1d"/><polygon points="98,50 ${98 + 2.04 * threat},50 ${98 + 2.04 * threat},54 100,54" fill="#d96bf5"/>${[20, 40, 60, 80].map(t => `<polygon points="${98 + 2.04 * t - 5},52 ${98 + 2.04 * t},45 ${98 + 2.04 * t + 5},52 ${98 + 2.04 * t},59" fill="${t <= threat ? '#d96bf5' : '#7f7cb3'}"/>`).join('')}
    <path d="M150 24Q200 ${24 - o * 1.500} 250 24Q200 ${24 + o * 1.500} 150 24Z" fill="#f4e8cf"/><clipPath id="lid"><path d="M150 24Q200 ${24 - o * 1.500} 250 24Q200 ${24 + o * 1.500} 150 24Z"/></clipPath><g clip-path="url(#lid)"><circle cx="200" cy="24" r="15" fill="#d96bf5"/><path d="M200 8L206 24L200 40L194 24Z" fill="#120d1d"/></g><path d="M146 24Q200 ${24 - o * 1.500 - 4} 254 24" fill="none" stroke="#120d1d" stroke-width="6"/></svg>`
}
const equipped = (items, quick = true, ability = 'breath') => `<div class="abs" style="left:34px;bottom:128px;display:flex;align-items:center;gap:8px;font-size:30px;color:${quick ? '#ffb445' : '#4a4579'}">${icon('tool')}<span class="n" style="font-size:23px">${quick ? '×1' : '×0'}</span></div>` + items.map((it, i) => `<div class="slot ${it ? '' : 'empty'}" style="${quick || !it ? '' : 'opacity:.5;'}left:${32 + i * 96}px;bottom:28px">${it ? `<span style="display:contents;color:${it[1]}">${icon(it[0])}</span>` : ''}</div>`).join('') + `<div class="slot" style="left:${44 + items.length * 96}px;bottom:28px;${quick ? '' : 'opacity:.35;'}background:#ffb445;color:#120d1d;--cut:#ffb445">${icon(ability)}</div>`
const go = (inside, lit = true) => `<div class="end"><div class="in" style="${lit ? '' : 'background:#4a4579;--cut:#4a4579;color:#f4e8cf'}">${inside}</div></div>`
const end = (lose = 0) => `<div class="end"><div class="in">${icon('endturn')}${lose ? `<span class="cost">−${lose}${icon('hurt')}</span>` : ''}</div></div>`
const piles = (draw, discard) => `<div class="stat" style="top:auto;bottom:154px;right:150px;font-size:25px">${icon('draw')}${draw}</div><div class="stat" style="top:auto;bottom:154px;right:48px;font-size:25px">${icon('drop')}${discard}</div>`
