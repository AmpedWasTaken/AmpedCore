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
	m := Manifest{ID: doc.String("plugin.id"), Name: doc.String("plugin.name"), Version: doc.String("plugin.version"), APIVersion: doc.Int("plugin.api_version"), Timeout: doc.Int("runtime.timeout")}
	if !idPattern.MatchString(m.ID) || strings.TrimSpace(m.Name) == "" || !versionPattern.MatchString(m.Version) {
		return Manifest{}, fmt.Errorf("invalid plugin identity or version")
	}
	if m.APIVersion != plugin.APIVersion || m.Timeout < 1 || m.Timeout > 60 {
		return Manifest{}, fmt.Errorf("unsupported plugin API or timeout")
	}
	for _, key := range []string{"ui.entry", "ui.theme"} {
		value := doc.String(key)
		if value != "" && (!filepath.IsLocal(value) || strings.ContainsAny(value, "\\:")) {
			return Manifest{}, fmt.Errorf("%s must be a local relative path", key)
		}
	}
	return m, nil
}
