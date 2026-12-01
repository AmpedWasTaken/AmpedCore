package module

import (
	"context"
	"fmt"
	"runtime"
)

type Doctor struct{}

func (Doctor) Describe() Descriptor {
	return Descriptor{ID: "core/doctor", Name: "Runtime doctor", Description: "Inspect the local runtime without network access"}
}

func (Doctor) Run(ctx context.Context) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return Result{Summary: fmt.Sprintf("%s/%s | %s | logical CPUs: %d", runtime.GOOS, runtime.GOARCH, runtime.Version(), runtime.NumCPU())}, nil
}
