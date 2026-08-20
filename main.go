package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type portRange struct{ Start, End int }

func parseCIDRs(v []string) ([]*net.IPNet, error) {
	o := make([]*net.IPNet, 0, len(v))
	for _, s := range v {
		_, n, e := net.ParseCIDR(strings.TrimSpace(s))
		if e != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", s, e)
		}
		o = append(o, n)
	}
	return o, nil
}
func parsePorts(s string) ([]portRange, error) {
	var o []portRange
	for _, x := range strings.Split(s, ",") {
		p := strings.Split(strings.TrimSpace(x), "-")
		if p[0] == "" {
			continue
		}
		a, e := parsePort(p[0])
		if e != nil {
			return nil, e
		}
		b := a
		if len(p) > 1 {
			b, e = parsePort(p[1])
			if e != nil {
				return nil, e
			}
		}
		if a > b {
			return nil, fmt.Errorf("invalid port range %q", x)
		}
		o = append(o, portRange{a, b})
	}
	if len(o) == 0 {
		return nil, fmt.Errorf("ports cannot be empty")
	}
	return o, nil
}
func parsePort(s string) (int, error) {
	var p int
	if _, e := fmt.Sscanf(strings.TrimSpace(s), "%d", &p); e != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return p, nil
}

type multiString []string

func (m *multiString) String() string     { return strings.Join(*m, ",") }
func (m *multiString) Set(s string) error { *m = append(*m, s); return nil }
func main() {
	if len(os.Args) < 2 || os.Args[1] != "scan" {
		fmt.Fprintln(os.Stderr, "usage: mdnsmap scan --cidr CIDR --ports PORTS")
		return
	}
	f := flag.NewFlagSet("scan", flag.ExitOnError)
	var c multiString
	f.Var(&c, "cidr", "CIDR")
	ps := f.String("ports", "", "ports")
	format := f.String("format", "text", "format")
	iface := f.String("interface", "", "interface")
	lt := f.Duration("listen-timeout", 5*time.Second, "timeout")
	pt := f.Duration("probe-timeout", 2*time.Second, "timeout")
	out := f.String("output", "", "output")
	np := f.Bool("no-probe", false, "disable probes")
	f.Parse(os.Args[2:])
	n, e := parseCIDRs(c)
	if e != nil {
		fatal(e)
	}
	p, e := parsePorts(*ps)
	if e != nil {
		fatal(e)
	}
	a, e := scanMDNS(n, p, *iface, *lt, *pt, !*np)
	if e != nil {
		fatal(e)
	}
	var w *os.File = os.Stdout
	if *out != "" {
		w, e = os.Create(*out)
		if e != nil {
			fatal(e)
		}
		defer w.Close()
	}
	if e = writeOutput(w, a, *format); e != nil {
		fatal(e)
	}
}
func fatal(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(2) }
