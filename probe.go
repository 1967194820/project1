package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

func probeAsset(asset *Asset, timeout time.Duration) {
	label := strings.ToLower(asset.ServiceType + " " + asset.InstanceName)
	if strings.Contains(label, "_http._tcp") { probeHTTP(asset, false, timeout); return }
	if strings.Contains(label, "_https._tcp") { probeHTTP(asset, true, timeout); return }
	if asset.Port > 0 && asset.Transport == "tcp" {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(asset.IP, fmt.Sprint(asset.Port)), timeout)
		if err == nil { asset.Banner.Protocol = map[string]any{"reachable": true}; _ = conn.Close() } else { asset.Banner.Protocol = map[string]any{"reachable": false, "error": err.Error()} }
	}
}

func probeHTTP(asset *Asset, httpsMode bool, timeout time.Duration) {
	path := "/"; if value, ok := asset.TXT["path"]; ok && strings.HasPrefix(value, "/") { path = value }
	scheme := "http"; transport := &http.Transport{}
	if httpsMode { scheme = "https"; transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12} }
	client := &http.Client{Timeout: timeout, Transport: transport, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest(http.MethodHead, scheme+"://"+net.JoinHostPort(asset.IP, fmt.Sprint(asset.Port))+path, nil)
	if err != nil { asset.Banner.Protocol = map[string]any{"error": err.Error()}; return }
	req.Header.Set("User-Agent", "mdnsmap/0.1")
	resp, err := client.Do(req); if err != nil { asset.Banner.Protocol = map[string]any{"error": err.Error()}; return }; defer resp.Body.Close()
	info := map[string]any{"status": resp.StatusCode, "content_type": resp.Header.Get("Content-Type"), "server": resp.Header.Get("Server"), "location": resp.Header.Get("Location"), "path": path}
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 { cert := resp.TLS.PeerCertificates[0]; info["tls_version"] = tlsVersion(resp.TLS.Version); info["certificate_subject"] = cert.Subject.String(); info["certificate_not_after"] = cert.NotAfter.Format(time.RFC3339) }
	asset.Banner.Protocol = info
}

func tlsVersion(v uint16) string { switch v { case tls.VersionTLS13: return "TLS1.3"; case tls.VersionTLS12: return "TLS1.2"; case tls.VersionTLS11: return "TLS1.1"; case tls.VersionTLS10: return "TLS1.0"; default: return fmt.Sprintf("0x%x", v) } }
