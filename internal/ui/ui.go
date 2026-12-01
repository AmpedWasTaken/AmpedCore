package ui

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/AmpedCore/internal/module"
	"github.com/AmpedWasTaken/SML"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

//go:embed assets/home.sml
var markup []byte

// Run hosts SML in a native terminal event loop. Action IDs are allowlisted.
func Run(reg *module.Registry) error {
	view, err := sml.Parse(markup)
	if err != nil {
		return err
	}
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.EnableMouse()

	bindings := map[string]string{
		"page.title": "Dashboard",
		"page.body": "Local workspace | select a view.",
		"page.modules": "no",
		"status": "Ready",
	}
	dispatch := func(action string) bool {
		bindings["page.modules"] = "no"
		switch action {
		case "nav.home":
			bindings["page.title"] = "Dashboard"
			bindings["page.body"] = "Local workspace | select a view."
		case "nav.modules":
			bindings["page.title"] = "Modules"
			bindings["page.modules"] = "yes"
			var lines []string
			for _, m := range reg.List() {
				lines = append(lines, m.ID+" | "+m.Description)
			}
			bindings["page.body"] = strings.Join(lines, "\n")
		case "nav.projects":
			bindings["page.title"] = "Projects"
			bindings["page.body"] = "Validate project files with: amped project check <file.scl>"
		case "module.doctor":
			bindings["page.modules"] = "yes"
			result, err := reg.Run(context.Background(), "core/doctor")
			if err != nil {
				bindings["status"] = err.Error()
			} else {
				bindings["status"] = result.Summary
			}
		case "app.quit":
			return false
		}
		return true
	}

	style := tcell.StyleDefault.Foreground(tcell.NewRGBColor(225, 250, 50)).Background(tcell.NewRGBColor(12, 14, 14))
	screen.SetStyle(style)
	for {
		w, h := screen.Size()
		screen.Clear()
		if w < 12 || h < 1 {
			if ev, ok := screen.PollEvent().(*tcell.EventKey); ok && (ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q') {
				return nil
			}
			continue
		}
		if w > 240 {
			w = 240
		}
		if h > 3000 {
			h = 3000
		}
		frame, err := view.RenderFrame(bindings, w)
		if err != nil {
			return fmt.Errorf("render workspace: %w", err)
		}
		visible, err := frame.Window(0, 0, w, h)
		if err != nil {
			return err
		}
		for y, line := range visible.Lines {
			g := uniseg.NewGraphemes(line)
			x := 0
			for g.Next() {
				runes := g.Runes()
				width := g.Width()
				if len(runes) > 0 && width > 0 && x+width <= w {
					screen.SetContent(x, y, runes[0], runes[1:], style)
				}
				x += width
			}
		}
		screen.Show()
		switch ev := screen.PollEvent().(type) {
		case *tcell.EventResize:
			screen.Sync()
		case *tcell.EventMouse:
			if ev.Buttons()&tcell.Button1 != 0 {
				x, y := ev.Position()
				if spot, ok := visible.HitTest(x, y); ok && !dispatch(spot.Action) {
					return nil
				}
			}
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyCtrlC || ev.Key() == tcell.KeyEscape {
				return nil
			}
			switch ev.Rune() {
			case '1':
				dispatch("nav.home")
			case '2':
				dispatch("nav.modules")
			case '3':
				dispatch("nav.projects")
			case 'r', 'R':
				if bindings["page.modules"] == "yes" {
					dispatch("module.doctor")
				}
			case 'q', 'Q':
				return nil
			}
		case nil:
			return nil
		}
	}
}
