package lsp

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/compiler"
	"github.com/nutria-lang/nutriac/token"
)

type location struct {
	URI   string `json:"uri"`
	Range span   `json:"range"`
}

func (s *server) definition(msg request) error {
	var args struct {
		TextDocument document  `json:"textDocument"`
		Position     *position `json:"position"`
	}
	if err := json.Unmarshal(msg.Params, &args); err != nil || args.Position == nil || args.TextDocument.URI == "" {
		return s.rpcError(msg.ID, -32602, "invalid definition parameters")
	}
	var result *location
	if s.ready && !s.stopped && !s.capacityExceeded {
		result = s.findDefinition(args.TextDocument.URI, *args.Position)
	}
	return write(s.out, map[string]any{"id": msg.ID, "result": result})
}

func (s *server) findDefinition(uri string, pos position) *location {
	entry, path, _, at, ok := s.symbolOrigin(uri, pos)
	if !ok {
		return nil
	}
	target := compiler.FindDefinition(entry, s.sourceOverlay(), path, at)
	if target == nil || !s.allowed(target.File) {
		return nil
	}
	r := target.Range
	a, b := token.Point{Line: r[0], Column: r[1]}, token.Point{Line: r[2], Column: r[3]}
	targetURI := pathURI(target.File)
	if buffer, ok := s.docs[target.File]; ok {
		targetURI = buffer.URI
	}
	return &location{targetURI, span{utf16Position(target.Source, a), utf16Position(target.Source, b)}}
}

// symbolOrigin requires a current open document for all symbol queries.
func (s *server) symbolOrigin(uri string, pos position) (entry, path string, doc document, at token.Point, ok bool) {
	path, ok = uriPath(uri)
	if !ok || !s.allowed(path) || !nutriaSource(path) {
		return "", "", document{}, token.Point{}, false
	}
	doc, open := s.docs[path]
	if !open {
		return "", "", document{}, token.Point{}, false
	}
	at, ok = sourcePoint(doc.Text, pos)
	if !ok {
		return "", "", document{}, token.Point{}, false
	}
	entry = s.entry(path)
	if entry == "" {
		return "", "", document{}, token.Point{}, false
	}
	return entry, path, doc, at, true
}

// sourcePoint maps an LSP position to the lexer's one-based rune coordinates.
// Reject a position inside a surrogate pair, before source (BOM), or past EOL.
func sourcePoint(src string, p position) (token.Point, bool) {
	if p.Line < 0 || p.Character < 0 {
		return token.Point{}, false
	}
	src = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\r", "\n")
	for i := 0; i < p.Line; i++ {
		_, rest, found := strings.Cut(src, "\n")
		if !found {
			return token.Point{}, false
		}
		src = rest
	}
	line, _, _ := strings.Cut(src, "\n")
	utf16 := p.Character
	if p.Line == 0 && strings.HasPrefix(line, "\ufeff") {
		line = strings.TrimPrefix(line, "\ufeff")
		utf16--
	}
	col := int32(1)
	for utf16 > 0 && line != "" {
		r, size := utf8.DecodeRuneInString(line)
		utf16--
		if r > 0xffff {
			utf16--
		}
		col++
		line = line[size:]
	}
	return token.Point{Line: int32(p.Line + 1), Column: col}, utf16 == 0
}
