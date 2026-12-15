package caps

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Plan is the config one agent is given for one model.
type Plan struct {
	Agent       string   `json:"agent"`
	Model       string   `json:"model"`
	Protocol    string   `json:"protocol"`
	Path        string   `json:"path,omitempty"`
	EffortWhere string   `json:"effortWhere,omitempty"`
	Effort      string   `json:"effort,omitempty"`
	Efforts     []string `json:"efforts,omitempty"`
	Context     int      `json:"context,omitempty"`
	MaxOutput   int      `json:"maxOutput,omitempty"`
	Image       bool     `json:"image"`
	Tools       bool     `json:"tools"`
	Stream      bool     `json:"stream"`
	ConfigFile  string   `json:"configFile,omitempty"`
	ConfigKeys  []string `json:"configKeys,omitempty"`
	Skip        bool     `json:"skip,omitempty"`
	Note        string   `json:"note,omitempty"`
}

// PlanFor is the config written for agent and model, after the model
// fact and any pair override.
func PlanFor(agentID, modelID string, fact Fact) Plan {
	ag, _ := Agent(agentID)
	ov, has := matchOverride(agentID, modelID)
	efforts := append([]string(nil), fact.Efforts...)
	thinking := fact.Thinking
	if has && len(ov.Efforts) > 0 {
		efforts = append([]string(nil), ov.Efforts...)
	}
	if has && ov.Thinking != "" {
		thinking = ov.Thinking
	}
	offered := offer(efforts, ag.EffortNames)
	def := fact.DefaultEffort
	if def == "" && len(offered) > 0 {
		def = offered[len(offered)-1]
	}
	if def != "" && len(offered) > 0 {
		def = Nearest(def, offered)
	}
	image := fact.Vision
	if fact.VisionSet && !fact.Vision {
		image = false
	}
	if has && ov.StripImages {
		image = false
	}
	tools := true
	if fact.ToolsSet && !fact.Tools {
		tools = false
	}
	if has && ov.StripTools {
		tools = false
	}
	p := Plan{
		Agent: agentID, Model: Normalize(modelID), Protocol: ag.Protocol, Path: ag.Path,
		EffortWhere: ag.EffortWhere, Effort: def, Efforts: offered,
		Context: fact.Context, MaxOutput: fact.MaxOutput, Image: image, Tools: tools,
		Stream: ag.Stream, ConfigFile: ag.ConfigFile, ConfigKeys: ag.ConfigKeys,
	}
	if thinking == "forced" && p.Note == "" {
		p.Note = "thinking is forced"
	}
	if has && ov.Skip {
		p.Skip = true
		p.Note = ov.Note
	} else if has && ov.Note != "" {
		p.Note = ov.Note
	}
	return p
}

func offer(model, agent []string) []string {
	if len(model) == 0 {
		return nil
	}
	if len(agent) == 0 {
		return append([]string(nil), model...)
	}
	var out []string
	for _, m := range model {
		for _, a := range agent {
			if strings.EqualFold(m, a) {
				out = append(out, m)
				break
			}
		}
	}
	if len(out) == 0 {
		return append([]string(nil), model...)
	}
	return out
}

// StripsImages reports whether a signed override tells every agent to
// leave images off this model. The catalog then lists it as text-only,
// so an agent does not send a picture the relay will refuse.
func StripsImages(id string) bool {
	ov, ok := matchOverride("*", id)
	return ok && ov.StripImages
}

// Hidden reports whether a signed override tells every agent to leave
// this model out of the list. A skip for one agent does not hide it.
func Hidden(id string) bool {
	ov, ok := matchOverride("*", id)
	if !ok || !ov.Skip {
		return false
	}
	agent := strings.ToLower(strings.TrimSpace(ov.Agent))
	return agent == "*" || agent == ""
}

func matchOverride(agent, model string) (Override, bool) {
	agent = strings.ToLower(strings.TrimSpace(agent))
	model = Normalize(model)
	var star Override
	var starOK bool
	for _, o := range Overrides() {
		oa := strings.ToLower(strings.TrimSpace(o.Agent))
		om := Normalize(o.Model)
		if om != model && om != "*" && o.Model != "*" {
			continue
		}
		if oa == agent && (om == model || om == "*" || o.Model == "*") {
			return o, true
		}
		if oa == "*" && (om == model || om == "*" || o.Model == "*") {
			star, starOK = o, true
		}
	}
	return star, starOK
}

// Adapt rewrites an upstream body for this agent and model using the
// rules in memory. The next request sees a document installed while
// the process is running.
func Adapt(agent, model, proto string, body []byte) []byte {
	return Rewrite(agent, model, proto, body, Resolve(model, Input{}))
}

// Rewrite maps the effort onto a level the model accepts, forces
// thinking when the model requires it, and drops an image or a tool
// list the pair says the model will refuse.
func Rewrite(agent, model, proto string, body []byte, fact Fact) []byte {
	if !json.Valid(body) {
		return body
	}
	ov, has := matchOverride(agent, model)
	efforts := fact.Efforts
	thinking := fact.Thinking
	if has && len(ov.Efforts) > 0 {
		efforts = ov.Efforts
	}
	if has && ov.Thinking != "" {
		thinking = ov.Thinking
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if dec.Decode(&m) != nil {
		return body
	}
	if asked := effortOf(proto, m); asked != "" && len(efforts) > 0 && IsPersistent(proto, asked) {
		// Codex's Persistent: the model's own word for it on Responses
		// ("disabled"), else its strongest level, where the API can't say
		// it, the model has none, or a pair override set its levels
		// (persistent.go)
		next := Nearest("max", efforts)
		if proto == "responses" && fact.Persistent != "" && !(has && len(ov.Efforts) > 0) {
			next = fact.Persistent
		}
		if next != "" && next != asked {
			setEffort(proto, m, next)
		}
	} else if asked != "" && len(efforts) > 0 {
		if next := Nearest(asked, efforts); next != "" && !strings.EqualFold(next, asked) {
			setEffort(proto, m, next)
		}
	} else if thinking == "forced" && len(efforts) > 0 && effortOf(proto, m) == "" {
		def := fact.DefaultEffort
		if def == "" {
			def = efforts[len(efforts)-1]
		}
		if next := Nearest(def, efforts); next != "" {
			setEffort(proto, m, next)
		}
	}
	if thinking == "forced" {
		forceThinking(proto, m)
	}
	stripImage := has && ov.StripImages
	if fact.VisionSet && !fact.Vision {
		stripImage = true
	}
	if stripImage {
		dropImages(proto, m)
	}
	if has && ov.StripTools || (fact.ToolsSet && !fact.Tools) {
		delete(m, "tools")
		delete(m, "tool_choice")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(m) != nil {
		return body
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func effortOf(proto string, m map[string]any) string {
	switch proto {
	case "chat":
		return str(m["reasoning_effort"])
	case "responses":
		r, _ := m["reasoning"].(map[string]any)
		if r == nil {
			return ""
		}
		return str(r["effort"])
	case "anthropic":
		oc, _ := m["output_config"].(map[string]any)
		if oc == nil {
			return ""
		}
		return str(oc["effort"])
	case "gemini":
		gc, _ := m["generationConfig"].(map[string]any)
		if gc == nil {
			return ""
		}
		tc, _ := gc["thinkingConfig"].(map[string]any)
		if tc == nil {
			return ""
		}
		return str(tc["thinkingLevel"])
	default:
		if s := str(m["reasoning_effort"]); s != "" {
			return s
		}
		return ""
	}
}

func setEffort(proto string, m map[string]any, effort string) {
	switch proto {
	case "responses":
		r, _ := m["reasoning"].(map[string]any)
		if r == nil {
			r = map[string]any{}
		}
		r["effort"] = effort
		m["reasoning"] = r
	case "anthropic":
		oc, _ := m["output_config"].(map[string]any)
		if oc == nil {
			oc = map[string]any{}
		}
		oc["effort"] = effort
		m["output_config"] = oc
	case "gemini":
		gc, _ := m["generationConfig"].(map[string]any)
		if gc == nil {
			gc = map[string]any{}
		}
		tc, _ := gc["thinkingConfig"].(map[string]any)
		if tc == nil {
			tc = map[string]any{}
		}
		tc["thinkingLevel"] = effort
		gc["thinkingConfig"] = tc
		m["generationConfig"] = gc
	default:
		m["reasoning_effort"] = effort
	}
}

func forceThinking(proto string, m map[string]any) {
	switch proto {
	case "gemini":
		gc, _ := m["generationConfig"].(map[string]any)
		if gc == nil {
			gc = map[string]any{}
		}
		tc, _ := gc["thinkingConfig"].(map[string]any)
		if tc == nil {
			tc = map[string]any{}
		}
		if str(tc["thinkingLevel"]) == "" {
			tc["thinkingLevel"] = "high"
		}
		gc["thinkingConfig"] = tc
		m["generationConfig"] = gc
	default:
		th, _ := m["thinking"].(map[string]any)
		if th == nil {
			th = map[string]any{}
		}
		if !strings.EqualFold(str(th["type"]), "enabled") && !strings.EqualFold(str(th["type"]), "adaptive") {
			th["type"] = "enabled"
		}
		m["thinking"] = th
	}
}

func dropImages(proto string, m map[string]any) {
	switch proto {
	case "anthropic", "chat":
		msgs, _ := m["messages"].([]any)
		for _, raw := range msgs {
			msg, _ := raw.(map[string]any)
			if msg == nil {
				continue
			}
			parts, ok := msg["content"].([]any)
			if !ok {
				continue
			}
			var keep []any
			for _, p := range parts {
				part, _ := p.(map[string]any)
				if part == nil {
					keep = append(keep, p)
					continue
				}
				t := str(part["type"])
				if t == "image" || t == "image_url" {
					keep = append(keep, map[string]any{"type": "text", "text": ImageNote})
					continue
				}
				keep = append(keep, p)
			}
			if len(keep) == 0 {
				msg["content"] = ImageNote
			} else {
				msg["content"] = keep
			}
		}
	case "responses":
		// A Responses body carries the picture as input_image. The same
		// models that refuse an image on chat refuse it here, and a
		// fallback onto Responses must not send the picture the rule
		// already dropped.
		items, _ := m["input"].([]any)
		if items == nil {
			break
		}
		var next []any
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if item == nil {
				next = append(next, raw)
				continue
			}
			if str(item["type"]) == "input_image" || str(item["type"]) == "image_url" {
				next = append(next, map[string]any{"type": "input_text", "text": ImageNote})
				continue
			}
			parts, ok := item["content"].([]any)
			if ok {
				var keep []any
				for _, p := range parts {
					part, _ := p.(map[string]any)
					if part == nil {
						keep = append(keep, p)
						continue
					}
					t := str(part["type"])
					if t == "input_image" || t == "image" || t == "image_url" {
						keep = append(keep, map[string]any{"type": "input_text", "text": ImageNote})
						continue
					}
					keep = append(keep, p)
				}
				if len(keep) == 0 {
					item["content"] = ImageNote
				} else {
					item["content"] = keep
				}
			}
			next = append(next, item)
		}
		m["input"] = next
	case "gemini":
		contents, _ := m["contents"].([]any)
		for _, raw := range contents {
			c, _ := raw.(map[string]any)
			if c == nil {
				continue
			}
			parts, _ := c["parts"].([]any)
			var keep []any
			for _, p := range parts {
				part, _ := p.(map[string]any)
				if part != nil && part["inlineData"] != nil {
					keep = append(keep, map[string]any{"text": ImageNote})
					continue
				}
				keep = append(keep, p)
			}
			c["parts"] = keep
		}
	}
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}
