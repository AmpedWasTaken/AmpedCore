package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
	"github.com/AmpedWasTaken/AmpedCore/internal/store"
)

func plugins(ctx context.Context,args []string)error{
	if args[0]=="plugins"{args=[]string{"plugin","list"}}
	if len(args)<2{return fmt.Errorf("usage: amped plugin list|check|install|update|show|remove")}
	action:=args[1]
	var m pluginmeta.Manifest
	switch action{
	case "check","install","update":
		if len(args)!=3{return fmt.Errorf("usage: amped plugin %s <plugin.scl>",action)}
		var err error
		m,err=pluginmeta.Load(args[2])
		if err!=nil{return err}
		if action=="check"{fmt.Printf("Valid plugin: %s %s (API %d)\n",m.ID,m.Version,m.APIVersion);return nil}
	case "list":
		if len(args)!=2{return fmt.Errorf("usage: amped plugin list")}
	case "show","remove":
		if len(args)!=3{return fmt.Errorf("usage: amped plugin %s <id>",action)}
	default:return fmt.Errorf("unknown plugin command %q",action)
	}
	s,err:=store.OpenDefault()
	if err!=nil{return err}
	defer s.Close()
	switch action{
	case "install","update":
		if err:=s.InstallPlugin(ctx,m,action=="update");err!=nil{return err}
		fmt.Printf("Registered %s %s (metadata only)\n",m.ID,m.Version)
	case "list":
		list,err:=s.Plugins(ctx,1000)
		if err!=nil{return err}
		for _,p:=range list{fmt.Printf("%-20s %-12s registered\n",p.ID,p.Version)}
	case "show":
		m,err:=s.Plugin(ctx,args[2])
		if err!=nil{return err}
		enc:=json.NewEncoder(os.Stdout)
		enc.SetIndent("","  ")
		return enc.Encode(m)
	case "remove":
		if err:=s.RemovePlugin(ctx,args[2]);err!=nil{return err}
		fmt.Println("Plugin metadata removed.")
	}
	return nil
}
