// Package terminal provides a terminal window that can execute a command from the launcher.
package terminal

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/constants"
	terminalLocales "github.com/alanjm0532/godock/internal/plugins/terminal/locales"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	mygoterminal "github.com/egoist/mygo/plugins/terminal"
)

type terminalPayload struct {
	Command string
	Execute bool
}

type terminalSession struct {
	term *mygoterminal.Terminal
	win  *mygo.Window
}

var defaultSearchKeywords = [...]string{"terminal", "term"}

// Terminal opens a new native terminal window for each executed search result.
type Terminal struct {
	mu       sync.Mutex
	sessions map[*mygoterminal.Terminal]terminalSession
}

func New() *Terminal {
	return &Terminal{sessions: make(map[*mygoterminal.Terminal]terminalSession)}
}

func (p *Terminal) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               constants.TerminalPluginID,
		Name:             terminalLocales.Message("name"),
		Description:      terminalLocales.Message("description"),
		Priority:         constants.TerminalPriority,
		SettingsPriority: constants.TerminalSettingsPriority,
		SearchKeywords:   defaultSearchKeywords[:],
		SearchByKeyword:  true,
	}
}

func (p *Terminal) Search(_ context.Context, request plugin.SearchRequest) []plugin.Result {
	if !request.KeywordMatch && !request.SearchPrefixMatch {
		return nil
	}
	execute := !isDefaultKeywordPrefix(request.Query)
	command := request.Query
	if !execute {
		command = ""
	}
	return []plugin.Result{{
		ID:        request.Query,
		UniqueKey: request.RequestID.String(),
		PluginID:  constants.TerminalPluginID,
		Display: plugin.Display{
			Mode:     plugin.DisplayModeTwoLine,
			Title:    terminalLocales.Message("name"),
			Subtitle: command,
			Icon:     icon(),
		},
		Executable: true,
		Payload:    terminalPayload{Command: command, Execute: execute},
	}}
}

func isDefaultKeywordPrefix(query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	for _, keyword := range defaultSearchKeywords {
		if strings.HasPrefix(keyword, query) {
			return true
		}
	}
	return false
}

func (p *Terminal) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[terminalPayload](request.Result)
	if !ok {
		return fmt.Errorf("terminal result has invalid payload")
	}
	return p.open(payload.Command, payload.Execute)
}

func (p *Terminal) OpenWindow() {
	if err := p.open("", false); err != nil {
		log.Printf("open terminal: %v", err)
	}
}

func (p *Terminal) open(command string, execute bool) error {
	var win *mygo.Window
	var term *mygoterminal.Terminal
	ready := make(chan struct{})
	options := mygoterminal.Options{}
	options.OnTitle = func(title string) {
		<-ready
		win.SetTitle(title)
	}
	options.OnExit = func(int) {
		<-ready
		win.Close()
	}
	var err error
	term, err = mygoterminal.New(options)
	if err != nil {
		return err
	}
	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           terminalLocales.Message("name"),
		Width:           windowWidth,
		Height:          windowHeight,
		BackgroundColor: appstyle.WindowBackground,
		Content: appstyle.View(func() {
			mygoterminal.View(term).Style(terminalViewStyle).Focus()
		}),
	})
	if iconErr := win.SetIcon(terminalIcon); iconErr != nil {
		log.Printf("set terminal icon: %v", iconErr)
	}
	p.mu.Lock()
	p.sessions[term] = terminalSession{term: term, win: win}
	p.mu.Unlock()
	close(ready)
	win.OnClosed(func() {
		if closeErr := term.Close(); closeErr != nil {
			log.Printf("close terminal: %v", closeErr)
		}
		p.mu.Lock()
		delete(p.sessions, term)
		p.mu.Unlock()
	})
	win.Show()
	if execute {
		time.AfterFunc(1000*time.Millisecond, func() {
			term.Send([]byte(command))
			term.Send([]byte("\r"))
		})
	}
	return nil
}

func (p *Terminal) Close() {
	p.mu.Lock()
	sessions := make([]terminalSession, 0, len(p.sessions))
	for _, session := range p.sessions {
		sessions = append(sessions, session)
	}
	p.sessions = make(map[*mygoterminal.Terminal]terminalSession)
	p.mu.Unlock()

	for _, session := range sessions {
		if err := session.term.Close(); err != nil {
			log.Printf("close terminal: %v", err)
		}
		session.win.Close()
	}
}

var _ plugin.WindowOpener = (*Terminal)(nil)
