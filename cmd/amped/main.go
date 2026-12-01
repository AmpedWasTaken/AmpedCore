package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
	"github.com/AmpedWasTaken/AmpedCore/internal/store"
	"github.com/AmpedWasTaken/AmpedCore/internal/ui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(),os.Interrupt)
	defer stop()
	if err := run(ctx,os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr,"amped:",err)
		os.Exit(1)
	}
}

func run(ctx context.Context,args []string) error {
	reg:=module.NewRegistry()
	if err:=reg.Register(module.Doctor{});err!=nil{return err}
	if len(args)==0 {args=[]string{"tui"}}
	switch args[0] {
	case "help","--help","-h":
		fmt.Println("amped tui | modules | run <module> [--project <name>] | project check|add <file.scl> | projects | results <project> | plugin check <plugin.scl>")
		return nil
	case "modules":
		for _,m:=range reg.List(){fmt.Printf("%-20s %s\n",m.ID,m.Description)}
		return nil
	case "plugin":
		if len(args)!=3 || args[1]!="check" {return fmt.Errorf("usage: amped plugin check <plugin.scl>")}
		m,err:=pluginmeta.Load(args[2])
		if err!=nil{return err}
		fmt.Printf("Valid plugin: %s %s (API %d)\n",m.ID,m.Version,m.APIVersion)
		return nil
	case "project":
		if len(args)!=3 || (args[1]!="check" && args[1]!="add"){return fmt.Errorf("usage: amped project check|add <file.scl>")}
		cfg,err:=project.Load(args[2])
		if err!=nil{return err}
		if args[1]=="add" {
			s,err:=store.OpenDefault()
			if err!=nil{return err}
			defer s.Close()
			if err:=s.SaveProject(ctx,cfg);err!=nil{return err}
		}
		fmt.Printf("Project: %s (%d workers, %ds timeout)\n",cfg.Name,cfg.Workers,cfg.TimeoutSeconds)
		return nil
	case "tui":
		s,err:=store.OpenDefault()
		if err!=nil{return err}
		defer s.Close()
		return ui.Run(reg,s)
	case "projects","results","run":
		return workspace(ctx,reg,args)
	default:
		return fmt.Errorf("unknown command %q; run amped help",args[0])
	}
}

func workspace(ctx context.Context,reg *module.Registry,args []string) error {
	if args[0]=="run" && len(args)!=2 && (len(args)!=4 || args[2]!="--project"){return fmt.Errorf("usage: amped run <module> [--project <name>]")}
	if args[0]=="results" && len(args)!=2{return fmt.Errorf("usage: amped results <project>")}
	if args[0]=="projects" && len(args)!=1{return fmt.Errorf("usage: amped projects")}
	var s *store.Store
	if args[0]!="run" || len(args)==4 {
		var err error
		s,err=store.OpenDefault()
		if err!=nil{return err}
		defer s.Close()
	}
	switch args[0] {
	case "projects":
		list,err:=s.Projects(ctx,1000)
		if err!=nil{return err}
		for _,p:=range list{fmt.Println(p.Name)}
	case "results":
		if _,err:=s.Project(ctx,args[1]);err!=nil{return err}
		runs,err:=s.Runs(ctx,args[1],1000)
		if err!=nil{return err}
		enc:=json.NewEncoder(os.Stdout)
		enc.SetIndent("","  ")
		return enc.Encode(runs)
	case "run":
		workers,timeout:=1,10
		if s!=nil{
			cfg,err:=s.Project(ctx,args[3])
			if err!=nil{return err}
			workers,timeout=cfg.Workers,cfg.TimeoutSeconds
		}
		q,err:=jobs.New(workers,16)
		if err!=nil{return err}
		defer q.Close()
		h,err:=q.Submit(ctx,args[1],time.Duration(timeout)*time.Second,func(ctx context.Context)(string,error){
			v,err:=reg.Run(ctx,args[1])
			return v.Summary,err
		})
		if err!=nil{return err}
		run,err:=h.Wait(ctx)
		if err!=nil{
			h.Cancel()
			return err
		}
		if s!=nil{
			if err:=s.SaveRun(ctx,args[3],run);err!=nil{return err}
		}
		if run.State!=jobs.Done{return fmt.Errorf("%s: %s",run.State,run.Error)}
		fmt.Println(run.Summary)
	}
	return nil
}
