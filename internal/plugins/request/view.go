package request

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alanjm0532/godock/internal/util"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type workspace struct {
	opened          time.Time
	method, address *ui.Signal[string]
	params, headers *table
	body            *editor.State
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

func (w *workspace) load(d draft) {
	w.clearResponse()
	w.method.Set(d.method)
	w.address.Set(d.address)
	w.follow = d.follow
	w.headers.reset(d.headers)
	w.params.reset(parameters(d.address))
	w.body.Buffer.SetLanguage(bodyLanguage(d.body))
	w.body.Buffer.Reset(d.body)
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
		ui.Current().Toast(message("invalidCurl"))
	}
	return true
}

func (w *workspace) view() {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(barStyle).Children(func() {
			ui.Select(w.method, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT"}).
				Label(message("method")).Style(methodStyle)
			ui.TextInput(w.address).Placeholder(message("url")).OnPaste(w.paste).OnChange(func() {
				w.params.reset(parameters(w.address.Peek()))
			}).OnSubmit(w.submit).Label(message("url")).Style(addressStyle).AutoFocus()
			ui.Button(func() string {
				if w.busy.Get() {
					return message("cancel")
				}
				return message("send")
			}).Style(sendStyle).OnClick(func() {
				if w.busy.Peek() {
					w.clearResponse()
				} else {
					w.submit()
				}
			})
		})
		ui.Row().Style(splitStyle).Children(func() {
			ui.Column().Style(paneStyle).Children(func() {
				tabs(w.left, message("parameters"), message("requestBody"), message("requestHeaders"))
				ui.TabPanels(w.left, w.params.view, w.requestBody, w.headers.view).Style(frameStyle)
			})
			ui.Column().Style(paneStyle).Children(func() {
				ui.Row().Style(barStyle).Children(func() {
					tabs(w.right, message("responseHeaders"), message("responseBody"))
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

func (w *workspace) submit() {
	if w.busy.Peek() {
		return
	}
	w.clearResponse()
	d := draft{method: w.method.Peek(), address: w.address.Peek(), headers: w.headers.values()}
	var body strings.Builder
	w.body.Buffer.WriteTo(&body)
	d.body = body.String()
	ctx, cancel := context.WithCancel(context.Background())
	req, problem := d.build(ctx)
	if problem != "" {
		cancel()
		w.failure.Set(message(problem))
		return
	}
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
			w.result.Set(result)
		})
	}()
}

func (w *workspace) requestBody() {
	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Button(message("format")).Style(toolStyle).OnClick(func() { w.format(false) })
		ui.Button(message("compact")).Style(toolStyle).OnClick(func() { w.format(true) })
		ui.Spacer()
		copyButton(w.body.Buffer)
	})
	editor.View(w.body).Style(editorStyle).Label(message("requestBody"))
}

func (w *workspace) format(compact bool) {
	text, err := util.FormatJSON(w.body.Buffer.String(), compact)
	if err != nil {
		ui.Current().Toast(message("invalidJSON"))
		return
	}
	w.body.Buffer.SetLanguage(editor.LanguageNamed("json"))
	w.body.Buffer.Set(text)
}

func (w *workspace) responseView() {
	ui.Dynamic(func() {
		r := w.result.Get()
		if r == nil {
			err, busy := w.failure.Get(), w.busy.Get()
			ui.Column().Style(emptyStyle).Children(func() {
				if err != "" {
					ui.Text(message("failed")).Style(errorStyle)
					ui.Text(err).Style(hintStyle)
				} else if busy {
					ui.Text(message("waiting")).Style(hintStyle)
				} else {
					ui.Text(message("empty")).Style(hintStyle)
				}
			})
			return
		}
		state := newEditor(r.body, true)
		state.Buffer.SetLanguage(bodyLanguage(r.body))
		if w.pretty.Peek() {
			if formatted, err := util.FormatJSON(r.body, false); err == nil {
				state.Buffer.Reset(formatted)
			}
		}
		ui.TabPanels(w.right, func() {
			state := newEditor(r.headers, true)
			ui.Row().Style(toolbarStyle).Children(func() {
				ui.Spacer()
				copyButton(state.Buffer)
			})
			editor.View(state).Style(editorStyle).Label(message("responseHeaders"))
		}, func() { responseBody(r, state, w.pretty) })
	})
}

func responseBody(r *response, state *editor.State, pretty *ui.Signal[bool]) {
	if r.binary {
		ui.Column().Style(emptyStyle).Children(func() { ui.Text(message("binary")).Style(hintStyle) })
		return
	}
	ui.Row().Style(toolbarStyle).Children(func() {
		if r.truncated {
			ui.Text(message("truncated")).Style(hintStyle)
		} else {
			ui.Button(func() string {
				if pretty.Get() {
					return message("raw")
				}
				return message("format")
			}).Style(toolStyle).OnClick(func() {
				if pretty.Peek() {
					state.Buffer.Reset(r.body)
				} else {
					text, err := util.FormatJSON(r.body, false)
					if err != nil {
						ui.Current().Toast(message("invalidJSON"))
						return
					}
					state.Buffer.SetLanguage(editor.LanguageNamed("json"))
					state.Buffer.Reset(text)
				}
				pretty.Set(!pretty.Peek())
			})
		}
		ui.Spacer()
		copyButton(state.Buffer)
	})
	editor.View(state).Style(editorStyle).Label(message("responseBody"))
}

func copyButton(b *editor.Buffer) {
	ui.Button(message("copy")).Style(toolStyle).OnClick(func() {
		ui.Current().Clipboard().SetText(b.String())
		ui.Current().Toast(message("copied"))
	})
}
