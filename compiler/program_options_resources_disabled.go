//go:build nutria_experimental_prepared_program && !nutria_experimental_resources

package compiler

// CompileOptions contains only source and declarations, never run authority.
type CompileOptions struct {
	Source      string
	HostModules []ProgramHostModule
	// No entries defaults to Main; explicit named-only sources need no Main.
	Entrypoints []string
	// Nil is unrestricted; an empty non-nil allowlist permits pure entries.
	AllowedEffects []string
}

func (CompileOptions) inspectResources() bool { return false }
