//go:build js || wasip1

package compiler

import (
	"errors"

	"github.com/nutria-lang/nutriac/token"
)

type networkPolicy struct{}

func parseNetworkPolicy(grants []string) (networkPolicy, error) {
	if len(grants) != 0 {
		return networkPolicy{}, errors.New("network grants are unavailable in WebAssembly")
	}
	return networkPolicy{}, nil
}

// Keep the API visible for portable source and static checks, but never link
// a transport into the offline WebAssembly interpreter.
func (m *machine) requestJSON(at token.Pos, _ string) any {
	networkDenied(at, "http.TryGetJSON: live network access is unavailable in WebAssembly")
	return nil
}
