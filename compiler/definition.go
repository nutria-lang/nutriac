package compiler

import (
	"io"
	"path/filepath"
	"strings"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// Definition is the declaration and the exact source used to find it.
type Definition struct {
	File   string
	Range  token.Span
	Source string
}

type definitionQuery struct {
	file     string
	at       token.Point
	target   token.Pos
	name     string
	function *ast.Function
	useRange token.Span
}

// FindDefinition resolves a source position against the entry package and
// its current local imports. file is the canonical absolute source name, and
// at uses the parser's one-based rune coordinates. Nothing is executed.
func FindDefinition(entry string, overlay map[string]string, file string, at token.Point) *Definition {
	query, sources := resolveDefinition(entry, overlay, file, at)
	if query != nil {
		if src, ok := sources[query.target.File]; ok && query.name != "" {
			return &Definition{query.target.File, token.WordSpan(query.target, query.name), src}
		}
	}
	return nil
}

// FunctionHover describes a resolved Nutria function and the origin token to
// which the signature applies. Builtins and dynamic members have no signature.
type FunctionHover struct {
	Signature string
	Range     token.Span
}

// FindFunctionHover uses the same current-source resolution as FindDefinition.
func FindFunctionHover(entry string, overlay map[string]string, file string, at token.Point) *FunctionHover {
	query, _ := resolveDefinition(entry, overlay, file, at)
	if query == nil || query.function == nil {
		return nil
	}
	fn := query.function
	var signature strings.Builder
	signature.WriteString("fun ")
	signature.WriteString(fn.Name.Text)
	signature.WriteByte('(')
	contract := 0
	for i, p := range fn.Params {
		if i > 0 {
			signature.WriteString(", ")
		}
		signature.WriteString(p.Text)
		if contract < len(fn.Contracts) && fn.Contracts[contract].Index == i {
			kind := fn.Contracts[contract].Type.Text
			if !knownContract(kind) {
				return nil
			}
			signature.WriteString(": ")
			signature.WriteString(kind)
			contract++
		}
	}
	signature.WriteByte(')')
	return &FunctionHover{Signature: signature.String(), Range: query.useRange}
}

func resolveDefinition(entry string, overlay map[string]string, file string, at token.Point) (*definitionQuery, map[string]string) {
	if !filepath.IsAbs(file) || at.Line < 1 || at.Column < 1 {
		return nil, nil
	}
	query := &definitionQuery{file: file, at: at}
	state := newCheckState(overlay)
	state.definition = query
	m := machine{check: state}
	m.tryCheck(func() { m.prepare(entry, io.Discard, true) })
	if state.halted {
		return nil, nil
	}
	return query, m.sources
}

func (q *definitionQuery) link(use token.Pos, name string, declaration token.Pos, fn *ast.Function) {
	if declaration.File == "" || use.File != q.file || int32(use.Line) != q.at.Line {
		return
	}
	word := token.WordSpan(use, name)
	if q.at.Column >= word[1] && q.at.Column < word[3] {
		q.target, q.name, q.function, q.useRange = declaration, name, fn, word
	}
}
