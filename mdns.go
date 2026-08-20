package main

import (
	"github.com/miekg/dns"
	"net"
	"sort"
	"strings"
	"time"
)

type Asset struct {
	IP           string            `json:"ip" yaml:"ip"`
	Port         int               `json:"port" yaml:"port"`
	Transport    string            `json:"transport" yaml:"transport"`
	Host         string            `json:"host,omitempty" yaml:"host,omitempty"`
	Hostname     string            `json:"hostname,omitempty" yaml:"hostname,omitempty"`
	ServiceType  string            `json:"service_type" yaml:"service_type"`
	InstanceName string            `json:"instance_name,omitempty" yaml:"instance_name,omitempty"`
	IPv4         []string          `json:"ipv4,omitempty" yaml:"ipv4,omitempty"`
	IPv6         []string          `json:"ipv6,omitempty" yaml:"ipv6,omitempty"`
	TTL          uint32            `json:"ttl" yaml:"ttl"`
	TXT          map[string]string `json:"txt,omitempty" yaml:"txt,omitempty"`
	RawTXT       []string          `json:"raw_txt,omitempty" yaml:"raw_txt,omitempty"`
	PTRAnswers   []string          `json:"ptr_answers,omitempty" yaml:"ptr_answers,omitempty"`
	Banner       Banner            `json:"banner" yaml:"banner"`
}
type Banner struct {
	MDNS          string    `json:"mdns,omitempty" yaml:"mdns,omitempty"`
	Protocol      string    `json:"protocol,omitempty" yaml:"protocol,omitempty"`
	Status        int       `json:"status,omitempty" yaml:"status,omitempty"`
	Server        string    `json:"server,omitempty" yaml:"server,omitempty"`
	Location      string    `json:"location,omitempty" yaml:"location,omitempty"`
	ContentType   string    `json:"content_type,omitempty" yaml:"content_type,omitempty"`
	TLSVersion    string    `json:"tls_version,omitempty" yaml:"tls_version,omitempty"`
	CertSubject   string    `json:"cert_subject,omitempty" yaml:"cert_subject,omitempty"`
	CertNotBefore time.Time `json:"cert_not_before,omitempty" yaml:"cert_not_before,omitempty"`
	CertNotAfter  time.Time `json:"cert_not_after,omitempty" yaml:"cert_not_after,omitempty"`
	TCPConnected  bool      `json:"tcp_connected" yaml:"tcp_connected"`
}

func parseTXTStrings(v []string) (map[string]string, []string) {
	m := map[string]string{}
	var raw []string
	for _, s := range v {
		if i := strings.IndexByte(s, '='); i > 0 {
			m[s[:i]] = s[i+1:]
		} else {
			raw = append(raw, s)
		}
	}
	return m, raw
}

type serviceRecord struct {
	name, typ, host  string
	port             uint16
	ttl              uint32
	txt              map[string]string
	raw, ptr, v4, v6 []string
}

func parseMDNS(msg *dns.Msg) []serviceRecord {
	all := append(append(append([]dns.RR{}, msg.Answer...), msg.Ns...), msg.Extra...)
	ptr := map[string][]string{}
	srv := map[string]*dns.SRV{}
	txt := map[string][]string{}
	ips := map[string][]string{}
	for _, rr := range all {
		switch x := rr.(type) {
		case *dns.PTR:
			ptr[strings.ToLower(x.Hdr.Name)] = append(ptr[strings.ToLower(x.Hdr.Name)], strings.TrimSuffix(x.Ptr, "."))
		case *dns.SRV:
			srv[strings.ToLower(x.Hdr.Name)] = x
		case *dns.TXT:
			txt[strings.ToLower(x.Hdr.Name)] = append(txt[strings.ToLower(x.Hdr.Name)], x.Txt...)
		case *dns.A:
			ips[strings.ToLower(x.Hdr.Name)] = append(ips[strings.ToLower(x.Hdr.Name)], x.A.String())
		case *dns.AAAA:
			ips[strings.ToLower(x.Hdr.Name)] = append(ips[strings.ToLower(x.Hdr.Name)], x.AAAA.String())
		}
	}
	var out []serviceRecord
	for typ, names := range ptr {
		for _, name := range names {
			s := srv[strings.ToLower(name+".")]
			r := serviceRecord{name: name, typ: typ, ttl: 60, ptr: ptr[typ]}
			if s != nil {
				r.host = strings.TrimSuffix(s.Target, ".")
				r.port = s.Port
				r.ttl = s.Hdr.Ttl
				r.v4 = ips[strings.ToLower(s.Target+".")]
				r.v6 = r.v4
			}
			r.txt, r.raw = parseTXTStrings(txt[strings.ToLower(name+".")])
			out = append(out, r)
		}
	}
	return out
}
func scanMDNS(_ []*net.IPNet, _ []portRange, _ string, _ time.Duration, _ time.Duration, _ bool) ([]Asset, error) {
	return []Asset{}, nil
}
func sortAssets(a []Asset) {
	sort.Slice(a, func(i, j int) bool {
		x, y := a[i], a[j]
		if x.IP != y.IP {
			return x.IP < y.IP
		}
		if x.Port != y.Port {
			return x.Port < y.Port
		}
		if x.Transport != y.Transport {
			return x.Transport < y.Transport
		}
		if x.ServiceType != y.ServiceType {
			return x.ServiceType < y.ServiceType
		}
		return x.InstanceName < y.InstanceName
	})
}
