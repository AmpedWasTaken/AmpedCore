package main

import (
	"context"
	"encoding/json"
	"fmt"
	"flag"
	"os"
	"os/signal"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/report"
	"github.com/AmpedWasTaken/AmpedCore/internal/httpcheck"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
	"github.com/AmpedWasTaken/AmpedCore/internal/store"
	"github.com/AmpedWasTaken/AmpedCore/internal/ui"
	"github.com/AmpedWasTaken/AmpedCore/internal/workspace"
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
		fmt.Println("amped tui | modules | run <module> [--project <name>] [--authorized] | project check|add <file.scl> | projects | results <project> | report <project> --format json|html|markdown | plugin check <plugin.scl>")
		return nil
	case "modules":
		for _,m:=range reg.List(){fmt.Printf("%-20s %s\n",m.ID,m.Description)}
		fmt.Println("http/headers         Observe security headers on one explicitly configured URL")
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
	case "projects","results","run","report":
		return workspace(ctx,reg,args)
	default:
		return fmt.Errorf("unknown command %q; run amped help",args[0])
	}
}

func workspace(ctx context.Context,reg *module.Registry,args []string) error {
	if args[0]=="run" && len(args)<2{return fmt.Errorf("usage: amped run <module> [--project <name>] [--authorized]")}
	if args[0]=="results" && len(args)!=2{return fmt.Errorf("usage: amped results <project>")}
	if args[0]=="projects" && len(args)!=1{return fmt.Errorf("usage: amped projects")}
	var projectName string
	var authorized bool
	if args[0]=="run" {
		flags:=flag.NewFlagSet("run",flag.ContinueOnError)
		flags.StringVar(&projectName,"project","","saved project")
		flags.BoolVar(&authorized,"authorized",false,"confirm permission to assess the configured target")
		if err:=flags.Parse(args[2:]);err!=nil{return err}
		if flags.NArg()!=0{return fmt.Errorf("unexpected run arguments")}
	}
	var s *store.Store
	if args[0]!="run" || projectName!="" {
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
	case "report":
		if len(args)<2{return fmt.Errorf("usage: amped report <project> --format json|html|markdown")}
		flags:=flag.NewFlagSet("report",flag.ContinueOnError)
		format:=flags.String("format","json","output format")
		if err:=flags.Parse(args[2:]);err!=nil{return err}
		if flags.NArg()!=0{return fmt.Errorf("unexpected report arguments")}
		if _,err:=s.Project(ctx,args[1]);err!=nil{return err}
		runs,err:=s.Runs(ctx,args[1],1000)
		if err!=nil{return err}
		return report.Write(os.Stdout,*format,args[1],runs)
	case "results":
		if _,err:=s.Project(ctx,args[1]);err!=nil{return err}
		runs,err:=s.Runs(ctx,args[1],1000)
		if err!=nil{return err}
		enc:=json.NewEncoder(os.Stdout)
		enc.SetIndent("","  ")
		return enc.Encode(runs)
	case "run":
		workers,timeout:=1,10
		var target string
		var config project.Config
		if s!=nil{
			cfg,err:=s.Project(ctx,projectName)
			if err!=nil{return err}
			workers,timeout=cfg.Workers,cfg.TimeoutSeconds
			config=cfg
			target=cfg.Target
		}
		if args[1]=="http/headers" && (!authorized || target==""){
			return fmt.Errorf("http/headers requires a saved project and --authorized")
		}
		if args[1]!="http/headers"{
			var history workspace.History
			if s!=nil{history=s}
			service,err:=workspace.New(reg,history,workers)
			if err!=nil{return err}
			r,err:=service.Submit(ctx,config,args[1])
			if err!=nil{_ = service.Close();return err}
			result,waitErr:=r.Job.Wait(ctx)
			closeErr:=service.Close()
			if waitErr!=nil{return waitErr}
			if closeErr!=nil{return closeErr}
			if result.State!=jobs.Done{return fmt.Errorf("%s: %s",result.State,result.Error)}
			fmt.Println(result.Summary)
			return nil
		}
		client:=httpcheck.New()
		defer client.Close()

		q,err:=jobs.New(workers,16)
		if err!=nil{return err}
		defer q.Close()
		h,err:=q.Submit(ctx,args[1],time.Duration(timeout)*time.Second,func(ctx context.Context)(string,error){
			return client.Check(ctx,target)
		})
		if err!=nil{return err}
		run,err:=h.Wait(ctx)
		if err!=nil{
			h.Cancel()
			return err
		}
		if s!=nil{
			if err:=s.SaveRun(ctx,projectName,run);err!=nil{return err}
		}
		if run.State!=jobs.Done{return fmt.Errorf("%s: %s",run.State,run.Error)}
		fmt.Println(run.Summary)
	}
	return nil
}
