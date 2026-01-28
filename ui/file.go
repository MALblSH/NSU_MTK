package ui

import (
	"io"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

var currentFile fyne.URI

func NewFile(editArea *widget.Entry, lineNumbers *widget.Label) {
	editArea.SetText("")
	lineNumbers.SetText("1")
	currentFile = nil
}

func OpenFile(win fyne.Window, editArea *widget.Entry, lineNumbers *widget.Label) {
	openDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		data, err := io.ReadAll(reader)
		if err != nil {
			dialog.ShowError(err, win)
			return
		}

		editArea.SetText(string(data))
		updateLineNumbers(editArea, lineNumbers)
		currentFile = reader.URI()

		win.SetTitle("Текстовый редактор")
	}, win)

	openDialog.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
	openDialog.Show()
}

func SaveFile(win fyne.Window, editArea *widget.Entry) {
	if currentFile == nil {
		SaveFileAs(win, editArea)
		return
	}

	data := []byte(editArea.Text)
	err := os.WriteFile(currentFile.Path(), data, 0644)
	if err != nil {
		dialog.ShowError(err, win)
		return
	}
	dialog.ShowInformation("Сохранено", "Файл успешно сохранён.", win)
}

func SaveFileAs(win fyne.Window, editArea *widget.Entry) {
	saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()

		data := []byte(editArea.Text)
		_, err = writer.Write(data)
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		currentFile = writer.URI()
		dialog.ShowInformation("Сохранено", "Файл успешно сохранён.", win)

		win.SetTitle("Текстовый редактор")
	}, win)
	saveDialog.SetFileName("новый_документ.txt")
	saveDialog.Show()
}
