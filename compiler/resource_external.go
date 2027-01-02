//go:build nutria_experimental_resources || (nutria_experimental_prepared_program && nutria_experimental_resource_runtime)

package compiler

import "strings"

// Count an attempted guest-level external operation once per invocation.
// Stream consumption is not another guest-call attempt; WordCounts is
// itself a consuming native operation. Backend-specific syscalls are out of scope.
func resourceExternalNative(name string) (bool, bool) {
	if name == "text.WordCounts" || strings.HasPrefix(name, "workspace.") {
		return true, true
	}
	fx, known := nativeEffect(name)
	const external = effectStdout | effectStdin | effectRead | effectCreate | effectNetwork | effectEnv | effectClock | effectEntropy | effectArgs
	return fx&external != 0, known
}
