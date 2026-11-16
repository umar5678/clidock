// Package desktop is the window's side of the app, and the only package
// that imports Wails. It turns a call from the UI into a call on the chat
// service, and an event from the service into an event for the UI. It holds
// no rule of its own, so another shell (Wails v3, a web server, a TUI) can
// replace it and nothing below it changes.
package desktop

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"clidock/internal/chat"
	"clidock/internal/core"
)

// App is bound to the UI as window.go.desktop.App.
type App struct {
	ctx     context.Context
	svc     *chat.Service
	dataDir string
	hello   sync.Once
}

// New returns the App. Call SetService before the window opens.
func New(dataDir string) *App { return &App{dataDir: dataDir} }

// SetService hands the App the chat service. The App is the service's
// Sink, so main builds the App first and the service second.
func (a *App) SetService(svc *chat.Service) { a.svc = svc }

// Startup is the Wails OnStartup hook.
func (a *App) Startup(ctx context.Context) { a.ctx = ctx }

// Shutdown is the Wails OnShutdown hook. It stops every CLI process.
func (a *App) Shutdown(context.Context) { a.svc.Shutdown() }

// chatEvent is what the UI gets on the "chat" channel.
type chatEvent struct {
	ConversationID string     `json:"conversationId"`
	Event          core.Event `json:"event"`
}

// Publish makes App a core.Sink.
func (a *App) Publish(id string, e core.Event) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "chat", chatEvent{ConversationID: id, Event: e})
	}
}

// Providers reports each CLI: installed or not, signed in or not.
func (a *App) Providers() []core.ProviderStatus {
	out := a.svc.Providers(a.ctx)
	// The UI asks this first. One line in the log shows the window reached Go.
	a.hello.Do(func() {
		for _, p := range out {
			log.Printf("ui connected: %s installed=%v signed_in=%s", p.ID, p.Installed, p.LoggedIn)
		}
	})
	return out
}

// Conversations lists the conversations, newest first.
func (a *App) Conversations() ([]core.Conversation, error) { return a.svc.List() }

// Open loads one conversation with its transcript.
func (a *App) Open(id string) (chat.Opened, error) { return a.svc.Open(id) }

// Create starts a conversation.
func (a *App) Create(in chat.Settings) (core.Conversation, error) { return a.svc.Create(in) }

// Update changes the settings of a conversation.
func (a *App) Update(id string, in chat.Settings) (core.Conversation, error) {
	return a.svc.Update(id, in)
}

// Delete removes a conversation.
func (a *App) Delete(id string) error { return a.svc.Delete(id) }

// Send saves the message and starts the reply.
func (a *App) Send(id, text string) (core.Turn, error) { return a.svc.Send(id, text) }

// Stop ends the reply of a conversation.
func (a *App) Stop(id string) { a.svc.Cancel(id) }

// PickWorkspace opens the folder dialog. It returns "" if the user closes it.
func (a *App) PickWorkspace(current string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose the folder the agent works in", DefaultDirectory: current, CanCreateDirectories: true,
	})
}

// OpenDocs opens a provider's own setup page in the browser. It opens only
// a URL that a provider declares, so the UI cannot send the user elsewhere.
func (a *App) OpenDocs(url string) error {
	for _, p := range a.svc.Providers(a.ctx) {
		if url == p.InstallURL || url == p.AuthURL {
			if !strings.HasPrefix(url, "https://") {
				break
			}
			runtime.BrowserOpenURL(a.ctx, url)
			return nil
		}
	}
	return errors.New("not a provider page")
}

// DataFolder is where conversations are kept.
func (a *App) DataFolder() string { return a.dataDir }
