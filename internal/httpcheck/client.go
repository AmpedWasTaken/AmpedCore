// Package httpcheck provides a bounded, read-only HTTP observation service.
package httpcheck

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	http *http.Client
	transport *http.Transport
}

func New() *Client {
	t := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 3*time.Second, KeepAlive: 30*time.Second}).DialContext,
		MaxIdleConns: 8,
		MaxIdleConnsPerHost: 2,
		MaxConnsPerHost: 2,
		IdleConnTimeout: 30*time.Second,
		TLSHandshakeTimeout: 5*time.Second,
		ResponseHeaderTimeout: 5*time.Second,
		MaxResponseHeaderBytes: 64 << 10,
		ForceAttemptHTTP2: true,
		DisableCompression: true,
	}
	return &Client{
		transport: t,
		http: &http.Client{
			Transport: t,
			Timeout: 10*time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (c *Client) Close() { c.transport.CloseIdleConnections() }

// Check performs one GET against the configured URL. It never follows redirects,
// submits forms, discovers additional destinations or retains response bodies.
func (c *Client) Check(ctx context.Context, target string) (string,error) {
	u,err:=url.Parse(target)
	if err!=nil || u.Hostname()=="" || u.User!=nil || u.Fragment!="" || (u.Scheme!="http" && u.Scheme!="https") {
		return "",fmt.Errorf("invalid HTTP target")
	}
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil)
	if err!=nil{return "",fmt.Errorf("invalid request")}
	req.Header.Set("User-Agent","AmpedCore/0.1 (security assessment)")
	res,err:=c.http.Do(req)
	if err!=nil{return "",fmt.Errorf("HTTP observation failed")}
	defer res.Body.Close()
	_,_ = io.Copy(io.Discard,io.LimitReader(res.Body,16<<10))
	names:=[]string{"Content-Security-Policy","X-Content-Type-Options","Referrer-Policy","Permissions-Policy","X-Frame-Options"}
	if u.Scheme=="https"{names=append(names,"Strict-Transport-Security")}
	var missing []string
	for _,name:=range names{
		if strings.TrimSpace(res.Header.Get(name))==""{missing=append(missing,name)}
	}
	if len(missing)==0{return fmt.Sprintf("HTTP %d | selected headers present (values not validated)",res.StatusCode),nil}
	return fmt.Sprintf("HTTP %d | absent headers for manual review: %s",res.StatusCode,strings.Join(missing,", ")),nil
}
