package jobs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBoundedQueueAndCancellation(t *testing.T) {
	s, err := New(1, 1)
	if err != nil { t.Fatal(err) }
	defer s.Close()
	started := make(chan struct{})
	a, err := s.Submit(context.Background(), "first", time.Minute, func(ctx context.Context) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	})
	if err != nil { t.Fatal(err) }
	<-started
	b, err := s.Submit(context.Background(), "second", time.Minute, func(context.Context) (string, error) {
		return "ok", nil
	})
	if err != nil { t.Fatal(err) }
	if _, err := s.Submit(context.Background(), "third", time.Minute, func(context.Context) (string, error) {
		return "", nil
	}); !errors.Is(err, ErrFull) { t.Fatalf("want full, got %v", err) }
	a.Cancel()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first, err := a.Wait(ctx)
	if err != nil || first.State != Cancelled { t.Fatalf("%+v %v", first, err) }
	second, err := b.Wait(ctx)
	if err != nil || second.State != Done || second.Summary != "ok" { t.Fatalf("%+v %v", second, err) }
}

func TestTimeoutAndPanic(t *testing.T) {
	s, err := New(1, 2)
	if err != nil { t.Fatal(err) }
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, task := range []Task{
		func(ctx context.Context) (string, error) { <-ctx.Done(); return "", ctx.Err() },
		func(context.Context) (string, error) { panic("not exposed") },
	} {
		h, err := s.Submit(ctx, "failure", 10*time.Millisecond, task)
		if err != nil { t.Fatal(err) }
		v, err := h.Wait(ctx)
		if err != nil || v.State != Failed || v.Error == "" { t.Fatalf("%+v %v", v, err) }
	}
}
