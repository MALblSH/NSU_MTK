package ui

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateTextAreas() (*widget.Entry, *widget.RichText, *widget.Label) {
	lineNumbers := widget.NewLabel("1")
	lineNumbers.Wrapping = fyne.TextWrapOff
	lineNumbers.Alignment = fyne.TextAlignTrailing
	lineNumbers.TextStyle.Monospace = true

	editArea := widget.NewMultiLineEntry()
	editArea.SetPlaceHolder("Введите текст здесь...")

	editArea.OnChanged = func(_ string) {
		updateLineNumbers(editArea, lineNumbers)
	}

	resultArea := NewMonoOutput()

	return editArea, resultArea, lineNumbers
}

func CreateMainLayout(menu *fyne.MainMenu, toolbar fyne.CanvasObject, edit fyne.CanvasObject, result fyne.CanvasObject) fyne.CanvasObject {
	split := container.NewVSplit(edit, result)
	split.Offset = 0.7
	return container.NewBorder(toolbar, nil, nil, nil, split)
}

func updateLineNumbers(editArea *widget.Entry, lineNumbers *widget.Label) {
	lines := strings.Count(editArea.Text, "\n") + 1
	var b strings.Builder
	for i := 1; i <= lines; i++ {
		b.WriteString(strconv.Itoa(i))
		b.WriteByte('\n')
	}
	lineNumbers.SetText(b.String())
}

func NewMonoOutput() *widget.RichText {
	seg := &widget.TextSegment{Text: ""}
	seg.Style = widget.RichTextStyle{TextStyle: fyne.TextStyle{Monospace: true}}
	rt := widget.NewRichText(seg)
	rt.Wrapping = fyne.TextWrapOff
	return rt
}

func SetResultText(rt *widget.RichText, s string) {
	seg := &widget.TextSegment{Text: s}
	seg.Style = widget.RichTextStyle{TextStyle: fyne.TextStyle{Monospace: true}}
	rt.Segments = []widget.RichTextSegment{seg}
	rt.Refresh()
}
