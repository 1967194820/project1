package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

func writeOutput(assets []Asset, format, path string) error {
	var w io.Writer = os.Stdout
	if path != "" { file, err := os.Create(path); if err != nil { return err }; defer file.Close(); w = file }
	switch format {
	case "jsonl":
		enc := json.NewEncoder(w); for _, asset := range assets { if err := enc.Encode(asset); err != nil { return err } }; return nil
	case "yaml":
		data, err := yaml.Marshal(assets); if err != nil { return err }; _, err = w.Write(data); return err
	default:
		writeText(w, assets); return nil
	}
}

func writeText(w io.Writer, assets []Asset) {
	fmt.Fprintln(w, "services:")
	seen := map[string]bool{}
	for _, a := range assets {
		key := fmt.Sprintf("%s/%d/%s/%s", a.IP, a.Port, a.Transport, a.ServiceType); if seen[key] { continue }; seen[key] = true
		fmt.Fprintf(w, "  %d/%s %s:\n", a.Port, a.Transport, serviceLabel(a.ServiceType))
		fmt.Fprintf(w, "    Name=%s\n", a.InstanceName)
		for _, ip := range a.IPv4 { fmt.Fprintf(w, "    IPv4=%s\n", ip) }; for _, ip := range a.IPv6 { fmt.Fprintf(w, "    IPv6=%s\n", ip) }
		fmt.Fprintf(w, "    Hostname=%s\n    TTL=%d\n", a.Hostname, a.TTL)
		keys := make([]string, 0, len(a.TXT)); for k := range a.TXT { keys = append(keys, k) }; sort.Strings(keys); for _, k := range keys { fmt.Fprintf(w, "    %s=%s\n", k, a.TXT[k]) }
		if len(a.Banner.Protocol) > 0 { fmt.Fprintf(w, "    Banner=%s\n", compactMap(a.Banner.Protocol)) }
	}
	if len(assets) > 0 && len(assets[0].PTRAnswers) > 0 { fmt.Fprintln(w, "  answers:"); fmt.Fprintln(w, "    PTR:"); for _, p := range assets[0].PTRAnswers { fmt.Fprintf(w, "      %s\n", p) } }
}

func compactMap(values map[string]any) string { parts := make([]string, 0, len(values)); for k, v := range values { parts = append(parts, fmt.Sprintf("%s=%v", k, v)) }; sort.Strings(parts); return strings.Join(parts, ",") }
