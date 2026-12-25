// A cut-paper skeleton. A rig says how the bones join, a skin says what's pinned to each
// one, and a pose says how far each is turned. None of them knows about the others.
// Everyone faces right here, and is flipped if they're an enemy.
//
// at: where it turns, in the drawing. to: where it points when nobody's moved it.
const RIG = {
  hips: { at: [150, 220] },
  thigh_b: { on: 'hips', at: [172, 220], to: [196, 282] }, shin_b: { on: 'thigh_b', at: [196, 282], to: [190, 338] },
  thigh_a: { on: 'hips', at: [128, 220], to: [120, 282] }, shin_a: { on: 'thigh_a', at: [120, 282], to: [108, 338] },
  chest: { on: 'hips', at: [150, 220], to: [150, 120] },
  arm_a: { on: 'chest', at: [120, 134], to: [144, 174] }, fist_a: { on: 'arm_a', at: [144, 174], to: [200, 134] },
  head: { on: 'chest', at: [156, 106], to: [156, 40] },
  scarf: { on: 'chest', at: [128, 112], to: [56, 150] },
  arm_b: { on: 'chest', at: [180, 130], to: [208, 172] }, fist_b: { on: 'arm_b', at: [208, 172], to: [252, 132] },
}
const DRAW = ['arm_b_back', 'thigh_b', 'shin_b', 'thigh_a', 'shin_a', 'chest', 'arm_a', 'fist_a', 'head', 'scarf', 'arm_b', 'fist_b']

const HAND = (x, y) => P('#e8dcc4', `${x - 26},${y - 12} ${x - 4},${y - 28} ${x + 22},${y - 18} ${x + 24},${y + 10} ${x + 4},${y + 26} ${x - 20},${y + 16}`) + P('#f4e8cf', `${x - 26},${y - 12} ${x - 4},${y - 28} ${x + 22},${y - 18} ${x + 6},${y - 6} ${x - 18},${y + 14}`) + L('#a8967f', 3, `${x - 18},${y - 16} ${x + 2},${y + 22}`, `${x - 6},${y - 24} ${x + 14},${y + 14}`) + P('#dd9160', `${x + 4},${y - 28} ${x + 24},${y - 18} ${x + 26},${y} ${x + 12},${y - 10}`)
const SKINS = {
  marta: {
    thigh_a: P('#5c3318', '106,212 150,212 140,290 108,292') + P('#7a4522', '106,212 124,212 118,292 108,292'), shin_a: P('#5c3318', '106,272 138,272 124,340 96,340') + P('#3d2212', '88,332 124,336 122,352 68,352 72,342'.replace('68,352 72,342', '84,352')) + P('#3d2212', '92,334 124,336 144,350 88,352'),
    thigh_b: P('#7a4522', '150,212 194,212 214,284 182,292') + P('#94582e', '174,212 194,212 214,284 200,288'), shin_b: P('#7a4522', '182,272 214,274 206,340 176,340') + P('#4f2c15', '174,334 206,334 236,344 236,352 172,352'),
    chest: P('#3b5f63', '100,118 178,110 200,150 194,228 104,230 92,166') + P('#5b8a88', '100,118 128,115 118,170 124,229 104,230 92,166') + P('#2a4649', '176,111 200,150 194,228 176,229 182,160') + P(K, '100,206 198,202 198,218 101,222') + P('#ffb445', '138,203 156,202 156,220 139,221') + P('#c97f50', '142,96 172,96 172,116 142,118'),
    arm_a: P('#c97f50', '102,126 136,120 162,172 134,190 112,166') + P('#e8a06c', '102,126 118,123 140,186 112,166'), fist_a: P('#c97f50', '132,164 154,186 208,150 194,122') + P('#e8a06c', '132,164 194,122 198,132 142,174') + HAND(202, 130),
    head: P('#dd9160', '132,46 176,44 192,66 192,90 176,108 148,110 132,92') + P('#b46d42', '176,44 192,66 192,90 176,108 168,108 176,84 170,64') + P('#1f1428', '118,76 122,42 148,24 180,26 198,46 192,60 168,56 154,62 150,84 140,96 126,96') + P('#43305a', '122,42 148,24 164,25 136,44 128,74 118,76') + P(K, '172,70 184,68 184,76 173,77', '176,94 188,92 187,96 177,98'),
    scarf: P('#f0633c', '122,106 84,112 46,142 66,142 54,166 96,140 126,124') + P('#b63d24', '96,140 126,124 122,118 88,128') + P('#f0633c', '122,100 184,104 194,120 136,130 116,118') + P('#ff9560', '122,100 150,102 140,128 116,118'),
    arm_b: P('#dd9160', '164,122 196,118 224,164 200,184'), fist_b: P('#dd9160', '196,160 216,186 262,148 244,120') + P('#f0b083', '196,160 244,120 250,130 204,172') + HAND(256, 128),
  },
  bones: {
    thigh_a: P('#e9dcc0', '118,214 138,212 130,288 110,288') + P(K, '111,280 131,282 130,288 111,287'), shin_a: P('#e9dcc0', '112,278 128,278 118,340 100,340') + P('#e9dcc0', '100,336 118,336 140,350 96,350'),
    thigh_b: P('#a8967f', '162,214 182,212 206,282 188,290') + P(K, '186,278 205,274 207,281 188,285'), shin_b: P('#a8967f', '188,278 206,278 200,340 182,340') + P('#a8967f', '182,336 200,336 224,350 180,350'),
    chest: `<g transform="translate(296 0) scale(-1 1)">${bones().trunk}</g>`, head: `<g transform="translate(304 0) scale(-1 1)">${bones().skull}</g>` + P('#6c6a86', '208,58 194,30 154,18 118,34 112,62 128,52 164,50') + P('#9a99b4', '118,34 154,18 162,20 136,50 128,52 112,62') + P('#c0432f', '156,20 144,-8 104,2 90,34 114,24 128,30'),
    arm_a: P('#a8967f', '110,130 128,126 154,170 138,182'), fist_a: P('#a8967f', '136,166 150,182 206,146 198,130') + P('#6d3a2b', '180,92 232,104 236,150 204,180 176,146') + P('#9c5a3c', '180,92 206,98 204,180 176,146') + C('#e0b050', [206, 134, 10]),
    scarf: P('#4a2a5e', '176,112 118,110 72,230 96,222 104,254 120,226 138,240'),
    arm_b: P('#e9dcc0', '170,128 188,122 218,166 200,180'), fist_b: P('#e9dcc0', '200,164 214,182 262,142 252,126') + P(K, '236,112 276,142 270,150 230,120') + P('#c9cbe0', '252,120 266,130 330,36 334,16 318,26') + P('#8d8fae', '259,125 266,130 330,36 334,16') + P('#7a5230', '246,130 258,138 246,154 236,146'),
  },
}

// A pose is a place for the hips, how far the body and head lean, and where each limb points,
// in degrees. 0 is straight ahead, and 90 is down. Anything left out stays as it was drawn.
const POSES = {
  idle: {},
  breathe: { hips: [0, 3], chest: 1.5, head: -1, scarf: 4, arm_a: 64, fist_a: -31, arm_b: 60, fist_b: -38 },
  wind_up: { hips: [-16, 5], chest: -14, head: 9, arm_b: 128, fist_b: 12, arm_a: 40, fist_a: -52, thigh_a: 112, shin_a: 90, thigh_b: 58, shin_b: 106, scarf: 14 },
  punch: { hips: [34, 7], chest: 13, head: -8, arm_b: -12, fist_b: -8, arm_a: 104, fist_a: -36, thigh_a: 126, shin_a: 118, thigh_b: 46, shin_b: 94, scarf: 28 },
  block: { hips: [-8, 11], chest: 8, head: 9, arm_a: 20, fist_a: -78, arm_b: 16, fist_b: -104, thigh_a: 112, shin_a: 80, thigh_b: 54, shin_b: 112, scarf: -6 },
  hurt: { hips: [-24, 4], chest: -21, head: -15, arm_a: 118, fist_a: 62, arm_b: 44, fist_b: 4, thigh_a: 108, shin_a: 92, thigh_b: 76, shin_b: 82, scarf: -28 },
  tired: { hips: [0, 16], chest: 31, head: 13, arm_a: 74, fist_a: 88, arm_b: 72, fist_b: 80, thigh_a: 116, shin_a: 74, thigh_b: 52, shin_b: 116, scarf: -34 },
  step: { hips: [6, 1], chest: 5, head: -3, thigh_a: 60, shin_a: 98, thigh_b: 118, shin_b: 134, arm_a: 92, fist_a: -6, arm_b: 38, fist_b: -48, scarf: 16 },
}
const angleOf = b => Math.atan2(b.to[1] - b.at[1], b.to[0] - b.at[0]) * 180 / Math.PI
const LEANS = ['chest', 'head', 'scarf']
// How far a bone is turned from where it was drawn, compared to the chest or hips it hangs from.
const turned = (pose, id) => pose[id] === undefined ? 0 : LEANS.includes(id) ? pose[id] : pose[id] - angleOf(RIG[id])
function between(a, b, t) {
  const mix = {}
  for (const id of Object.keys(RIG)) if (id !== 'hips') mix[id] = turned(a, id) * (1 - t) + turned(b, id) * t
  const [ax, ay] = a.hips ?? [0, 0], [bx, by] = b.hips ?? [0, 0]
  return { turns: mix, hips: [ax + (bx - ax) * t, ay + (by - ay) * t] }
}
const JOINTED = { shin_a: 'thigh_a', shin_b: 'thigh_b', fist_a: 'arm_a', fist_b: 'arm_b' }
function transforms({ turns, hips }) {
  const local = id => turns[id] - (JOINTED[id] ? turns[JOINTED[id]] : 0)
  const chain = id => id === 'hips' ? `translate(${hips[0].toFixed(2)} ${hips[1].toFixed(2)})` : `${chain(RIG[id].on)} rotate(${local(id).toFixed(2)} ${RIG[id].at.join(' ')})`
  return Object.fromEntries(Object.keys(RIG).map(id => [id, chain(id)]))
}
const PARTS = DRAW.filter(id => RIG[id])
const joints = ids => ids.map(id => { const b = RIG[id]; return b.to ? `<path d="M${b.at} L${b.to}" stroke="#86e0e6" stroke-width="5" stroke-linecap="round"/><circle cx="${b.at[0]}" cy="${b.at[1]}" r="8" fill="#120d1d" stroke="#86e0e6" stroke-width="4"/>` : '' }).join('')
// One person, posed. show: "skin", "bones", or "both".
function posed(skin, frame, show = 'skin') {
  const t = transforms(frame)
  return PARTS.map(id => `<g data-bone="${id}" transform="${t[id]}">${show === 'bones' ? '' : `<g opacity="${show === 'both' ? .45 : 1}">${SKINS[skin][id]}</g>`}${show === 'skin' ? '' : joints([id])}</g>`).join('')
}
const still = (skin, pose, show, w = 300) => `<svg viewBox="-10 -30 370 400" width="${w}" style="overflow:visible"><g filter="url(#rough)">${posed(skin, between(POSES[pose], POSES[pose], 0), show)}</g></svg>`
