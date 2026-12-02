// Package pluginmeta validates extension manifests without loading executable code.
package pluginmeta

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/AmpedWasTaken/AmpedCore/pkg/plugin"
	"github.com/AmpedWasTaken/SCL"
)

type Manifest struct {
	ID string
	Name string
	Version string
	APIVersion int
	Timeout int
	Description string
	Category string
	Author string
	UIEntry string
	UITheme string
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([+-][A-Za-z0-9.-]+)?$`)

func Load(path string) (Manifest, error) {
	doc, err := scl.Load(path, scl.Schema{
		"plugin.id": {Kind: scl.String},
		"plugin.name": {Kind: scl.String},
		"plugin.version": {Kind: scl.String},
		"plugin.author": {Kind: scl.String},
		"plugin.description": {Kind: scl.String},
		"plugin.category": {Kind: scl.String},
		"plugin.api_version": {Kind: scl.Integer},
		"runtime.timeout": {Kind: scl.Integer, Default: 30},
		"ui.entry": {Kind: scl.String},
		"ui.theme": {Kind: scl.String},
	})
	if err != nil { return Manifest{}, err }
	m := Manifest{ID: doc.String("plugin.id"), Name: doc.String("plugin.name"), Version: doc.String("plugin.version"), APIVersion: doc.Int("plugin.api_version"), Timeout: doc.Int("runtime.timeout"), Description:doc.String("plugin.description"), Category:doc.String("plugin.category"), Author:doc.String("plugin.author"), UIEntry:doc.String("ui.entry"), UITheme:doc.String("ui.theme")}
	if err := m.Validate(); err != nil { return Manifest{}, err }
	return m,nil
}

func (m Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) || strings.TrimSpace(m.Name) == "" || !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("invalid plugin identity or version")
	}
	if m.APIVersion != plugin.APIVersion || m.Timeout < 1 || m.Timeout > 60 {
		return fmt.Errorf("unsupported plugin API or timeout")
	}
	for key, value := range map[string]string{"ui.entry":m.UIEntry, "ui.theme":m.UITheme} {
		if value != "" && (!filepath.IsLocal(value) || strings.ContainsAny(value, "\\:")) {
			return fmt.Errorf("%s must be a local relative path", key)
		}
	}
	for _, value := range []string{m.Name,m.Description,m.Category,m.Author,m.UIEntry,m.UITheme} {
		if len(value)>2048 || strings.ContainsAny(value,"\x00\x1b\r\n") { return fmt.Errorf("invalid or oversized manifest field") }
	}
	return nil
}
