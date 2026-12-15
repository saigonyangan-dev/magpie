package caps

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Codex's Persistent (持续, "Keep working on long-running tasks") is GPT-6.3
// Astra's mode for working one task for up to a day. Codex keeps
// "persistent" as the setting and asks the Responses API for
// reasoning.effort "disabled", the API's word for it (codex-rs
// openai_models/reasoning_effort.rs; yetone/magpie abf64d513, b6fd79bd6).
// x6 takes "disabled" on gpt-6.3-astra's Responses API (200) and turns
// "persistent" away (400), 2026-12-14.
//
// The model's levels in a rule (efforts) stay the seven API levels: a
// launcher before v0.1.29 fits any level it doesn't know to the model's
// first one, so the level is said in a field of its own,
// persistentEffort, which those launchers ignore. Fact.Levels adds
// "persistent" after the model's levels for the agents' lists.

// PersistentLevel is the level agents are offered and send.
const PersistentLevel = "persistent"

// persistentOff in a rule's persistentEffort says the model has none.
const persistentOff = "off"

// astraFamily is a bare GPT Astra id with its version, a dated snapshot
// allowed: gpt-6.3-astra, gpt-7-astra, gpt-6.3-astra-2026-12-10.
var astraFamily = regexp.MustCompile(`^gpt-(\d+)(?:\.(\d+))?-astra(?:-\d{4}-\d{2}-\d{2})?$`)

// builtinPersistent is the family rule used when no signed rule names the
// model's persistentEffort: GPT Astra from 6.3 on, as Codex lists it
// (provider.OffersPersistent upstream). Not 6.2 Astra, nor Sol, Terra or
// Luna.
func builtinPersistent(name string) bool {
	m := astraFamily.FindStringSubmatch(name)
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[1])
	minor := 0
	if m[2] != "" {
		minor, _ = strconv.Atoi(m[2])
	}
	return major > 6 || major == 6 && minor >= 3
}

// persistentOf is the Responses word for Persistent on the normalized id:
// the last matching rule's persistentEffort, else the built-in family
// rule's "disabled". A model with no levels has none: it is asked no
// level at all.
func persistentOf(name string, efforts []string) string {
	if len(efforts) == 0 {
		return ""
	}
	said := ""
	for _, r := range rules() {
		if r.re == nil || !r.re.MatchString(name) || strings.TrimSpace(r.PersistentEffort) == "" {
			continue
		}
		said = strings.ToLower(strings.TrimSpace(r.PersistentEffort))
	}
	switch {
	case said == persistentOff:
		return ""
	case said != "":
		return said
	case builtinPersistent(name):
		return "disabled"
	}
	return ""
}

// Levels are the levels an agent's list offers for the model: its own,
// then Persistent where it has it. Persistent is last, above max, and is
// never the default (DefaultEffort is picked from Efforts alone).
func (f Fact) Levels() []string {
	if f.Persistent == "" || len(f.Efforts) == 0 || slices.Contains(f.Efforts, PersistentLevel) {
		return f.Efforts
	}
	return append(slices.Clone(f.Efforts), PersistentLevel)
}

// IsPersistent reports whether effort, asked on proto, is Codex's
// Persistent: "persistent" on any API, and "disabled" on Responses alone
// (a Chat or Anthropic "disabled" is no level, as before).
func IsPersistent(proto, effort string) bool {
	e := strings.ToLower(strings.TrimSpace(effort))
	return e == PersistentLevel || proto == "responses" && e == "disabled"
}

// stripPersistent drops the Persistent words from a list of API levels: a
// source that lists them (a relay's /v1/models some day) does not put
// them among the levels efforts are fitted to.
func stripPersistent(efforts []string) []string {
	if !slices.ContainsFunc(efforts, func(e string) bool { return IsPersistent("responses", e) }) {
		return efforts
	}
	return slices.DeleteFunc(slices.Clone(efforts), func(e string) bool { return IsPersistent("responses", e) })
}
