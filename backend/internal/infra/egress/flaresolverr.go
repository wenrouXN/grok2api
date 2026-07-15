package egress

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	application "github.com/chenyme/grok2api/backend/internal/application/egress"
)

// FlareSolverrConfig controls optional automatic Cloudflare clearance refresh.
// Official Go docs say first-party only none/manual; this is a local experimental patch.
type FlareSolverrConfig struct {
	Enabled     bool
	URL         string
	MaxTimeout  time.Duration
	TargetURL   string
	MinInterval time.Duration
}

type flareCookie struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Domain string `json:"domain"`
}

type flareSolution struct {
	URL       string        `json:"url"`
	Status    int           `json:"status"`
	Cookies   []flareCookie `json:"cookies"`
	UserAgent string        `json:"userAgent"`
}

type flareResponse struct {
	Status   string        `json:"status"`
	Message  string        `json:"message"`
	Solution *flareSolution `json:"solution"`
}

type clearanceResult struct {
	Cookies   string
	UserAgent string
}

func (c FlareSolverrConfig) normalized() FlareSolverrConfig {
	out := c
	out.URL = strings.TrimRight(strings.TrimSpace(out.URL), "/")
	if out.MaxTimeout <= 0 {
		out.MaxTimeout = 90 * time.Second
	}
	if out.MinInterval <= 0 {
		out.MinInterval = 45 * time.Second
	}
	if strings.TrimSpace(out.TargetURL) == "" {
		out.TargetURL = "https://grok.com/"
	}
	return out
}

func (m *Manager) solveClearance(ctx context.Context, proxyURL string) (clearanceResult, error) {
	cfg := m.flare.normalized()
	if !cfg.Enabled || cfg.URL == "" {
		return clearanceResult{}, fmt.Errorf("FlareSolverr 未启用")
	}
	endpoint := cfg.URL
	if !strings.HasSuffix(endpoint, "/v1") {
		endpoint += "/v1"
	}
	body := map[string]any{
		"cmd":        "request.get",
		"url":        cfg.TargetURL,
		"maxTimeout": int(cfg.MaxTimeout / time.Millisecond),
	}
	if proxy := strings.TrimSpace(proxyURL); proxy != "" {
		// FlareSolverr expects host-reachable proxy URL.
		body["proxy"] = map[string]string{"url": proxy}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return clearanceResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return clearanceResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: cfg.MaxTimeout + 15*time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return clearanceResult{}, err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return clearanceResult{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return clearanceResult{}, fmt.Errorf("FlareSolverr HTTP %d: %s", resp.StatusCode, truncate(string(payload), 200))
	}
	var decoded flareResponse
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return clearanceResult{}, err
	}
	if !strings.EqualFold(decoded.Status, "ok") || decoded.Solution == nil {
		return clearanceResult{}, fmt.Errorf("FlareSolverr 失败: %s", strings.TrimSpace(decoded.Message))
	}
	parts := make([]string, 0, 4)
	for _, cookie := range decoded.Solution.Cookies {
		name := strings.TrimSpace(cookie.Name)
		value := strings.TrimSpace(cookie.Value)
		if name == "" || value == "" {
			continue
		}
		lower := strings.ToLower(name)
		if lower == "cf_clearance" || lower == "__cf_bm" || lower == "_cfuvid" || strings.HasPrefix(lower, "cf_chl_") {
			parts = append(parts, lower+"="+value)
		}
	}
	cookies := application.SanitizeCloudflareCookies(strings.Join(parts, "; "))
	if cookies == "" || !strings.Contains(cookies, "cf_clearance=") {
		return clearanceResult{}, fmt.Errorf("FlareSolverr 未返回 cf_clearance")
	}
	return clearanceResult{Cookies: cookies, UserAgent: strings.TrimSpace(decoded.Solution.UserAgent)}, nil
}

func hostReachableProxyURL(proxyURL string) string {
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return ""
	}
	parsed, err := url.Parse(proxyURL)
	if err != nil {
		return proxyURL
	}
	host := parsed.Hostname()
	// docker bridge gateway -> host LAN IP for FlareSolverr container on another network
	switch host {
	case "172.24.0.1", "172.17.0.1", "host.docker.internal", "127.0.0.1", "localhost":
		parsed.Host = strings.Replace(parsed.Host, host, "192.168.1.68", 1)
		return parsed.String()
	}
	return proxyURL
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
