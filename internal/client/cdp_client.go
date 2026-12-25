package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

// Config controls how CDPClient connects to or launches Chrome.
type Config struct {
	// CDPURL specifies a remote Chrome DevTools endpoint:
	//   - "auto": auto-detect local Chrome's DevToolsActivePort file
	//   - "ws://..." or "http://...": connect to an existing Chrome remote debugging instance
	//   - "": launch a managed Chrome browser via chromedp
	CDPURL   string
	Headless bool
	BaseURL  string
	MinDelay time.Duration
	Timeout  time.Duration
}

// FetchResponse represents the HTTP result of a fetch() call executed inside the browser session.
type FetchResponse struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error"`
}

// CDPClient executes same-origin JSON API requests through a real Chrome session via ChromeDP.
type CDPClient struct {
	allocCancel context.CancelFunc
	tabCancel   context.CancelFunc
	tabCtx      context.Context

	baseURL  string
	minDelay time.Duration
	timeout  time.Duration

	mu      sync.Mutex
	lastReq time.Time
}

// NewCDPClient creates a ChromeDP session and loads the target origin so first-party APIs work cleanly.
func NewCDPClient(parentCtx context.Context, cfg Config) (*CDPClient, error) {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://www.adidas.jp/men"
	}
	if cfg.MinDelay <= 0 {
		cfg.MinDelay = 150 * time.Millisecond
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}

	var (
		allocCtx    context.Context
		allocCancel context.CancelFunc
	)

	cdpTarget := strings.TrimSpace(cfg.CDPURL)
	if strings.EqualFold(cdpTarget, "auto") {
		wsURL, err := discoverLocalDevToolsWS()
		if err != nil {
			return nil, fmt.Errorf("auto-detect Chrome DevToolsActivePort failed: %w", err)
		}
		cdpTarget = wsURL
	}

	if cdpTarget != "" {
		wsURL, err := resolveWSURL(cdpTarget)
		if err != nil {
			return nil, fmt.Errorf("resolve CDP URL %q: %w", cdpTarget, err)
		}
		allocCtx, allocCancel = remote.NewAllocator(parentCtx, wsURL, remote.WithDialTimeout(90*time.Second))
	} else {
		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("lang", "ja-JP"),
			chromedp.WindowSize(1440, 900),
		)
		if cfg.Headless {
			opts = append(opts, chromedp.Headless)
		} else {
			opts = append(opts, chromedp.VisibleWindow)
		}
		allocCtx, allocCancel = chromedp.NewExecAllocator(parentCtx, opts...)
	}

	tabCtx, tabCancel := chromedp.NewContext(allocCtx)

	c := &CDPClient{
		allocCancel: allocCancel,
		tabCancel:   tabCancel,
		tabCtx:      tabCtx,
		baseURL:     cfg.BaseURL,
		minDelay:    cfg.MinDelay,
		timeout:     cfg.Timeout,
	}

	if err := c.warmup(parentCtx); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// Close closes the crawler tab and releases the allocator.
func (c *CDPClient) Close() {
	if c.tabCancel != nil {
		c.tabCancel()
	}
	if c.allocCancel != nil {
		c.allocCancel()
	}
}

func (c *CDPClient) warmup(ctx context.Context) error {
	// Bind browser & target lifecycle to c.tabCtx (no short timeout),
	// so later timeout-scoped actions do not close the browser tab.
	if err := chromedp.Do(c.tabCtx); err != nil {
		return fmt.Errorf("failed to attach Chrome target: %w", err)
	}

	navCtx, cancel := context.WithTimeout(c.tabCtx, 120*time.Second)
	defer cancel()

	go func() {
		select {
		case <-ctx.Done():
			cancel()
		case <-navCtx.Done():
		}
	}()

	err := chromedp.Do(navCtx,
		chromedp.Navigate(c.baseURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(1500*time.Millisecond),
	)
	if err != nil {
		return fmt.Errorf("failed to load %s in Chrome: %w", c.baseURL, err)
	}
	pageTitle, _ := chromedp.Run(navCtx, chromedp.Title())
	currentURL, _ := chromedp.Run(navCtx, chromedp.Location())
	bodySample, _ := chromedp.Run(navCtx, chromedp.Evaluate[string](`(document.body && document.body.innerText ? document.body.innerText.slice(0, 400) : "")`))

	lowerBody := strings.ToLower(bodySample)
	if strings.Contains(lowerBody, "unable to give you access") ||
		strings.Contains(lowerBody, "security issue was automatically identified") {
		return fmt.Errorf("access denied by site WAF while loading %s (URL=%s, title=%q)", c.baseURL, currentURL, pageTitle)
	}

	return nil
}

// FetchJSON performs a single rate-limited, retry-aware GET request for a JSON endpoint.
func (c *CDPClient) FetchJSON(ctx context.Context, url string) (FetchResponse, error) {
	results, err := c.FetchBatchJSON(ctx, []string{url})
	if err != nil {
		return FetchResponse{URL: url, Error: err.Error()}, err
	}
	if len(results) == 0 {
		return FetchResponse{URL: url, Error: "empty response"}, errors.New("empty response")
	}
	return results[0], nil
}

// FetchBatchJSON fetches multiple same-origin URLs concurrently inside the browser tab via Promise.all,
// retrying transient 429 / 5xx / network errors with exponential backoff.
func (c *CDPClient) FetchBatchJSON(ctx context.Context, urls []string) ([]FetchResponse, error) {
	if len(urls) == 0 {
		return nil, nil
	}

	const maxAttempts = 3
	results := make([]FetchResponse, len(urls))
	pending := make([]int, len(urls))
	for i := range urls {
		pending[i] = i
	}

	for attempt := 1; attempt <= maxAttempts && len(pending) > 0; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		batchURLs := make([]string, len(pending))
		for i, origIdx := range pending {
			batchURLs[i] = urls[origIdx]
		}

		batchRes, err := c.evalBatchFetch(ctx, batchURLs)
		if err != nil {
			if attempt == maxAttempts {
				return nil, err
			}
			sleepWithContext(ctx, time.Duration(attempt)*1500*time.Millisecond)
			continue
		}

		var retryIndices []int
		for i, origIdx := range pending {
			if i < len(batchRes) {
				results[origIdx] = batchRes[i]
				if isRetryable(batchRes[i]) && attempt < maxAttempts {
					retryIndices = append(retryIndices, origIdx)
				}
			} else if attempt < maxAttempts {
				retryIndices = append(retryIndices, origIdx)
			}
		}

		pending = retryIndices
		if len(pending) > 0 {
			backoff := time.Duration(attempt*attempt) * 1200 * time.Millisecond
			sleepWithContext(ctx, backoff)
		}
	}

	return results, nil
}

func (c *CDPClient) evalBatchFetch(ctx context.Context, urls []string) ([]FetchResponse, error) {
	c.mu.Lock()
	if wait := c.minDelay - time.Since(c.lastReq); wait > 0 {
		time.Sleep(wait)
	}
	c.lastReq = time.Now()
	defer c.mu.Unlock()

	urlsJSON, err := json.Marshal(urls)
	if err != nil {
		return nil, err
	}

	script := fmt.Sprintf(`(async () => {
		const urls = %s;
		const results = await Promise.all(urls.map(async (u) => {
			try {
				const resp = await fetch(u, {
					method: "GET",
					credentials: "include",
					headers: { "Accept": "application/json, text/plain, */*" }
				});
				const body = await resp.text();
				return { url: u, status: resp.status, body: body, error: "" };
			} catch (e) {
				return { url: u, status: 0, body: "", error: String(e) };
			}
		}));
		return JSON.stringify(results);
	})()`, string(urlsJSON))

	evalCtx, cancel := context.WithTimeout(c.tabCtx, c.timeout)
	defer cancel()
	go func() {
		select {
		case <-ctx.Done():
			cancel()
		case <-evalCtx.Done():
		}
	}()

	raw, err := chromedp.Run(evalCtx, chromedp.Evaluate[string](script, chromedp.EvalAwaitPromise))
	if err != nil {
		return nil, fmt.Errorf("CDP fetch batch failed: %w", err)
	}

	var parsed []FetchResponse
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("decode fetch batch response: %w", err)
	}
	return parsed, nil
}

func isRetryable(r FetchResponse) bool {
	if r.Error != "" || r.Status == 0 {
		return true
	}
	return r.Status == http.StatusTooManyRequests || r.Status >= 500
}

func sleepWithContext(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

func discoverLocalDevToolsWS() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	candidates := []string{
		filepath.Join(home, ".config", "google-chrome", "DevToolsActivePort"),
		filepath.Join(home, ".config", "chromium", "DevToolsActivePort"),
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(lines) >= 2 {
			port := strings.TrimSpace(lines[0])
			wsPath := strings.TrimSpace(lines[1])
			if port != "" && strings.HasPrefix(wsPath, "/") {
				return fmt.Sprintf("ws://127.0.0.1:%s%s", port, wsPath), nil
			}
		}
	}
	return "", errors.New("DevToolsActivePort not found in ~/.config/google-chrome or ~/.config/chromium")
}

func resolveWSURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "ws://") || strings.HasPrefix(raw, "wss://") {
		return raw, nil
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		resp, err := http.Get(strings.TrimRight(raw, "/") + "/json/version")
		if err == nil {
			defer resp.Body.Close()
			var info struct {
				WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
			}
			if decErr := json.NewDecoder(resp.Body).Decode(&info); decErr == nil && info.WebSocketDebuggerURL != "" {
				return info.WebSocketDebuggerURL, nil
			}
		}
		// Fallback to Chrome 136+ DevToolsActivePort when /json/version is disabled
		if wsURL, err := discoverLocalDevToolsWS(); err == nil {
			return wsURL, nil
		}
		return "", fmt.Errorf("could not discover WebSocket URL from %s", raw)
	}
	return "", fmt.Errorf("unsupported CDP URL scheme: %s", raw)
}
