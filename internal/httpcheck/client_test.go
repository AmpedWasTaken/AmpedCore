package httpcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNoRedirect(t *testing.T) {
	var followed atomic.Bool
	dst:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){followed.Store(true)}))
	defer dst.Close()
	src:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		http.Redirect(w,r,dst.URL,http.StatusFound)
	}))
	defer src.Close()
	c:=New()
	defer c.Close()
	got,err:=c.Check(context.Background(),src.URL)
	if err!=nil || !strings.Contains(got,"HTTP 302") || followed.Load(){t.Fatalf("%s %v",got,err)}
}

func TestHeaderObservation(t *testing.T) {
	s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Security-Policy","default-src 'self'")
		w.WriteHeader(200)
	}))
	defer s.Close()
	c:=New()
	defer c.Close()
	got,err:=c.Check(context.Background(),s.URL)
	if err!=nil || strings.Contains(got,"Content-Security-Policy") || !strings.Contains(got,"X-Content-Type-Options"){t.Fatalf("%s %v",got,err)}
}
