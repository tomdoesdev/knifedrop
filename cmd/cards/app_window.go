//go:build !server

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// onlyOne stops you opening it twice, because each would replace the other's unsaved work.
func onlyOne() *application.SingleInstanceOptions {
	return &application.SingleInstanceOptions{
		UniqueID: "dev.knifedrop.cards",
		OnSecondInstanceLaunch: func(application.SecondInstanceData) {
			for _, window := range application.Get().Window.GetAll() {
				window.Focus()
			}
		},
	}
}

func chooser(app *application.App) func() (string, error) {
	return func() (string, error) {
		return app.Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(false).
			SetTitle("Choose your Knifedrop folder").SetButtonText("Choose").PromptForSingleSelection()
	}
}
