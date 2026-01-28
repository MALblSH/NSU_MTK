package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func CreateMenu(win fyne.Window, editArea *widget.Entry, lineNumbers *widget.Label) *fyne.MainMenu {
	fileMenu := fyne.NewMenu("Файл",
		fyne.NewMenuItem("Создать", func() { NewFile(editArea, lineNumbers) }),
		fyne.NewMenuItem("Открыть", func() { OpenFile(win, editArea, lineNumbers) }),
		fyne.NewMenuItem("Сохранить", func() { SaveFile(win, editArea) }),
	)

	editMenu := fyne.NewMenu("Правка",
		fyne.NewMenuItem("Отменить", func() { Undo(editArea, lineNumbers) }),
		fyne.NewMenuItem("Повторить", func() { Redo(editArea, lineNumbers) }),
		fyne.NewMenuItem("Вырезать", func() { Cut(win, editArea) }),
		fyne.NewMenuItem("Копировать", func() { Copy(win, editArea) }),
		fyne.NewMenuItem("Вставить", func() { Paste(win, editArea) }),
		fyne.NewMenuItem("Удалить", func() { DeleteSelected(editArea) }),
	)

	textMenu := fyne.NewMenu("Текст")
	textItem := fyne.NewMenuItem("Открыть документ", func() {
		OpenDocxWindow(win)
	})
	textMenu.Items = []*fyne.MenuItem{textItem}

	helpMenu := fyne.NewMenu("Справка",
		fyne.NewMenuItem("Вызов справки", func() { ShowHelp(win) }),
		fyne.NewMenuItem("О программе", func() { ShowAbout(win) }),
	)

	mainMenu := fyne.NewMainMenu(fileMenu, editMenu, textMenu, helpMenu)
	win.SetMainMenu(mainMenu)
	return mainMenu
}
