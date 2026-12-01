package module

import (
	"context"
	"errors"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Doctor{}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Doctor{}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if len(r.List()) != 1 {
		t.Fatal("unexpected list")
	}
	if _, err := r.Run(context.Background(), "core/doctor"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Run(ctx, "core/doctor"); !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := r.Run(context.Background(), "missing"); err == nil {
		t.Fatal("unknown module accepted")
	}
}
