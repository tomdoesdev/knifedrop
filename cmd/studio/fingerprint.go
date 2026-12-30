package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// built is the fingerprint of the code that an app was built from. "mise run cards-app" sets it.
// It's empty when you run the code directly, which is never out of date.
var built string

// madeFrom is every folder that has code in the builder.
var madeFrom = []string{"cmd/studio", "content", "engine", "engine/design", "engine/internal/dungeon", "engine/internal/fight", "engine/internal/fight/state", "engine/internal/luck", "engine/internal/model", "engine/internal/run", "engine/internal/words", "engine/player", "internal/budget", "internal/checkpoint", "internal/luafile", "internal/trial", "look", "sim"}

// fingerprint is different whenever the code is. The rules are built into the app, but it reads
// today's cards, so an old app could be wrong about them.
func fingerprint(project fs.FS) (string, error) {
	sum := sha256.New()
	for _, folder := range madeFrom {
		err := fs.WalkDir(project, folder, func(name string, file fs.DirEntry, err error) error {
			if err != nil || file.IsDir() || !isCode(name) {
				return err
			}
			text, err := fs.ReadFile(project, name)
			_, _ = fmt.Fprintf(sum, "%s %d\n", name, len(text))
			_, _ = sum.Write(text)
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil)[:8]), nil
}

func isCode(name string) bool {
	inPage := strings.HasPrefix(name, "cmd/studio/web/")
	return inPage || path.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go")
}

// isOld says if the project's code has changed since this was built.
func isOld(project fs.FS) bool {
	now, err := fingerprint(project)
	return built != "" && (err != nil || now != built)
}
