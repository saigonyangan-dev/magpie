package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/catalog"
)

type ruleRow struct {
	Match         string   `json:"match"`
	Layer         string   `json:"layer"`
	Efforts       []string `json:"efforts"`
	DefaultEffort string   `json:"defaultEffort"`
	Thinking      string   `json:"thinking"`
	Context       int      `json:"context"`
	MaxOutput     int      `json:"maxOutput"`
	Vision        *bool    `json:"vision"`
	Tools         *bool    `json:"tools"`
	re            *regexp.Regexp
}

func writeReport(probePath string, w io.Writer) error {
	probes, err := readProbe(probePath)
	if err != nil {
		return err
	}
	rules, err := loadRules("internal/caps/rules.json")
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(probes))
	for id := range probes {
		ids = append(ids, id)
	}
	sortStrings(ids)
	fmt.Fprintln(w, "## 43-model discrepancy")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Model | Probe text | Probe image | Probe tools | X6 efforts | ZCode | Docs | Magpie | Resolved | Upstream |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, id := range ids {
		raw := probes[id]
		name := caps.Normalize(id)
		z, d := matchLayers(rules, name)
		levels := stringList(raw["x6Efforts"])
		mag := catalog.EffortsOf(id)
		resolved := caps.Resolve(id, caps.Input{
			X6Efforts: levels, X6Known: raw["x6Efforts"] != nil,
			MagpieEfforts: mag,
			MagpieContext: catalog.ContextOf(id),
			MagpieOutput:  catalog.OutputOf(id),
		})
		fmt.Fprintf(w, "| `%s` | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			id, probeText(raw), probeField(raw, "image"), probeField(raw, "tools"),
			joinOr(levels, "—"), layerCell(z), layerCell(d), joinOr(mag, "—"),
			resolvedCell(resolved), joinOr(caps.Upstream(id), "—"))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## Agent layer")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Agent | Protocol | Effort | Efforts the agent can name | Config |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- |")
	for _, a := range caps.Agents() {
		fmt.Fprintf(w, "| %s (`%s`) | %s `%s` | %s | %s | `%s` |\n",
			a.Name, a.ID, a.Protocol, a.Path, a.EffortWhere, joinOr(a.EffortNames, "model's own"), a.ConfigFile)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## Overrides")
	fmt.Fprintln(w)
	ovs := caps.Overrides()
	if len(ovs) == 0 {
		fmt.Fprintln(w, "None.")
		return nil
	}
	fmt.Fprintln(w, "| Agent | Model | Skip | Strip images | Strip tools | Efforts | Note |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, o := range ovs {
		fmt.Fprintf(w, "| `%s` | `%s` | %v | %v | %v | %s | %s |\n",
			o.Agent, o.Model, o.Skip, o.StripImages, o.StripTools, joinOr(o.Efforts, "—"), o.Note)
	}
	return nil
}

func loadRules(path string) ([]ruleRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Rules []ruleRow `json:"rules"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	var out []ruleRow
	for _, r := range doc.Rules {
		re, err := regexp.Compile("(?i)" + r.Match)
		if err != nil {
			continue
		}
		if re.MatchString("gemini-4-argon") && re.MatchString("gpt-6-sol") && re.MatchString("glm-5.4") {
			continue
		}
		r.re = re
		out = append(out, r)
	}
	return out, nil
}

func matchLayers(rules []ruleRow, name string) (z, doc *ruleRow) {
	for i := range rules {
		if rules[i].re == nil || !rules[i].re.MatchString(name) {
			continue
		}
		if rules[i].Layer == "docs" {
			row := rules[i]
			doc = &row
			continue
		}
		if len(rules[i].Efforts) > 0 || rules[i].Context > 0 || rules[i].Vision != nil {
			row := rules[i]
			z = &row
		}
	}
	return z, doc
}

func layerCell(r *ruleRow) string {
	if r == nil {
		return "—"
	}
	parts := []string{}
	if len(r.Efforts) > 0 {
		parts = append(parts, strings.Join(r.Efforts, ","))
	}
	if r.Thinking != "" {
		parts = append(parts, "thinking "+r.Thinking)
	}
	if r.Vision != nil {
		parts = append(parts, fmt.Sprintf("vision %v", *r.Vision))
	}
	if len(parts) == 0 {
		return "matched, no efforts"
	}
	return strings.Join(parts, "; ")
}

func resolvedCell(f caps.Fact) string {
	s := joinOr(f.Efforts, "no efforts")
	if f.DefaultEffort != "" {
		s += " default " + f.DefaultEffort
	}
	if f.Thinking != "" {
		s += " thinking " + f.Thinking
	}
	if len(f.Conflicts) > 0 {
		s += fmt.Sprintf(" (%d conflicts)", len(f.Conflicts))
	}
	return s
}

func probeText(raw map[string]any) string {
	low := statusOf(raw, "low")
	high := statusOf(raw, "high")
	if low == "" && high == "" {
		return "—"
	}
	return "low " + low + ", high " + high
}

func probeField(raw map[string]any, key string) string {
	v, ok := raw[key]
	if !ok || v == nil {
		return "—"
	}
	switch n := v.(type) {
	case float64:
		return fmt.Sprintf("%.0f", n)
	default:
		return fmt.Sprint(v)
	}
}

func statusOf(raw map[string]any, key string) string {
	m, _ := raw[key].(map[string]any)
	if m == nil {
		return ""
	}
	switch n := m["status"].(type) {
	case float64:
		return fmt.Sprintf("%.0f", n)
	case string:
		return n
	default:
		if m["status"] == nil {
			return ""
		}
		return fmt.Sprint(m["status"])
	}
}

func stringList(v any) []string {
	items, _ := v.([]any)
	var out []string
	for _, e := range items {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func joinOr(s []string, empty string) string {
	if len(s) == 0 {
		return empty
	}
	return strings.Join(s, ",")
}
