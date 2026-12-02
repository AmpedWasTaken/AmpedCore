package ui

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/AmpedCore/internal/commands"
	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
	"github.com/AmpedWasTaken/AmpedCore/internal/store"
	"github.com/AmpedWasTaken/AmpedCore/internal/workspace"
	"github.com/AmpedWasTaken/SML"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

//go:embed assets/home.sml
var markup []byte

// display keeps untrusted strings out of the terminal control channel.
func display(s string) string {
	s=strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf,r){return ' '}
		return r
	},s)
	runes:=[]rune(s)
	if len(runes)>240{return string(runes[:240])+"…"}
	return s
}

func Run(reg *module.Registry, storage *store.Store) (result error) {
	view,err:=sml.Parse(markup)
	if err!=nil{return err}
	// Explicit custom assets are validated before the terminal is opened.
	if root:=os.Getenv("AMPEDCORE_UI_ASSETS");root!=""{
		views,err:=sml.LoadDir(root)
		if err!=nil{return fmt.Errorf("load workspace assets: %w",err)}
		custom,ok:=views["home"]
		if !ok{return fmt.Errorf("custom assets must include views/home.sml")}
		view=custom
	}
	screen,err:=tcell.NewScreen()
	if err!=nil{return err}
	if err:=screen.Init();err!=nil{return err}
	defer screen.Fini()
	screen.EnableMouse()
	svc,err:=workspace.New(reg,storage,4)
	if err!=nil{return err}
	defer func(){if err:=svc.Close();result==nil{result=err}}()
	stop:=make(chan struct{})
	stopped:=make(chan struct{})
	go func(){
		defer close(stopped)
		for{
			select{
			case <-stop:return
			case <-svc.Changes():_=screen.PostEvent(tcell.NewEventInterrupt(nil))
			}
		}
	}()
	defer func(){close(stop);<-stopped}()

	var active project.Config
	var projects []project.Config
	var plugins []pluginmeta.Manifest
	var history []jobs.Snapshot
	var historyError bool
	loadHistory:=func(){
		history=nil;historyError=false
		if active.Name==""{return}
		ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
		defer cancel()
		var err error
		history,err=storage.Runs(ctx,active.Name,20)
		historyError=err!=nil
	}
	modules:=reg.List()
	allModules:=modules
	query:=""
	palette:=false
	paletteIndex:=0
	commandQuery:=""
	commandHistory:=commands.NewHistory(32)
	page:="home"
	selected:=0
	status:="Ready"
	bindings:=map[string]string{}
	refresh:=func(){
		bindings["project.active"]="None"
		if active.Name!=""{bindings["project.active"]=display(active.Name)}
		bindings["page.select"]="no"
		bindings["page.jobs"]="no"
		bindings["page.history"]="no"
		bindings["select.label"]=""
		bindings["status"]=display(status)
		bindings["palette.open"]="no"
		bindings["palette.query"]=""
		bindings["palette.matches"]=""
		if palette{
			bindings["palette.open"]="yes"
			bindings["palette.query"]=display(commandQuery)
			var matches []string
			for i,c:=range commands.Search(commandQuery){marker:="  ";if i==paletteIndex{marker="> "};matches=append(matches,marker+c.Label+" | "+c.Name)}
			if len(matches)==0{matches=append(matches,"No matching commands")}
			bindings["palette.matches"]=strings.Join(matches,"\n")
		}
		var lines []string
		switch page{
		case "home":
			bindings["page.title"]="Dashboard"
			lines=[]string{fmt.Sprintf("%d local modules | %d session jobs",len(modules),len(svc.Runs())),"Select a saved project to persist module runs."}
		case "modules":
			bindings["page.title"]="Module browser"
			bindings["page.select"]="yes"
			bindings["select.label"]="Run selected module"
			lines=append(lines,"Filter: "+display(query)+" (type to search; Backspace to clear)")
			for i,m:=range modules{
				if i<selected-8 || i>selected+8{continue}
				marker:="  ";if i==selected{marker="> "}
				lines=append(lines,marker+display(m.ID)+" | "+display(m.Description))
			}
			if len(modules)==0{lines=append(lines,"No local modules")}
		case "projects":
			bindings["page.title"]="Projects"
			bindings["page.select"]="yes"
			bindings["select.label"]="Use selected project"
			lines=append(lines,"Import SCL with: amped project add <file.scl>")
			for i,p:=range projects{
				if i<selected-8 || i>selected+8{continue}
				marker:="  ";if i==selected{marker="> "}
				lines=append(lines,marker+display(p.Name))
			}
		case "plugins":
			bindings["page.title"]="Plugin catalog"
			lines=append(lines,"Registered metadata | executable loading disabled")
			for i,p:=range plugins{if i>=30{break};lines=append(lines,display(p.ID)+" "+display(p.Version)+" | "+display(p.Description))}
			if len(plugins)==0{lines=append(lines,"No registered plugins. Use amped plugin install <plugin.scl>.")}
		case "jobs":
			bindings["page.title"]="Session jobs"
			bindings["page.jobs"]="yes"
			runs:=svc.Runs()
			for i:=len(runs)-1;i>=0;i--{
				r:=runs[i];s:=r.Job.Snapshot()
				lines=append(lines,fmt.Sprintf("#%d %s | %s | %s",s.ID,display(s.Name),s.State,display(r.Project)))
			}
		case "history":
			bindings["page.title"]="Saved history"
			bindings["page.history"]="yes"
			if active.Name==""{lines=append(lines,"Select a project first.");break}
			if historyError{lines=append(lines,"Could not load history.");break}
			for _,r:=range history{lines=append(lines,fmt.Sprintf("#%d %s | %s | %s",r.ID,display(r.Name),r.State,display(r.Summary+" "+r.Error)))}
		}
		if len(lines)==0{lines=append(lines,"Nothing to show.")}
		bindings["page.body"]=strings.Join(lines,"\n")
	}
	dispatch:=func(action string)bool{
		switch action{
		case "nav.home","nav.modules","nav.projects","nav.jobs","nav.history","nav.plugins":
			page=strings.TrimPrefix(action,"nav.")
			selected=0
			if page=="modules"{query="";modules=allModules}
			if page=="plugins"{
				ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
				list,err:=storage.Plugins(ctx,30);cancel()
				if err!=nil{status="Could not load plugins";plugins=nil}else{plugins=list}
			}
			if page=="history"{loadHistory()}
			if page=="projects"{
				ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
				list,err:=storage.Projects(ctx,1000)
				cancel()
				if err!=nil{status="Could not load projects";projects=nil}else{projects=list}
			}
		case "select.prev","select.next":
			n:=0
			if page=="projects"{n=len(projects)}else if page=="modules"{n=len(modules)}
			if n>0{
				delta:=1;if action=="select.prev"{delta=-1}
				selected=(selected+delta+n)%n
			}
		case "select.apply":
			switch page{
			case "projects":
				if selected<len(projects){active=projects[selected];status="Project selected: "+active.Name}
			case "modules":
				if selected<len(modules){
					r,err:=svc.Submit(context.Background(),active,modules[selected].ID)
					if err!=nil{status=err.Error()}else{status=fmt.Sprintf("Queued job #%d",r.Job.Snapshot().ID)}
				}
			}
		case "job.cancel":
			runs:=svc.Runs()
			for i:=len(runs)-1;i>=0;i--{
				s:=runs[i].Job.Snapshot()
				if s.State==jobs.Queued || s.State==jobs.Running{runs[i].Job.Cancel();status="Cancellation requested";break}
			}
		case "job.flush":
			ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
			err:=svc.Flush(ctx);cancel()
			if err!=nil{status="Could not save history; retry."}else{status="History saved."}
		case "palette.open":palette=true;commandQuery="";paletteIndex=0;commandHistory.Reset()
		case "palette.close":palette=false
		case "app.quit":return false
		}
		return true
	}

	applyPalette:=func()bool{
		matches:=commands.Search(commandQuery)
		if paletteIndex<0 || paletteIndex>=len(matches){return true}
		c:=matches[paletteIndex]
		commandHistory.Add(c.Name)
		palette=false
		return dispatch(c.Action)
	}
	filterModules:=func(){
		modules=commands.FilterModules(allModules,query)
		selected=0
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
		refresh()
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
		case *tcell.EventInterrupt:
			runs:=svc.Runs()
			if len(runs)>0{s:=runs[len(runs)-1].Job.Snapshot();status=fmt.Sprintf("#%d %s | %s %s",s.ID,s.State,s.Summary,s.Error)}
			ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
			if err:=svc.Flush(ctx);err!=nil{status="Could not save history; retry in Jobs."}
			cancel()
			if page=="history"{loadHistory()}
		case *tcell.EventMouse:
			buttons:=ev.Buttons()
			if buttons&tcell.WheelDown!=0{scroll+=3}
			if buttons&tcell.WheelUp!=0{scroll-=3}
			pressed:=buttons&tcell.Button1!=0
			if pressed && !mouseDown{
				x,y:=ev.Position()
				if spot,ok:=visible.HitTest(x,y);ok{
					if palette && spot.Action=="palette.apply"{if !applyPalette(){return nil};scroll=0} else if !palette || spot.Action=="palette.close"{if !dispatch(spot.Action){return nil}}
					if strings.HasPrefix(spot.Action,"nav."){scroll=0}
				}
			}
			mouseDown=pressed
		case *tcell.EventKey:
			if ev.Key()==tcell.KeyCtrlC{return nil}
			if palette{
				switch ev.Key(){
				case tcell.KeyEscape:palette=false
				case tcell.KeyEnter:if !applyPalette(){return nil};scroll=0
				case tcell.KeyTab,tcell.KeyDown:
					n:=len(commands.Search(commandQuery));if n>0{paletteIndex=(paletteIndex+1)%n}
				case tcell.KeyBacktab,tcell.KeyUp:
					n:=len(commands.Search(commandQuery));if n>0{paletteIndex=(paletteIndex+n-1)%n}
				case tcell.KeyCtrlR:
					commandQuery=commandHistory.Previous(commandQuery);paletteIndex=0
				case tcell.KeyBackspace,tcell.KeyBackspace2:
					r:=[]rune(commandQuery);if len(r)>0{commandQuery=string(r[:len(r)-1])};paletteIndex=0
				case tcell.KeyRune:
					if unicode.IsPrint(ev.Rune()) && len([]rune(commandQuery))<80{commandQuery+=string(ev.Rune());paletteIndex=0}
				}
				continue
			}
			if ev.Key()==tcell.KeyCtrlP{dispatch("palette.open");scroll=0;continue}
			if page=="modules"{
				switch ev.Key(){
				case tcell.KeyBackspace,tcell.KeyBackspace2:
					r:=[]rune(query);if len(r)>0{query=string(r[:len(r)-1])};filterModules();continue
				case tcell.KeyRune:
					if unicode.IsPrint(ev.Rune()) && len([]rune(query))<80{query+=string(ev.Rune());filterModules();continue}
				}
			}
			switch ev.Key(){
			case tcell.KeyCtrlC:return nil
			case tcell.KeyEscape:if page!="home"{dispatch("nav.home");scroll=0;continue};return nil
			case tcell.KeyUp:scroll--
			case tcell.KeyDown:scroll++
			case tcell.KeyTab:dispatch("select.next")
			case tcell.KeyBacktab:dispatch("select.prev")
			case tcell.KeyEnter:dispatch("select.apply")
			}
			switch ev.Rune(){
			case '1':dispatch("nav.home");scroll=0
			case '2':dispatch("nav.modules");scroll=0
			case '3':dispatch("nav.projects");scroll=0
			case '4':dispatch("nav.jobs");scroll=0
			case '5':dispatch("nav.history");scroll=0
			case '6':dispatch("nav.plugins");scroll=0
			case 'q','Q':return nil
			}
		case nil:return nil
		}
	}
}
