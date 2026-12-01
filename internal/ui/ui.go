package ui

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/store"
	"github.com/AmpedWasTaken/SML"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

//go:embed assets/home.sml
var markup []byte

// Run hosts SML in a native, event-driven terminal loop.
func Run(reg *module.Registry, storage *store.Store) error {
	view,err:=sml.Parse(markup)
	if err!=nil{return err}
	screen,err:=tcell.NewScreen()
	if err!=nil{return err}
	if err:=screen.Init();err!=nil{return err}
	defer screen.Fini()
	screen.EnableMouse()
	q,err:=jobs.New(4,32)
	if err!=nil{return err}
	defer q.Close()
	stop:=make(chan struct{})
	stopped:=make(chan struct{})
	go func(){
		defer close(stopped)
		for{
			select{
			case <-stop:return
			case <-q.Changes(): _=screen.PostEvent(tcell.NewEventInterrupt(nil))
			}
		}
	}()
	defer func(){close(stop);<-stopped}()
	bindings:=map[string]string{"page.title":"Dashboard","page.body":"Local workspace | select a view.","page.modules":"no","page.jobs":"no","status":"Ready"}
	var handles []jobs.Handle
	refreshJobs:=func(){
		lines:=make([]string,0,len(handles))
		for _,h:=range handles{
			s:=h.Snapshot()
			lines=append(lines,fmt.Sprintf("#%d %s | %s %s",s.ID,s.Name,s.State,s.Summary))
		}
		if len(lines)==0{lines=append(lines,"No jobs in this session.")}
		if bindings["page.jobs"]=="yes"{bindings["page.body"]=strings.Join(lines,"\n")}
		if len(handles)>0{
			s:=handles[len(handles)-1].Snapshot()
			bindings["status"]=fmt.Sprintf("#%d %s | %s %s",s.ID,s.State,s.Summary,s.Error)
		}
	}
	dispatch:=func(action string)bool{
		switch action{
		case "nav.home","nav.modules","nav.projects","nav.jobs":
			bindings["page.modules"]="no"
			bindings["page.jobs"]="no"
		}
		switch action{
		case "nav.home":
			bindings["page.title"]="Dashboard"
			bindings["page.body"]="Local workspace | select a view."
		case "nav.modules":
			bindings["page.title"]="Modules"
			bindings["page.modules"]="yes"
			var lines []string
			for _,m:=range reg.List(){lines=append(lines,m.ID+" | "+m.Description)}
			bindings["page.body"]=strings.Join(lines,"\n")
		case "nav.projects":
			bindings["page.title"]="Projects"
			ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
			list,err:=storage.Projects(ctx,20)
			cancel()
			if err!=nil{bindings["page.body"]=err.Error();break}
			lines:=[]string{"Add a project: amped project add <file.scl>"}
			for _,p:=range list{lines=append(lines,p.Name)}
			bindings["page.body"]=strings.Join(lines,"\n")
		case "nav.jobs":
			bindings["page.title"]="Jobs"
			bindings["page.jobs"]="yes"
			refreshJobs()
		case "module.doctor":
			if len(handles)>=32{
				trim:=-1
				for i,h:=range handles{
					s:=h.Snapshot().State
					if s!=jobs.Queued && s!=jobs.Running{trim=i;break}
				}
				if trim<0{bindings["status"]="Job history is full; wait for completion.";break}
				copy(handles[trim:],handles[trim+1:])
				handles=handles[:len(handles)-1]
			}
			h,err:=q.Submit(context.Background(),"core/doctor",10*time.Second,func(ctx context.Context)(string,error){
				r,err:=reg.Run(ctx,"core/doctor");return r.Summary,err
			})
			if err!=nil{bindings["status"]=err.Error()}else{handles=append(handles,h);refreshJobs()}
		case "job.cancel":
			for i:=len(handles)-1;i>=0;i--{
				s:=handles[i].Snapshot().State
				if s==jobs.Queued || s==jobs.Running{handles[i].Cancel();break}
			}
		case "app.quit":return false
		}
		return true
	}

	style:=tcell.StyleDefault.Foreground(tcell.NewRGBColor(225,250,50)).Background(tcell.NewRGBColor(12,14,14))
	screen.SetStyle(style)
	scroll:=0
	var previous []string
	lastW,lastH:=0,0
	mouseDown:=false
	for{
		w,h:=screen.Size()
		if w<12 || h<1{
			ev:=screen.PollEvent()
			if ev==nil{return nil}
			if key,ok:=ev.(*tcell.EventKey);ok && (key.Key()==tcell.KeyCtrlC || key.Rune()=='q'){return nil}
			continue
		}
		if w>240{w=240};if h>3000{h=3000}
		frame,err:=view.RenderFrame(bindings,w)
		if err!=nil{return fmt.Errorf("render workspace: %w",err)}
		if max:=frame.Height-h;scroll>max{scroll=max}
		if scroll<0{scroll=0}
		visible,err:=frame.Window(0,scroll,w,h)
		if err!=nil{return err}
		if w!=lastW || h!=lastH{screen.Clear();previous=nil}
		for y,line:=range visible.Lines{
			if y<len(previous) && previous[y]==line{continue}
			for x:=0;x<w;x++{screen.SetContent(x,y,' ',nil,style)}
			g:=uniseg.NewGraphemes(line)
			x:=0
			for g.Next(){
				runes,width:=g.Runes(),g.Width()
				if len(runes)>0 && width>0 && x+width<=w{screen.SetContent(x,y,runes[0],runes[1:],style)}
				x+=width
			}
		}
		previous=append(previous[:0],visible.Lines...)
		lastW,lastH=w,h
		screen.Show()
		switch ev:=screen.PollEvent().(type){
		case *tcell.EventResize:screen.Sync();previous=nil
		case *tcell.EventInterrupt:refreshJobs()
		case *tcell.EventMouse:
			buttons:=ev.Buttons()
			if buttons&tcell.WheelDown!=0{scroll+=3}
			if buttons&tcell.WheelUp!=0{scroll-=3}
			pressed:=buttons&tcell.Button1!=0
			if pressed && !mouseDown{
				x,y:=ev.Position()
				if spot,ok:=visible.HitTest(x,y);ok{
					if !dispatch(spot.Action){return nil}
					if strings.HasPrefix(spot.Action,"nav."){scroll=0}
				}
			}
			mouseDown=pressed
		case *tcell.EventKey:
			switch ev.Key(){
			case tcell.KeyCtrlC,tcell.KeyEscape:return nil
			case tcell.KeyUp:scroll--
			case tcell.KeyDown:scroll++
			}
			switch ev.Rune(){
			case '1':dispatch("nav.home");scroll=0
			case '2':dispatch("nav.modules");scroll=0
			case '3':dispatch("nav.projects");scroll=0
			case '4':dispatch("nav.jobs");scroll=0
			case 'r','R':if bindings["page.modules"]=="yes"{dispatch("module.doctor")}
			case 'q','Q':return nil
			}
		case nil:return nil
		}
	}
}
