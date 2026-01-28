package ui

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func (e *ErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, ex antlr.RecognitionException) {
	errorMsg := fmt.Sprintf("Строка %d:%d - %s", line, column, msg)
	e.Errors = append(e.Errors, errorMsg)
}

func NewErrorListener() *ErrorListener {
	return &ErrorListener{Errors: make([]string, 0)}
}
