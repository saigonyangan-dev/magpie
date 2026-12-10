//go:build !relayonly

package gateway

import "testing"

func TestStockLeavesABusy400(t *testing.T) {
	body := []byte(`{"error":{"message":"服务暂时不可用，请稍后重试"}}`)
	if requestBusy(400, body) {
		t.Fatal("stock asked a 400 again")
	}
}
