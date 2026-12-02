package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
)

func TestPluginCatalog(t *testing.T){
	s,err:=Open(filepath.Join(t.TempDir(),"workspace.db"))
	if err!=nil{t.Fatal(err)}
	defer s.Close()
	ctx:=context.Background()
	m:=pluginmeta.Manifest{ID:"doctor",Name:"Doctor",Version:"0.1.0",APIVersion:1,Timeout:10}
	if err:=s.InstallPlugin(ctx,m,false);err!=nil{t.Fatal(err)}
	if err:=s.InstallPlugin(ctx,m,false);err==nil{t.Fatal("duplicate install accepted")}
	if err:=s.InstallPlugin(ctx,m,true);err==nil{t.Fatal("same version update accepted")}
	m.Version="0.2.0"
	if err:=s.InstallPlugin(ctx,m,true);err!=nil{t.Fatal(err)}
	got,err:=s.Plugin(ctx,m.ID)
	if err!=nil || got!=m{t.Fatalf("%+v %v",got,err)}
	list,err:=s.Plugins(ctx,10)
	if err!=nil || len(list)!=1{t.Fatalf("%+v %v",list,err)}
	m.ID="../bad"
	if err:=s.InstallPlugin(ctx,m,false);err==nil{t.Fatal("invalid ID accepted")}
	if err:=s.RemovePlugin(ctx,"doctor");err!=nil{t.Fatal(err)}
	if err:=s.RemovePlugin(ctx,"doctor");err==nil{t.Fatal("missing plugin accepted")}
}
