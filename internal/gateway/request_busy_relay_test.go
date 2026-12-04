//go:build relayonly

package gateway

import (
	"net/http"
	"testing"
)

func TestRelayBusy400IsAskedAgain(t *testing.T) {
	body := []byte(`{"error":{"message":"服务暂时不可用，请稍后重试"}}`)
	if !requestBusy(http.StatusBadRequest, body) {
		t.Fatal("a relay busy 400 was not asked again")
	}
	if busy(http.StatusBadRequest, body) {
		t.Fatal("patience would wait out a 400 that may not clear")
	}
	wait, ok := passing(http.StatusBadRequest, nil, body, 0)
	if !ok || wait <= 0 {
		t.Fatalf("passing = %v %s", ok, wait)
	}
	if _, ok := passing(http.StatusBadRequest, nil, body, lastRetries); ok {
		t.Fatal("retried past the same-account limit")
	}
	eng := []byte(`{"error":{"message":"The service is temporarily unavailable. Please retry later."}}`)
	if !requestBusy(http.StatusBadRequest, eng) {
		t.Fatal("english busy 400 was left")
	}
	wall := []byte(`{"error":{"code":"user_model_rate_limited","message":"您的模型请求频率超限，请稍后重试"}}`)
	if requestBusy(http.StatusBadRequest, wall) {
		t.Fatal("a rate wall was taken for a moment's busy")
	}
	fault := []byte(`{"error":{"message":"messages: field required"}}`)
	if requestBusy(http.StatusBadRequest, fault) {
		t.Fatal("a bad request was asked again")
	}
	if requestBusy(http.StatusBadGateway, body) {
		t.Fatal("a 502 went through the 400 path")
	}
}
