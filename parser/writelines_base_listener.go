// Code generated from WriteLines.g4 by ANTLR 4.13.1. DO NOT EDIT.

package parser // WriteLines

import "github.com/antlr4-go/antlr/v4"

// BaseWriteLinesListener is a complete listener for a parse tree produced by WriteLinesParser.
type BaseWriteLinesListener struct{}

var _ WriteLinesListener = &BaseWriteLinesListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseWriteLinesListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseWriteLinesListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseWriteLinesListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseWriteLinesListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterStart is called when production start is entered.
func (s *BaseWriteLinesListener) EnterStart(ctx *StartContext) {}

// ExitStart is called when production start is exited.
func (s *BaseWriteLinesListener) ExitStart(ctx *StartContext) {}

// EnterArgs is called when production args is entered.
func (s *BaseWriteLinesListener) EnterArgs(ctx *ArgsContext) {}

// ExitArgs is called when production args is exited.
func (s *BaseWriteLinesListener) ExitArgs(ctx *ArgsContext) {}

// EnterArg is called when production arg is entered.
func (s *BaseWriteLinesListener) EnterArg(ctx *ArgContext) {}

// ExitArg is called when production arg is exited.
func (s *BaseWriteLinesListener) ExitArg(ctx *ArgContext) {}

// EnterVector is called when production vector is entered.
func (s *BaseWriteLinesListener) EnterVector(ctx *VectorContext) {}

// ExitVector is called when production vector is exited.
func (s *BaseWriteLinesListener) ExitVector(ctx *VectorContext) {}

// EnterVectorElements is called when production vectorElements is entered.
func (s *BaseWriteLinesListener) EnterVectorElements(ctx *VectorElementsContext) {}

// ExitVectorElements is called when production vectorElements is exited.
func (s *BaseWriteLinesListener) ExitVectorElements(ctx *VectorElementsContext) {}

// EnterNamedArg is called when production namedArg is entered.
func (s *BaseWriteLinesListener) EnterNamedArg(ctx *NamedArgContext) {}

// ExitNamedArg is called when production namedArg is exited.
func (s *BaseWriteLinesListener) ExitNamedArg(ctx *NamedArgContext) {}

// EnterArgValue is called when production argValue is entered.
func (s *BaseWriteLinesListener) EnterArgValue(ctx *ArgValueContext) {}

// ExitArgValue is called when production argValue is exited.
func (s *BaseWriteLinesListener) ExitArgValue(ctx *ArgValueContext) {}
