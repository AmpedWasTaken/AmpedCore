// Package commands contains the allowlisted terminal command palette.
package commands

import (
	"strings"

	"github.com/AmpedWasTaken/AmpedCore/internal/module"
)

type Command struct {
	Name string
	Label string
	Action string
}

var catalog=[]Command{
	{"home","Open dashboard","nav.home"},
	{"modules","Browse local modules","nav.modules"},
	{"projects","Select a project","nav.projects"},
	{"jobs","Show session jobs","nav.jobs"},
	{"history","Show saved history","nav.history"},
	{"plugins","Browse plugin catalog","nav.plugins"},
	{"cancel","Cancel latest active job","job.cancel"},
	{"save","Retry saving completed jobs","job.flush"},
}

func matches(text,query string)bool{
	text=strings.ToLower(text)
	for _,word:=range strings.Fields(strings.ToLower(query)){
		if !strings.Contains(text,word){return false}
	}
	return true
}

func Search(query string)[]Command{
	result:=make([]Command,0,len(catalog))
	for _,c:=range catalog{if matches(c.Name+" "+c.Label,query){result=append(result,c)}}
	return result
}

func FilterModules(modules []module.Descriptor,query string)[]module.Descriptor{
	result:=make([]module.Descriptor,0,len(modules))
	for _,m:=range modules{if matches(m.ID+" "+m.Name+" "+m.Description,query){result=append(result,m)}}
	return result
}

type History struct{
	limit int
	items []string
	cursor int
}

func NewHistory(limit int)*History{
	if limit<1{limit=1}
	if limit>128{limit=128}
	return &History{limit:limit}
}

func (h *History) Reset(){h.cursor=len(h.items)}

func (h *History) Add(command string){
	if command==""{return}
	if len(h.items)>0 && h.items[len(h.items)-1]==command{h.Reset();return}
	if len(h.items)==h.limit{copy(h.items,h.items[1:]);h.items=h.items[:len(h.items)-1]}
	h.items=append(h.items,command)
	h.Reset()
}

func (h *History) Previous(fallback string)string{
	if len(h.items)==0{return fallback}
	if h.cursor>0{h.cursor--}
	return h.items[h.cursor]
}
