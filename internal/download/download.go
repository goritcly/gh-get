package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Fetch tries each URL in order (mirror first, direct as fallback), with
// retries and resume support. A completed file of the expected size in dest
// is treated as a cache hit.
func Fetch(ctx context.Context, hc *http.Client, urls []string, dest string, wantSize int64) error {
	if fi, err := os.Stat(dest); err == nil && fi.Size() > 0 && (wantSize <= 0 || fi.Size() == wantSize) {
		fmt.Fprintf(os.Stderr, "==> Using cached %s\n", dest)
		return nil
	}
	part := dest + ".part"
	var lastErr error
	for i, u := range urls {
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt) * time.Second)
			}
			lastErr = fetchOnce(ctx, hc, u, part, wantSize)
			if lastErr == nil {
				return os.Rename(part, dest)
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		if i < len(urls)-1 {
			fmt.Fprintf(os.Stderr, "==> Source failed (%v), trying next source\n", lastErr)
		}
	}
	return fmt.Errorf("all download sources failed: %w", lastErr)
}

func fetchOnce(ctx context.Context, hc *http.Client, url, part string, wantSize int64) error {
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return err
	}
	offset := fi.Size()
	if wantSize > 0 && offset > wantSize {
		offset = 0
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		if offset > 0 {
			if err := f.Truncate(0); err != nil {
				return err
			}
			offset = 0
		}
	case http.StatusPartialContent:
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return err
		}
	case http.StatusRequestedRangeNotSatisfiable:
		if wantSize > 0 && offset == wantSize {
			return nil
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
		return errors.New("stale partial file reset, retrying from start")
	default:
		return fmt.Errorf("HTTP %s", resp.Status)
	}

	total := int64(-1)
	if resp.ContentLength >= 0 {
		total = offset + resp.ContentLength
	} else if wantSize > 0 {
		total = wantSize
	}

	fmt.Fprintf(os.Stderr, "==> Downloading %s\n", url)
	buf := make([]byte, 32*1024)
	done := offset
	start := time.Now()
	lastPrint := time.Time{}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			done += int64(n)
			if time.Since(lastPrint) > 200*time.Millisecond {
				printProgress(done, offset, total, start)
				lastPrint = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	printProgress(done, offset, total, start)
	fmt.Fprintln(os.Stderr)

	if wantSize > 0 && done != wantSize {
		return fmt.Errorf("size mismatch: got %d bytes, want %d", done, wantSize)
	}
	return nil
}

func printProgress(done, base, total int64, start time.Time) {
	elapsed := time.Since(start).Seconds()
	speed := float64(0)
	if elapsed > 0 {
		speed = float64(done-base) / elapsed
	}
	if total > 0 {
		fmt.Fprintf(os.Stderr, "\r    %5.1f%% (%s / %s) %s/s   ",
			float64(done)/float64(total)*100, human(done), human(total), human(int64(speed)))
	} else {
		fmt.Fprintf(os.Stderr, "\r    %s %s/s   ", human(done), human(int64(speed)))
	}
}

func human(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}
