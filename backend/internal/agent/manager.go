package agent

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// AgentConn represents a connected remote agent.
type AgentConn struct {
	ID       string
	Source   string
	Conn     *websocket.Conn
	Sessions map[string]bool // sessionID -> exists

	pending map[string]chan *SessionDataMessage // requestID -> response channel
	mu      sync.Mutex
	writeMu sync.Mutex
}

func (ac *AgentConn) sendJSON(v any) error {
	ac.writeMu.Lock()
	defer ac.writeMu.Unlock()
	return ac.Conn.WriteJSON(v)
}

// RemoteEvent is sent to SSE subscribers when a remote session updates.
type RemoteEvent struct {
	SessionID  string
	TotalLines int
}

// Manager manages all connected agents and routes session requests.
type Manager struct {
	token string // required auth token

	mu       sync.RWMutex
	agents   map[string]*AgentConn          // connID -> agent
	sessions map[string]string              // sessionID -> connID
	lines    map[string]int                 // sessionID -> last known totalLines

	sseMu   sync.RWMutex
	sseSubs map[string]map[chan RemoteEvent]struct{} // sessionID -> subscribers

	nextID atomic.Int64
}

func NewManager(token string) *Manager {
	return &Manager{
		token:    token,
		agents:   make(map[string]*AgentConn),
		sessions: make(map[string]string),
		lines:    make(map[string]int),
		sseSubs:  make(map[string]map[chan RemoteEvent]struct{}),
	}
}

// Authenticate checks the agent's token.
func (m *Manager) Authenticate(token string) bool {
	if m.token == "" {
		return true // no auth configured
	}
	return token == m.token
}

// Register adds a new agent connection.
func (m *Manager) Register(source string, conn *websocket.Conn) *AgentConn {
	id := fmt.Sprintf("agent-%d", m.nextID.Add(1))
	ac := &AgentConn{
		ID:       id,
		Source:   source,
		Conn:     conn,
		Sessions: make(map[string]bool),
		pending:  make(map[string]chan *SessionDataMessage),
	}
	m.mu.Lock()
	m.agents[id] = ac
	m.mu.Unlock()
	log.Printf("agent registered: %s (source=%s)", id, source)
	return ac
}

// Unregister removes an agent and its sessions.
func (m *Manager) Unregister(ac *AgentConn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for sid := range ac.Sessions {
		delete(m.sessions, sid)
		delete(m.lines, sid)
	}
	delete(m.agents, ac.ID)
	log.Printf("agent unregistered: %s (source=%s)", ac.ID, ac.Source)
}

// UpdateSessions replaces the session list for an agent.
func (m *Manager) UpdateSessions(ac *AgentConn, sessionIDs []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Remove old mappings
	for sid := range ac.Sessions {
		if m.sessions[sid] == ac.ID {
			delete(m.sessions, sid)
		}
	}
	ac.Sessions = make(map[string]bool, len(sessionIDs))
	for _, sid := range sessionIDs {
		ac.Sessions[sid] = true
		m.sessions[sid] = ac.ID
	}
}

// HasSession returns true if any connected agent has this session.
func (m *Manager) HasSession(sessionID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.sessions[sessionID]
	return ok
}

// RequestSession sends a get_session request to the agent and waits for response.
func (m *Manager) RequestSession(sessionID string, offset, limit int) (*SessionDataMessage, error) {
	m.mu.RLock()
	connID, ok := m.sessions[sessionID]
	if !ok {
		m.mu.RUnlock()
		return nil, fmt.Errorf("session not found on any agent: %s", sessionID)
	}
	ac, ok := m.agents[connID]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("agent disconnected: %s", connID)
	}

	reqID := fmt.Sprintf("req-%d", m.nextID.Add(1))
	ch := make(chan *SessionDataMessage, 1)

	ac.mu.Lock()
	ac.pending[reqID] = ch
	ac.mu.Unlock()

	defer func() {
		ac.mu.Lock()
		delete(ac.pending, reqID)
		ac.mu.Unlock()
	}()

	req := GetSessionRequest{
		Type:      MessageTypeGetSession,
		RequestID: reqID,
		SessionID: sessionID,
		Offset:    offset,
		Limit:     limit,
	}
	if err := ac.sendJSON(req); err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	select {
	case resp := <-ch:
		if resp.Error != "" {
			return nil, fmt.Errorf("agent error: %s", resp.Error)
		}
		return resp, nil
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("request timeout for session: %s", sessionID)
	}
}

// HandleSessionData routes a session_data response to the waiting caller.
func (m *Manager) HandleSessionData(ac *AgentConn, raw json.RawMessage) {
	var msg SessionDataMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		log.Printf("failed to unmarshal session_data: %v", err)
		return
	}
	ac.mu.Lock()
	ch, ok := ac.pending[msg.RequestID]
	ac.mu.Unlock()
	if ok {
		ch <- &msg
	}
}

// HandleSessionUpdate processes a session_update from an agent and notifies SSE subscribers.
func (m *Manager) HandleSessionUpdate(ac *AgentConn, raw json.RawMessage) {
	var msg SessionUpdateMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		log.Printf("failed to unmarshal session_update: %v", err)
		return
	}

	m.mu.Lock()
	prev := m.lines[msg.SessionID]
	m.lines[msg.SessionID] = msg.TotalLines
	m.mu.Unlock()

	if prev == msg.TotalLines {
		return
	}

	evt := RemoteEvent{SessionID: msg.SessionID, TotalLines: msg.TotalLines}
	m.sseMu.RLock()
	subs := m.sseSubs[msg.SessionID]
	for ch := range subs {
		select {
		case ch <- evt:
		default:
		}
	}
	m.sseMu.RUnlock()
}

// GetTotalLines returns the cached total lines for a remote session.
func (m *Manager) GetTotalLines(sessionID string) (int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n, ok := m.lines[sessionID]
	return n, ok
}

// SubscribeSSE subscribes to remote session updates for SSE bridging.
func (m *Manager) SubscribeSSE(sessionID string) chan RemoteEvent {
	ch := make(chan RemoteEvent, 8)
	m.sseMu.Lock()
	if m.sseSubs[sessionID] == nil {
		m.sseSubs[sessionID] = make(map[chan RemoteEvent]struct{})
	}
	m.sseSubs[sessionID][ch] = struct{}{}
	m.sseMu.Unlock()

	// Tell the agent to watch this session (acquire mu separately, never nested under sseMu)
	m.mu.RLock()
	connID, ok := m.sessions[sessionID]
	if ok {
		if ac, ok := m.agents[connID]; ok {
			_ = ac.sendJSON(SubscribeRequest{Type: MessageTypeSubscribe, SessionID: sessionID})
		}
	}
	m.mu.RUnlock()

	return ch
}

// UnsubscribeSSE removes an SSE subscriber.
func (m *Manager) UnsubscribeSSE(sessionID string, ch chan RemoteEvent) {
	var shouldUnsubscribe bool

	m.sseMu.Lock()
	if subs, ok := m.sseSubs[sessionID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(m.sseSubs, sessionID)
			shouldUnsubscribe = true
		}
	}
	m.sseMu.Unlock()

	// Tell agent to stop watching (acquire mu separately, never nested under sseMu)
	if shouldUnsubscribe {
		m.mu.RLock()
		connID, ok := m.sessions[sessionID]
		if ok {
			if ac, ok := m.agents[connID]; ok {
				_ = ac.sendJSON(UnsubscribeRequest{Type: MessageTypeUnsubscribe, SessionID: sessionID})
			}
		}
		m.mu.RUnlock()
	}
}
