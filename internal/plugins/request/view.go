package request

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type workspace struct {
	opened          time.Time
	method, address *ui.Signal[string]
	params, headers *table
	body            *editor.State
	originalBody    editor.Snapshot
	follow          bool
	left, right     *ui.Signal[int]
	result          *ui.Signal[*response]
	failure         *ui.Signal[string]
	busy            *ui.Signal[bool]
	cancel          context.CancelFunc
	pretty          *ui.Signal[bool]
}

func newWorkspace(d draft) *workspace {
	w := &workspace{
		opened: time.Now(),
		method: ui.NewSignal(""), address: ui.NewSignal(""),
		headers: newTable(nil), pretty: ui.NewSignal(false),
		body: newEditor("", false),
		left: ui.NewSignal(0), right: ui.NewSignal(1),
		result: ui.NewSignal[*response](nil), failure: ui.NewSignal(""), busy: ui.NewSignal(false),
	}
	w.params = newTable(func(values []pair) {
		w.address.Set(withParameters(w.address.Peek(), values))
	})
	w.load(d)
	return w
}

func newEditor(text string, readOnly bool) *editor.State {
	return &editor.State{Buffer: editor.NewBuffer(text), NoActiveLine: true, ReadOnly: readOnly, SoftWrap: true, BracketColors: true}
}

func bodyLanguage(body string) *editor.Language {
	text := strings.TrimSpace(body)
	switch {
	case strings.HasPrefix(text, "{"), strings.HasPrefix(text, "["), text == "":
		return editor.LanguageNamed("json")
	case strings.HasPrefix(text, "<?xml"):
		return editor.LanguageNamed("xml")
	case strings.HasPrefix(text, "<"):
		return editor.LanguageNamed("html")
	default:
		return nil
	}
}

// Automatic indentation only changes the display. Keep the imported
// bytes for sending and saving until the user edits the request.
func (w *workspace) requestSnapshot() editor.Snapshot {
	if w.originalBody.Len() != 0 && !w.body.Buffer.Modified() {
		return w.originalBody
	}
	return w.body.Buffer.Snapshot()
}

func (w *workspace) load(d draft) {
	w.clearResponse()
	w.method.Set(d.method)
	w.address.Set(d.address)
	w.follow = d.follow
	w.headers.reset(d.headers)
	w.params.reset(parameters(d.address))
	w.body.Buffer.SetLanguage(bodyLanguage(d.body))
	display := d.body
	w.originalBody = editor.Snapshot{}
	if formatted := formattedJSON(d.body); formatted != "" && formatted != d.body {
		w.originalBody = editor.NewBuffer(d.body).Snapshot()
		display = formatted
	}
	w.body.Buffer.Reset(display)
	w.left.Set(0)
	if d.body != "" {
		w.left.Set(1)
	}
	w.right.Set(1)
}

func (w *workspace) paste(text string) bool {
	if !isCurl(strings.TrimSpace(text)) {
		return false
	}
	if d, ok := parseCurl(text); ok {
		w.load(d)
	} else {
		ui.Current().Toast(locales.RequestInvalidCurl())
	}
	return true
}

func (w *workspace) view(onSend func()) {
	submit := func() { w.submit(onSend) }
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(barStyle).Children(func() {
			ui.Select(w.method, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT"}).
				Label(locales.RequestMethod()).Style(methodStyle)
			ui.TextInput(w.address).Placeholder(locales.RequestUrl()).OnPaste(w.paste).OnChange(func() {
				w.params.reset(parameters(w.address.Peek()))
			}).OnSubmit(submit).Label(locales.RequestUrl()).Style(addressStyle).AutoFocus()
			ui.Button(func() string {
				if w.busy.Get() {
					return locales.RequestCancel()
				}
				return locales.RequestSend()
			}).Style(sendStyle).OnClick(func() {
				if w.busy.Peek() {
					w.clearResponse()
				} else {
					submit()
				}
			})
		})
		ui.Row().Style(splitStyle).Children(func() {
			ui.Column().Style(paneStyle).Children(func() {
				tabs(w.left, locales.RequestParameters(), locales.RequestBody(), locales.RequestHeaders())
				ui.TabPanels(w.left, w.params.view, w.requestBody, w.headers.view).Style(frameStyle)
			})
			ui.Column().Style(paneStyle).Children(func() {
				ui.Row().Style(barStyle).Children(func() {
					tabs(w.right, locales.RequestResponseHeaders(), locales.RequestResponseBody())
					ui.Spacer()
					ui.Dynamic(func() {
						if r := w.result.Get(); r != nil {
							status := ui.Text(fmt.Sprint(r.code)).Style(statusStyle)
							if r.code >= 400 {
								status.Style(badStatusStyle)
							}
							ui.Text(fmt.Sprintf("%d ms", r.elapsed.Milliseconds())).Style(metricStyle)
							ui.Text(byteSize(r.size)).Style(metricStyle)
						}
					})
				})
				ui.Column().Style(frameStyle).Children(w.responseView)
			})
		})
	})
}

func tabs(selected *ui.Signal[int], labels ...string) {
	list := ui.Tabs(selected, labels...)
	for i := range labels {
		list.Choice(i).Style(tabStyle)
	}
}

func byteSize(size int) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	if size < 1<<20 {
		return fmt.Sprintf("%.1f KiB", float64(size)/1024)
	}
	return fmt.Sprintf("%.1f MiB", float64(size)/(1<<20))
}

func (w *workspace) cancelRequest() {
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
}

func (w *workspace) clearResponse() {
	w.cancelRequest()
	w.busy.Set(false)
	w.failure.Set("")
	w.result.Set(nil)
	w.pretty.Set(false)
}

func requestProblemMessage(problem string) string {
	switch problem {
	case "invalidURL":
		return locales.RequestInvalidURL()
	case "invalidHeader":
		return locales.RequestInvalidHeader()
	default:
		return problem
	}
}

func (w *workspace) submit(onSend func()) {
	if w.busy.Peek() {
		return
	}
	w.clearResponse()
	d := draft{method: w.method.Peek(), address: w.address.Peek(), headers: w.headers.values()}
	var body strings.Builder
	_, _ = w.requestSnapshot().WriteTo(&body)
	d.body = body.String()
	ctx, cancel := context.WithCancel(context.Background())
	req, problem := d.build(ctx)
	if problem != "" {
		cancel()
		w.failure.Set(requestProblemMessage(problem))
		return
	}
	onSend()
	w.busy.Set(true)
	w.cancel = cancel
	w.right.Set(1)
	c := ui.Current()
	follow := w.follow
	go func() {
		result, err := send(req, follow)
		c.Post(func() {
			if ctx.Err() != nil {
				return
			}
			w.clearResponse()
			if err != nil {
				w.failure.Set(err.Error())
				return
			}
			w.pretty.Set(result.formatted != "")
			w.result.Set(result)
		})
	}()
}

func (w *workspace) requestBody() {
	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Button(locales.RequestFormat()).Style(toolStyle).OnClick(func() { w.format(false) })
		ui.Button(locales.RequestCompact()).Style(toolStyle).OnClick(func() { w.format(true) })
		ui.Spacer()
		copyButton(w.body.Buffer)
	})
	editor.View(w.body).Style(editorStyle).Label(locales.RequestBody())
}

func (w *workspace) format(compact bool) {
	text, err := util.FormatJSON(w.body.Buffer.String(), compact)
	if err != nil {
		ui.Current().Toast(locales.RequestInvalidJSON())
		return
	}
	w.originalBody = editor.Snapshot{}
	w.body.Buffer.SetLanguage(editor.LanguageNamed("json"))
	w.body.Buffer.Set(text)
}

func (w *workspace) responseView() {
	ui.Dynamic(func() {
		r := w.result.Get()
		if r == nil {
			err, busy := w.failure.Get(), w.busy.Get()
			ui.Column().Style(emptyStyle).Children(func() {
				switch {
				case err != "":
					ui.Text(locales.RequestFailed()).Style(errorStyle)
					ui.Text(err).Style(hintStyle)
				case busy:
					ui.Text(locales.RequestWaiting()).Style(hintStyle)
				default:
					ui.Text(locales.RequestEmpty()).Style(hintStyle)
				}
			})
			return
		}
		display := r.body
		if w.pretty.Peek() {
			display = r.formatted
		}
		state := newEditor(display, true)
		state.Buffer.SetLanguage(bodyLanguage(display))
		ui.TabPanels(w.right, func() {
			headers := newEditor(r.headers, true)
			ui.Row().Style(toolbarStyle).Children(func() {
				ui.Spacer()
				copyButton(headers.Buffer)
			})
			editor.View(headers).Style(editorStyle).Label(locales.RequestResponseHeaders())
		}, func() { responseBody(r, state, w.pretty) })
	})
}

func responseBody(r *response, state *editor.State, pretty *ui.Signal[bool]) {
	if r.binary {
		ui.Column().Style(emptyStyle).Children(func() { ui.Text(locales.RequestBinary()).Style(hintStyle) })
		return
	}
	ui.Row().Style(toolbarStyle).Children(func() {
		if r.truncated {
			ui.Text(locales.RequestTruncated()).Style(hintStyle)
		} else if r.formatted != "" {
			ui.Button(func() string {
				if pretty.Get() {
					return locales.RequestRaw()
				}
				return locales.RequestFormat()
			}).Style(toolStyle).OnClick(func() {
				if pretty.Peek() {
					state.Buffer.Reset(r.body)
				} else {
					state.Buffer.Reset(r.formatted)
				}
				pretty.Set(!pretty.Peek())
			})
		}
		ui.Spacer()
		copyButton(state.Buffer)
	})
	editor.View(state).Style(editorStyle).Label(locales.RequestResponseBody())
}

func copyButton(b *editor.Buffer) {
	ui.Button(locales.RequestCopy()).Style(toolStyle).OnClick(func() {
		ui.Current().Clipboard().SetText(b.String())
		ui.Current().Toast(locales.RequestCopied())
	})
}
