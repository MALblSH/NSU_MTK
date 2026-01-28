package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func loadIcon(name string) fyne.Resource {
	path := filepath.Join("assets", name)
	res, err := fyne.LoadResourceFromPath(path)
	if err != nil {
		return nil
	}
	return res
}

func makeIconButton(label string, res fyne.Resource, onTapped func()) *widget.Button {
	if res != nil {
		return widget.NewButtonWithIcon("", res, onTapped)
	}
	return widget.NewButton(label, onTapped)
}

func CreateToolbar(win fyne.Window, editArea *widget.Entry, resultArea *widget.RichText, lineNumbers *widget.Label) *fyne.Container {
	leftButtons := container.NewHBox(
		makeIconButton("New", loadIcon("new.png"), func() { NewFile(editArea, lineNumbers) }),
		makeIconButton("Open", loadIcon("open.png"), func() { OpenFile(win, editArea, lineNumbers) }),
		makeIconButton("Save", loadIcon("save.png"), func() { SaveFile(win, editArea) }),
		makeIconButton("Undo", loadIcon("undo.png"), func() { Undo(editArea, lineNumbers) }),
		makeIconButton("Redo", loadIcon("redo.png"), func() { Redo(editArea, lineNumbers) }),
		makeIconButton("Copy", loadIcon("copy.png"), func() { Copy(win, editArea) }),
		makeIconButton("Cut", loadIcon("cut.png"), func() { Cut(win, editArea) }),
		makeIconButton("Paste", loadIcon("paste.png"), func() { Paste(win, editArea) }),
	)

	rightButtons := container.NewHBox(
		makeIconButton("Play", loadIcon("play.png"), func() {
			lines := strings.Split(editArea.Text, "\n")
			var b strings.Builder

			for lineNum, raw := range lines {
				line := strings.TrimSpace(raw)
				if line == "" {
					continue
				}

				if !strings.HasPrefix(line, "writeLines") {
					continue
				}

				msg := AnalyzeText(line)
				b.WriteString(fmt.Sprintf("Строка %d:\n", lineNum+1))
				b.WriteString(msg)
				b.WriteString("\n\n")
			}

			out := b.String()
			if len(lines) == 0 || (len(lines) == 1 && strings.TrimSpace(lines[0]) == "") {
				out = "Нет кода для анализа."
			}
			if out == "" {
				out = "Нет строк с writeLines для анализа."
			}
			SetResultText(resultArea, out)
		}),
		makeIconButton("Help", loadIcon("help.png"), func() { ShowHelp(win) }),
		makeIconButton("About", loadIcon("info.png"), func() { ShowAbout(win) }),
	)

	return container.NewHBox(leftButtons, layout.NewSpacer(), rightButtons)
}
