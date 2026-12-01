package mirror

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ProbeResult struct {
	Template string
	OK       bool
	Latency  time.Duration
	Err      error
}

// Probe fetches probeURL through each template concurrently and measures
// latency. An empty template means direct (no mirror).
func Probe(ctx context.Context, hc *http.Client, templates []string, probeURL string, timeout time.Duration) []ProbeResult {
	results := make([]ProbeResult, len(templates))
	var wg sync.WaitGroup
	for i, tmpl := range templates {
		wg.Add(1)
		go func(i int, tmpl string) {
			defer wg.Done()
			results[i] = probeOne(ctx, hc, tmpl, probeURL, timeout)
		}(i, tmpl)
	}
	wg.Wait()
	return results
}

func probeOne(ctx context.Context, hc *http.Client, tmpl, probeURL string, timeout time.Duration) ProbeResult {
	res := ProbeResult{Template: tmpl}
	u := probeURL
	if tmpl != "" {
		u = strings.ReplaceAll(tmpl, "{url}", probeURL)
	}
	pctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, u, nil)
	if err != nil {
		res.Err = err
		return res
	}
	resp, err := hc.Do(req)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		res.Err = fmt.Errorf("HTTP %s", resp.Status)
		return res
	}
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		res.Err = err
		return res
	}
	res.OK = true
	res.Latency = time.Since(start)
	return res
}
