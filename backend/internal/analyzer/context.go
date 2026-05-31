package analyzer

import (
	"net/http"
	"time"

	"golang.org/x/net/html"
)

type PageContext struct {
	URL             string
	FinalURL        string
	StatusCode      int
	ResponseTime    time.Duration
	Headers         http.Header
	Body            []byte
	Document        *html.Node
	HasHTTPS        bool
	ContentLength   int64
	UsesCompression bool
}
