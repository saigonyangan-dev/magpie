//go:build !relayonly

package gateway

// requestBusy reports a 400 whose words say the vendor was busy for a
// moment. Stock builds leave every 400 with the client: a 400 is the
// request's. The relay build asks the same account again.
func requestBusy(status int, body []byte) bool { return false }
