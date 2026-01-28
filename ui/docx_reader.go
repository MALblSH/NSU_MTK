package ui

import (
	"os/exec"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func OpenDocxWindow(win fyne.Window) {

	path := "C:\\Users\\dengr\\Desktop\\Тех лист МТК.docx"

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/C", "start", "", path)
	case "darwin":

		cmd = exec.Command("open", path)
	default:

		cmd = exec.Command("xdg-open", path)
	}

	if err := cmd.Start(); err != nil {
		errWin := fyne.CurrentApp().NewWindow("Ошибка")
		errWin.SetContent(widget.NewLabel("Не удалось открыть документ:\n" + err.Error()))
		errWin.Resize(fyne.NewSize(400, 200))
		errWin.Show()
		return
	}
}
