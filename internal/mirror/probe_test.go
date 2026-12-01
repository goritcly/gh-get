package mirror

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbe(t *testing.T) {
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("probe"))
	}))
	defer fast.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.Write([]byte("probe"))
	}))
	defer slow.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer broken.Close()

	probeURL := fast.URL + "/probe.txt"
	templates := []string{
		"",
		fast.URL + "/{url}",
		slow.URL + "/{url}",
		broken.URL + "/{url}",
		"http://127.0.0.1:1/{url}",
	}
	results := Probe(context.Background(), fast.Client(), templates, probeURL, 5*time.Second)
	if len(results) != len(templates) {
		t.Fatalf("got %d results", len(results))
	}
	if !results[0].OK || !results[1].OK || !results[2].OK {
		t.Fatalf("expected direct/fast/slow OK: %+v", results)
	}
	if results[3].OK || results[4].OK {
		t.Fatalf("expected broken/unreachable to fail: %+v", results)
	}
	if results[2].Latency < 100*time.Millisecond {
		t.Fatalf("slow probe latency too small: %v", results[2].Latency)
	}
}
