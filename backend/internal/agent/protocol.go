package agent

import "github.com/caiguanhao/ClawView/backend/internal/parser"

// Message types for agent-server WebSocket communication.

const (
	MessageTypeHello          = "hello"
	MessageTypeSessionList    = "session_list"
	MessageTypeSessionData    = "session_data"
	MessageTypeSessionUpdate  = "session_update"
	MessageTypeGetSession     = "get_session"
	MessageTypeSubscribe      = "subscribe"
	MessageTypeUnsubscribe    = "unsubscribe"
)

// Envelope is the base message wrapper for all WebSocket messages.
type Envelope struct {
	Type string `json:"type"`
}

// --- Agent → Server ---

type HelloMessage struct {
	Type   string `json:"type"` // MessageTypeHello
	Source string `json:"source"`
	Token  string `json:"token"`
}

type SessionListMessage struct {
	Type     string   `json:"type"` // MessageTypeSessionList
	Sessions []string `json:"sessions"`
}

type SessionDataMessage struct {
	Type      string             `json:"type"` // MessageTypeSessionData
	RequestID string             `json:"requestId"`
	Data      *parser.SessionInfo `json:"data"`
	Error     string             `json:"error,omitempty"`
}

type SessionUpdateMessage struct {
	Type       string `json:"type"` // MessageTypeSessionUpdate
	SessionID  string `json:"sessionId"`
	TotalLines int    `json:"totalLines"`
}

// --- Server → Agent ---

type GetSessionRequest struct {
	Type      string `json:"type"` // MessageTypeGetSession
	RequestID string `json:"requestId"`
	SessionID string `json:"sessionId"`
	Offset    int    `json:"offset"`
	Limit     int    `json:"limit"`
}

type SubscribeRequest struct {
	Type      string `json:"type"` // MessageTypeSubscribe
	SessionID string `json:"sessionId"`
}

type UnsubscribeRequest struct {
	Type      string `json:"type"` // MessageTypeUnsubscribe
	SessionID string `json:"sessionId"`
}
