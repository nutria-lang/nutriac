package compiler

import (
	"io"
	"path/filepath"

	"github.com/nutria-lang/nutriac/token"
)

// Definition is the declaration and the exact source used to find it.
type Definition struct {
	File   string
	Range  token.Span
	Source string
}

type definitionQuery struct {
	file   string
	at     token.Point
	target token.Pos
	name   string
}

// FindDefinition resolves a source position against the entry package and
// its current local imports. file is the canonical absolute source name, and
// at uses the parser's one-based rune coordinates. Nothing is executed.
func FindDefinition(entry string, overlay map[string]string, file string, at token.Point) *Definition {
	if !filepath.IsAbs(file) || at.Line < 1 || at.Column < 1 {
		return nil
	}
	query := &definitionQuery{file: file, at: at}
	state := newCheckState(overlay)
	state.definition = query
	m := machine{check: state}
	m.tryCheck(func() { m.prepare(entry, io.Discard, true) })
	if state.halted {
		return nil
	}
	if src, ok := m.sources[query.target.File]; ok && query.name != "" {
		return &Definition{query.target.File, token.WordSpan(query.target, query.name), src}
	}
	return nil
}

func (q *definitionQuery) link(use token.Pos, name string, declaration token.Pos) {
	if declaration.File == "" || use.File != q.file || int32(use.Line) != q.at.Line {
		return
	}
	word := token.WordSpan(use, name)
	if q.at.Column >= word[1] && q.at.Column < word[3] {
		q.target, q.name = declaration, name
	}
}
