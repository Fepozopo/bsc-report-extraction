package main

import (
	"context"
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"
)

// selectFiles prompts for a report type and file path, returning empty values if the window is closed.
func selectFiles(a fyne.App) (string, string) {
	window := a.NewWindow("Report Extractor")

	window.Resize(fyne.NewSize(900, 800))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	file := widget.NewEntry()
	list := widget.NewSelect([]string{"commission", "royalty"}, nil)
	var browseButton *widget.Button
	browseButton = widget.NewButton("Browse", func() {
		browseButton.Disable()
		go func() {
			// Zenity uses the system file picker on Windows and macOS and a desktop dialog utility on Linux.
			path, err := zenity.SelectFile(zenity.Title("Select the commission report"), zenity.Context(ctx))
			fyne.Do(func() {
				if ctx.Err() != nil {
					return
				}
				browseButton.Enable()
				if errors.Is(err, zenity.ErrCanceled) {
					return
				}
				if err != nil {
					dialog.ShowError(err, window)
					return
				}
				file.SetText(path)
			})
		}()
	})

	var selection, filePath string
	submitButton := widget.NewButton("Submit", func() {
		selection = list.Selected
		filePath = file.Text
		window.Close()
	})

	window.SetContent(container.New(
		layout.NewVBoxLayout(),
		widget.NewLabelWithStyle("Which report type are you looking for?", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		list,
		layout.NewSpacer(),
		widget.NewLabelWithStyle("Select the commission report:", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		file,
		browseButton,
		layout.NewSpacer(),
		submitButton,
	))

	window.ShowAndRun()

	return selection, filePath
}
