package dialog

import (
	"fmt"
	"io/fs"
	"slices"

	"knifedrop/internal/luafile"
)

const themeFile = "ui/themes.lua"

// Accents are the colours that a theme can ask for. The game decides how each
// one looks.
var Accents = []string{"gold", "teal", "ember", "violet"}

// Themes are resolved once per load. They can vary the type scale and
// palette accent without changing semantics or shipping arbitrary colors.
type Theme struct {
	Accent                 string
	Heading, Text, Caption int
}

func (s Sheet) Theme() Theme { return s.theme }

func loadThemes(files fs.FS) (map[string]Theme, error) {
	data, err := fs.ReadFile(files, themeFile)
	if err != nil {
		return nil, err
	}
	var themes map[string]Theme
	if err := luafile.Decode(themeFile, data, &themes); err != nil {
		return nil, err
	}
	for name, t := range themes {
		if err := t.validate(); err != nil {
			return nil, fmt.Errorf("%s: %s.%w", themeFile, name, err)
		}
	}
	return themes, nil
}

func (t Theme) validate() error {
	if !slices.Contains(Accents, t.Accent) {
		return fmt.Errorf("accent: unknown %q", t.Accent)
	}
	if t.Heading < 28 || t.Heading > 80 {
		return fmt.Errorf("heading: expected 28 to 80")
	}
	if t.Text < 22 || t.Text > 42 {
		return fmt.Errorf("text: expected 22 to 42")
	}
	if t.Caption < 22 || t.Caption > 42 {
		return fmt.Errorf("caption: expected 22 to 42")
	}
	return nil
}
