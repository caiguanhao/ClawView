package parser

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var safeSessionIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

func ValidateSessionID(sessionID string) error {
	if !safeSessionIDRe.MatchString(sessionID) {
		return fmt.Errorf("invalid session ID: %s", sessionID)
	}
	return nil
}

// ResolveSessionFile finds the JSONL file for a session ID within dir.
// It prefers an exact match (e.g. "abc.jsonl") and falls back to the
// most recent suffixed file (e.g. "abc.jsonl.20260317").
func ResolveSessionFile(dir, sessionID string) (string, error) {
	exactName := sessionID + ".jsonl"
	prefix := exactName + "."

	var exact string
	var suffixed []string

	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if name == exactName {
			exact = path
		} else if strings.HasPrefix(name, prefix) {
			suffixed = append(suffixed, path)
		}
		return nil
	})

	if exact != "" {
		return exact, nil
	}
	if len(suffixed) > 0 {
		sort.Strings(suffixed)
		return suffixed[len(suffixed)-1], nil
	}
	return "", fmt.Errorf("session not found: %s", sessionID)
}

// ExtractSessionID returns the session ID from a filename like
// "abc.jsonl" or "abc.jsonl.suffix". Returns empty string if not a JSONL file.
func ExtractSessionID(filename string) string {
	if idx := strings.Index(filename, ".jsonl"); idx > 0 {
		return filename[:idx]
	}
	return ""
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
		FileSize:       fileSize,
		TotalLines:     totalLines,
		Events:         events,
		HasMore:        hasMore,
		NextOffset:     nextOffset,
		MalformedLines: malformedLines,
	}, nil
}
