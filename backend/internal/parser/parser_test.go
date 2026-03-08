package parser

import (
	"strings"
	"testing"
)

func makeReader(lines ...string) *strings.Reader {
	return strings.NewReader(strings.Join(lines, "\n"))
}

func TestParseSessionHeader(t *testing.T) {
	r := makeReader(
		`{"type":"session","version":3,"id":"abc123","timestamp":"2026-03-06T06:16:21.982Z","cwd":"/tmp"}`,
		`{"type":"message","id":"m1","parentId":null,"timestamp":"2026-03-06T06:16:22.000Z","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}`,
	)
	info, err := parseFromReader(r, "/tmp/abc123.jsonl", 1000, FilterOptions{Limit: 100})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.TotalLines != 2 {
		t.Errorf("expected 2 total lines, got %d", info.TotalLines)
	}
	if len(info.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(info.Events))
	}
	if info.Events[0].Type != "session" {
		t.Errorf("expected first event type 'session', got %q", info.Events[0].Type)
	}
	if info.Events[0].Line != 1 {
		t.Errorf("expected line 1, got %d", info.Events[0].Line)
	}
}

func TestParseWithOffset(t *testing.T) {
	r := makeReader(
		`{"type":"session","version":3,"id":"abc123","timestamp":"2026-03-06T06:00:00Z","cwd":"/tmp"}`,
		`{"type":"message","id":"m1","timestamp":"2026-03-06T06:01:00Z","message":{"role":"user","content":"hello"}}`,
		`{"type":"message","id":"m2","timestamp":"2026-03-06T06:02:00Z","message":{"role":"assistant","content":"hi"}}`,
	)
	info, err := parseFromReader(r, "/tmp/test.jsonl", 500, FilterOptions{Offset: 1, Limit: 100})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(info.Events))
	}
	if info.Events[0].Type != "message" {
		t.Errorf("expected message, got %q", info.Events[0].Type)
	}
}

func TestParseWithLimit(t *testing.T) {
	r := makeReader(
		`{"type":"session","version":3,"id":"abc123","timestamp":"2026-03-06T06:00:00Z","cwd":"/tmp"}`,
		`{"type":"message","id":"m1","timestamp":"2026-03-06T06:01:00Z","message":{"role":"user","content":"hello"}}`,
		`{"type":"message","id":"m2","timestamp":"2026-03-06T06:02:00Z","message":{"role":"assistant","content":"hi"}}`,
	)
	info, err := parseFromReader(r, "/tmp/test.jsonl", 500, FilterOptions{Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(info.Events))
	}
	if !info.HasMore {
		t.Error("expected hasMore to be true")
	}
	if info.NextOffset != 2 {
		t.Errorf("expected nextOffset 2, got %d", info.NextOffset)
	}
}

func TestMalformedLines(t *testing.T) {
	r := makeReader(
		`{"type":"session","version":3,"id":"abc123","timestamp":"2026-03-06T06:00:00Z","cwd":"/tmp"}`,
		`this is not json`,
		`{"type":"message","id":"m1","timestamp":"2026-03-06T06:01:00Z","message":{"role":"user","content":"hello"}}`,
	)
	info, err := parseFromReader(r, "/tmp/test.jsonl", 500, FilterOptions{Limit: 100})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.TotalLines != 3 {
		t.Errorf("expected 3 total lines, got %d", info.TotalLines)
	}
	if len(info.Events) != 2 {
		t.Errorf("expected 2 events (malformed skipped), got %d", len(info.Events))
	}
	if len(info.MalformedLines) != 1 || info.MalformedLines[0] != 2 {
		t.Errorf("expected malformed line at line 2, got %v", info.MalformedLines)
	}
}

func TestValidateSessionID(t *testing.T) {
	tests := []struct {
		id    string
		valid bool
	}{
		{"abc123", true},
		{"1dd3f24b-6fdc-4a3d-800e-9df129f33987", true},
		{"session.2024", true},
		{"../../etc/passwd", false},
		{"", false},
		{".hidden", false},
		{"-start", false},
		{strings.Repeat("a", 129), false},
	}
	for _, tt := range tests {
		err := ValidateSessionID(tt.id)
		if tt.valid && err != nil {
			t.Errorf("expected %q to be valid, got error: %v", tt.id, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("expected %q to be invalid", tt.id)
		}
	}
}
