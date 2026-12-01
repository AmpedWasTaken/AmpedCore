// Package module defines the built-in module contract.
package module

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

type Descriptor struct {
	ID string
	Name string
	Description string
}

type Result struct {
	Summary string
}

type Module interface {
	Describe() Descriptor
	Run(context.Context) (Result, error)
}

type Registry struct {
	mu sync.RWMutex
	modules map[string]Module
}

func NewRegistry() *Registry {
	return &Registry{modules: make(map[string]Module)}
}

func (r *Registry) Register(m Module) error {
	if m == nil {
		return fmt.Errorf("nil module")
	}
	id := m.Describe().ID
	if id == "" {
		return fmt.Errorf("empty module ID")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.modules[id]; ok {
		return fmt.Errorf("duplicate module %q", id)
	}
	r.modules[id] = m
	return nil
}

func (r *Registry) List() []Descriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Descriptor, 0, len(r.modules))
	for _, m := range r.modules {
		result = append(result, m.Describe())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (r *Registry) Run(ctx context.Context, id string) (Result, error) {
	r.mu.RLock()
	m, ok := r.modules[id]
	r.mu.RUnlock()
	if !ok {
		return Result{}, fmt.Errorf("unknown module %q", id)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return m.Run(ctx)
}
