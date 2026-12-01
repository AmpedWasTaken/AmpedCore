// Package workspace coordinates local modules, project history and jobs.
package workspace

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
)

type History interface {
	SaveRun(context.Context, string, jobs.Snapshot) error
}

type Run struct {
	Project string
	Job jobs.Handle
}

type Service struct {
	reg *module.Registry
	history History
	queue *jobs.Scheduler
	mu sync.Mutex
	closed bool
	runs []Run
	pending map[uint64]bool
	errors map[uint64]string
}

func New(reg *module.Registry, history History, workers int) (*Service, error) {
	if reg == nil { return nil, fmt.Errorf("module registry is required") }
	q, err := jobs.New(workers, 32)
	if err != nil { return nil, err }
	return &Service{reg:reg, history:history, queue:q, pending:make(map[uint64]bool), errors:make(map[uint64]string)}, nil
}

func (s *Service) Changes() <-chan struct{} { return s.queue.Changes() }

func (s *Service) Submit(ctx context.Context, cfg project.Config, id string) (Run,error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed { return Run{},jobs.ErrClosed }
	known:=false
	for _,m:=range s.reg.List(){if m.ID==id{known=true;break}}
	if !known{return Run{},fmt.Errorf("unknown local module %q",id)}
	if len(s.runs)>=32 {
		remove:=-1
		for i,r:=range s.runs{
			snap:=r.Job.Snapshot()
			if terminal(snap.State) && !s.pending[snap.ID]{remove=i;break}
		}
		if remove<0{return Run{},fmt.Errorf("session history is full")}
		delete(s.errors,s.runs[remove].Job.Snapshot().ID)
		copy(s.runs[remove:],s.runs[remove+1:])
		s.runs[len(s.runs)-1]=Run{}
		s.runs=s.runs[:len(s.runs)-1]
	}
	timeout:=cfg.TimeoutSeconds
	if timeout==0{timeout=10}
	if timeout<1 || timeout>60{return Run{},fmt.Errorf("invalid job timeout")}
	h,err:=s.queue.Submit(ctx,id,time.Duration(timeout)*time.Second,func(ctx context.Context)(string,error){
		result,err:=s.reg.Run(ctx,id)
		return result.Summary,err
	})
	if err!=nil{return Run{},err}
	r:=Run{Project:cfg.Name,Job:h}
	s.runs=append(s.runs,r)
	if cfg.Name!="" && s.history!=nil{s.pending[h.Snapshot().ID]=true}
	return r,nil
}

func terminal(state jobs.State)bool{
	return state==jobs.Done || state==jobs.Failed || state==jobs.Cancelled
}

func (s *Service) Runs() []Run{
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Run(nil),s.runs...)
}

// Flush records completed jobs exactly once after a successful insert.
// Calls are serialized, and failures remain pending for explicit retry.
func (s *Service) Flush(ctx context.Context)error{
	s.mu.Lock()
	defer s.mu.Unlock()
	var first error
	for _,r:=range s.runs{
		snap:=r.Job.Snapshot()
		if !s.pending[snap.ID] || !terminal(snap.State){continue}
		if err:=s.history.SaveRun(ctx,r.Project,snap);err!=nil{
			s.errors[snap.ID]="could not save run"
			if first==nil{first=err}
			continue
		}
		delete(s.pending,snap.ID)
		delete(s.errors,snap.ID)
	}
	return first
}

func (s *Service) Close()error{
	s.mu.Lock()
	s.closed=true
	s.mu.Unlock()
	s.queue.Close()
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	return s.Flush(ctx)
}
