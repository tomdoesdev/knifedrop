package main

// A fight flickers continuously. Other rooms breathe in their ribbon
// colour. Keep the rim visible even at the dimmest part of the pulse.
func (a *stage) roomAura(p pen, kind string) {
	path := roomFrame()
	p.kit.outline = p.outlined(p.kit.outline, path[:])
	o, tint := p.kit.outline, styles[kind].aura
	if kind == "fight" {
		p.fireLight(p.lightBand(tint, o, 39), a.idling())
		return
	}
	pulse := .5 + a.dawdle(.5, 270)
	reach := 20 + 19*pulse
	p.fill(p.faded(.24+.36*pulse).lightBand(tint, o, reach))
	p.fill(p.faded(.53+.43*pulse).lightBand(tint, o, reach/3))
}

// Give the shader local card coordinates so the tongues keep their size
// and direction on a Retina display and when the table resizes. Only the
// presentation clock advances the fire, independently of the run's seed.
func (p pen) fireLight(m *mesh, now float64) {
	inverse := p.m
	inverse.Invert()
	for i := range m.corners {
		v := &m.corners[i]
		x, y := inverse.Apply(float64(v.DstX), float64(v.DstY))
		v.Custom0, v.Custom1 = float32(x), float32(y)
		v.Custom2, v.Custom3 = float32(i%2), float32(now/1000)
	}
	p.on.DrawTrianglesShader32(m.corners, m.order, p.kit.fireRim, nil)
}
