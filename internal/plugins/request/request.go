// Package request provides a small Postman-like HTTP request window.
package request

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	requestLocales "github.com/alanjm0532/godock/internal/plugins/request/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	windowWidth  = 1060
	windowHeight = 760
)

type requestPayload struct {
	method  string
	url     string
	headers string
	body    string
}

type parsedRequest struct {
	method  string
	url     string
	headers string
	body    string
}

type Request struct {
	mu       sync.Mutex
	win      *mygo.Window
	method   *ui.Signal[string]
	url      *ui.Signal[string]
	headers  *ui.Signal[string]
	body     *ui.Signal[string]
	response *ui.Signal[string]
	status   *ui.Signal[string]
	busy     *ui.Signal[bool]
}

func New() *Request {
	return &Request{
		method:   ui.NewSignal("GET"),
		url:      ui.NewSignal("https://httpbin.org/get"),
		headers:  ui.NewSignal(""),
		body:     ui.NewSignal(""),
		response: ui.NewSignal(""),
		status:   ui.NewSignal(requestLocales.Ready()),
		busy:     ui.NewSignal(false),
	}
}

func (p *Request) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "request",
		Name:             requestLocales.RequestName(),
		Version:          "1.0.0",
		Description:      requestLocales.RequestDescription(),
		Priority:         170,
		SearchEmptyQuery: false,
	}
}

func (p *Request) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	if err := ctx.Err(); err != nil {
		return nil
	}
	query := strings.TrimSpace(request.Query)
	parsed, ok := parseInput(query)
	if !ok {
		return nil
	}
	return []plugin.Result{{
		ID:        parsed.url,
		UniqueKey: parsed.method + " " + parsed.url,
		PluginID:  "request",
		Display: plugin.Display{
			Mode:     plugin.DisplayModeTwoLine,
			Title:    parsed.method + " " + requestLocales.RequestName(),
			Subtitle: parsed.url,
			Icon:     icon(),
		},
		Index:      0,
		Executable: true,
		Payload:    requestPayload{method: parsed.method, url: parsed.url, headers: parsed.headers, body: parsed.body},
	}}
}

func (p *Request) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[requestPayload](request.Result)
	if !ok {
		return fmt.Errorf("request result has invalid payload")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.method.Set(payload.method)
	p.url.Set(payload.url)
	p.headers.Set(payload.headers)
	p.body.Set(payload.body)
	p.response.Set("")
	p.status.Set(requestLocales.Ready())
	p.openWindow()
	return nil
}

func (p *Request) OpenWindow() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.openWindow()
}

func (p *Request) openWindow() {
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           requestLocales.RequestWindowTitle(),
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: "#ffffff",
			Content:         ui.View(p.view),
		})
		p.win.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			p.win.Hide()
		})
	}
	p.win.Show()
}

func (p *Request) view() {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(requestRowStyle).Children(func() {
			method := ui.SelectBase(p.method)
			method.Trigger.Style(methodStyle).Label(requestLocales.Method()).Children(func() {
				ui.Text(func() string { return p.method.Get() })
				ui.Text("⌄")
			})
			method.Popup(func(panel ui.Element) {
				for _, value := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"} {
					method.Item(value).Label(value)
				}
			})
			urlInput := ui.TextInput(p.url).Placeholder(requestLocales.URL())
			urlInput.OnSubmit(p.send)
			urlInput.Label(requestLocales.URL()).Style(urlStyle)
			ui.PrimaryButton(requestLocales.Send()).OnClick(p.send).Disabled(func() bool { return p.busy.Get() })
		})
		ui.Column().Style(sectionStyle).Children(func() {
			ui.Text(requestLocales.Headers()).Style(labelStyle)
			ui.TextArea(p.headers).Placeholder(requestLocales.HeadersPlaceholder()).Label(requestLocales.Headers()).Style(headerStyle)
		})
		ui.Column().Style(sectionStyle).Children(func() {
			ui.Text(requestLocales.Body()).Style(labelStyle)
			ui.TextArea(p.body).Placeholder(requestLocales.BodyPlaceholder()).Label(requestLocales.Body()).Style(bodyStyle)
		})
		ui.Column().Style(responseStyle).Children(func() {
			ui.Row().Style(requestRowStyle).Children(func() {
				ui.Text(requestLocales.Response()).Style(labelStyle)
				ui.Text(func() string { return p.status.Get() }).Style(statusStyle)
			})
			ui.TextArea(p.response).ReadOnly(true).Label(requestLocales.Response()).Style(responseTextStyle)
		})
	})
}

func (p *Request) send() {
	if p.busy.Peek() {
		return
	}
	method := p.method.Peek()
	destination := p.url.Peek()
	headers := p.headers.Peek()
	body := p.body.Peek()
	p.busy.Set(true)
	p.status.Set(requestLocales.Sending())
	c := ui.Current()
	go func() {
		started := time.Now()
		result, status, err := performRequest(method, destination, headers, body)
		duration := time.Since(started).Round(time.Millisecond).String()
		c.Post(func() {
			p.busy.Set(false)
			if err != nil {
				p.status.Set(requestLocales.RequestFailed(err.Error()))
				p.response.Set("")
				return
			}
			p.status.Set(requestLocales.ResponseStatus(status, duration))
			p.response.Set(result)
		})
	}()
}

func performRequest(method, destination, headers, body string) (string, int, error) {
	parsed, err := url.ParseRequestURI(destination)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", 0, fmt.Errorf("%s", requestLocales.InvalidRequest())
	}
	requestBody := io.Reader(nil)
	if body != "" {
		requestBody = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, destination, requestBody)
	if err != nil {
		return "", 0, err
	}
	for _, line := range strings.Split(headers, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return "", 0, errors.New(requestLocales.InvalidHeaders(line))
		}
		req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return "", 0, err
	}
	return string(data), response.StatusCode, nil
}

func parseInput(input string) (parsedRequest, bool) {
	if strings.HasPrefix(strings.ToLower(input), "curl ") || strings.EqualFold(input, "curl") {
		return parseCurl(input)
	}
	if validURL(input) {
		return parsedRequest{method: "GET", url: input}, true
	}
	return parsedRequest{}, false
}

func parseCurl(input string) (parsedRequest, bool) {
	words, ok := shellWords(input)
	if !ok || len(words) < 2 || words[0] != "curl" {
		return parsedRequest{}, false
	}
	result := parsedRequest{method: "GET"}
	for index := 1; index < len(words); index++ {
		word := words[index]
		switch word {
		case "-X", "--request":
			if index+1 >= len(words) {
				return parsedRequest{}, false
			}
			index++
			result.method = strings.ToUpper(words[index])
		case "-H", "--header":
			if index+1 >= len(words) {
				return parsedRequest{}, false
			}
			index++
			if result.headers != "" {
				result.headers += "\n"
			}
			result.headers += words[index]
		case "-d", "--data", "--data-raw", "--data-binary":
			if index+1 >= len(words) {
				return parsedRequest{}, false
			}
			index++
			result.body = words[index]
			if result.method == "GET" {
				result.method = "POST"
			}
		case "--url":
			if index+1 >= len(words) {
				return parsedRequest{}, false
			}
			index++
			result.url = words[index]
		default:
			if strings.HasPrefix(word, "-") {
				continue
			}
			if result.url != "" {
				return parsedRequest{}, false
			}
			result.url = word
		}
	}
	if !validURL(result.url) {
		return parsedRequest{}, false
	}
	return result, true
}

func validURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

func shellWords(input string) ([]string, bool) {
	words := make([]string, 0)
	var current strings.Builder
	quote := rune(0)
	escaped := false
	for _, char := range input {
		if escaped {
			current.WriteRune(char)
			escaped = false
			continue
		}
		if char == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if char == quote {
				quote = 0
				continue
			}
			current.WriteRune(char)
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			continue
		}
		if char == ' ' || char == '\t' || char == '\n' || char == '\r' {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteRune(char)
	}
	if escaped || quote != 0 {
		return nil, false
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	return words, true
}
