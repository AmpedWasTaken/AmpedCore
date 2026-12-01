package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
)

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(),"workspace.db")
	s, err := Open(path)
	if err != nil { t.Fatal(err) }
	ctx := context.Background()
	cfg := project.Config{Name:"lab",Target:"http://localhost:8080",Workers:2,TimeoutSeconds:10}
	if err := s.SaveProject(ctx,cfg); err != nil { t.Fatal(err) }
	if err := s.SaveRun(ctx,"lab",jobs.Snapshot{State:jobs.Done,Created:time.Now(),Summary:"ok"}); err != nil { t.Fatal(err) }
	if err := s.SaveRun(ctx,"missing",jobs.Snapshot{State:jobs.Done}); err == nil { t.Fatal("missing project accepted") }
	if err := s.Close(); err != nil { t.Fatal(err) }
	s,err=Open(path)
	if err != nil { t.Fatal(err) }
	defer s.Close()
	got,err:=s.Project(ctx,"lab")
	if err != nil || got != cfg { t.Fatalf("%+v %v",got,err) }
	runs,err:=s.Runs(ctx,"lab",10)
	if err != nil || len(runs)!=1 || runs[0].Summary!="ok" { t.Fatalf("%+v %v",runs,err) }
}
