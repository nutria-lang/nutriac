//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime

package nutria

import "github.com/nutria-lang/nutriac/compiler"

type ResourceLimits = compiler.ResourceLimits
type ResourceUsage = compiler.ResourceUsage
type ResourceOperationUsage = compiler.ResourceOperationUsage
type ResourceRejection = compiler.ResourceRejection
type ResourceRunResult = compiler.ResourceRunResult

const MaxResourceCounter = compiler.MaxResourceCounter
