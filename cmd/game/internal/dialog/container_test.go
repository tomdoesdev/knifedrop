package dialog

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestInvalidInventories(t *testing.T) {
	const slot = `{ kind = "slot", value = "weapon", height = 220 }`
	for _, tc := range []struct{ from, to, want string }{
		{"", "", ""},
		{slot, `{ kind = "slot", value = "pack", height = 220 }`, "duplicate container pack"},
		{slot, `{ kind = "slot", height = 220 }`, "name the container"},
		{slot, `{ kind = "slot", value = "weapon", height = 50 }`, "use a height"},
		{slot, `{ kind = "slot", value = "weapon", columns = 2, rows = 2, cell = 100 }`, "use a height"},
		{"cell = 112", "cell = 60", "use 72 to 160"},
		{"cell = 112", "cell = 150", "too narrow"},
		{"columns = 4, rows = 4", "columns = 9, rows = 4", "use 1 to 8"},
		{`{ kind = "backpack", columns = 4, rows = 1, cell = 110 },`, "", "exactly one backpack"},
		{`action = "item.turn"`, `action = "close"`, "expected exactly one"},
		{slot, `{ kind = "text", text = "Hi", cell = 90 }`, "cell"},
	} {
		files := fixture(t, "", "").(fstest.MapFS)
		path := "ui/inventory.lua"
		data := string(files[path].Data)
		if !strings.Contains(data, tc.from) {
			t.Fatalf("fixture missing %q", tc.from)
		}
		files[path].Data = []byte(strings.Replace(data, tc.from, tc.to, 1))
		_, err := Load(fs.FS(files))
		if (tc.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("want %q, got %v", tc.want, err)
		}
	}
}

// Only an inventory window can hold items, since no other has a way to
// show the ones that don't fit.
func TestContainerNeedsInventory(t *testing.T) {
	files := fixture(t, `{ kind = "caption", text = "REWARD" }`, `{ kind = "slot", value = "weapon", height = 100 }`)
	if _, err := Load(files); err == nil || !strings.Contains(err.Error(), "inventory window") {
		t.Fatal(err)
	}
}
