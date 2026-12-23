package headless

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"knifedrop/sim"
)

const assets = "assets"

// Assets opens one of the folders that ship with the game. They're next to the
// program, or in the folder you're running it from, which is where go run finds
// them.
func Assets(name string) (fs.FS, error) {
	var tried []string
	for _, place := range assetPlaces() {
		folder := filepath.Join(place, assets, name)
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return os.DirFS(folder), nil
		}
		tried = append(tried, folder)
	}
	return nil, fmt.Errorf("the game's %s folder should be next to the program. Looked for %q", assets, tried)
}

func assetPlaces() []string {
	program, err := os.Executable()
	if err != nil {
		return []string{"."}
	}
	return []string{filepath.Dir(program), "."}
}

// LoadContent reads everything you play with. Every program does this first.
func LoadContent() error {
	files, err := Assets("content")
	if err != nil {
		return err
	}
	if err := sim.Load(files); err != nil {
		return fmt.Errorf("%s/content: %w", assets, err)
	}
	return nil
}
