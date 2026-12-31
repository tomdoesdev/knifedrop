package dialog

import (
	"os"
	"testing"
)

// A partial page reserves space but never binds a button for a missing
// item. Test every collection and clamp a stale page after removing items.
func TestStablePages(t *testing.T) {
	sheets, err := Load(os.DirFS("../../../../assets/look"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"deck", "forgetting", "recipes", "equipment"} {
		t.Run(name, func(t *testing.T) { checkPages(t, sheets[name]) })
	}
}

func checkPages(t *testing.T, s Sheet) {
	t.Helper()
	n := s.pageSize
	first, last := s.Page(n+1, 0), s.Page(n+1, 99)
	if n == 0 || first.Height != last.Height || last.Number != 1 || last.Count != 1 {
		t.Fatal("unstable pages")
	}
	checkEntries(t, last, n)
	if s.Page(n, 1).First != 0 || s.Page(0, 1).Count != 0 {
		t.Fatal("stale index")
	}
	checkBounds(t, first.Layout, s.Anchor)
}

func checkEntries(t *testing.T, p Page, offset int) {
	t.Helper()
	bound := 0
	for _, cell := range p.Cells {
		c, ok := p.Bind(cell)
		if !ok || cell.Index < 0 {
			continue
		}
		if c.Index != offset {
			t.Fatal("wrong absolute index")
		}
		bound++
	}
	if bound == 0 {
		t.Fatal("nothing bound")
	}
}

// One template can flow from a list to a grid without a new renderer.
func TestGridGeometry(t *testing.T) {
	n := Node{Kind: "list", Columns: 2, Rows: 2, Gap: 20, Each: []Node{{Kind: "heading", Height: 60}, {Kind: "text", Height: 40}}}
	s := Sheet{Width: 816, Children: []Node{n}, pageSize: n.capacity()}
	p := s.Page(5, 1)
	a, b, c := p.Cells[0], p.Cells[2], p.Cells[4]
	if a.W != 350 || b.X != a.X+370 || c.Y != a.Y+120 || c.X != a.X {
		t.Fatal(p.Cells)
	}
	checkEntries(t, p, 4)
}
