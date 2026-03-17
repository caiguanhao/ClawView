# Remote Agent Setup

This guide explains how to set up ClawView to read sessions from remote servers using the agent feature.

## Architecture

```
Server A (no public IP)          Server B (ClawView)
┌─────────────────┐             ┌──────────────────────┐
│  claw-agent      │────WS────→│  ClawView Backend     │
│                  │  outbound  │  /api/ws/agent        │
│  Watches local   │  connection│                      │
│  session files   │            │  Proxies to frontend  │
└─────────────────┘             └──────────────────────┘
```

Server A initiates the WebSocket connection to Server B, solving the "no public IP" problem.

## Setup

### 1. Server B (ClawView) Configuration

Enable agent support by setting environment variables:

```bash
export AGENT_ENABLED=true
export AGENT_TOKEN="your-secret-token-here"
```

Or in `config.yaml`:

```yaml
agent:
  enabled: true
  token: "your-secret-token-here"
```

Start the server:

```bash
./server
```

The WebSocket endpoint will be available at: `ws://your-server:8080/api/ws/agent`

### 2. Server A (Agent) Setup

Build the agent:

```bash
cd backend
go build -o claw-agent ./cmd/agent
```

Run the agent:

```bash
./claw-agent \
  -server ws://server-b-hostname:8080/api/ws/agent \
  -token your-secret-token-here \
  -source "server-a" \
  -dir /path/to/sessions
```

**Parameters:**
- `-server`: WebSocket URL of ClawView server (use `wss://` for HTTPS)
- `-token`: Authentication token (must match Server B's `AGENT_TOKEN`)
- `-source`: Friendly name for this agent (e.g., hostname)
- `-dir`: Path to JSONL session directory (e.g., `~/.claude/projects/...`)

### 3. Verify Connection

Check Server B logs for:
```
agent registered: agent-1 (source=server-a)
agent-1: updated 42 sessions
```

Now open ClawView in your browser and you should see sessions from Server A.

## Multiple Agents

You can connect multiple agents to the same ClawView server:

```bash
# Server A
./claw-agent -server ws://clawview:8080/api/ws/agent -token xxx -source office -dir /sessions

# Server C
./claw-agent -server ws://clawview:8080/api/ws/agent -token xxx -source home -dir /sessions

# Server D
./claw-agent -server ws://clawview:8080/api/ws/agent -token xxx -source lab -dir /sessions
```

All sessions will be available in the ClawView UI.

## Security

- **Use HTTPS/WSS in production**: Change `ws://` to `wss://` for encrypted connections
- **Strong token**: Generate a secure random token (e.g., `openssl rand -hex 32`)
- **Firewall**: Only allow WebSocket connections from trusted agents

## Troubleshooting

**Agent can't connect:**
- Check firewall rules on Server B
- Verify the WebSocket URL is correct
- Ensure `AGENT_ENABLED=true` on Server B

**Sessions not showing:**
- Check agent logs for "updated N sessions"
- Verify the `-dir` path contains `.jsonl` files
- Check file permissions

**Connection drops:**
- Agent will automatically reconnect every 5 seconds
- Check network stability between servers

## Running as a Service

### systemd (Linux)

Create `/etc/systemd/system/claw-agent.service`:

```ini
[Unit]
Description=ClawView Agent
After=network.target

[Service]
Type=simple
User=youruser
ExecStart=/path/to/claw-agent \
  -server wss://clawview.example.com/api/ws/agent \
  -token your-token \
  -source server-a \
  -dir /home/youruser/.claude/projects/...
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable claw-agent
sudo systemctl start claw-agent
sudo systemctl status claw-agent
```
