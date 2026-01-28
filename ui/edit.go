package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

var (
	undoStack      []string
	redoStack      []string
	lastText       string
	suppressChange bool
)

const maxUndo = 100

func AttachChangeHandler(editArea *widget.Entry, lineNumbers *widget.Label) {
	lastText = editArea.Text
	undoStack = nil
	redoStack = nil
	suppressChange = false

	updateLineNumbers(editArea, lineNumbers)

	editArea.OnChanged = func(newText string) {
		if suppressChange {
			lastText = newText
			return
		}
		if newText == lastText {
			return
		}

		undoStack = append(undoStack, lastText)
		if len(undoStack) > maxUndo {
			undoStack = undoStack[1:]
		}
		redoStack = nil
		lastText = newText

		updateLineNumbers(editArea, lineNumbers)
	}
}

func Undo(editArea *widget.Entry, lineNumbers *widget.Label) {
	if len(undoStack) == 0 {
		return
	}

	suppressChange = true
	redoStack = append(redoStack, editArea.Text)

	n := len(undoStack)
	prev := undoStack[n-1]
	undoStack = undoStack[:n-1]

	editArea.SetText(prev)
	lastText = prev
	suppressChange = false

	updateLineNumbers(editArea, lineNumbers)
}

func Redo(editArea *widget.Entry, lineNumbers *widget.Label) {
	if len(redoStack) == 0 {
		return
	}

	suppressChange = true

	undoStack = append(undoStack, editArea.Text)

	n := len(redoStack)
	next := redoStack[n-1]
	redoStack = redoStack[:n-1]

	editArea.SetText(next)
	lastText = next
	suppressChange = false

	updateLineNumbers(editArea, lineNumbers)
}

func Cut(win fyne.Window, editArea *widget.Entry) {
	c := win.Clipboard()
	c.SetContent(editArea.SelectedText())
	DeleteSelected(editArea)
}

func Copy(win fyne.Window, editArea *widget.Entry) {
	c := win.Clipboard()
	c.SetContent(editArea.SelectedText())
}

func Paste(win fyne.Window, editArea *widget.Entry) {
	c := win.Clipboard()
	content := c.Content()

	editArea.SetText(editArea.Text + content)
}

func DeleteSelected(editArea *widget.Entry) {
	sel := editArea.SelectedText()
	if sel == "" {
		return
	}
	editArea.SetText(strings.Replace(editArea.Text, sel, "", 1))
}

func ShowHelp(win fyne.Window) {
	dialog.ShowInformation("Справка",
		"Функции:\n\nСоздать, Открыть, Сохранить, Отменить, Повторить, Копировать, Вырезать, Вставить, Удалить.",
		win)
}

func ShowAbout(win fyne.Window) {
	dialog.ShowInformation("О программе",
		"Текстовый редактор на Go с GUI (Fyne)\nАвтор: Гридин Денис",
		win)
}
