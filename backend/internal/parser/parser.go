package parser

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var safeSessionIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

func ValidateSessionID(sessionID string) error {
	if !safeSessionIDRe.MatchString(sessionID) {
		return fmt.Errorf("invalid session ID: %s", sessionID)
	}
	return nil
}

type Event struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	ParentID  string          `json:"parentId,omitempty"`
	Timestamp string          `json:"timestamp,omitempty"`
	Line      int             `json:"line"`
	Raw       json.RawMessage `json:"raw"`
}

type Message struct {
	Role    string `json:"role,omitempty"`
	Content any    `json:"content,omitempty"`
}

type EventWithMessage struct {
	Type       string   `json:"type"`
	ID         string   `json:"id,omitempty"`
	ParentID   string   `json:"parentId,omitempty"`
	Timestamp  string   `json:"timestamp,omitempty"`
	Message    *Message `json:"message,omitempty"`
	CustomType string   `json:"customType,omitempty"`
}

type SessionInfo struct {
	SessionID  string  `json:"sessionId"`
	FilePath   string  `json:"filePath"`
	FileSize   int64   `json:"fileSize"`
	TotalLines    int            `json:"totalLines"`
	Events        []Event        `json:"events"`
	HasMore       bool           `json:"hasMore"`
	NextOffset    int            `json:"nextOffset"`
	MalformedLines []int         `json:"malformedLines,omitempty"`
}

type FilterOptions struct {
	Offset    int
	Limit     int
	EventType string
	ToolName  string
	Search    string
	StartTime string
	EndTime   string
}

func ParseSessionFile(filePath string, opts FilterOptions) (*SessionInfo, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	return parseFromReader(f, filePath, stat.Size(), opts)
}

func parseFromReader(r io.Reader, filePath string, fileSize int64, opts FilterOptions) (*SessionInfo, error) {
	if opts.Limit <= 0 {
		opts.Limit = 100
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024) // up to 10MB per line

	var events []Event
	var malformedLines []int
	totalLines := 0
	matchedCount := 0
	lineNum := 0

	var startTime, endTime time.Time
	if opts.StartTime != "" {
		if t, err := time.Parse(time.RFC3339, opts.StartTime); err == nil {
			startTime = t
		}
	}
	if opts.EndTime != "" {
		if t, err := time.Parse(time.RFC3339, opts.EndTime); err == nil {
			endTime = t
		}
	}

	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}

		totalLines++

		// Check if line is valid UTF-8
		if !utf8.Valid(line) {
			// Convert non-UTF8 bytes to hex representation
			hexLine := []byte(fmt.Sprintf(`{"type":"error","line":%d,"error":"non-UTF8 content","hex":"%s"}`, lineNum, hex.EncodeToString(line)))
			raw := make(json.RawMessage, len(hexLine))
			copy(raw, hexLine)

			if matchedCount >= opts.Offset && len(events) < opts.Limit {
				events = append(events, Event{
					Type:      "error",
					Line:      lineNum,
					Raw:       raw,
				})
			}
			matchedCount++
			continue
		}

		var base EventWithMessage
		if err := json.Unmarshal(line, &base); err != nil {
			malformedLines = append(malformedLines, lineNum)
			continue
		}

		if !matchesFilter(&base, opts, startTime, endTime) {
			continue
		}

		matchedCount++
		if matchedCount <= opts.Offset {
			continue
		}

		if len(events) < opts.Limit {
			raw := make(json.RawMessage, len(line))
			copy(raw, line)
			events = append(events, Event{
				Type:      base.Type,
				ID:        base.ID,
				ParentID:  base.ParentID,
				Timestamp: base.Timestamp,
				Line:      lineNum,
				Raw:       raw,
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file at line %d: %w", lineNum, err)
	}

	hasMore := matchedCount > opts.Offset+len(events)
	nextOffset := opts.Offset + len(events)

	return &SessionInfo{
		SessionID:      "",
		FilePath:       filePath,
		FileSize:       fileSize,
		TotalLines:     totalLines,
		Events:         events,
		HasMore:        hasMore,
		NextOffset:     nextOffset,
		MalformedLines: malformedLines,
	}, nil
}

func matchesFilter(evt *EventWithMessage, opts FilterOptions, startTime, endTime time.Time) bool {
	if opts.EventType != "" && evt.Type != opts.EventType {
		return false
	}

	if opts.ToolName != "" {
		if !matchesToolName(evt, opts.ToolName) {
			return false
		}
	}

	if !startTime.IsZero() || !endTime.IsZero() {
		if evt.Timestamp != "" {
			if t, err := time.Parse(time.RFC3339, evt.Timestamp); err == nil {
				if !startTime.IsZero() && t.Before(startTime) {
					return false
				}
				if !endTime.IsZero() && t.After(endTime) {
					return false
				}
			}
		}
	}

	if opts.Search != "" {
		if !matchesSearch(evt, opts.Search) {
			return false
		}
	}

	return true
}

func matchesToolName(evt *EventWithMessage, toolName string) bool {
	if evt.Message == nil {
		return false
	}
	// Check toolResult messages
	if evt.Message.Role == "toolResult" {
		// Raw JSON check needed - we check via content
		return false // will be handled by raw search
	}
	// Check assistant messages with toolCall content
	if evt.Message.Role == "assistant" {
		if content, ok := evt.Message.Content.([]any); ok {
			for _, item := range content {
				if m, ok := item.(map[string]any); ok {
					if m["type"] == "toolCall" && m["name"] == toolName {
						return true
					}
				}
			}
		}
	}
	return false
}

func matchesSearch(evt *EventWithMessage, search string) bool {
	searchLower := strings.ToLower(search)

	if evt.Message != nil {
		if matchesContentSearch(evt.Message.Content, searchLower) {
			return true
		}
	}

	if strings.Contains(strings.ToLower(evt.Type), searchLower) {
		return true
	}
	if evt.CustomType != "" && strings.Contains(strings.ToLower(evt.CustomType), searchLower) {
		return true
	}

	return false
}

func matchesContentSearch(content any, searchLower string) bool {
	switch c := content.(type) {
	case string:
		return strings.Contains(strings.ToLower(c), searchLower)
	case []any:
		for _, item := range c {
			if m, ok := item.(map[string]any); ok {
				if text, ok := m["text"].(string); ok {
					if strings.Contains(strings.ToLower(text), searchLower) {
						return true
					}
				}
				if name, ok := m["name"].(string); ok {
					if strings.Contains(strings.ToLower(name), searchLower) {
						return true
					}
				}
			}
		}
	}
	return false
}
