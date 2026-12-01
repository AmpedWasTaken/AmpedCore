// Package jobs provides a bounded, cancellable runtime shared by CLI and TUI.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrFull = errors.New("job queue is full")
	ErrClosed = errors.New("scheduler is closed")
)

type State string

const (
	Queued State = "queued"
	Running State = "running"
	Done State = "done"
	Failed State = "failed"
	Cancelled State = "cancelled"
)

type Snapshot struct {
	ID uint64 `json:"id"`
	Name string `json:"name"`
	State State `json:"state"`
	Created time.Time `json:"created"`
	Started time.Time `json:"started"`
	Finished time.Time `json:"finished"`
	Summary string `json:"summary,omitempty"`
	Error string `json:"error,omitempty"`
}

type Task func(context.Context) (string, error)

type entry struct {
	mu sync.Mutex
	snapshot Snapshot
	ctx context.Context
	cancel context.CancelFunc
	task Task
	timeout time.Duration
	done chan struct{}
}

type Handle struct { e *entry }

func (h Handle) Snapshot() Snapshot {
	h.e.mu.Lock()
	defer h.e.mu.Unlock()
	return h.e.snapshot
}

func (h Handle) Cancel() { h.e.cancel() }

func (h Handle) Wait(ctx context.Context) (Snapshot, error) {
	select {
	case <-h.e.done:
		return h.Snapshot(), nil
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	}
}

type Scheduler struct {
	mu sync.Mutex
	closed bool
	next uint64
	active map[uint64]*entry
	queue chan *entry
	changed chan struct{}
	wg sync.WaitGroup
}

func New(workers, capacity int) (*Scheduler, error) {
	if workers < 1 || workers > 32 || capacity < 1 || capacity > 4096 {
		return nil, fmt.Errorf("invalid scheduler limits")
	}
	s := &Scheduler{
		active: make(map[uint64]*entry),
		queue: make(chan *entry, capacity),
		changed: make(chan struct{}, 1),
	}
	for i := 0; i < workers; i++ {
		s.wg.Add(1)
		go s.worker()
	}
	return s, nil
}

// Changes is a coalesced wake-up signal, not a durable event log.
func (s *Scheduler) Changes() <-chan struct{} { return s.changed }

func (s *Scheduler) notify() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func (s *Scheduler) Submit(parent context.Context, name string, timeout time.Duration, task Task) (Handle, error) {
	if task == nil || name == "" || timeout <= 0 {
		return Handle{}, fmt.Errorf("name, timeout and task are required")
	}
	if err := parent.Err(); err != nil {
		return Handle{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Handle{}, ErrClosed
	}
	ctx, cancel := context.WithCancel(parent)
	s.next++
	e := &entry{
		snapshot: Snapshot{ID: s.next, Name: name, State: Queued, Created: time.Now().UTC()},
		ctx: ctx, cancel: cancel, task: task, timeout: timeout, done: make(chan struct{}),
	}
	select {
	case s.queue <- e:
		s.active[s.next] = e
		s.notify()
		return Handle{e: e}, nil
	default:
		cancel()
		return Handle{}, ErrFull
	}
}

func (s *Scheduler) worker() {
	defer s.wg.Done()
	for e := range s.queue {
		e.mu.Lock()
		if e.ctx.Err() == nil {
			e.snapshot.State = Running
			e.snapshot.Started = time.Now().UTC()
		}
		e.mu.Unlock()
		s.notify()
		ctx, cancel := context.WithTimeout(e.ctx, e.timeout)
		var summary string
		var err error
		if ctx.Err() == nil {
			summary, err = invoke(ctx, e.task)
		}
		contextErr := ctx.Err()
		cancel()
		e.cancel()
		e.mu.Lock()
		switch {
		case errors.Is(contextErr, context.Canceled):
			e.snapshot.State = Cancelled
		case contextErr != nil:
			e.snapshot.State = Failed
			e.snapshot.Error = contextErr.Error()
		case err != nil:
			e.snapshot.State = Failed
			e.snapshot.Error = err.Error()
		default:
			e.snapshot.State = Done
			e.snapshot.Summary = summary
		}
		e.snapshot.Finished = time.Now().UTC()
		e.task = nil
		id := e.snapshot.ID
		e.mu.Unlock()
		s.mu.Lock()
		delete(s.active, id)
		s.mu.Unlock()
		close(e.done)
		s.notify()
	}
}

func invoke(ctx context.Context, task Task) (summary string, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("module panicked")
		}
	}()
	return task(ctx)
}

// Close cancels pending and running jobs and prevents new submissions.
// Tasks must cooperate with cancellation; a Go goroutine is not a sandbox.
func (s *Scheduler) Close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		for _, e := range s.active {
			e.cancel()
		}
		close(s.queue)
	}
	s.mu.Unlock()
	s.wg.Wait()
}
