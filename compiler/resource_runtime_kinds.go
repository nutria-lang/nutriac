package compiler

// Private indices shared by the compile-time guarded runtime hooks. These
// are logical resource channels, not sizes of Go representations.
const (
	runtimeResourceList = iota
	runtimeResourceDict
	runtimeResourceSet
	runtimeResourceExternal
)
