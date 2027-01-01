package session

import (
	"io/fs"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A packaged app must not write inside its own bundle.
func TestPackagedAppSavesOutsideItself(t *testing.T) {
	for program, want := range map[string]string{
		"/Applications/Knifedrop.app/Contents/MacOS/Knifedrop": "/config/Knifedrop/" + folder(engine.Format),
		"/tmp/go-build/exe/game":                               DefaultDir,
	} {
		check.ErrorIf(t, homeFor(program, "/config") != want, "%s saves in %s", program, homeFor(program, "/config"))
	}
}

func TestAssetsFromTheCurrentFolder(t *testing.T) {
	t.Chdir("..")
	files, err := Assets("look")
	check.NoError(t, err)
	_, err = fs.Stat(files, "look.json")
	check.NoError(t, err)
	_, err = Assets("nothing")
	check.ErrorIf(t, err == nil, "found a folder that doesn't exist")
}
