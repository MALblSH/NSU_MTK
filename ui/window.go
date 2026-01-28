package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

func CreateMainWindow() {
	myApp := app.New()
	myApp.Settings().SetTheme(theme.LightTheme())

	window := myApp.NewWindow("Parser")

	editArea, resultArea, lineNumbers := CreateTextAreas()
	AttachChangeHandler(editArea, lineNumbers)

	menuBar := CreateMenu(window, editArea, lineNumbers)
	toolBar := CreateToolbar(window, editArea, resultArea, lineNumbers)

	layout := CreateMainLayout(menuBar, toolBar, container.NewMax(editArea), container.NewVScroll(resultArea))

	window.SetContent(layout)
	window.Resize(fyne.NewSize(900, 700))
	window.CenterOnScreen()
	window.ShowAndRun()
}
