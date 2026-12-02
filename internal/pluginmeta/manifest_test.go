package pluginmeta

import "testing"

func TestManifestValidation(t *testing.T){
	m:=Manifest{ID:"doctor",Name:"Doctor",Version:"0.1.0",APIVersion:1,Timeout:10}
	if err:=m.Validate();err!=nil{t.Fatal(err)}
	for _,change:=range []func(*Manifest){
		func(m *Manifest){m.ID="../bad"},
		func(m *Manifest){m.APIVersion=99},
		func(m *Manifest){m.Timeout=0},
		func(m *Manifest){m.UIEntry="../other"},
		func(m *Manifest){m.Name="bad\x1b"},
	}{
		bad:=m;change(&bad)
		if err:=bad.Validate();err==nil{t.Fatalf("invalid manifest accepted: %+v",bad)}
	}
}
