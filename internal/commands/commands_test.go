package commands

import (
	"testing"

	"github.com/AmpedWasTaken/AmpedCore/internal/module"
)

func TestSearch(t *testing.T){
	r:=Search("SAVED hist")
	if len(r)!=1 || r[0].Action!="nav.history"{t.Fatalf("%+v",r)}
	if len(Search("bash -c"))!=0{t.Fatal("unexpected command")}
	m:=FilterModules([]module.Descriptor{{ID:"core/doctor",Name:"Doctor",Description:"Local runtime"}},"doctor runtime")
	if len(m)!=1{t.Fatal("missing module")}
}

func TestHistoryBound(t *testing.T){
	h:=NewHistory(2)
	h.Add("home");h.Add("jobs");h.Add("plugins");h.Add("plugins")
	if h.Previous("")!="plugins" || h.Previous("")!="jobs" || h.Previous("")!="jobs"{t.Fatal("history order or limit wrong")}
}
