// Code generated from WriteLines.g4 by ANTLR 4.13.1. DO NOT EDIT.

package parser // WriteLines

import "github.com/antlr4-go/antlr/v4"

// WriteLinesListener is a complete listener for a parse tree produced by WriteLinesParser.
type WriteLinesListener interface {
	antlr.ParseTreeListener

	// EnterStart is called when entering the start production.
	EnterStart(c *StartContext)

	// EnterArgs is called when entering the args production.
	EnterArgs(c *ArgsContext)

	// EnterArg is called when entering the arg production.
	EnterArg(c *ArgContext)

	// EnterVector is called when entering the vector production.
	EnterVector(c *VectorContext)

	// EnterVectorElements is called when entering the vectorElements production.
	EnterVectorElements(c *VectorElementsContext)

	// EnterNamedArg is called when entering the namedArg production.
	EnterNamedArg(c *NamedArgContext)

	// EnterArgValue is called when entering the argValue production.
	EnterArgValue(c *ArgValueContext)

	// ExitStart is called when exiting the start production.
	ExitStart(c *StartContext)

	// ExitArgs is called when exiting the args production.
	ExitArgs(c *ArgsContext)

	// ExitArg is called when exiting the arg production.
	ExitArg(c *ArgContext)

	// ExitVector is called when exiting the vector production.
	ExitVector(c *VectorContext)

	// ExitVectorElements is called when exiting the vectorElements production.
	ExitVectorElements(c *VectorElementsContext)

	// ExitNamedArg is called when exiting the namedArg production.
	ExitNamedArg(c *NamedArgContext)

	// ExitArgValue is called when exiting the argValue production.
	ExitArgValue(c *ArgValueContext)
}
