# ClawView - OpenClaw Session Viewer Specification

## Project Overview

ClawView is a web application for viewing and analyzing OpenClaw session JSONL files. It provides a clean, structured interface to browse session transcripts, filter events, search content, and export data.

## Core Functionality

### Session Access
- **URL-based routing**: Access sessions via `/session/{sessionId}` (e.g., `/session/abc123`)
- **Manual input**: Text input field to enter session ID directly
- **File location**: Sessions stored at `{JSONL_DIR}/{sessionId}.jsonl`
- **Agent support**: Files organized by agent: `{JSONL_DIR}/agents/{agentId}/sessions/{sessionId}.jsonl`

### Data Display
- **Structured table/list view**: Display events in chronological order
- **Concise event cards**: Show meaningful content extracted from events, not raw JSON
- **Content extraction**: Extract and display actual content based on event type and role:
  - `message` (role=`user`):
    - Display a "user" role badge
    - Render all text from `message.content` array as markdown paragraphs
    - Each text block should be rendered as a separate paragraph
  - `message` (role=`assistant`, text blocks):
    - Display an "assistant" role badge
    - Render text content blocks as markdown
    - For `toolCall` content blocks:
      - Display each tool call on a separate line
      - Show tool name in a badge (e.g., badge: "read", "bash", "edit")
      - Display arguments indented below the tool name
      - Show each argument key in a badge with its value (e.g., badge: "path" → `/path/to/file`)
  - `message` (role=`toolResult`):
    - Display a "toolResult" role badge with the tool name (e.g., "toolResult: read")
    - Render the content as markdown (from `message.content` array)
    - Support full markdown rendering (not truncated)
  - `session`: Show session ID and working directory (`cwd`)
  - `custom`: Show `customType` label and a summary of `data` fields
  - `thinking_level_change`: Show the `thinkingLevel` value (e.g., "Thinking level: off")
  - `error`: Show the `error` message text
  - Unknown types: Show event type as label with no content preview
- **Details modal**: Click "Details" button to open modal with full JSON
- **JSON tree view**: Modal shows collapsible/expandable JSON trees (expanded by default)
- **Syntax highlighting**: Color-coded JSON and code blocks in modal
- **Line numbers**: Show JSONL line numbers for each event
- **Copy functionality**: Copy individual fields, entire events, or selected text from modal

### Filtering & Search
- **Time range filter**: Filter events by timestamp range (start/end datetime)
- **Event type filter**: Filter by event type (message, session, custom, tool_execution_*, etc.)
- **Tool/action filter**: Filter by tool name (read, write, bash, etc.)
- **Text search**: Full-text search across message content and event data
- **Combined filters**: All filters work together (AND logic)

### Export
- **PDF export**: Export filtered/searched results to PDF format
- **Preserve formatting**: Maintain syntax highlighting and structure in exports

### Performance
- **Lazy loading**: Load events incrementally as user scrolls
- **Large file handling**: Stream and process files >100MB efficiently
- **Pagination**: Configurable page size for event batches

### Real-time Updates
- **File watching with SSE**: Use filesystem watching (fsnotify in Go) to detect file changes and push notifications via Server-Sent Events
- **SSE connection**: Establish persistent SSE connection to `/api/session/:sessionId/watch` endpoint
- **Push notifications**: Backend pushes events when file changes are detected (new lines added)
- **Always-visible notification bar**: Fixed bar at the bottom of the page with different states:
  - **Connected, no new events**: "Watching for new events..." with a pulse/spinner icon
  - **Connected, new events available**: "X new events available - Click to load" with a badge showing count
  - **Disconnected**: "Disconnected - Click to refresh" as a clickable refresh button
- **Manual load**: Click the notification bar to append new events to the end of the current list (no page refresh)
- **Incremental loading**: Only fetch events added since the last known event (using line number/offset)
- **Connection management**: Auto-reconnect on connection loss with exponential backoff
- **Fallback to polling**: If SSE is not supported or fails, fall back to polling every 5 seconds
- **Visual states**: Use color coding (green for connected, yellow for new events, red/gray for disconnected)

## Technical Architecture

### Frontend
- **Framework**: React 18+ with TypeScript
- **Build tool**: Vite
- **UI library**: Tailwind CSS + shadcn/ui components
- **Routing**: React Router for URL-based session access
- **State management**: React Context or Zustand for app state
- **JSON rendering**: react-json-view or similar for tree view in details modal
- **Markdown rendering**: react-markdown or marked.js for rendering message content
- **Syntax highlighting**: Prism.js or highlight.js for code blocks in markdown
- **PDF generation**: jsPDF or react-pdf
- **SSE client**: Native EventSource API with reconnection logic

### Backend
- **Language**: Go 1.21+
- **Web framework**: Gin or Echo
- **API design**: RESTful JSON API
- **File handling**: Streaming JSONL parser for large files
- **File watching**: fsnotify library for detecting file changes
- **SSE support**: Server-Sent Events for real-time push notifications
- **CORS**: Enabled for local development

### API Endpoints

#### GET /api/config
Returns server configuration
```json
{
  "jsonlDir": "/path/to/sessions",
  "maxFileSize": 1073741824,
  "pageSize": 100
}
```

#### GET /api/session/:sessionId
Returns session metadata and first page of events
```json
{
  "sessionId": "abc123",
  "filePath": "/path/to/abc123.jsonl",
  "fileSize": 12345,
  "totalLines": 150,
  "events": [...],
  "hasMore": true,
  "nextOffset": 100
}
```

Query parameters:
- `offset` (int): Starting line number (default: 0)
- `limit` (int): Number of events to return (default: 100)
- `eventType` (string): Filter by event type
- `toolName` (string): Filter by tool name
- `search` (string): Full-text search query
- `startTime` (ISO8601): Filter events after this timestamp
- `endTime` (ISO8601): Filter events before this timestamp

#### GET /api/session/:sessionId/check
Check for new events since a given offset (for polling fallback)
```json
{
  "sessionId": "abc123",
  "currentTotalLines": 180,
  "newEventCount": 30,
  "hasNewEvents": true
}
```

Query parameters:
- `lastOffset` (int): Last known line number (required)

#### GET /api/session/:sessionId/watch
Server-Sent Events endpoint for real-time file change notifications

**SSE Event Format:**
```
event: update
data: {"sessionId":"abc123","currentTotalLines":180,"newEventCount":30}

event: error
data: {"error":"File not found"}

event: ping
data: {"timestamp":"2026-03-08T12:00:00Z"}
```

Query parameters:
- `lastOffset` (int): Last known line number (required)

**SSE Events:**
- `update`: Sent when new events are detected in the file
- `error`: Sent when an error occurs (file deleted, permission denied, etc.)
- `ping`: Sent every 30 seconds to keep connection alive

#### GET /api/session/:sessionId/export
Exports session data as PDF
- Same query parameters as GET /api/session/:sessionId
- Returns PDF file with Content-Type: application/pdf

#### GET /api/health
Health check endpoint
```json
{
  "status": "ok",
  "version": "1.0.0"
}
```

## OpenClaw Session JSONL Format

### File Structure
Each session JSONL file contains one JSON object per line. The first line is always a session header.

### Session Header (Line 1)
```json
{
  "type": "session",
  "version": 3,
  "id": "abc123-def456-...",
  "timestamp": "2026-03-06T06:16:21.982Z",
  "cwd": "/path/to/working/directory"
}
```

### Event Types

#### Message Events
Messages from user, assistant, or tool results.

**User Message:**
```json
{
  "type": "message",
  "id": "msg-id",
  "parentId": "parent-id",
  "timestamp": "2026-03-06T06:16:22.056Z",
  "message": {
    "role": "user",
    "content": [
      {
        "type": "text",
        "text": "User's message text"
      }
    ],
    "timestamp": 1772777782053
  }
}
```

**Assistant Message with Tool Calls:**
```json
{
  "type": "message",
  "id": "msg-id",
  "parentId": "parent-id",
  "timestamp": "2026-03-06T06:16:27.546Z",
  "message": {
    "role": "assistant",
    "content": [
      {
        "type": "toolCall",
        "id": "tooluse_xyz",
        "name": "read",
        "arguments": {
          "file_path": "/path/to/file.txt"
        }
      }
    ],
    "api": "anthropic-messages",
    "provider": "claude",
    "model": "claude-opus-4-6",
    "usage": {
      "input": 168,
      "output": 97,
      "cacheRead": 20937,
      "cacheWrite": 873,
      "totalTokens": 22075,
      "cost": {
        "input": 0.0000025,
        "output": 0.0000485,
        "cacheRead": 0.0002094,
        "cacheWrite": 0.0000873,
        "total": 0.0002477
      }
    },
    "stopReason": "tool_use",
    "timestamp": 1772777787546
  }
}
```

**Tool Result:**
```json
{
  "type": "message",
  "id": "msg-id",
  "parentId": "parent-id",
  "timestamp": "2026-03-06T06:16:27.561Z",
  "message": {
    "role": "toolResult",
    "toolCallId": "tooluse_xyz",
    "toolName": "read",
    "content": [
      {
        "type": "text",
        "text": "File contents here..."
      }
    ],
    "isError": false,
    "timestamp": 1772777787556
  }
}
```

#### Custom Events
```json
{
  "type": "custom",
  "customType": "model-snapshot",
  "data": {
    "timestamp": 1772777782045,
    "provider": "claude",
    "modelApi": "anthropic-messages",
    "modelId": "claude-opus-4-6"
  },
  "id": "event-id",
  "parentId": "parent-id",
  "timestamp": "2026-03-06T06:16:22.045Z"
}
```

#### Thinking Level Change
```json
{
  "type": "thinking_level_change",
  "id": "event-id",
  "parentId": "parent-id",
  "timestamp": "2026-03-06T06:16:22.044Z",
  "thinkingLevel": "off"
}
```

#### Other Event Types
The following event types may also appear:
- `auto_compaction_start` / `auto_compaction_end`
- `auto_retry_start` / `auto_retry_end`
- `session_start`, `session_switch`, `session_fork`, `session_compact`, `session_shutdown`
- `agent_start`, `agent_end`, `turn_start`, `turn_end`
- `message_start`, `message_update`, `message_end`
- `tool_execution_start`, `tool_execution_update`, `tool_execution_end`
- `tool_call`, `tool_result`
- `model_select`, `user_bash`, `input`

### Content Types
Message content is an array of content blocks:
- `text`: Plain text content
- `toolCall`: Tool invocation with name, id, and arguments
- `toolResult`: Tool execution result (in toolResult messages)

## UI/UX Design

### Layout
Single-page application with:
- **Header**: App title, session ID input, filter controls
- **Main content**: Scrollable event list with lazy loading
- **Event cards**: Each event displayed as a card with:
  - Event type badge
  - Timestamp
  - Line number
  - Expandable JSON tree
  - Copy button

### Color Scheme (Tailwind)
- Background: `bg-slate-50` (light) / `bg-slate-900` (dark)
- Cards: `bg-white` (light) / `bg-slate-800` (dark)
- Borders: `border-slate-200` (light) / `border-slate-700` (dark)
- Text: `text-slate-900` (light) / `text-slate-100` (dark)
- Accent: `text-blue-600` (light) / `text-blue-400` (dark)

### Components (shadcn/ui)
- `Input`: Session ID input field
- `Button`: Action buttons (search, export, copy)
- `Card`: Event display cards
- `Badge`: Event type badges, role badges (user/assistant/toolResult), tool name badges, argument key badges
- `Select`: Filter dropdowns
- `DatePicker`: Time range filter
- `ScrollArea`: Scrollable event list
- `Collapsible`: Expandable JSON trees
- `Toast`: Success/error notifications
- `Alert`: Always-visible fixed notification bar at bottom with three states:
  - Connected idle: "Watching for new events..." (green/blue, with pulse icon)
  - Connected with updates: "X new events available - Click to load" (yellow/orange, with badge)
  - Disconnected: "Disconnected - Click to refresh" (red/gray, clickable button)
- Markdown renderer: For rendering message content with full markdown support (code blocks, lists, links, etc.)

### Responsive Design
- Desktop: Full layout with sidebar filters
- Tablet: Stacked layout with collapsible filters
- Mobile: Single column with bottom sheet filters

## Configuration

### Environment Variables

**Backend (Go):**
```bash
JSONL_DIR=/path/to/sessions          # Required: Path to session files
PORT=8080                             # Optional: Server port (default: 8080)
HOST=0.0.0.0                          # Optional: Server host (default: 0.0.0.0)
MAX_FILE_SIZE=1073741824              # Optional: Max file size in bytes (default: 1GB)
PAGE_SIZE=100                         # Optional: Events per page (default: 100)
CORS_ORIGIN=http://localhost:5173     # Optional: CORS origin (default: *)
SSE_ENABLED=true                      # Optional: Enable SSE for real-time updates (default: true)
SSE_PING_INTERVAL=30000               # Optional: SSE ping interval in ms (default: 30000)
POLL_INTERVAL=5000                    # Optional: Fallback polling interval in ms (default: 5000)
```

**Frontend (React):**
```bash
VITE_API_URL=http://localhost:8080    # Backend API URL
VITE_SSE_ENABLED=true                 # Enable SSE for real-time updates (default: true)
VITE_POLL_INTERVAL=5000               # Fallback polling interval in ms (default: 5000)
VITE_SSE_RECONNECT_DELAY=1000         # Initial SSE reconnect delay in ms (default: 1000)
VITE_SSE_MAX_RECONNECT_DELAY=30000    # Max SSE reconnect delay in ms (default: 30000)
```

### Configuration File
Optional `config.yaml` for backend:
```yaml
jsonl_dir: /path/to/sessions
server:
  port: 8080
  host: 0.0.0.0
  cors_origin: "*"
limits:
  max_file_size: 1073741824  # 1GB
  page_size: 100
  max_search_results: 1000
realtime:
  sse_enabled: true
  sse_ping_interval: 30000  # 30 seconds
  poll_interval: 5000       # Fallback polling interval
```

## Error Handling

### Backend Errors
1. **Session not found (404)**
   - File doesn't exist at expected path
   - Return: `{"error": "Session not found", "sessionId": "abc123"}`

2. **Invalid JSONL (400)**
   - Malformed JSON on a line
   - Return: `{"error": "Invalid JSONL at line 42", "line": 42, "details": "..."}`

3. **File too large (413)**
   - File exceeds MAX_FILE_SIZE
   - Return: `{"error": "File too large", "size": 2147483648, "maxSize": 1073741824}`

4. **Permission denied (403)**
   - Cannot read file due to permissions
   - Return: `{"error": "Permission denied", "path": "/path/to/file"}`

5. **Invalid session ID (400)**
   - Session ID contains invalid characters
   - Return: `{"error": "Invalid session ID", "sessionId": "../../etc/passwd"}`

### Frontend Error Handling
- Display error messages in toast notifications
- Show empty state when no events found
- Gracefully handle network errors with retry button
- Show loading skeletons during data fetch

### Edge Cases
1. **Empty JSONL files**: Show "No events in this session" message
2. **Very long lines (>10MB)**: Truncate display, show "View full content" button
3. **Non-UTF8 content**: Display as hex or show encoding error
4. **Concurrent access**: Read-only access, no locking needed
5. **Malformed timestamps**: Display raw value, don't crash
6. **Missing required fields**: Show "N/A" or placeholder values
7. **File deleted during watch**: Close SSE connection, show error notification
8. **File renamed/moved**: Detect via fsnotify, close connection gracefully
9. **Multiple clients watching same file**: Each client gets independent SSE connection
10. **Network interruption**: Auto-reconnect with exponential backoff, fall back to polling if SSE fails repeatedly

## Security Considerations

### Path Traversal Prevention
- Validate session IDs against regex: `^[a-z0-9][a-z0-9._-]{0,127}$`
- Resolve all paths to absolute paths within JSONL_DIR
- Reject any path that escapes JSONL_DIR

### Input Validation
- Sanitize all user inputs (session ID, search queries, filters)
- Limit search query length (max 1000 characters)
- Validate timestamp formats (ISO8601)
- Limit offset/limit parameters (max offset: 1000000, max limit: 1000)

### Rate Limiting
- Implement rate limiting on API endpoints (100 requests/minute per IP)
- Throttle export endpoint (10 exports/minute per IP)

### CORS
- Configure CORS to allow only trusted origins in production
- Use wildcard (*) only in development

## Testing Strategy

### Backend Tests (Go)
1. **Unit tests**:
   - JSONL parsing logic
   - Filtering and search algorithms
   - Path validation and security
   - Error handling
   - File watching and SSE event generation

2. **Integration tests**:
   - API endpoint responses
   - File streaming and pagination
   - Filter combinations
   - Export functionality
   - SSE connection lifecycle (connect, update, disconnect, reconnect)
   - File change detection and notification delivery

3. **Test fixtures**:
   - Sample JSONL files with various event types
   - Edge cases (empty files, malformed JSON, huge files)
   - Security test cases (path traversal attempts)
   - File modification scenarios (append, truncate, delete, rename)

### Test Coverage Target
- Minimum 80% code coverage for backend
- Focus on critical paths: file reading, filtering, security

## Deployment

### Build Process
```bash
# Frontend
cd frontend
npm install
npm run build
# Output: frontend/dist/

# Backend
cd backend
go build -o clawview
# Output: backend/clawview
```

### Directory Structure
```
/opt/clawview/
├── clawview              # Go binary
├── static/               # Frontend build (from frontend/dist/)
│   ├── index.html
│   ├── assets/
│   └── ...
├── config.yaml           # Configuration file
└── sessions/             # JSONL files (or symlink)
    └── agents/
        ├── main/
        │   └── sessions/
        │       ├── abc123.jsonl
        │       └── ...
        └── db-query/
            └── sessions/
                └── ...
```

### Systemd Service
```ini
[Unit]
Description=ClawView - OpenClaw Session Viewer
After=network.target

[Service]
Type=simple
User=clawview
WorkingDirectory=/opt/clawview
ExecStart=/opt/clawview/clawview
Restart=on-failure
Environment="JSONL_DIR=/opt/clawview/sessions"
Environment="PORT=8080"

[Install]
WantedBy=multi-user.target
```

### Nginx Reverse Proxy
```nginx
server {
    listen 80;
    server_name clawview.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

## Documentation

### README.md
- Project overview and features
- Installation instructions
- Configuration guide
- Usage examples
- Development setup
- Troubleshooting

### Config Examples
- `config.example.yaml`: Sample configuration file
- `.env.example`: Sample environment variables
- `docker-compose.example.yml`: Docker deployment example (optional)

## Future Enhancements (Out of Scope)
- Session list/browse functionality
- Multi-session comparison
- Advanced analytics (token usage, cost tracking)
- User authentication
- Session annotations/notes
- Export to other formats (JSON, CSV, Markdown)
- Dark mode toggle
- Keyboard shortcuts
- Session tree visualization (parent/child relationships)
- WebSocket-based bidirectional communication (currently using SSE for server-to-client push)

## Success Criteria
1. Successfully load and display any valid OpenClaw session JSONL file
2. Filter and search work correctly with all combinations
3. Lazy loading handles files >100MB without performance issues
4. PDF export generates readable, formatted output
5. All security validations prevent path traversal and injection attacks
6. Backend tests achieve >80% code coverage
7. Application runs stably on self-hosted server
8. Documentation is clear and complete for setup and usage

## Timeline Estimate
- **Backend development**: 2-3 weeks
  - JSONL parsing and streaming: 3-4 days
  - API endpoints: 3-4 days
  - Filtering and search: 2-3 days
  - PDF export: 2-3 days
  - Testing: 3-4 days
- **Frontend development**: 2-3 weeks
  - React setup and routing: 2 days
  - UI components: 4-5 days
  - Event display and JSON tree: 3-4 days
  - Filtering and search UI: 2-3 days
  - Lazy loading: 2-3 days
  - Polish and responsive design: 2-3 days
- **Integration and deployment**: 1 week
  - Integration testing: 2-3 days
  - Deployment setup: 2-3 days
  - Documentation: 2 days

**Total**: 5-7 weeks for production-ready application
