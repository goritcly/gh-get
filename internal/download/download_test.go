package download

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func serve(t *testing.T, body string, supportRange bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if supportRange {
			if rng := r.Header.Get("Range"); strings.HasPrefix(rng, "bytes=") {
				start, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-"))
				if start >= len(body) {
					w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
					return
				}
				w.Header().Set("Content-Length", strconv.Itoa(len(body)-start))
				w.WriteHeader(http.StatusPartialContent)
				fmt.Fprint(w, body[start:])
				return
			}
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		fmt.Fprint(w, body)
	}))
}

func TestFetchSuccess(t *testing.T) {
	body := strings.Repeat("deb-content-", 1000)
	srv := serve(t, body, false)
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "pkg.deb")
	err := Fetch(context.Background(), srv.Client(), []string{srv.URL}, dest, int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != body {
		t.Fatal("content mismatch")
	}
}

func TestFetchFallback(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()
	body := "good-content"
	good := serve(t, body, false)
	defer good.Close()

	dest := filepath.Join(t.TempDir(), "pkg.deb")
	err := Fetch(context.Background(), good.Client(), []string{bad.URL, good.URL}, dest, int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != body {
		t.Fatal("fallback content mismatch")
	}
}

func TestFetchResume(t *testing.T) {
	body := strings.Repeat("x", 4096)
	srv := serve(t, body, true)
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "pkg.deb")
	if err := os.WriteFile(dest+".part", []byte(body[:1024]), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Fetch(context.Background(), srv.Client(), []string{srv.URL}, dest, int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != body {
		t.Fatalf("resume content mismatch: got %d bytes", len(got))
	}
}

func TestFetchCacheHit(t *testing.T) {
	body := "cached"
	dest := filepath.Join(t.TempDir(), "pkg.deb")
	if err := os.WriteFile(dest, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	err := Fetch(context.Background(), srv.Client(), []string{srv.URL}, dest, int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("expected cache hit, server was called")
	}
}

func TestFetchSizeMismatch(t *testing.T) {
	srv := serve(t, "short", false)
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "pkg.deb")
	err := Fetch(context.Background(), srv.Client(), []string{srv.URL}, dest, 999)
	if err == nil {
		t.Fatal("expected size mismatch error")
	}
}
