// Package lsp provides Nutria's diagnostics, navigation, and formatting stdio language server.
package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxMessage = 16 << 20

type request struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}

func read(r *bufio.Reader) (request, error) {
	var msg request
	size := -1
	for i := 0; i < 16; i++ {
		header, err := r.ReadSlice('\n')
		if err != nil {
			return msg, err
		}
		line := strings.TrimRight(string(header), "\r\n")
		if line == "" {
			if size < 0 || size > maxMessage {
				return msg, fmt.Errorf("invalid Content-Length")
			}
			body := make([]byte, size)
			if _, err := io.ReadFull(r, body); err != nil {
				return msg, err
			}
			return msg, json.Unmarshal(body, &msg)
		}
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(name, "Content-Length") {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil || size != -1 || n < 0 {
				return msg, fmt.Errorf("invalid Content-Length")
			}
			size = n
		}
	}
	return msg, fmt.Errorf("too many message headers")
}

func write(w io.Writer, v map[string]any) error {
	v["jsonrpc"] = "2.0"
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	_, err = w.Write(body)
	return err
}
