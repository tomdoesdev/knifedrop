// Package dialog loads presentation tables and lays them out without a
// renderer or session. Names below refer only to disclosed client data.
package dialog

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"knifedrop/internal/luafile"
	"knifedrop/internal/picture"
)

const file = "ui/dialogues.lua"

type Sheet struct {
	Anchor     Anchor
	Style      string
	Width, Gap int
	Children   []Node
	plans      map[int]Layout
	pageSize   int
	requires   string
	reduced    *Sheet
	theme      Theme
}

type Anchor struct {
	Region, Point string
	X, Y          int
}

// Each repeats a template for a public collection. It never creates or
// selects offers. Children are ordinary groups without a data binding.
type Node struct {
	Kind, Text, Value, Action  string
	Secondary, HideUnavailable bool
	binding                    Binding
	Source, Layout, Empty      string
	Height, Gap                int
	Columns, Rows, Cell        int
	Children, Each             []Node
}

// Load validates every file into a fresh set before publishing any of it.
func Load(files fs.FS) (map[string]Sheet, error) {
	themes, err := loadThemes(files)
	if err != nil {
		return nil, err
	}
	all := map[string]Sheet{}
	for _, b := range bundles {
		sheets, err := b.read(files, themes)
		if err != nil {
			return nil, err
		}
		for key, s := range sheets {
			all[b.prefix+key] = s
		}
	}
	return all, nil
}

type bundle struct {
	path      string
	contracts map[string]contract
	prefix    string // authors name these windows, and they all share one contract
}

// Inventories is where each inventory window is, before its own name.
const Inventories = "inventory/"

var bundles = []bundle{
	{path: file, contracts: basic}, {path: "ui/visits.lua", contracts: visits},
	{path: "ui/collections.lua", contracts: collections}, {path: "ui/inventory.lua", prefix: Inventories},
}

func (b bundle) expected(sheets map[string]Sheet) map[string]contract {
	if b.prefix == "" {
		return b.contracts
	}
	named := map[string]contract{}
	for name := range sheets {
		named[name] = inventory
	}
	return named
}

func (b bundle) read(files fs.FS, themes map[string]Theme) (map[string]Sheet, error) {
	file := b.path
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return nil, err
	}
	var sheets map[string]Sheet
	if err := luafile.Decode(file, data, &sheets); err != nil {
		return nil, err
	}
	if err := b.validate(files, sheets, themes); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return sheets, nil
}

func (b bundle) validate(files fs.FS, sheets map[string]Sheet, themes map[string]Theme) error {
	contracts := b.expected(sheets)
	for name, c := range contracts {
		s, ok := sheets[name]
		if !ok {
			return fmt.Errorf("missing %s", name)
		}
		s.theme = themes[s.Style]
		var optional string
		v := check{contract: c, files: files, seen: map[string]int{}, capacity: &s.pageSize, optional: &optional}
		if err := v.sheet(&s); err != nil {
			return fmt.Errorf("%s.%w", name, err)
		}
		// Cache the supported page lengths once. No Lua or tree walk is
		// needed when the player resizes or receives a new set of offers.
		s.cache()
		if optional != "" {
			s.collapse(optional, Requirement(c.actions[optional].Kind))
		}
		sheets[name] = s
	}
	return checkNames(sheets, contracts)
}

func checkNames(sheets map[string]Sheet, contracts map[string]contract) error {
	for key := range sheets {
		if _, ok := contracts[key]; !ok {
			return fmt.Errorf("unknown dialogue %s", key)
		}
	}
	return nil
}

type check struct {
	contract
	files    fs.FS
	seen     map[string]int
	depth    int
	capacity *int
	optional *string
}

func (v check) sheet(s *Sheet) error {
	if err := s.Anchor.validate(); err != nil {
		return err
	}
	if s.badSize() {
		return fmt.Errorf("width or gap out of range")
	}
	if s.Style == "" || s.theme.Accent == "" {
		return fmt.Errorf("style: unknown %q", s.Style)
	}
	if err := v.group("children", s.Children, false); err != nil {
		return err
	}
	if err := v.required(); err != nil {
		return err
	}
	// The comparison has two branches. Validate the largest real set
	// rather than reserving space for an extra reward offer.
	if v.source == "branches" {
		return s.fit(2)
	}
	return s.fit(max(3, s.pageSize+1))
}

func (s Sheet) badSize() bool {
	return s.Width < 500 || s.Width > 1800 || s.Gap < 0 || s.Gap > 80
}

// Reject groups whose gaps would consume an entire column, or buttons
// too narrow to show their labels. Check a full page at startup.
func (s Sheet) fit(count int) error {
	// Exercise the same reserved footer as a short last page.
	layout := s.Page(count, 0)
	if layout.Height > 1270 {
		return fmt.Errorf("children: content too tall for a readable panel")
	}
	for _, c := range layout.Cells {
		if c.W < max(60, float64(c.Node.Columns*c.Node.Cell)) || c.Node.Kind == "button" && c.W < 220 {
			return fmt.Errorf("children: %s too narrow, check width and gaps", c.Node.Kind)
		}
	}
	return nil
}

func (v check) required() error {
	if v.hasTray() && v.seen["container"] == 0 {
		return fmt.Errorf("children: expected a slot or a grid")
	}
	for _, key := range append(slices.Sorted(maps.Keys(v.actions)), v.fields...) {
		if v.seen[key] != 1 {
			return fmt.Errorf("children: expected exactly one %s", key)
		}
	}
	return nil
}

// Bound nesting and reject inactive fields such as an action on a heading.
func (v check) group(path string, nodes []Node, repeated bool) error {
	if len(nodes) == 0 || len(nodes) > 12 || v.depth > 5 {
		return fmt.Errorf("%s: empty or oversized group", path)
	}
	v.depth++
	for i := range nodes {
		if err := v.node(&nodes[i], repeated); err != nil {
			return fmt.Errorf("%s[%d].%w", path, i+1, err)
		}
	}
	return nil
}

func (v check) node(n *Node, repeated bool) error {
	if n.Holds() {
		return v.container(*n, repeated)
	}
	if err := n.dimensions(); err != nil {
		return err
	}
	if n.badSize() {
		return fmt.Errorf("height or gap out of range")
	}
	switch n.Kind {
	case "row", "column":
		return v.stack(*n, repeated)
	case "choices", "list":
		return v.repeat(*n, repeated)
	}
	if n.groupFields() {
		return fmt.Errorf("unexpected group field on %s", n.Kind)
	}
	switch n.Kind {
	case "button":
		return v.button(n, repeated)
	case "die":
		return v.die(n, repeated)
	}
	if n.buttonOptions() {
		return fmt.Errorf("action, secondary and hideunavailable require a button")
	}
	return v.display(*n, repeated)
}

func (v check) stack(n Node, repeated bool) error {
	if err := n.plainGroup(); err != nil {
		return err
	}
	if n.Each != nil || n.Source != "" || n.Layout != "" || n.Empty != "" {
		return fmt.Errorf("children: unexpected group field")
	}
	return v.group("children", n.Children, repeated)
}

func (n Node) groupFields() bool {
	return n.Each != nil || n.Children != nil || n.Source != "" || n.Layout != "" || n.Empty != "" || n.Gap != 0
}

func (n Node) buttonOptions() bool { return n.Action != "" || n.HideUnavailable || n.Secondary }

// Bound the product before constructing any repeated geometry.
func (n Node) dimensions() error {
	if n.Cell != 0 {
		return fmt.Errorf("cell: use it on grids and the backpack")
	}
	if n.Columns == 0 && n.Rows == 0 {
		return nil
	}
	if n.Kind != "list" || n.Columns < 1 || n.Columns > 6 || n.Rows < 1 || n.Rows > 6 {
		return fmt.Errorf("rows and columns: use 1 to 6 on lists")
	}
	if n.Columns*n.Rows > 12 {
		return fmt.Errorf("rows and columns: at most 12 entries")
	}
	return nil
}

func (n Node) badSize() bool {
	return n.Gap < 0 || n.Gap > 80 || n.Height != 0 && (n.Height < 40 || n.Height > 540)
}

func (n Node) plainGroup() error {
	if n.Text != "" || n.Value != "" || n.buttonOptions() || n.Height != 0 {
		return fmt.Errorf("group cannot contain text, value, height or button options")
	}
	return nil
}

func (v check) repeat(n Node, repeated bool) error {
	if err := n.plainGroup(); err != nil {
		return err
	}
	if repeated || n.Source != v.source || n.Source == "" || n.Children != nil {
		return fmt.Errorf("source: unavailable %q", n.Source)
	}
	if err := n.sourceLayout(); err != nil {
		return err
	}
	if n.Kind == "list" {
		*v.capacity = n.capacity()
	}
	v.seen[n.Source]++
	if v.seen[n.Source] > 1 {
		return fmt.Errorf("source: duplicate %s", n.Source)
	}
	return v.group("each", n.Each, true)
}

func (n Node) sourceLayout() error {
	if n.Kind == "choices" && (!n.isChoice() || !slices.Contains([]string{"row", "column"}, n.Layout) || n.Empty != "") {
		return fmt.Errorf("layout: expected row or column of choices")
	}
	if n.Kind == "list" && (n.isChoice() || n.Layout != "" || strings.TrimSpace(n.Empty) == "") {
		return fmt.Errorf("list: expected a collection with empty text")
	}
	return nil
}

func (n Node) isChoice() bool { return n.Source == "offers" || n.Source == "branches" }

func (v check) button(n *Node, repeated bool) error {
	binding, ok := v.actions[n.Action]
	if !ok || repeated != binding.repeated() || binding.Target == Die || binding.Target == Face {
		return fmt.Errorf("action: unavailable %q", n.Action)
	}
	if n.Value != "" || strings.TrimSpace(n.Text) == "" || n.Height != 0 {
		return fmt.Errorf("button: expected text and action")
	}
	n.binding = binding
	v.seen[n.Action]++
	if n.HideUnavailable {
		return v.hide(n)
	}
	return nil
}

// A die is a picture. With an action it's also what you click, as long as that
// action is about dice.
func (v check) die(n *Node, repeated bool) error {
	if n.Action != "" {
		binding, ok := v.actions[n.Action]
		if !ok || binding.Target != Die && binding.Target != Face {
			return fmt.Errorf("action: unavailable %q", n.Action)
		}
		n.binding = binding
		v.seen[n.Action]++
	}
	picture := *n
	picture.Action = ""
	if picture.buttonOptions() {
		return fmt.Errorf("secondary and hideunavailable require a button")
	}
	return v.display(picture, repeated)
}

// Only optional navigation may disappear. Prices must remain inspectable,
// and required decisions must never lose their way out.
func (v check) hide(n *Node) error {
	if *v.optional != "" || Requirement(n.binding.Kind) == "" {
		return fmt.Errorf("hideunavailable: cannot hide %q", n.Action)
	}
	*v.optional = n.Action
	return nil
}

func (v check) symbol(n Node) error {
	if n.Text != "" || !fs.ValidPath(n.Value) || strings.Contains(n.Value, "/") {
		return fmt.Errorf("value: expected a symbol name")
	}
	return picture.Find(v.files, "symbols/"+n.Value)
}

func (v check) fire(n Node) error {
	if v.seen["fire"] > 0 || !slices.Contains(v.fields, "camp.heal") || n.Text != "" || n.Value != "" {
		return fmt.Errorf("fire: expected one undecorated campfire at camp")
	}
	v.seen["fire"]++
	return nil
}

// Scoped bindings can never index a collection outside its template.
func inEntry(key string) bool {
	scope, _, _ := strings.Cut(key, ".")
	switch scope {
	case "offer", "item", "recipe", "entry", "branch":
		return true
	}
	return false
}

// Shows is whether this kind of thing and its data go together. Only a card can
// show a card, and a card can show nothing else.
func shows(n Node, kind string) bool { return (n.Kind == kind) == strings.HasSuffix(n.Value, "."+kind) }

func (v check) display(n Node, repeated bool) error {
	switch n.Kind {
	case "fire":
		return v.fire(n)
	case "icon":
		return v.symbol(n)
	case "card", "die", "text", "caption", "heading":
		return v.content(n, repeated)
	}
	return fmt.Errorf("kind: unknown %q", n.Kind)
}

// Content is literal words, or data that the panel has in this place.
func (v check) content(n Node, repeated bool) error {
	if !shows(n, "card") || !shows(n, "die") {
		return fmt.Errorf("value: only a card can show a card, and only a die can show a die")
	}
	if n.Value == "" && strings.TrimSpace(n.Text) != "" {
		return nil
	}
	if n.Text != "" || repeated != inEntry(n.Value) || !slices.Contains(v.fields, n.Value) {
		return fmt.Errorf("value: unavailable %q", n.Value)
	}
	v.seen[n.Value]++
	return nil
}
