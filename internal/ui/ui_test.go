package ui

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/SML"
)

func TestWorkspaceMarkup(t *testing.T){
	v,err:=sml.Parse(markup)
	if err!=nil{t.Fatal(err)}
	for _,width:=range []int{40,80,120}{
		f,err:=v.RenderFrame(map[string]string{"page.title":"Modules","page.select":"yes","select.label":"Run","project.active":"lab"},width)
		if err!=nil{t.Fatal(err)}
		if len(f.Hotspots)==0{t.Fatal("no clickable controls")}
	}
}
func TestDisplay(t *testing.T){
	if strings.Contains(display("hello\x1b[31m"),"\x1b"){t.Fatal("terminal control retained")}
	if len([]rune(display(strings.Repeat("x",1000))))>241{t.Fatal("unbounded output")}
}
