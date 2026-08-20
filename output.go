package main

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"strings"
)

func writeOutput(w io.Writer, a []Asset, f string) error {
	switch f {
	case "jsonl":
		for _, x := range a {
			b, e := json.Marshal(x)
			if e != nil {
				return e
			}
			fmt.Fprintln(w, string(b))
		}
		return nil
	case "yaml":
		return yaml.NewEncoder(w).Encode(a)
	default:
		fmt.Fprintln(w, "services:")
		for _, x := range a {
			fmt.Fprintf(w, "  %d/%s %s:\n", x.Port, x.Transport, strings.TrimPrefix(x.ServiceType, "_"))
			if x.InstanceName != "" {
				fmt.Fprintf(w, "    Name=%s\n", x.InstanceName)
			}
			if len(x.IPv4) > 0 {
				fmt.Fprintf(w, "    IPv4=%s\n", strings.Join(x.IPv4, ","))
			}
			if x.Hostname != "" {
				fmt.Fprintf(w, "    Hostname=%s\n", x.Hostname)
			}
			fmt.Fprintf(w, "    TTL=%d\n", x.TTL)
			for k, v := range x.TXT {
				fmt.Fprintf(w, "    %s=%s\n", k, v)
			}
		}
		return nil
	}
}
