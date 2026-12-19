package relayhome

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/yetone/magpie/internal/caps"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// catalogPage is an optional notice beside the relay's /v1/models list.
// A missing page, or one that does not parse, leaves the saved list.
const catalogPage = "https://x6.ai/relay/catalog.json"

type notice struct {
	Revision string `json:"revision"`
	Banner   string `json:"banner"`
}

// RefreshResult is what 更新模型 reports. Saved means the relay could not
// be asked and the list already stored is unchanged.
type RefreshResult struct {
	Models   int    `json:"models"`
	Revision string `json:"revision,omitempty"`
	Banner   string `json:"banner,omitempty"`
	Saved    bool   `json:"saved,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Refresh asks the saved X6 provider for /v1/models again and reads the
// optional notice. A failure keeps the list already stored.
func Refresh(ctx context.Context) RefreshResult {
	out := RefreshResult{}
	if n, err := readNotice(); err == nil {
		out.Revision, out.Banner = n.Revision, n.Banner
	}
	p, err := provider.Find("x6-relay")
	if err != nil {
		out.Saved = true
		out.Error = "no X6 account saved"
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	ms, ferr := p.Fetch(ctx)
	if ferr != nil {
		out.Saved = true
		out.Error = ferr.Error()
	} else {
		out.Models = len(ms)
		out.Saved = false
		out.Error = ""
		// 更新 is 刷新 and 重新接入 at once: every connected app's model
		// list is written from the list just fetched, changed or not (a
		// file another program held at the last sync is written now)
		SyncWired()
	}
	if n, err := fetchNotice(ctx); err == nil {
		out.Revision, out.Banner = n.Revision, n.Banner
		_ = writeNotice(n)
	}
	return out
}

// RefreshRules fetches the signed rules. A file that does not verify
// leaves the document already in use.
func RefreshRules(ctx context.Context) caps.FetchResult {
	return caps.Refresh(ctx, settings.Dir())
}

// Notice is the last optional banner, for the main screen.
func Notice() (revision, banner string) {
	n, err := readNotice()
	if err != nil {
		return "", ""
	}
	return n.Revision, n.Banner
}

func noticePath() string { return filepath.Join(settings.Dir(), "relay-catalog.json") }

func readNotice() (notice, error) {
	var n notice
	b, err := os.ReadFile(noticePath())
	if err != nil {
		return n, err
	}
	err = json.Unmarshal(b, &n)
	return n, err
}

func writeNotice(n notice) error {
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(settings.Dir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(noticePath(), append(b, '\n'), 0o600)
}

func fetchNotice(ctx context.Context) (notice, error) {
	var n notice
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogPage, nil)
	if err != nil {
		return n, err
	}
	cli := &http.Client{Timeout: 4 * time.Second}
	res, err := cli.Do(req)
	if err != nil {
		return n, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return n, errors.New(res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return n, err
	}
	if json.Unmarshal(b, &n) != nil || (n.Revision == "" && n.Banner == "") {
		return notice{}, errors.New("catalog notice is not a revision and a banner")
	}
	return n, nil
}
