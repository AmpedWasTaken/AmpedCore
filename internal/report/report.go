// Package report exports recorded run summaries without raw HTTP evidence.
package report

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"strings"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
)

type Document struct {
	Project string `json:"project"`
	Runs []jobs.Snapshot `json:"runs"`
}

var page=template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><title>AmpedCore report</title>
<style>body{background:#0d100e;color:#e4e6df;font:16px system-ui;margin:3rem}h1{color:#e1fa32}article{padding:1rem;border:1px solid #444;margin:1rem 0}pre{white-space:pre-wrap;overflow-wrap:anywhere}</style>
<h1>AMPEDCORE / {{.Project}}</h1><p>Recorded run summaries; observations require review.</p>
{{range .Runs}}<article><h2>#{{.ID}} {{.Name}}</h2><p>{{.State}} · {{.Created}}</p><pre>{{.Summary}}{{.Error}}</pre></article>{{else}}<p>No runs recorded.</p>{{end}}</html>`))

func Write(w io.Writer, format, project string, runs []jobs.Snapshot) error {
	doc:=Document{Project:project,Runs:runs}
	switch format {
	case "json":
		enc:=json.NewEncoder(w)
		enc.SetIndent("","  ")
		return enc.Encode(doc)
	case "html":
		return page.Execute(w,doc)
	case "markdown","md":
		var b strings.Builder
		fmt.Fprintf(&b,"# AmpedCore report\n\nProject: %s\n\n",plain(project))
		for _,r:=range runs{
			fmt.Fprintf(&b,"## Run %d\n\n    %s | %s\n    %s\n\n",r.ID,plain(r.Name),plain(string(r.State)),plain(r.Summary+" "+r.Error))
		}
		_,err:=io.WriteString(w,b.String())
		return err
	default:
		return fmt.Errorf("unknown report format %q",format)
	}
}

func plain(s string) string {
	s=html.EscapeString(strings.Join(strings.Fields(s)," "))
	return strings.NewReplacer("[","\\[","]","\\]","*","\\*","_","\\_","`","\\`").Replace(s)
}
