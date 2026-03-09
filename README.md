# ClawView

A web-based viewer for OpenClaw session JSONL files with filtering, search, and export capabilities.

## Features

- View OpenClaw session events in a clean, organized interface
- Display assistant thinking content with visual distinction
- Filter events by type, tool name, time range, and text search
- Export sessions to PDF with syntax highlighting
- Dark mode support
- Rate limiting for API protection
- Responsive design for desktop, tablet, and mobile

## Installation

### Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- npm or yarn

### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Create a configuration file (optional):
   ```bash
   cp config.example.yaml config.yaml
   # Edit config.yaml with your settings
   ```

4. Set environment variables (optional):
   ```bash
   export JSONL_DIR=/path/to/your/sessions
   export PORT=8080
   ```

5. Build and run:
   ```bash
   go build -o clawview cmd/server/main.go
   ./clawview
   ```

### Frontend Setup

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Create environment file:
   ```bash
   cp .env.example .env
   # Edit .env if needed (default: http://localhost:8080)
   ```

4. For development:
   ```bash
   npm run dev
   ```

5. For production build:
   ```bash
   npm run build
   ```

## Configuration

### Backend Configuration

The backend can be configured via environment variables or `config.yaml`:

**Environment Variables:**
- `JSONL_DIR`: Directory containing session JSONL files (required)
- `PORT`: Server port (default: 8080)
- `HOST`: Server host (default: 0.0.0.0)
- `CORS_ORIGIN`: CORS origin (default: *)
- `MAX_FILE_SIZE`: Maximum file size in bytes (default: 1GB)
- `PAGE_SIZE`: Default page size for pagination (default: 100)

**config.yaml:**
```yaml
jsonl_dir: "/path/to/sessions"
server:
  port: "8080"
  host: "0.0.0.0"
  cors_origin: "*"
limits:
  max_file_size: 1073741824
  page_size: 100
  max_search_results: 1000
```

### Frontend Configuration

The frontend uses `/session/api/` prefix for all API calls, which is proxied to the backend through Vite's dev server configuration.

```
## API Endpoints

- `GET /api/health` - Health check
- `GET /api/config` - Server configuration
- `GET /api/session/:sessionId` - Get session events with filtering
- `GET /api/session/:sessionId/export` - Export session to PDF

### Query Parameters

- `offset`: Pagination offset (default: 0)
- `limit`: Page size (default: 100, max: 1000)
- `eventType`: Filter by event type
- `toolName`: Filter by tool name
- `search`: Full-text search
- `startTime`: Filter events after this time (ISO8601)
- `endTime`: Filter events before this time (ISO8601)

## Development

### Running Tests

Backend:
```bash
cd backend
go test ./...
```

### Building for Production

1. Build frontend:
   ```bash
   cd frontend
   npm run build
   ```

2. Copy frontend build to backend:
   ```bash
   cp -r frontend/dist backend/static
   ```

3. Build backend:
   ```bash
   cd backend
   go build -o clawview cmd/server/main.go
   ```

4. Run:
   ```bash
   ./clawview
   ```

## License

MIT
