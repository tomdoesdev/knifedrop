package dialog

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// Start from the isolated preview so changing a label or a gap in the
// shipped skin cannot invalidate malformed-input tests.
func fixture(t *testing.T, from, to string) fs.FS {
	t.Helper()
	root := os.DirFS("../../../../assets/look")
	data, err := os.ReadFile("../../testdata/dialogues.lua")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(string(data), from, to, 1)
	if from != "" && src == string(data) {
		t.Fatalf("fixture missing %q", from)
	}
	files := fstest.MapFS{file: {Data: []byte(src)}}
	return withAssets(t, files, root)
}

func withAssets(t *testing.T, files fstest.MapFS, root fs.FS) fs.FS {
	t.Helper()
	paths := []string{themeFile}
	for _, b := range bundles[1:] {
		paths = append(paths, b.path)
	}
	for _, path := range paths {
		data, err := os.ReadFile("../../testdata/" + strings.TrimPrefix(path, "ui/"))
		if err != nil {
			t.Fatal(err)
		}
		files[path] = &fstest.MapFile{Data: data}
	}
	names, err := fs.Glob(root, "symbols/*.png")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		files[name] = &fstest.MapFile{}
	}
	return files
}

// Packaging replaces every PNG with a prepared texture. The shipped game
// has to accept the same dialogues as the project does.
func TestPackagedSymbols(t *testing.T) {
	files := fixture(t, "", "").(fstest.MapFS)
	for name, data := range files {
		if base, ok := strings.CutSuffix(name, ".png"); ok {
			delete(files, name)
			files[base+".rgba"] = data
		}
	}
	if _, err := Load(files); err != nil {
		t.Fatal(err)
	}
}

// Malformed layout data must fail at startup rather than letting a
// player discover an unreachable choice after paying for it.
func TestInvalidDialogues(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{"beside_hero", "elsewhere", "anchor.region"},
		{"point = \"center\"", "point = \"middle\"", "anchor.point"},
		{"gap = 26", "gpa = 26", "gpa"},
		{"reward.claim", "offer.keep", "action"},
		{"offer.forecast", "item.text", "value"},
		{"offer.keep", "close", "action"},
		{"kind = \"button\", text = \"Collect\", action = \"reward.claim\"", "kind = \"text\", text = \"Collect\"", "reward.claim"},
		{"keepsake", "../outside", "symbol"},
		{"layout = \"column\"", "layout = \"diagonal\"", "layout"},
		{"width = 1440", "width = 500", "too narrow"},
		{"return {", "while true do end\nreturn {", "instruction limit"},
		{"gap = 26", "gap = function() return 1 end", "function"},
		{"return {", "local loop={kind='column'};loop.children={loop};return {nested={children={loop}},", "size limit"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			_, err := Load(fixture(t, tc.from, tc.to))
			if err == nil || !strings.Contains(err.Error(), file) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// Both orientations display exactly the same three complete groups.
// A tiny region also exercises uniform scaling and offset clamping.
func TestOfferLayouts(t *testing.T) {
	for _, layout := range []string{"row", "column"} {
		skins, err := Load(fixture(t, "layout = \"column\"", "layout = \""+layout+"\" "))
		if err != nil {
			t.Fatal(err)
		}
		s := skins["keep_one"]
		plan := s.Compose(3)
		checkOptions(t, keepButtons(t, plan), layout)
		checkBounds(t, plan, s.Anchor)
	}
}

func keepButtons(t *testing.T, plan Layout) []Cell {
	t.Helper()
	var buttons []Cell
	for _, c := range plan.Cells {
		if c.Node.Action == "offer.keep" {
			buttons = append(buttons, c)
		}
	}
	if len(buttons) != 3 {
		t.Fatalf("%d buttons", len(buttons))
	}
	for i, c := range buttons {
		if c.Index != i {
			t.Fatal("copy order changed")
		}
	}
	return buttons
}

func checkOptions(t *testing.T, buttons []Cell, layout string) {
	t.Helper()
	a, b := buttons[0], buttons[1]
	if layout == "row" && (a.Y != b.Y || a.X+a.W > b.X) {
		t.Fatal("bad horizontal placement")
	}
	if layout == "column" && (a.X != b.X || a.Y+a.H > b.Y) {
		t.Fatal("bad vertical placement")
	}
}

func checkBounds(t *testing.T, l Layout, a Anchor) {
	t.Helper()
	for point := range points {
		a.Point, a.X, a.Y = point, 1400, -1300
		region := Rect{100, 82, 1220, 695}
		x, y, k := l.Place(a, region)
		if x < 100 || y < 82 || x+l.Width*k > 1320.01 || y+l.Height*k > 777.01 {
			t.Fatalf("escaped %s", point)
		}
	}
}

// A designer can put an icon beside a column of text. The rest of
// the dialogue must follow the taller child, including both gaps.
func TestNestedFlow(t *testing.T) {
	note := Node{Kind: "text", Height: 60}
	row := Node{Kind: "row", Gap: 20, Children: []Node{
		{Kind: "icon", Height: 80},
		{Kind: "column", Gap: 10, Children: []Node{note, note}},
	}}
	l := Sheet{Width: 716, Gap: 16, Children: []Node{row, note}}.Compose(0)
	a, b, last := l.Cells[0], l.Cells[1], l.Cells[3]
	if a.W != 300 || a.Y != padding+25 || b.X != padding+320 || last.Y != padding+146 {
		t.Fatal(l.Cells)
	}
}
