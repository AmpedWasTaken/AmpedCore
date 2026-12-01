package module

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/AmpedWasTaken/AmpedCore/pkg/plugin"
)

type Descriptor = plugin.Descriptor
type Result = plugin.Result
type Module = plugin.Module

type registered struct {
	module Module
	descriptor Descriptor
}

type Registry struct {
	mu sync.RWMutex
	modules map[string]registered
}

func NewRegistry() *Registry {
	return &Registry{modules: make(map[string]registered)}
}

func (r *Registry) Register(m Module) error {
	if m == nil {
		return fmt.Errorf("nil module")
	}
	d := m.Describe()
	if d.ID == "" || d.Name == "" {
		return fmt.Errorf("module ID and name are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.modules[d.ID]; ok {
		return fmt.Errorf("duplicate module %q", d.ID)
	}
	r.modules[d.ID] = registered{module: m, descriptor: d}
	return nil
}

func (r *Registry) List() []Descriptor {
	r.mu.RLock()
	result := make([]Descriptor, 0, len(r.modules))
	for _, m := range r.modules {
		result = append(result, m.descriptor)
	}
	r.mu.RUnlock()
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
	return m.module.Run(ctx)
}
