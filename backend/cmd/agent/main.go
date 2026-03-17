package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/caiguanhao/ClawView/backend/internal/agent"
	"github.com/caiguanhao/ClawView/backend/internal/parser"
	"github.com/caiguanhao/ClawView/backend/internal/watcher"
	"github.com/fsnotify/fsnotify"
	"github.com/gorilla/websocket"
)

func main() {
	hostname, _ := os.Hostname()
	cwd, _ := os.Getwd()

	serverURL := flag.String("server", "ws://localhost:8080/api/ws/agent", "ClawView WebSocket URL")
	token := flag.String("token", "", "Authentication token")
	source := flag.String("source", hostname, "Agent source name")
	jsonlDir := flag.String("dir", cwd, "JSONL session directory")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown on SIGINT/SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("received %v, shutting down...", sig)
		cancel()
	}()

	a := &agentClient{
		serverURL: *serverURL,
		token:     *token,
		source:    *source,
		jsonlDir:  *jsonlDir,
		subs:      make(map[string]context.CancelFunc),
	}
	a.run(ctx)
}

type agentClient struct {
	serverURL string
	token     string
	source    string
	jsonlDir  string

	conn   *websocket.Conn
	connMu sync.Mutex
	subs   map[string]context.CancelFunc // sessionID -> cancel for file watcher
	subsMu sync.Mutex
}

func (a *agentClient) run(ctx context.Context) {
	for {
		if err := a.connect(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("connection error: %v", err)
		}
		if ctx.Err() != nil {
			return
		}
		log.Println("reconnecting in 5 seconds...")
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func (a *agentClient) connect(ctx context.Context) error {
	u, err := url.Parse(a.serverURL)
	if err != nil {
		return fmt.Errorf("invalid server URL: %w", err)
	}

	log.Printf("connecting to %s", u.String())
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}

	// Derive a connection-scoped context so all goroutines stop on disconnect
	connCtx, connCancel := context.WithCancel(ctx)
	defer func() {
		connCancel()
		conn.Close()
	}()

	a.connMu.Lock()
	a.conn = conn
	a.connMu.Unlock()

	// Send hello
	hello := agent.HelloMessage{Type: agent.MessageTypeHello, Source: a.source, Token: a.token}
	if err := conn.WriteJSON(hello); err != nil {
		return fmt.Errorf("failed to send hello: %w", err)
	}
	log.Printf("connected as source=%s", a.source)

	// Send session list
	sessions := a.listSessions()
	msg := agent.SessionListMessage{Type: agent.MessageTypeSessionList, Sessions: sessions}
	if err := conn.WriteJSON(msg); err != nil {
		return fmt.Errorf("failed to send session list: %w", err)
	}
	log.Printf("sent %d sessions", len(sessions))

	// Start directory watcher tied to this connection
	go a.watchDirectory(connCtx)

	// Close connection when context is cancelled (unblocks ReadMessage)
	go func() {
		<-connCtx.Done()
		conn.Close()
	}()

	// Read loop - handle requests from server
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}
		a.handleMessage(connCtx, raw)
	}
}

func (a *agentClient) handleMessage(ctx context.Context, raw []byte) {
	var env agent.Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		log.Printf("invalid message: %v", err)
		return
	}

	switch env.Type {
	case agent.MessageTypeGetSession:
		var req agent.GetSessionRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			log.Printf("invalid get_session: %v", err)
			return
		}
		go a.handleGetSession(req)

	case agent.MessageTypeSubscribe:
		var req agent.SubscribeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return
		}
		go a.handleSubscribe(ctx, req.SessionID)

	case agent.MessageTypeUnsubscribe:
		var req agent.UnsubscribeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return
		}
		a.cancelSubscription(req.SessionID)

	case "error":
		log.Printf("server error: %s", string(raw))
	}
}

func (a *agentClient) handleGetSession(req agent.GetSessionRequest) {
	filePath, err := a.resolveSession(req.SessionID)
	if err != nil {
		a.sendJSON(agent.SessionDataMessage{
			Type:      agent.MessageTypeSessionData,
			RequestID: req.RequestID,
			Error:     err.Error(),
		})
		return
	}

	opts := parser.FilterOptions{Offset: req.Offset, Limit: req.Limit}
	info, err := parser.ParseSessionFile(filePath, opts)
	if err != nil {
		a.sendJSON(agent.SessionDataMessage{
			Type:      agent.MessageTypeSessionData,
			RequestID: req.RequestID,
			Error:     err.Error(),
		})
		return
	}
	info.SessionID = req.SessionID

	a.sendJSON(agent.SessionDataMessage{
		Type:      agent.MessageTypeSessionData,
		RequestID: req.RequestID,
		Data:      info,
	})
}

func (a *agentClient) handleSubscribe(ctx context.Context, sessionID string) {
	a.subsMu.Lock()
	if _, exists := a.subs[sessionID]; exists {
		a.subsMu.Unlock()
		return
	}
	subCtx, cancel := context.WithCancel(ctx)
	a.subs[sessionID] = cancel
	a.subsMu.Unlock()

	defer func() {
		a.subsMu.Lock()
		delete(a.subs, sessionID)
		a.subsMu.Unlock()
	}()

	filePath, err := a.resolveSession(sessionID)
	if err != nil {
		return
	}

	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer fsw.Close()

	if err := fsw.Add(filePath); err != nil {
		return
	}

	log.Printf("watching session: %s", sessionID)
	for {
		select {
		case <-subCtx.Done():
			log.Printf("stopped watching: %s", sessionID)
			return
		case event, ok := <-fsw.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Write) {
				totalLines, _ := watcher.CountLines(filePath)
				a.sendJSON(agent.SessionUpdateMessage{
					Type:       agent.MessageTypeSessionUpdate,
					SessionID:  sessionID,
					TotalLines: totalLines,
				})
			}
		case _, ok := <-fsw.Errors:
			if !ok {
				return
			}
		}
	}
}

func (a *agentClient) cancelSubscription(sessionID string) {
	a.subsMu.Lock()
	if cancel, ok := a.subs[sessionID]; ok {
		cancel()
	}
	a.subsMu.Unlock()
}

func (a *agentClient) sendJSON(v any) {
	a.connMu.Lock()
	defer a.connMu.Unlock()
	if a.conn != nil {
		_ = a.conn.WriteJSON(v)
	}
}

func (a *agentClient) resolveSession(sessionID string) (string, error) {
	if err := parser.ValidateSessionID(sessionID); err != nil {
		return "", err
	}
	return parser.ResolveSessionFile(a.jsonlDir, sessionID)
}

func (a *agentClient) listSessions() []string {
	seen := make(map[string]bool)
	filepath.WalkDir(a.jsonlDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if id := parser.ExtractSessionID(d.Name()); id != "" {
			seen[id] = true
		}
		return nil
	})

	sessions := make([]string, 0, len(seen))
	for id := range seen {
		sessions = append(sessions, id)
	}
	return sessions
}

func (a *agentClient) watchDirectory(ctx context.Context) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("failed to watch directory: %v", err)
		return
	}
	defer fsw.Close()

	if err := fsw.Add(a.jsonlDir); err != nil {
		log.Printf("failed to watch %s: %v", a.jsonlDir, err)
		return
	}

	// Debounce: resend session list at most once per 5 seconds
	var lastSent time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-fsw.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Create) && strings.HasSuffix(event.Name, ".jsonl") {
				if time.Since(lastSent) > 5*time.Second {
					sessions := a.listSessions()
					a.sendJSON(agent.SessionListMessage{Type: agent.MessageTypeSessionList, Sessions: sessions})
					lastSent = time.Now()
					log.Printf("updated session list: %d sessions", len(sessions))
				}
			}
		case _, ok := <-fsw.Errors:
			if !ok {
				return
			}
		}
	}
}
