package request

import (
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/antlabs/pcurl"
	"github.com/kballard/go-shellquote"
)

type pair struct{ key, value string }

type draft struct {
	method, address, body string
	headers               []pair
	follow                bool
}

func isCurl(s string) bool {
	return len(s) >= 5 && strings.EqualFold(s[:4], "curl") && strings.ContainsAny(s[4:5], " \t\r\n")
}

func parseCurl(input string) (draft, bool) {
	if !isCurl(strings.TrimSpace(input)) {
		return draft{}, false
	}
	// Split escaped quotes without executing shell expressions. The launcher
	// converts line continuations to a backslash followed by a space.
	input = strings.ReplaceAll(input, "\\\r\n", "\\\n")
	args, err := shellquote.Split(strings.ReplaceAll(input, " \\ ", " "))
	if err != nil {
		return draft{}, false
	}
	c := pcurl.ParseSlice(args)
	if c.Err != nil || (c.URL == "" && c.URL2 == "") || referencesFile(c) {
		return draft{}, false
	}
	// pcurl defaults form submissions to GET unless a method is specified.
	if c.Method == "" && !c.Get && (len(c.Form) > 0 || len(c.DataUrlencode) > 0) {
		c.Method = http.MethodPost
	}
	req, err := c.Request()
	if err != nil {
		return draft{}, false
	}
	defer func() { _ = req.Body.Close() }()
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return draft{}, false
	}

	if c.Get && len(body) > 0 {
		if req.URL.RawQuery != "" {
			req.URL.RawQuery += "&"
		}
		req.URL.RawQuery += string(body)
		body = nil
	}
	if len(body) > 0 && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	d := draft{method: req.Method, address: req.URL.String(), body: string(body), follow: c.Location}
	for _, key := range slices.Sorted(maps.Keys(req.Header)) {
		for _, value := range req.Header[key] {
			d.headers = append(d.headers, pair{key, strings.TrimSpace(value)})
		}
	}
	return d, true
}

// pcurl.Request opens these paths while building a request, before Send.
func referencesFile(c *pcurl.Curl) bool {
	for _, cookie := range c.Cookie {
		if !strings.Contains(cookie, "=") {
			return true
		}
	}
	for _, field := range c.Form {
		_, value, _ := strings.Cut(field, "=")
		if strings.HasPrefix(value, "@") || strings.HasPrefix(value, "<") {
			return true
		}
	}
	return strings.HasPrefix(c.Data, "@") || strings.HasPrefix(c.DataRaw, "@")
}

// Keep duplicate keys in their original order, unlike url.Values.Encode.
func parameters(address string) []pair {
	base, _, _ := strings.Cut(address, "#")
	_, query, _ := strings.Cut(base, "?")
	var params []pair
	for item := range strings.SplitSeq(query, "&") {
		if item == "" {
			continue
		}
		k, v, _ := strings.Cut(item, "=")
		params = append(params, pair{unescape(k), unescape(v)})
	}
	return params
}

func unescape(s string) string {
	value, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return value
}

func withParameters(address string, params []pair) string {
	base, fragment, hasFragment := strings.Cut(address, "#")
	base, _, _ = strings.Cut(base, "?")
	var query []string
	for _, p := range params {
		query = append(query, url.QueryEscape(p.key)+"="+url.QueryEscape(p.value))
	}
	if len(query) > 0 {
		base += "?" + strings.Join(query, "&")
	}
	if hasFragment {
		base += "#" + fragment
	}
	return base
}
