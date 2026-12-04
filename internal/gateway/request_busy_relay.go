//go:build relayonly

package gateway

import (
	"net/http"

	"github.com/yetone/magpie/internal/lazyre"
)

// requestBusy is a 400 that says the relay was busy for a moment
// ("服务暂时不可用，请稍后重试", "temporarily unavailable"). passing asks
// the same account again before the agent sees it. A rate wall that
// also says "请稍后重试" is not one, and neither is a request's own fault.
func requestBusy(status int, body []byte) bool {
	if status != http.StatusBadRequest {
		return false
	}
	w := wordsOf(body)
	if spentWords.Match(w) || tooLong(status, string(w)) || walled(body) {
		return false
	}
	return serviceBusy.Match(w)
}

// serviceBusy is the relay's own "try again" on a 400. "请稍后重试" alone
// is also how a rate wall is worded, so it is not enough.
var serviceBusy = lazyre.New(`(?i)服务暂时不可用|temporarily unavailable`)
