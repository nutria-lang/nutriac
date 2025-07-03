package compiler

import (
	"github.com/nutria-lang/nutriac/lexer"
	"github.com/nutria-lang/nutriac/parser"
)

// Parse parses a source file into an AST Program structure.
func Parse(filename, src string) (interface{}, error) {
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.ParseProgram()
	return prog, nil
}
