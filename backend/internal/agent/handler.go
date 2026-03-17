package agent

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// HandleWebSocket is the Gin handler for /api/ws/agent.
func HandleWebSocket(mgr *Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("websocket upgrade failed: %v", err)
			return
		}
		defer conn.Close()

		// First message must be hello with auth
		var hello HelloMessage
		if err := conn.ReadJSON(&hello); err != nil {
			log.Printf("failed to read hello: %v", err)
			return
		}
		if hello.Type != MessageTypeHello {
			log.Printf("expected hello, got: %s", hello.Type)
			return
		}
		if !mgr.Authenticate(hello.Token) {
			conn.WriteJSON(map[string]string{"type": "error", "error": "unauthorized"})
			return
		}

		ac := mgr.Register(hello.Source, conn)
		defer mgr.Unregister(ac)

		// Read loop
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
					log.Printf("agent %s read error: %v", ac.ID, err)
				}
				return
			}
			var env Envelope
			if err := json.Unmarshal(raw, &env); err != nil {
				log.Printf("agent %s: invalid message: %v", ac.ID, err)
				continue
			}

			switch env.Type {
			case MessageTypeSessionList:
				var msg SessionListMessage
				if err := json.Unmarshal(raw, &msg); err != nil {
					log.Printf("agent %s: invalid session_list: %v", ac.ID, err)
					continue
				}
				mgr.UpdateSessions(ac, msg.Sessions)
				log.Printf("agent %s: updated %d sessions", ac.ID, len(msg.Sessions))

			case MessageTypeSessionData:
				mgr.HandleSessionData(ac, raw)

			case MessageTypeSessionUpdate:
				mgr.HandleSessionUpdate(ac, raw)

			default:
				log.Printf("agent %s: unknown message type: %s", ac.ID, env.Type)
			}
		}
	}
}
