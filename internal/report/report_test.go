package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
)

func TestEscaping(t *testing.T) {
	var out bytes.Buffer
	runs:=[]jobs.Snapshot{{Name:"<script>alert(1)</script>",State:jobs.Done}}
	if err:=Write(&out,"html","lab",runs);err!=nil{t.Fatal(err)}
	if strings.Contains(out.String(),"<script>"){t.Fatal("unescaped report content")}
}
