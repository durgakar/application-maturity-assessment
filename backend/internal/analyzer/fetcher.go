package analyzer

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const maxBodySize = 2 << 20

func FetchPage(rawURL string) (*PageContext, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	start := time.Now()
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	req.Header.Set("User-Agent", "AppMaturityAgent/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach application: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	ctx := &PageContext{
		URL:           rawURL,
		FinalURL:      resp.Request.URL.String(),
		StatusCode:    resp.StatusCode,
		ResponseTime:  time.Since(start),
		Headers:       resp.Header,
		Body:          body,
		HasHTTPS:      strings.HasPrefix(resp.Request.URL.Scheme, "https"),
		ContentLength: int64(len(body)),
	}

	encoding := resp.Header.Get("Content-Encoding")
	ctx.UsesCompression = strings.Contains(encoding, "gzip") ||
		strings.Contains(encoding, "br") ||
		strings.Contains(encoding, "deflate")

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "text/html") || strings.Contains(contentType, "application/xhtml") {
		doc, err := html.Parse(strings.NewReader(string(body)))
		if err == nil {
			ctx.Document = doc
		}
	}

	return ctx, nil
}
