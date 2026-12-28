package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// probe is the game with a stopwatch on it, to find out what makes it slow. It writes a line
// for every frame, and a profile of where the time went.
//
// It runs at the pace you'd play at, and draws as many dots as you'd see, because a script on
// its own does neither.
type probe struct {
	*app
	art   string
	dots  float64 // how many real dots wide the screen is
	out   io.Writer
	began time.Time
	last  time.Time // when the last frame was drawn

	updates  int // since then, and how long they took
	updating time.Duration
}

const probeColumns = "ms,frame,updates,update,draw,scene,enemies,people,beats,floats,fliers,zones,cards,pictures,heapMB,allocMB,gcs,goroutines,gpuMB,textureMB,queued,art,content,panels"

// probed plays the game while measuring it. It makes name.csv, name.cpu, and name.heap.
func (a *app) probed(name string, dots float64) (err error) {
	table, err := os.Create(name + ".csv")
	if err != nil {
		return err
	}
	cpu, err := os.Create(name + ".cpu")
	if err != nil {
		return errors.Join(err, table.Close())
	}
	defer func() { err = errors.Join(err, table.Close(), cpu.Close()) }()
	if _, err := fmt.Fprintln(table, probeColumns); err != nil {
		return err
	}
	if err := pprof.StartCPUProfile(cpu); err != nil {
		return err
	}
	ebiten.SetTPS(ebiten.DefaultTPS)
	ebiten.SetVsyncEnabled(true)
	now := time.Now()
	revision, _ := fs.ReadFile(a.kit.files, "revision.txt")
	p := &probe{app: a, art: string(revision), dots: dots, out: table, began: now, last: now}
	err = ebiten.RunGameWithOptions(p, &ebiten.RunGameOptions{InitUnfocused: true})
	pprof.StopCPUProfile()
	return errors.Join(err, keepHeap(name+".heap"))
}

func keepHeap(name string) error {
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	runtime.GC()
	return errors.Join(pprof.WriteHeapProfile(file), file.Close())
}

func (p *probe) Layout(int, int) (int, int) {
	return p.resolution(p.dots, p.dots*high/wide)
}

func (p *probe) Update() error {
	since := time.Now()
	err := p.app.Update()
	p.updates++
	p.updating += time.Since(since)
	return err
}

func (p *probe) Draw(screen *ebiten.Image) {
	since := time.Now()
	p.app.Draw(screen)
	took := time.Since(since)
	p.note(since, took)
	p.last, p.updates, p.updating = since, 0, 0
}

// note writes down one frame. A frame is from when one starts being drawn until the next does,
// so it counts what the engine does after Draw, and waiting for the screen.
func (p *probe) note(at time.Time, drawing time.Duration) {
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var gpu ebiten.DebugInfo
	ebiten.ReadDebugInfo(&gpu)
	const mb = 1 << 20
	_, err := fmt.Fprintf(p.out, "%.1f,%.2f,%d,%.2f,%.2f,%s,%d,%d,%d,%d,%d,%d,%d,%d,%.1f,%.1f,%d,%d,%.1f,%.1f,%d,%s,%s,%d\n",
		ms(at.Sub(p.began)), ms(at.Sub(p.last)), p.updates, ms(p.updating), ms(drawing), p.where(),
		len(p.view.Enemies), len(p.people), len(p.beats), len(p.floats), len(p.fliers), len(p.ptr.last), len(p.kit.cards.pages), len(p.kit.ready),
		float64(m.HeapAlloc)/mb, float64(m.TotalAlloc)/mb, m.NumGC, runtime.NumGoroutine(), float64(gpu.TotalGPUImageMemoryUsageInBytes)/mb,
		float64(p.kit.resident)/mb, len(p.kit.coming), p.art, p.catalog.Version(), len(p.panels))
	if err != nil {
		p.quit = true
	}
}
