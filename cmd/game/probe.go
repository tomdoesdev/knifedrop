package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// The probe wraps real Update and Draw calls. Measure the interval between
// starts of draws as well as CPU work so a stalled frame stays visible.
type probe struct {
	*app
	out      *bufio.Writer
	last     time.Time
	updating time.Duration
}

func (a *app) measure(prefix string, opts *ebiten.RunGameOptions) error {
	if a.script == nil {
		return errors.New("a probe needs scripted controls")
	}
	file, err := os.OpenFile(prefix+".csv", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	p := &probe{app: a, out: bufio.NewWriter(file)}
	fmt.Fprintln(p.out, "frame,update,draw,scene,enemies,panels,gpuMB,textureMB,art")
	return errors.Join(ebiten.RunGameWithOptions(p, opts), p.out.Flush(), file.Close())
}

func (p *probe) Update() error {
	at := time.Now()
	err := p.app.Update()
	p.updating += time.Since(at)
	return err
}

func (p *probe) Draw(screen *ebiten.Image) {
	at := time.Now()
	p.app.Draw(screen)
	drawing := time.Since(at)
	var info ebiten.DebugInfo
	ebiten.ReadDebugInfo(&info)
	n, panels := 0, 0
	if p.view.Combat != nil {
		n = len(p.view.Combat.Foes)
	}
	if p.panel == "deck" {
		panels = 1
	}
	const mb = 1 << 20
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	fmt.Fprintf(p.out, "%.2f,%.2f,%.2f,%s,%d,%d,%.1f,%.1f,%d\n",
		ms(at.Sub(p.last)), ms(p.updating), ms(drawing), p.view.Decision, n, panels,
		float64(info.TotalGPUImageMemoryUsageInBytes)/mb, float64(p.kit.resident)/mb, len(p.kit.ready))
	p.last, p.updating = at, 0
}
