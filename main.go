package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	// Dev only. In prod, restrict origins.
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{conns: make(map[*websocket.Conn]bool)}
}

func (h *Hub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.conns[c] = true
	h.mu.Unlock()
}

func (h *Hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.conns, c)
	h.mu.Unlock()
	_ = c.Close()
}

func (h *Hub) broadcast(sender *websocket.Conn, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.conns {
		if c == sender {
			continue
		}
		_ = c.WriteMessage(websocket.TextMessage, msg) // best-effort
	}
}

func main() {
	hub := NewHub()

	r := gin.Default()

	// WebSocket signalling endpoint
	r.GET("/ws", func(c *gin.Context) {
		ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("upgrade:", err)
			return
		}
		hub.add(ws)
		log.Println("client connected")

		// Read loop: keeps connection alive + detects disconnect
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				break
			}
			hub.broadcast(ws, msg)
		}

		hub.remove(ws)
		log.Println("client disconnected")
	})

	// Serve landing page.
	r.GET("/", func(c *gin.Context) {
		c.File("./public/index.html")
	})

	// Browser usually requests this automatically; return empty to avoid 404 noise.
	r.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	log.Println("Open http://localhost:3000")
	if err := r.Run(":3000"); err != nil {
		log.Fatal(err)
	}
}
