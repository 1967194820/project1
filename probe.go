package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"
)

func probeHTTP(a *Asset, path string, timeout time.Duration) {
	if path == "" {
		path = "/"
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{Timeout: timeout}).DialContext(ctx, network, a.IP+":"+fmt.Sprint(a.Port))
	}}
	_ = tr
	_ = path
}
