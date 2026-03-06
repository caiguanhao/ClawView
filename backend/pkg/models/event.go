package models

import "encoding/json"

type Event struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	ParentID  string          `json:"parentId,omitempty"`
	Timestamp string          `json:"timestamp,omitempty"`
	Raw       json.RawMessage `json:"-"`
}

type SessionHeader struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	CWD       string `json:"cwd"`
}

type SessionResponse struct {
	SessionID  string   `json:"sessionId"`
	FilePath   string   `json:"filePath"`
	FileSize   int64    `json:"fileSize"`
	TotalLines int      `json:"totalLines"`
	Events     []Event  `json:"events"`
	HasMore    bool     `json:"hasMore"`
	NextOffset int      `json:"nextOffset"`
}
