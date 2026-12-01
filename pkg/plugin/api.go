// Package plugin is the versioned API for trusted, compiled-in extensions.
package plugin

import "context"

const APIVersion = 1

type Descriptor struct {
	ID string
	Name string
	Description string
}

type Result struct {
	Summary string
}

// Module implementations must honor context cancellation. The host owns
// scheduling, storage and UI actions. This interface is not a sandbox.
type Module interface {
	Describe() Descriptor
	Run(context.Context) (Result, error)
}
