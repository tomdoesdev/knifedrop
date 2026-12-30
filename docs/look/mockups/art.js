// What the build needs that isn't an ink drawing or an icon.
const P = (fill, ...shapes) => shapes.map(s => `<polygon points="${s}" fill="${fill}"/>`).join('')
const K = '#120d1d' // ink

// The rough edge on some of the pictures.
const DEFS = `<svg width="0" height="0" style="position:absolute"><defs><filter id="rough" x="-20%" y="-30%" width="140%" height="150%"><feTurbulence type="fractalNoise" baseFrequency=".035" numOctaves="2" seed="4"/><feDisplacementMap in="SourceGraphic" scale="5" xChannelSelector="R" yChannelSelector="G"/></filter></defs></svg>`

// For any card that hasn't been drawn yet. It's meant to look wrong, so nobody thinks it's done.
const NO_PICTURE = () => {
  const size = 26, squares = Array.from({ length: 10 * 8 }, (_, i) => [i % 10 - 1, Math.floor(i / 10) - 1])
  return P('#ff3fd2', '-20,-20 226,-20 226,162 -20,162') + squares.filter(([x, y]) => (x + y) % 2).map(([x, y]) => P(K, `${x * size},${y * size} ${x * size + size},${y * size} ${x * size + size},${y * size + size} ${x * size},${y * size + size}`)).join('')
    + P('#8d8fae', '34,150 44,124 84,112 122,112 162,124 172,150') + P('#c9cbe0', '34,150 44,124 84,112 100,150') + P('#b46d42', '86,98 120,98 124,120 103,130 82,120')
    + P('#c97f50', '56,58 48,56 46,74 54,84 62,80') + P('#a35c36', '150,58 158,56 160,74 152,84 144,80')
    + P('#dd9160', '58,44 74,18 103,8 132,18 148,44 150,82 134,110 103,120 72,110 56,82') + P('#b46d42', '132,18 148,44 150,82 134,110 103,120 122,96 130,60') + P('#f0b48a', '76,24 98,14 92,26 78,36')
    + P('#f4e8cf', '66,56 94,56 92,70 70,70', '112,56 140,56 136,70 114,70') + P('#c97f50', '64,52 96,53 95,62 65,62', '110,53 142,52 141,62 111,62') + P(K, '78,62 88,62 86,70 79,70', '120,62 130,62 128,70 121,70')
    + P('#5c3318', '62,46 94,48 94,53 62,52', '110,40 142,32 144,38 112,46')
    + P('#c97f50', '98,58 108,58 118,84 103,90 90,84') + P('#eba775', '98,58 103,58 101,82 90,84')
    + P('#5c3318', '103,88 124,90 140,102 130,106 103,100 76,106 66,102 82,90') + P('#7a4522', '103,88 82,90 66,102 80,100 103,94') + P(K, '92,107 116,105 116,108 92,110')
}
