package workspace

import (
	"context"
	"testing"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
)

type memoryHistory struct{ records []jobs.Snapshot; names []string }
func (m *memoryHistory) SaveRun(_ context.Context,name string,s jobs.Snapshot)error{
	m.records=append(m.records,s)
	m.names=append(m.names,name)
	return nil
}

func TestProjectSnapshotAndFlush(t *testing.T){
	reg:=module.NewRegistry()
	if err:=reg.Register(module.Doctor{});err!=nil{t.Fatal(err)}
	history:=&memoryHistory{}
	s,err:=New(reg,history,1)
	if err!=nil{t.Fatal(err)}
	defer s.Close()
	ctx,cancel:=context.WithTimeout(context.Background(),time.Second)
	defer cancel()
	cfg:=project.Config{Name:"alpha",TimeoutSeconds:10}
	r,err:=s.Submit(ctx,cfg,"core/doctor")
	if err!=nil{t.Fatal(err)}
	cfg.Name="beta"
	if _,err:=r.Job.Wait(ctx);err!=nil{t.Fatal(err)}
	for i:=0;i<2;i++{if err:=s.Flush(ctx);err!=nil{t.Fatal(err)}}
	if len(history.records)!=1 || history.names[0]!="alpha"{t.Fatalf("unexpected history: %+v",history)}
	if _,err:=s.Submit(ctx,cfg,"missing");err==nil{t.Fatal("unknown module accepted")}
}
