package dialog

const pagerHeight = 82

// A list without dimensions retains the original three-piece equipment page.
func (n Node) capacity() int {
	if n.Columns == 0 {
		return 3
	}
	return n.Columns * n.Rows
}

// One repeated cell tree determines each row's height. Indices are local
// to the page so identical geometry can be cached for any collection.
func (l *Layout) grid(n *Node, r Rect, count int) float64 {
	columns := max(1, n.Columns)
	gap := float64(n.Gap)
	r.W = share(r.W, gap, columns)
	h := 0.
	for i := range count {
		box := r
		box.X += float64(i%columns) * (box.W + gap)
		box.Y += float64(i/columns) * (h + gap)
		h = l.group(n.Each, box, false, 0, i, 0)
	}
	return float64((count+columns-1)/columns)*(h+gap) - gap
}

// Page also describes unpaged dialogues. Only occupied cells become hit
// targets, even when the short last page reserves a full panel's height.
type Page struct {
	Layout
	Number, Pages, First, Count int
}

func (s Sheet) Page(total, index int) Page {
	if s.pageSize == 0 || total <= s.pageSize {
		return Page{Layout: s.Compose(total), Count: total, Pages: 1}
	}
	pages := (total + s.pageSize - 1) / s.pageSize
	index = max(0, min(index, pages-1))
	start := index * s.pageSize
	frame := s.Compose(s.pageSize)
	frame.Height += pagerHeight
	return Page{Layout: frame, Number: index, Pages: pages, First: start, Count: min(total-start, s.pageSize)}
}

// PageOf keeps an inspected entry in view if a skin changes the grid.
func (s Sheet) PageOf(index int) int {
	if s.pageSize == 0 {
		return 0
	}
	return max(0, index) / s.pageSize
}

// Bind returns a copy, leaving the cached local index untouched.
func (p Page) Bind(c Cell) (Cell, bool) {
	if c.Index >= p.Count {
		return Cell{}, false
	}
	if c.Index >= 0 {
		c.Index += p.First
	}
	return c, true
}
