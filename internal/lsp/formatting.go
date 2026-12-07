package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/nutria-lang/nutriac/internal/formatter"
	"github.com/nutria-lang/nutriac/token"
)

type textEdit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

func (s *server) formatting(msg request) error {
	if !s.ready || s.stopped {
		return s.rpcError(msg.ID, -32600, "Nutria language server is not running")
	}
	var args struct {
		TextDocument struct{ URI string } `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &args); err != nil {
		return s.rpcError(msg.ID, -32602, "invalid formatting parameters")
	}
	path, ok := uriPath(args.TextDocument.URI)
	if !ok || !s.allowed(path) || !nutriaSource(path) {
		return s.rpcError(msg.ID, -32602, "formatting requires a Nutria file in the workspace")
	}
	doc, ok := s.docs[path]
	if !ok {
		// Closed or untracked buffers have no current text. Don't fall back to disk.
		return s.rpcError(msg.ID, -32803, "formatting requires an open Nutria buffer")
	}
	if doc.overLimit {
		return s.rpcError(msg.ID, -32803, "Nutria buffer exceeds the open-source size limit; no edits made")
	}
	// The shared formatter parses this snapshot only. Formatting options do not
	// override Nutria's canonical style, and we never load imports or run code.
	result, err := formatter.Format(path, doc.Text)
	if err != nil {
		var d *token.Diagnostic
		message := err.Error()
		if errors.As(err, &d) {
			message = d.Message
			if d.At.Line > 0 {
				message = fmt.Sprintf("line %d, column %d: %s", d.At.Line, d.At.Column, message)
			}
		}
		return s.rpcError(msg.ID, -32803, "Nutria could not format: "+message)
	}
	edits := []textEdit{}
	if result != doc.Text {
		edits = append(edits, textEdit{Range: span{End: documentEnd(doc.Text)}, NewText: result})
	}
	return write(s.out, map[string]any{"id": msg.ID, "result": edits})
}

func documentEnd(source string) position {
	// Both CRLF and lone CR occupy one line break in LSP coordinates.
	source = strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
	return position{
		Line:      strings.Count(source, "\n"),
		Character: utf16Length(source[strings.LastIndexByte(source, '\n')+1:]),
	}
}
