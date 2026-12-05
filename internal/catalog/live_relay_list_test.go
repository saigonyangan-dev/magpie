package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestFetchRelayListFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[
			{"id":"deepseek/deepseek-flash-discount","context_length":1048576,"max_output_tokens":393216,
			 "reasoning_efforts":["low","high","max"],
			 "supported_parameters":["max_tokens","reasoning_effort","temperature","tools","tool_choice"],
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]}},
			{"id":"zhipu/glm-5.3-discount","context_length":1000000,"max_output_tokens":131072,
			 "reasoning_efforts":["low","high","max"],
			 "supported_parameters":["max_tokens","tools"],
			 "architecture":{"input_modalities":["text"],"output_modalities":["text"]}},
			{"id":"anthropic/claude-fable-5-2-discount","context_length":1000000,"max_output_tokens":128000,
			 "reasoning_efforts":["low","medium","high","xhigh","max"],"force_adaptive_thinking":true,
			 "supported_parameters":["max_tokens","thinking","reasoning_effort","tools"],
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]}},
			{"id":"qwen/qwen3.7-max-discount","reasoning_efforts":null,
			 "supported_parameters":["max_tokens","reasoning","temperature"],
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]}},
			{"id":"xai/grok-4.7-discount","context_length":500000,
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},
			 "top_provider":{"context_length":500000,"max_completion_tokens":128000}}
		]}`))
	}))
	defer srv.Close()
	ms, err := FetchURL(context.Background(), srv.URL+"/v1/models", "", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Model{}
	for _, m := range ms {
		by[m.ID] = m
	}
	flash := by["deepseek/deepseek-flash-discount"]
	if !flash.Images || flash.ImageInput == nil || !*flash.ImageInput || !slices.Equal(flash.InputModalities, []string{"text", "image"}) {
		t.Fatalf("flash images: %+v", flash)
	}
	if flash.Context != 1048576 || flash.Output != 393216 || !slices.Equal(flash.Efforts, []string{"low", "high", "max"}) || !flash.EffortsKnown {
		t.Fatalf("flash limits: %+v", flash)
	}
	glm := by["zhipu/glm-5.3-discount"]
	if glm.Images || glm.ImageInput == nil || *glm.ImageInput {
		t.Fatalf("glm should be text only: %+v", glm)
	}
	fable := by["anthropic/claude-fable-5-2-discount"]
	if !fable.ForceAdaptive || !fable.Images || fable.Temperature == nil || *fable.Temperature {
		t.Fatalf("fable adaptive/images/temperature: %+v", fable)
	}
	qwen := by["qwen/qwen3.7-max-discount"]
	if !qwen.EffortsKnown || len(qwen.Efforts) != 0 || !qwen.Reasoning {
		t.Fatalf("qwen named no levels but thinks: %+v", qwen)
	}
	grok := by["xai/grok-4.7-discount"]
	if grok.Output != 128000 || grok.Context != 500000 {
		t.Fatalf("grok limits: %+v", grok)
	}
}
