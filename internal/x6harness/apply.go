package x6harness

import (
	"context"
	"time"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// ApplyKey saves the X6 provider on line using the device API key, then
// loads its models. The key is saved before the model list is asked, so a
// list that fails does not drop the key. Tests replace it.
var ApplyKey = applyKey

func applyKey(line Line, apiKey string) (int, error) {
	p, err := provider.FromPreset("x6-relay")
	if err != nil {
		return 0, err
	}
	p.Key = apiKey
	p.Chat = line.OpenAIBase()
	p.Responses = line.OpenAIBase()
	p.Anthropic = line.Data
	if err := provider.Save(p); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	models, err := p.List(ctx)
	if err != nil {
		return 0, err
	}
	if err := catalog.SaveLive(p.ID, p.Chat, models); err != nil {
		return len(models), err
	}
	return len(models), nil
}

// DropKey removes the X6 provider created for the device key.
var DropKey = func() error { return provider.Delete("x6-relay") }

// Unwire disconnects every agent this build is currently wired into, so
// logout does not leave Codex or Claude Code pointed at the device key.
var Unwire = func() error {
	var err error
	for _, a := range agent.All() {
		if a == nil || !a.Wired() {
			continue
		}
		if e := a.Disconnect(); e != nil && err == nil {
			err = e
		}
	}
	return err
}
