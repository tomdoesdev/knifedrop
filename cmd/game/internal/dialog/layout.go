package dialog

import "fmt"

// The client provides a rectangle in logical units for each named region.
// Offsets are applied inside that region, so a tall display never pushes a
// button under the header or off screen.
type Rect struct{ X, Y, W, H float64 }

var points = map[string][2]float64{
	"top_left": {0, 0}, "top": {.5, 0}, "top_right": {1, 0},
	"left": {0, .5}, "center": {.5, .5}, "right": {1, .5},
	"bottom_left": {0, 1}, "bottom": {.5, 1}, "bottom_right": {1, 1},
}

func (a Anchor) validate() error {
	if a.Region != "play_area" && a.Region != "beside_hero" {
		return fmt.Errorf("anchor.region: unknown %q", a.Region)
	}
	if _, ok := points[a.Point]; !ok {
		return fmt.Errorf("anchor.point: unknown %q", a.Point)
	}
	if a.X < -1920 || a.X > 1920 || a.Y < -1440 || a.Y > 1440 {
		return fmt.Errorf("anchor offset out of range")
	}
	return nil
}

// A layout contains only geometry and row indices. The screen binds each
// index to the current visible copy, never to a previous run's command.
type Layout struct {
	Width, Height float64
	Cells         []Cell
}

type Cell struct {
	Rect
	Node  *Node
	Index int
}

// Place returns one translation and uniform scale for drawing and hit testing.
func (l Layout) Place(a Anchor, region Rect) (x, y, scale float64) {
	scale = min(1., region.W/l.Width, region.H/l.Height)
	pt := points[a.Point]
	axis := func(size, space, at float64, offset int) float64 {
		spare := max(0., space-size*scale)
		return min(spare, max(0., at*spare+float64(offset)))
	}
	return region.X + axis(l.Width, region.W, pt[0], a.X), region.Y + axis(l.Height, region.H, pt[1], a.Y), scale
}

const padding = 48

func (s *Sheet) cache() {
	s.plans = map[int]Layout{}
	for count := range max(4, s.pageSize+1) {
		s.plans[count] = s.Compose(count)
	}
}

// Optional actions collapse with their empty ancestors. Precompute the
// shorter arrangement so reflow does not allocate during a frame.
func (s *Sheet) collapse(action, requires string) {
	short := *s
	short.Children = without(s.Children, action)
	short.cache()
	s.requires = requires
	s.reduced = &short
}

func without(nodes []Node, action string) []Node {
	var visible []Node
	for _, n := range nodes {
		if n.keepWithout(action) {
			visible = append(visible, n)
		}
	}
	return visible
}

// Only clone the child slices affected by reflow. The full sheet stays intact.
func (n *Node) keepWithout(action string) bool {
	if len(n.Each) > 0 {
		n.Each = without(n.Each, action)
		return len(n.Each) > 0
	}
	if len(n.Children) == 0 {
		return n.Action != action
	}
	n.Children = without(n.Children, action)
	return len(n.Children) > 0
}

// Select a cached variant before measurement, drawing and hit testing.
func (s Sheet) Visible(available func(string) bool) Sheet {
	if s.reduced != nil && !available(s.requires) {
		return *s.reduced
	}
	return s
}

// Compose sizes a tree from its leaves. The client can reuse this plan
// across window sizes and pages containing the same number of objects.
func (s Sheet) Compose(count int) Layout {
	if layout, ok := s.plans[count]; ok {
		return layout
	}
	l := Layout{Width: float64(s.Width)}
	h := l.group(s.Children, Rect{padding, padding, l.Width - 2*padding, 0}, false, float64(s.Gap), -1, count)
	l.Height = h + 2*padding
	return l
}

// A column grows with its children. Pass the same width to every row.
func (l *Layout) group(nodes []Node, r Rect, row bool, gap float64, index, count int) float64 {
	if row {
		return l.row(nodes, r, gap, index, count)
	}
	start := r.Y
	for i := range nodes {
		r.Y += l.add(&nodes[i], r, index, count) + gap
	}
	return r.Y - start - gap
}

// Centre shorter siblings vertically. Repeated choices count as one
// column per entry so adjacent fixed columns stay the same size.
func (l *Layout) row(nodes []Node, r Rect, gap float64, index, count int) float64 {
	first := len(l.Cells)
	columns := 0
	for _, n := range nodes {
		columns += n.span(count)
	}
	unit := share(r.W, gap, columns)
	h := 0.
	for i := range nodes {
		span := float64(nodes[i].span(count))
		r.W = unit*span + gap*(span-1)
		start := len(l.Cells)
		child := l.add(&nodes[i], r, index, count)
		l.shift(start, -child/2)
		r.X += r.W + gap
		h = max(h, child)
	}
	l.shift(first, h/2)
	return h
}

// In a row, give each horizontal choice the same space as an adjacent
// fixed column (for example the current card beside its upgrades).
func (n Node) span(count int) int {
	if n.Kind == "choices" && n.Layout == "row" {
		return max(1, count)
	}
	return 1
}

// Move a completed subtree without recalculating any of its line breaks.
func (l *Layout) shift(start int, dy float64) {
	for i := start; i < len(l.Cells); i++ {
		l.Cells[i].Y += dy
	}
}

func share(width, gap float64, n int) float64 {
	return (width - gap*float64(n-1)) / float64(n)
}

var heights = map[string]int{"heading": 80, "text": 84, "caption": 44, "icon": 100, "button": 96, "card": 444, "die": 460, "fire": 286}

func (l *Layout) add(n *Node, r Rect, index, count int) float64 {
	switch n.Kind {
	case "row", "column":
		return l.group(n.Children, r, n.Kind == "row", float64(n.Gap), index, count)
	case "choices", "list":
		if count == 0 {
			return l.add(&Node{Kind: "text", Text: n.Empty}, r, -1, 0)
		}
		if n.Kind == "list" {
			return l.grid(n, r, count)
		}
		return l.repeat(n, r, count)
	}
	return l.leaf(n, r, index)
}

// Inline controls keep their hit height even inside a compact offer.
func (l *Layout) leaf(n *Node, r Rect, index int) float64 {
	limit := r.H
	r.H = float64(n.Height)
	if r.H == 0 {
		r.H = float64(heights[n.Kind])
	}
	if n.Holds() {
		r.H = float64(CaptionHeight + n.Height + n.Rows*n.Cell)
	}
	if n.Secondary {
		r.H = 64
	}
	if limit > 0 {
		r.H = min(r.H, limit)
	}
	l.Cells = append(l.Cells, Cell{r, n, index})
	return r.H
}

// Flip the inner direction as well as the outer one for vertical offers.
// Three full columns stacked end to end would shrink every card to a stamp.
func (l *Layout) repeat(n *Node, r Rect, count int) float64 {
	gap := float64(n.Gap)
	if n.Layout == "row" {
		r.W = share(r.W, gap, count)
	}
	compact := n.Layout == "column"
	if compact {
		r.H = 214
	}
	var h float64
	for i := range count {
		h = l.group(n.Each, r, compact, 18, i, 0)
		if n.Layout == "row" {
			r.X += r.W + gap
		} else {
			r.Y += h + gap
		}
	}
	if n.Layout == "row" {
		return h
	}
	return float64(count)*(h+gap) - gap
}
