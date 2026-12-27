package request

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alanjm0532/godock/internal/util"
	"golang.org/x/net/http/httpguts"
)

const responseLimit = 4 << 20

type response struct {
	code                     int
	elapsed                  time.Duration
	headers, body, formatted string
	size                     int
	truncated, binary        bool
}

func (d draft) build(ctx context.Context) (*http.Request, string) {
	req, err := http.NewRequestWithContext(ctx, d.method, strings.TrimSpace(d.address), strings.NewReader(d.body))
	if err != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.Hostname() == "" {
		return nil, "invalidURL"
	}
	for _, h := range d.headers {
		key := strings.TrimSpace(h.key)
		if !httpguts.ValidHeaderFieldName(key) || !httpguts.ValidHeaderFieldValue(h.value) {
			return nil, "invalidHeader"
		}
		switch http.CanonicalHeaderKey(key) {
		case "Host":
			req.Host = h.value
		case "Content-Length":
			// net/http calculates this from the edited body.
		default:
			req.Header.Add(key, h.value)
		}
	}
	return req, ""
}

func send(req *http.Request, follow bool) (*response, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	if !follow {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	start := time.Now()
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	var reader io.Reader = res.Body
	// Go handles gzip unless an imported header requested it explicitly.
	if strings.EqualFold(res.Header.Get("Content-Encoding"), "gzip") && res.Body != http.NoBody {
		gz, gzipErr := gzip.NewReader(reader)
		if gzipErr != nil {
			return nil, gzipErr
		}
		defer func() { _ = gz.Close() }()
		reader = gz
	}
	b, err := io.ReadAll(io.LimitReader(reader, responseLimit+1))
	if err != nil {
		return nil, err
	}
	r := &response{code: res.StatusCode, elapsed: time.Since(start), truncated: len(b) > responseLimit}
	var headers strings.Builder
	fmt.Fprintf(&headers, "%s %s\n", res.Proto, res.Status)
	if err = res.Header.Write(&headers); err != nil {
		return nil, err
	}
	r.headers = headers.String()
	if r.truncated {
		end := responseLimit
		for end > responseLimit-utf8.UTFMax && !utf8.RuneStart(b[end]) {
			end--
		}
		b = b[:end]
	}
	r.size = len(b)
	r.binary = bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b)
	if !r.binary {
		r.body = string(b)
		if !r.truncated {
			r.formatted = formattedJSON(r.body)
		}
	}
	return r, nil
}

// An empty result means the body should be displayed as-is.
func formattedJSON(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	formatted, err := util.FormatJSON(text, false)
	if err != nil {
		return ""
	}
	return formatted
}
