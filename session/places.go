package session

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Assets opens one of the folders that ship with the game. They're next to the
// program, or in the folder you're running it from, which is where go run finds
// them.
func Assets(name string) (fs.FS, error) {
	var tried []string
	for _, place := range assetPlaces() {
		folder := filepath.Join(place, "assets", name)
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return os.DirFS(folder), nil
		}
		tried = append(tried, folder)
	}
	return nil, fmt.Errorf("the game's assets folder should be next to the program. Looked for %q", tried)
}

func assetPlaces() []string {
	program, err := os.Executable()
	if err != nil {
		return []string{"."}
	}
	return []string{filepath.Dir(program), "."}
}

// Home is where a player's progress goes unless they choose a folder.
func Home() string {
	program, err := os.Executable()
	if err != nil {
		return DefaultDir
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return DefaultDir
	}
	return homeFor(program, config)
}

// Finder can start the app from a read-only folder, so a packaged Mac game
// saves in Application Support. Every other build saves beside its assets.
func homeFor(program, config string) string {
	if !strings.HasSuffix(filepath.Dir(program), ".app/Contents/MacOS") {
		return DefaultDir
	}
	return filepath.Join(config, "Knifedrop", filepath.Base(DefaultDir))
}
