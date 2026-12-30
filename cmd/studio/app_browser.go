//go:build server

package main

import (
	"cmp"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func onlyOne() *application.SingleInstanceOptions {
	port := cmp.Or(os.Getenv("WAILS_SERVER_PORT"), "4180") // Wails reads this too
	log.Printf("The card builder is at http://127.0.0.1:%s/\nPress Ctrl+C to stop it.", port)
	return nil
}

// A browser can't ask you for a folder.
func chooser(*application.App) func() (string, error) { return nil }
