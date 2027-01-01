package binding

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Mouse buttons join the keys, with numbers no key uses. The left button is
// missing because it points, drags and clicks, which isn't one action.
const (
	MouseRight ebiten.Key = 1000 + iota
	MouseMiddle
)

var buttons = map[ebiten.Key]ebiten.MouseButton{
	MouseRight: ebiten.MouseButtonRight, MouseMiddle: ebiten.MouseButtonMiddle,
}

// Key reads a name such as E, 1, Space, ArrowLeft or MouseRight.
func Key(name string) (ebiten.Key, error) {
	switch name {
	case "MouseRight":
		return MouseRight, nil
	case "MouseMiddle":
		return MouseMiddle, nil
	case "Shift", "Alt", "Control", "Meta": // the keyboard never reports the pair
		return 0, fmt.Errorf("choose %[1]sLeft or %[1]sRight instead of %[1]s", name)
	}
	var k ebiten.Key
	if k.UnmarshalText([]byte(name)) != nil {
		return 0, fmt.Errorf("there's no key called %q", name)
	}
	return k, nil
}

// Pressed lists the keys and buttons that went down in this frame.
func Pressed() []ebiten.Key {
	keys := inpututil.AppendJustPressedKeys(nil)
	for _, k := range []ebiten.Key{MouseRight, MouseMiddle} {
		if inpututil.IsMouseButtonJustPressed(buttons[k]) {
			keys = append(keys, k)
		}
	}
	return keys
}

var short = map[ebiten.Key]string{
	MouseRight: "Right click", MouseMiddle: "Middle click", ebiten.KeyEscape: "Esc",
	ebiten.KeyArrowLeft: "←", ebiten.KeyArrowRight: "→", ebiten.KeyArrowUp: "↑", ebiten.KeyArrowDown: "↓",
}

// Name is what the player sees. A binding is a position on the keyboard, so
// ask what's printed there. Before the game starts, only US names are known.
func Name(k ebiten.Key) string {
	if name, ok := short[k]; ok {
		return name
	}
	name := k.String()
	if strings.HasPrefix(name, "Numpad") {
		return name
	}
	if printed := strings.TrimSpace(ebiten.KeyName(k)); printed != "" {
		return strings.ToUpper(printed)
	}
	return strings.TrimPrefix(name, "Digit")
}
